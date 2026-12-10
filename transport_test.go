package sandbox

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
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
			t.Error("missing request signature")
		}
		fmt.Fprint(w, `{"code":"200","requestId":"test-id","message":"ok","team":{"teamId":"scope"}}`)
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
			view, err := c.WithAPIHeaders(http.Header{"X-Test": {"one"}})
			if err != nil {
				t.Fatal(err)
			}
			start := make(chan struct{})
			done := make(chan error, 16)
			for i := range 16 {
				client := c
				if i%2 == 1 {
					client = view
				}
				go func() {
					<-start
					_, err := client.Team.GetInfo(t.Context(), GetTeamRequest{TeamID: "scope"})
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
