package sandbox

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCallOptionsReadRetriesPaginationAndUnknownWrite(t *testing.T) {
	var mu sync.Mutex
	var signed []string
	var traces []string
	var pages []string
	var writes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "ACS3-HMAC-SHA256") || r.Header.Get("X-API-Key") != "" {
			t.Error("native operation did not use only RAM")
		}
		if r.Method == http.MethodPost {
			writes.Add(1)
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
			return
		}
		page := r.URL.Query().Get("pageNumber")
		trace := r.Header.Get("X-Trace")
		mu.Lock()
		retry := len(pages) == 0 || trace == "once"
		signed = append(signed, r.Header.Get("X-Acs-Signature-Nonce"))
		traces = append(traces, trace)
		pages = append(pages, page)
		mu.Unlock()
		if retry {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
			return
		}
		n, _ := strconv.Atoi(page)
		w.Header().Set("x-acs-request-id", "receipt-"+page)
		json.NewEncoder(w).Encode(map[string]any{"success": true, "customDomains": []map[string]string{{"domainName": "visible"}}, "pageNumber": n, "pageSize": 1, "total": 2})
	}))
	defer server.Close()
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	base, err := NewClient(Config{APIURL: server.URL, Credential: exampleRAM{}, APIHeaders: http.Header{"X-Trace": {"base"}}, Logger: logger, Debug: true, Retries: Ptr(1)})
	if err != nil {
		t.Fatal(err)
	}
	view, err := base.WithOptions(CallOptions{APIHeaders: http.Header{"X-Trace": {"view"}}})
	if err != nil {
		t.Fatal(err)
	}
	req := ListCustomDomainsRequest{PageNumber: Ptr(1), PageSize: Ptr(1)}
	first, err := view.CustomDomain.List(t.Context(), req)
	if err != nil || first.ResponseMetadata.RequestID != "receipt-1" {
		t.Fatalf("first page: %v", err)
	}
	next, err := first.NextPage(t.Context())
	if err != nil || next.ResponseMetadata.RequestID != "receipt-2" {
		t.Fatalf("next page: %v", err)
	}
	if _, err = next.NextPage(t.Context()); !errors.Is(err, io.EOF) {
		t.Fatalf("end of pages: %v", err)
	}
	before := logs.Len()
	once, err := base.WithOptions(CallOptions{Retries: Ptr(0), Debug: Ptr(false), RequestTimeout: Ptr(time.Duration(0)), APIHeaders: http.Header{"X-Trace": {"once"}}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = once.CustomDomain.List(t.Context(), req)
	var api *APIError
	if !errors.As(err, &api) || api.StatusCode != 429 || logs.Len() != before {
		t.Fatalf("explicit zero or false not honored: %v", err)
	}
	if _, err = base.CustomDomain.List(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	_, err = base.Team.Create(t.Context(), CreateTeamRequest{Name: Ptr("local-only")})
	if !errors.As(err, &api) || api.StatusCode != 429 || writes.Load() != 1 {
		t.Fatalf("write sent %d times: %v", writes.Load(), err)
	}
	mu.Lock()
	defer mu.Unlock()
	if fmt.Sprint(traces) != "[view view view once base]" || fmt.Sprint(pages) != "[1 1 2 1 1]" || signed[0] == signed[1] || signed[0] == "" {
		t.Fatalf("unexpected pages, scope, or reused signature: %v, %v", traces, pages)
	}
	if !strings.Contains(logs.String(), "status=429") || !strings.Contains(logs.String(), "status=200") || strings.Contains(logs.String(), "private-key") || strings.Contains(logs.String(), "/pop/") || strings.Contains(logs.String(), "local-only") {
		t.Error("diagnostics must contain only request method, host and status")
	}
}

func TestCallOptionsOriginIsolation(t *testing.T) {
	var probes atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		probes.Add(1)
		if r.Header.Get("X-Previous") != "" || r.Header.Get("Cookie") != "" || r.Header.Get("X-Previous-Client") != "" || r.Header.Get("X-API-Key") != "" || r.Header.Get("X-New") != "new" || r.Header.Get("Authorization") == "" {
			t.Error("credentials, old headers or cookies crossed origins")
		}
		io.WriteString(w, `{"teams":[],"code":"OK","message":"","requestId":"ok"}`)
	}))
	defer other.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected call to original service") }))
	defer source.Close()
	apiConfig, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &source.URL}})
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPIClient(apiConfig, APIClientOptions{Cookies: map[string]string{"previous": "private"}, Headers: http.Header{"X-Previous-Client": {"old"}}})
	if err != nil {
		t.Fatal(err)
	}
	original, err := NewClient(Config{Endpoint: source.URL, APIClient: api, APIHeaders: http.Header{"X-Previous": {"old"}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []CallOptions{
		{APIURL: other.URL}, {Retries: Ptr(-1)}, {RequestTimeout: Ptr(-time.Second)}, {APIHeaders: http.Header{"Authorization": {"private"}}},
	} {
		if _, err := original.WithOptions(bad); err == nil {
			t.Fatal("invalid call scope accepted")
		}
	}
	if probes.Load() != 0 {
		t.Fatal("invalid options performed network I/O")
	}
	view, err := original.WithOptions(CallOptions{APIURL: other.URL, Credential: exampleRAM{}, APIHeaders: http.Header{"X-New": {"new"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = view.Team.List(t.Context(), ListTeamsRequest{}); err != nil || probes.Load() != 1 {
		t.Fatalf("new signed origin: %v", err)
	}
	if view.apiClient != nil || original.apiClient == nil {
		t.Error("new origin retained prior client or affected original")
	}
	sandbox := &Sandbox{client: original, SandboxID: "instance", TeamID: "team"}
	if _, err = sandbox.WithOptions(CallOptions{APIURL: other.URL, Credential: exampleRAM{}}); err == nil {
		t.Error("an existing instance changed origins")
	}
}

func TestScopedProxyUsesConfiguredResponseHeaderTimeout(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(130 * time.Millisecond):
			io.WriteString(w, `{"teams":[],"total":0}`)
		}
	}))
	defer slow.Close()
	client, err := NewClient(Config{Endpoint: slow.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range []string{slow.URL, ""} {
		view, err := client.WithOptions(CallOptions{Proxy: &address, RequestTimeout: Ptr(10 * time.Millisecond)})
		if err != nil {
			t.Fatal(err)
		}
		_, err = view.Team.List(t.Context(), ListTeamsRequest{})
		var timeout interface{ Timeout() bool }
		if !errors.As(err, &timeout) || !timeout.Timeout() {
			t.Fatalf("scoped proxy ignored 10ms waiting for HTTP headers: %v", err)
		}
	}
}

func TestClientRetriesRespectInjectedTimeoutAndSession(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.Header().Set("Set-Cookie", "continued=yes; Path=/")
			w.WriteHeader(429)
			return
		}
		if r.Header.Get("Cookie") != "continued=yes" {
			t.Error("lost the session across throttled calls")
		}
		w.WriteHeader(403)
	}))
	defer server.Close()
	cfg, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &server.URL}})
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPIClient(cfg, APIClientOptions{Timeout: &HTTPTimeout{Read: Ptr(300 * time.Millisecond)}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}, APIClient: api})
	if err != nil {
		t.Fatal(err)
	}
	c, err = c.WithOptions(CallOptions{Retries: Ptr(3), Proxy: Ptr("")})
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []int{429, 403} {
		_, err = c.Team.GetInfo(t.Context(), GetTeamRequest{TeamID: "team"})
		var rejection *APIError
		if !errors.As(err, &rejection) || rejection.StatusCode != status {
			t.Fatalf("expected %d, got %v after %d requests", status, err, calls.Load())
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("expected two requests, got %d", calls.Load())
	}
}
