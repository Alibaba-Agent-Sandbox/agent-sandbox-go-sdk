package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestPreviewSandboxMethods(t *testing.T) {
	const team = "test-team"
	const id = "test-instance"
	const key = "test-fixture"
	base := map[string]any{"sandboxID": id, "teamID": team, "domain": "cn-test.e2b.fc.aliyuncs.com", "envdVersion": "0.6.1", "envdAccessToken": "fixture-envd", "state": "running", "templateID": "tmpl", "metadata": map[string]string{"userKey": "ok", "fc.sandbox.private": "hidden"}}
	base["volumeMounts"] = []any{map[string]any{"name": "reports", "path": "/mnt/reports", "unusedToken": "hidden"}}
	var calls atomic.Int32
	serve := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("X-API-Key") != key || r.Header.Get("Authorization") != "" {
			t.Error("incorrect control credentials")
		}
		w.Header().Set("Should-Retry", "false")
		w.Header().Set("Set-Cookie", "secret fixture")
		w.Header().Set("X-Request-Id", "header")
		var body map[string]any
		if r.ContentLength > 0 {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /sandboxes":
			if body["templateID"] != "tmpl" || body["secure"] != true {
				t.Error("incorrect create form")
			}
			w.WriteHeader(201)
			_ = json.NewEncoder(w).Encode(base)
		case "GET /v2/sandboxes":
			w.Header().Set("X-Next-Token", "next")
			_ = json.NewEncoder(w).Encode([]any{base})
		case "GET /sandboxes/" + id, "POST /sandboxes/" + id + "/connect":
			_ = json.NewEncoder(w).Encode(base)
		case "POST /sandboxes/" + id + "/timeout":
			if body["timeout"] != float64(60) {
				t.Error("expected service minimum")
			}
			w.WriteHeader(204)
		case "POST /sandboxes/" + id + "/pause", "DELETE /sandboxes/" + id:
			w.WriteHeader(204)
		case "POST /sandboxes/" + id + "/fc-l4-ip":
			fmt.Fprint(w, `{"host":"host.test","port":2048,"internalPort":80,"protocol":"tcp"}`)
		default:
			t.Errorf("unexpected request %v %v", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer serve.Close()
	c, err := NewClient(Config{Endpoint: serve.URL, SandboxEndpoint: serve.URL, APIKey: key, APIKeyTeamID: team})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sb, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: team, TemplateID: Ptr("tmpl")})
	if err != nil {
		t.Fatal(err)
	}
	if sb.SandboxID != id || sb.Result.ResponseMetadata.StatusCode != 201 || sb.Result.ResponseMetadata.Headers.Get("Should-Retry") != "false" || sb.Result.ResponseMetadata.Headers.Get("Set-Cookie") != "" {
		t.Fatal("create receipt or public headers differ")
	}
	page, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: team, State: []string{"running"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Sandboxes) != 1 || page.NextToken == nil || *page.NextToken != "next" || page.ResponseMetadata.Headers.Get("X-Next-Token") != "" {
		t.Fatal("pagination or public headers differ")
	}
	info, err := sb.GetInfo(ctx)
	if err != nil || info.Metadata["userKey"] != "ok" || len(info.Metadata) != 1 {
		t.Fatal(info, err)
	}
	for _, mounts := range [][]SandboxVolumeMountInfo{info.VolumeMounts, page.Sandboxes[0].VolumeMounts} {
		if len(mounts) != 1 || mounts[0].Name != "reports" || mounts[0].Path != "/mnt/reports" || len(mounts[0].ExtraFields) != 0 {
			t.Fatal("missing or unfiltered named volume mount")
		}
	}
	if _, err = sb.Update(ctx, UpdateSandboxRequest{Timeout: Ptr(25)}); err != nil {
		t.Fatal(err)
	}
	if _, err = sb.Pause(ctx, nil); err != nil {
		t.Fatal(err)
	}
	old := sb.Commands
	connected, err := sb.Connect(ctx, ConnectSandboxRequest{})
	if err != nil || connected != sb || old == sb.Commands {
		t.Fatal("did not refresh bound instance", err)
	}
	if _, err = sb.AllocateL4Endpoint(ctx, 80, nil); err != nil {
		t.Fatal(err)
	}
	receipt, err := sb.Kill(ctx)
	if err != nil || receipt.Code != nil {
		t.Fatal(receipt, err)
	}
	_, err = c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: "other", SandboxID: id})
	if err == nil || calls.Load() != 8 {
		t.Fatal("unexpected Team or control request count", calls.Load())
	}
	if _, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: team, TemplateID: Ptr("tmpl"), IdleTimeout: Ptr(int64(120))}); err == nil || calls.Load() != 8 {
		t.Fatal("unavailable public option sent")
	}
	if _, err = sb.BindData(DataConnection{URL: "https://49983-foreign.cn-test.e2b.fc.aliyuncs.com", Version: "0.6.1"}); err == nil {
		t.Fatal("accepted a different instance")
	}
	bound, err := c.Sandbox.FromConnection(sb.Result, DataConnection{URL: serve.URL, DirectURL: serve.URL, Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	download, err := bound.DownloadURL("/fixture", nil)
	if err != nil || !strings.HasPrefix(download, serve.URL+"/files?") {
		t.Fatal("direct file origin", err)
	}
	if bound.SandboxID != sb.SandboxID || calls.Load() != 8 {
		t.Fatal("manual binding changed identity or made a request")
	}
}

func TestPreviewKeyExpiry(t *testing.T) {
	k := APIKeyInfo{TeamID: Ptr("t"), APIKeyID: Ptr("k"), Status: Ptr("active")}
	for _, tt := range []struct {
		expire string
		valid  bool
	}{{"2099-09-09t01:02:03.1234567890z", true}, {"2099-09-09T01:02:03+24:00", false}, {"2099-09-09T01:02:03+00:60", false}} {
		k.ExpireTime = Ptr(tt.expire)
		isActive, err := validTeamKey(k, "t")
		if isActive != tt.valid || (err == nil) != tt.valid {
			t.Errorf("expiry %s = %v,%v", tt.expire, isActive, err)
		}
	}
}
func TestSandboxMetadataAndContractError(t *testing.T) {
	for _, field := range []string{"metadata", "network", "lifecycle", "templateID", "volumeMounts"} {
		_, err := sandboxRecord(map[string]any{"sandboxID": "test", "state": "running", field: true}, "test", "team", false)
		var ce *ContractError
		if !errors.As(err, &ce) || ce.Field != field {
			t.Fatal(field, err)
		}
	}
	row, err := sandboxRecord(map[string]any{"sandboxID": "test", "state": "running", "alias": map[string]any{"secret": "x"}}, "test", "team", false)
	if err != nil || row["alias"] != nil {
		t.Fatal("untyped extra field", err)
	}
}

func TestManualSparseReceiptKeepsControlIdentity(t *testing.T) {
	c, err := NewClient(Config{Endpoint: "sandbox.cn-test.aliyuncs.com"})
	if err != nil {
		t.Fatal(err)
	}
	r := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "fixture", Domain: Ptr("cn-test.e2b.fc.aliyuncs.com")}}
	sb, err := c.Sandbox.FromConnection(r, DataConnection{URL: "https://49983-fixture.cn-test.e2b.fc.aliyuncs.com", Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	host, err := sb.GetHost(8080)
	if err != nil || host != "8080-fixture.cn-test.e2b.fc.aliyuncs.com" {
		t.Fatal(host, err)
	}
	if _, err = sb.IsRunning(context.Background()); !errors.Is(err, ErrDataUnavailable) {
		t.Fatalf("missing token: %v", err)
	}
	if sb.TeamID != "" {
		t.Fatal("invented Team")
	}
}

func TestNetworkTLSFlagRequiresExplicitPort(t *testing.T) {
	for _, tc := range []struct {
		host     string
		settings map[string]any
		want     string
		invalid  bool
	}{
		{"example.test", map[string]any{"tlsSkipVerify": false}, "", true},
		{"example.test:443", map[string]any{"tlsSkipVerify": false}, "false", false},
		{"example.test", map[string]any{}, "", false},
	} {
		rules := map[string]any{tc.host: []any{map[string]any{"transform": tc.settings}}}
		_, err := legacyNetwork(map[string]any{"rules": rules}, true)
		if (err != nil) != tc.invalid {
			t.Fatalf("%s: %v", tc.host, err)
		}
		if err == nil {
			header, ok := obj(tc.settings["headers"])["fc.sandbox.network.tls-skip-verify"]
			if ok != (tc.want != "") || ok && header != tc.want {
				t.Fatalf("%s: TLS header %v", tc.host, header)
			}
		}
	}
}
