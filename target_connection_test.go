package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/aliyun/credentials-go/credentials"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type exampleRAM struct{}

func (exampleRAM) GetCredential() (*credentials.CredentialModel, error) {
	return &credentials.CredentialModel{AccessKeyId: Ptr("unit-id"), AccessKeySecret: Ptr("unit-secret")}, nil
}

type targetRoundTrip func(*http.Request) (*http.Response, error)

func (f targetRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTargetInstanceConnection(t *testing.T) {
	for _, test := range []struct {
		name, domain, token, version, want string
		health                             bool
	}{
		{"known vendor build", "cn-hangzhou.e2b.fc.aliyuncs.com", "instance-token", "0.6.1-microsandbox-20260602", "0.6.1", true},
		{"known build on receipt", "cn-hangzhou.e2b.fc.aliyuncs.com", "instance-token", "0.6.1-microsandbox-20260602", "0.6.1", false},
		{"unrecognized build", "cn-hangzhou.e2b.fc.aliyuncs.com", "instance-token", "0.6.1-unknown", "", true},
		{"missing version", "cn-hangzhou.e2b.fc.aliyuncs.com", "instance-token", "", "", true},
		{"foreign region", "cn-shanghai.e2b.fc.aliyuncs.com", "instance-token", "", "", false},
		{"empty token", "cn-hangzhou.e2b.fc.aliyuncs.com", "", "", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			const team = "test-team"
			const id = "unit-instance"
			const endpoint = "sandbox.cn-hangzhou.aliyuncs.com"
			reqTimeout := time.Second
			var read, control int
			client, err := NewClient(Config{Endpoint: endpoint, Credential: exampleRAM{}, RequestTimeout: &reqTimeout, HTTPClient: &http.Client{Transport: targetRoundTrip(func(r *http.Request) (*http.Response, error) {
				out := &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("")), Request: r}
				if r.URL.Host == endpoint {
					control++
					if r.Header.Get("Authorization") == "" || r.Header.Get("X-Acs-Version") != "2026-12-15" || r.Header.Get("X-API-Key") != "" {
						t.Fatal("incorrect control credentials")
					}
					payload := map[string]any{"requestId": "rid", "code": "OK", "message": "", "sandbox": map[string]any{"sandboxId": id, "state": "running", "teamId": team, "onTimeout": "kill", "autoResume": false, "domain": test.domain, "accessToken": test.token}}
					if !test.health && test.version != "" {
						payload["sandbox"].(map[string]any)["envdVersion"] = test.version
					}
					buf, _ := json.Marshal(payload)
					out.Body = io.NopCloser(strings.NewReader(string(buf)))
					return out, nil
				}
				read++
				if r.URL.Host != "49983-"+id+"."+test.domain || r.URL.Path != "/health" || r.Header.Get("X-Access-Token") != test.token || r.Header.Get("Authorization") != "" {
					t.Fatal("unexpected instance route or credential")
				}
				d, ok := r.Context().Deadline()
				if !ok || time.Until(d) > reqTimeout {
					t.Fatal("health probe exceeded configured timeout")
				}
				out.StatusCode = 204
				if test.version != "" {
					out.Header.Set("X-Envd-Version", test.version)
				}
				return out, nil
			})}})
			if err != nil {
				t.Fatal(err)
			}
			sb, err := client.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: team, TemplateID: Ptr("template")})
			if err != nil || sb.SandboxID != id || sb.version != test.want {
				t.Fatalf("create/bind: %v", err)
			}
			if !test.health && test.version != "" {
				if value, _ := sb.Result.Sandbox.EnvdVersion.Get(); value != test.version || !sb.supports("0.6.1") {
					t.Fatal("raw receipt or runtime version lost")
				}
			}
			if control != 1 || (read == 1) != test.health {
				t.Errorf("%d control and %d instance calls", control, read)
			}
			if test.want == "" {
				if _, err := sb.IsRunning(context.Background()); !errors.Is(err, ErrDataUnavailable) {
					t.Errorf("missing data connection: %v", err)
				}
			}
		})
	}
}

// Local HTTP cases cover the two documented terminal states and a refused
// cleanup when the instance no longer matches the test's private marker.
func TestOwnedTargetRelease(t *testing.T) {
	for _, tc := range []struct {
		name, state, observed string
		wantDeletes           int
		wantErr               bool
	}{
		{"terminal record", "terminated", "marker", 1, false},
		{"removed record", "gone", "marker", 1, false},
		{"foreign marker", "running", "foreign", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deletions atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				action := r.Header.Get("X-Acs-Action")
				if action == "DeleteSandbox" {
					deletions.Add(1)
					_, _ = io.WriteString(w, `{"code":"OK","message":"","requestId":"r"}`)
					return
				}
				if action != "GetSandbox" {
					t.Errorf("unexpected operation %s", action)
					w.WriteHeader(400)
					return
				}
				state := "running"
				if deletions.Load() > 0 {
					state = tc.state
					if state == "gone" {
						w.WriteHeader(404)
						_, _ = io.WriteString(w, `{"code":"SandboxNotFound","message":"gone"}`)
						return
					}
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"requestId": "r", "code": "OK", "message": "", "sandbox": map[string]any{"sandboxId": "sb", "state": state, "teamId": "t", "onTimeout": "kill", "autoResume": false, "metadata": map[string]string{"go-sdk-test": tc.observed}}})
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			err = releaseOwnedTargetSandbox(t.Context(), c, "t", "sb", "marker")
			if (err != nil) != tc.wantErr || int(deletions.Load()) != tc.wantDeletes {
				t.Errorf("release: %v; deletions=%d", err, deletions.Load())
			}
		})
	}
}

func TestTargetFromConnectionUsesExplicitVersion(t *testing.T) {
	c, err := NewClient(Config{Endpoint: "sandbox.cn-hangzhou.aliyuncs.com", Credential: exampleRAM{}, HTTPClient: &http.Client{Transport: targetRoundTrip(func(*http.Request) (*http.Response, error) {
		t.Fatal("constructing a handle must not perform I/O")
		return nil, nil
	})}})
	if err != nil {
		t.Fatal(err)
	}
	domain := "cn-hangzhou.e2b.fc.aliyuncs.com"
	result := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "test-id", TeamID: Ptr("team"), Domain: &domain, AccessToken: Ptr("example-token")}}
	sb, err := c.Sandbox.FromConnection(result, DataConnection{Version: "0.6.1", URL: "https://49983-test-id." + domain})
	if err != nil || sb.SandboxID != "test-id" || sb.TeamID != "team" || sb.Runtime.version != "0.6.1" {
		t.Fatalf("could not restore instance from receipt: %v", err)
	}
	if _, err = c.Sandbox.FromConnection(result, DataConnection{Version: "0.6.1", URL: "https://49983-other-id." + domain}); err == nil {
		t.Fatal("accepted another instance's data origin")
	}
}
