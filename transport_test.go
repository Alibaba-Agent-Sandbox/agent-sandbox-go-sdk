package sandbox

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
)

func TestServiceErrorKeepsRetryHeadersAndRedactsMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", "test-secret")
		w.Header().Set("Retry-After", "3")
		w.Header().Set("Should-Retry", "true")
		w.Header().Set("X-Acs-Request-Id", "from-header")
		w.WriteHeader(429)
		fmt.Fprint(w, `{"RequestId":"from-body","Code":"Throttled","Message":"potential credential echo","AccessDeniedDetail":{"policyType":"test"}}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Team.List(context.Background(), ListTeamsRequest{})
	var api *APIError
	if !errors.As(err, &api) || api.Error() != "sandbox: cloud request failed (HTTP 429)" || api.Message != "potential credential echo" || api.RequestID != "from-body" || api.Headers.Get("Retry-After") != "3" || api.Headers.Get("Should-Retry") != "true" || api.Headers.Get("Set-Cookie") != "" || api.AccessDeniedDetail == nil {
		t.Fatalf("wrong error shape/type: %T", err)
	}
}

func TestEmbeddedServiceErrorRetainsResponseMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Acs-Request-Id", "from-header")
		w.Header().Set("Retry-After", "3")
		w.Header().Set("X-Access-Token", "private-value")
		fmt.Fprint(w, `{"code":"Denied","requestId":"from-body","Message":"service detail","details":["field"],"AccessDeniedDetail":{"policyType":"test"}}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Team.GetInfo(t.Context(), GetTeamRequest{TeamID: "scope"})
	var api *APIError
	if !errors.As(err, &api) || api.StatusCode != 200 || api.Code != "Denied" ||
		api.RequestID != "from-body" || api.Message != "service detail" || api.Error() != "sandbox: cloud request failed (HTTP 200)" {
		t.Fatalf("unexpected service error: %v", err)
	}
	if api.Headers.Get("Retry-After") != "3" || api.Headers.Get("X-Acs-Request-Id") != "from-header" || api.Headers.Get("X-Access-Token") != "" {
		t.Fatal("response headers do not match the public metadata")
	}
	details, ok := api.Details.([]any)
	if !ok || len(details) != 1 || details[0] != "field" || stringField(obj(api.AccessDeniedDetail), "policyType") != "test" {
		t.Fatal("missing structured error details")
	}
}

func TestConfiguredControlTimeoutAndBase64(t *testing.T) {
	if _, err := NewClient(Config{Endpoint: "sandbox.cn-hangzhou.aliyuncs.com", RequestTimeout: Ptr(-time.Millisecond)}); err == nil {
		t.Fatal("negative timeout")
	}
	for _, tt := range []struct {
		s     string
		valid bool
	}{{"aGVsbG8K", true}, {"", true}, {"aG\nVsbG8K", false}, {"YQ", false}, {"aGVs===", false}} {
		_, err := FileContent.FromBase64(tt.s)
		if (err == nil) != tt.valid {
			t.Error(tt.s, err)
		}
	}
}

// A custom provider may reuse its result until the next credential lookup.
type reusableCredentialProvider struct {
	model  credentials.CredentialModel
	secret string
}

func (c *reusableCredentialProvider) GetCredential() (*credentials.CredentialModel, error) {
	c.model.AccessKeyId = Ptr("unit-id")
	c.secret = "unit-secret"
	c.model.AccessKeySecret = &c.secret
	c.model.SecurityToken = Ptr("unit-token")
	c.model.ProviderName = Ptr("unit-provider")
	return &c.model, nil
}

func TestConcurrentClientsShareCredentialResolution(t *testing.T) {
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_ID", "unit-access-key")
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET", "unit-access-secret")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			t.Error("missing signature")
		}
		fmt.Fprint(w, `{"templates":[]}`)
	}))
	t.Cleanup(srv.Close)
	for _, tc := range []struct {
		name     string
		provider CredentialProvider
	}{
		{"default chain", nil},
		{"reused result", &reusableCredentialProvider{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := NewClient(Config{Endpoint: srv.URL, Credential: tc.provider})
			if err != nil {
				t.Fatal(err)
			}
			other, err := c.WithAPIHeaders(http.Header{"X-Test": {"one"}})
			if err != nil {
				t.Fatal(err)
			}
			start := make(chan struct{})
			done := make(chan error, 16)
			for i := range 16 {
				client := c
				if i%2 == 1 {
					client = other
				}
				go func() {
					<-start
					_, err := client.Template.List(context.Background(), ListTemplatesRequest{TeamID: "scope"})
					done <- err
				}()
			}
			close(start)
			for range 16 {
				if err := <-done; err != nil {
					t.Error(err)
				}
			}
		})
	}
}

func TestCancelledCredentialWaiterLeavesSharedGate(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	var calls atomic.Int32
	detail := errors.New("private-provider-detail")
	ram := credentialFunc(func() (*credentials.CredentialModel, error) {
		if calls.Add(1) == 1 {
			close(entered)
		}
		<-release
		return nil, detail
	})
	client, err := NewClient(Config{Endpoint: "https://example.invalid", Credential: ram})
	if err != nil {
		t.Fatal(err)
	}
	view, err := client.WithAPIHeaders(http.Header{"X-Trace": {"test"}})
	if err != nil {
		t.Fatal(err)
	}
	first := make(chan error, 1)
	go func() {
		_, err := client.Team.List(t.Context(), ListTeamsRequest{})
		first <- err
	}()
	<-entered
	second := make(chan error, 1)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	go func() {
		_, err := view.Team.List(ctx, ListTeamsRequest{})
		second <- err
	}()
	select {
	case err := <-second:
		if !errors.Is(err, context.DeadlineExceeded) || calls.Load() != 1 {
			t.Fatalf("waiting call: %v, provider calls %d", err, calls.Load())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancelled waiter blocked on the first provider call")
	}
	unblock()
	err = <-first
	if !errors.Is(err, errRAMCredential) || !errors.Is(err, detail) || strings.Contains(err.Error(), detail.Error()) {
		t.Fatal("provider failure lost its classification or included private details")
	}
}
