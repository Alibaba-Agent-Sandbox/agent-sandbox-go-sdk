package sandbox

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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
		_, err := DecodeBase64(tt.s)
		if (err == nil) != tt.valid {
			t.Error(tt.s, err)
		}
	}
}
