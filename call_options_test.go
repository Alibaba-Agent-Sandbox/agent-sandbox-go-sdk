package sandbox

import (
	"bytes"
	"context"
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
	base, err := NewClient(Config{APIURL: server.URL, SandboxEndpoint: server.URL, Credential: exampleRAM{}, APIKey: "private-key", APIKeyTeamID: "team", APIHeaders: http.Header{"X-Trace": {"base"}}, Logger: logger, Debug: true, Retries: Ptr(1)})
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

func TestCallOptionsOriginAndTeamIsolation(t *testing.T) {
	var probes atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		probes.Add(1)
		if r.Header.Get("X-Previous") != "" || r.Header.Get("Cookie") != "" || r.Header.Get("X-Previous-Client") != "" || r.Header.Get("X-API-Key") != "" || r.Header.Get("X-New") != "new" || r.Header.Get("Authorization") == "" {
			t.Error("credentials, old headers or cookies crossed origins")
		}
		io.WriteString(w, `{"teams":[],"pageNumber":1,"pageSize":20,"total":0}`)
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
	original, err := NewClient(Config{Endpoint: source.URL, SandboxEndpoint: source.URL, APIClient: api, APIHeaders: http.Header{"X-Previous": {"old"}}, APIKey: "old-key", APIKeyTeamID: "old-team"})
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []CallOptions{
		{APIURL: other.URL}, {SandboxEndpoint: other.URL}, {APIKey: "key-no-team"}, {APIKeyTeamID: "team-no-key"}, {Retries: Ptr(-1)}, {RequestTimeout: Ptr(-time.Second)}, {APIHeaders: http.Header{"Authorization": {"private"}}},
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
	if view.apiKey != "" || view.keyTeam != "" || view.sandboxEndpoint != "" || view.apiClient != nil || view.keyState == original.keyState || view.useTeamKeyResources || !original.useTeamKeyResources {
		t.Error("new origin retained prior auth state")
	}
	fresh, err := original.WithOptions(CallOptions{Credential: exampleRAM{}})
	if err != nil || fresh.apiKey != "" || fresh.apiClient != nil || len(fresh.headers) != 0 || fresh.useTeamKeyResources {
		t.Error("credential change kept the old key, cookies or headers")
	}
	gateway, err := original.WithOptions(CallOptions{SandboxEndpoint: other.URL, APIKey: "new-key", APIKeyTeamID: "new-team"})
	if err != nil || !gateway.useTeamKeyResources || gateway.keyTeam != "new-team" || len(gateway.headers) != 0 || gateway.apiClient != nil {
		t.Error("new gateway must use its own bound Team key")
	}
	sandbox := &Sandbox{client: original, SandboxID: "instance", TeamID: "old-team"}
	if _, err = sandbox.WithOptions(CallOptions{APIKey: "new-key", APIKeyTeamID: "new-team"}); err == nil {
		t.Error("an existing instance changed Teams")
	}
	if _, err = sandbox.WithOptions(CallOptions{APIURL: other.URL, Credential: exampleRAM{}}); err == nil {
		t.Error("an existing instance changed origins")
	}
	keyOnly, err := view.WithOptions(CallOptions{SandboxEndpoint: source.URL, APIKey: "explicit-team-key", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	inherited, err := keyOnly.WithOptions(CallOptions{Retries: Ptr(0)})
	if err != nil {
		t.Fatal(err)
	}
	for _, restricted := range []*Client{keyOnly, inherited} {
		if _, err := restricted.Team.List(t.Context(), ListTeamsRequest{}); !errors.Is(err, errRAMCredential) {
			t.Fatal("the key-only view reused a RAM credential", err)
		}
	}
	if probes.Load() != 1 {
		t.Fatal("a key-only view sent a signed request")
	}
	both, err := keyOnly.WithOptions(CallOptions{Credential: exampleRAM{}, APIKey: "explicit-team-key", APIKeyTeamID: "team", APIHeaders: http.Header{"X-New": {"new"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = both.Team.List(t.Context(), ListTeamsRequest{}); err != nil || probes.Load() != 2 {
		t.Fatal("explicitly providing both credentials should allow native signing", err)
	}
	regional, err := NewClient(Config{APIURL: "https://sandbox.cn-hangzhou.aliyuncs.com", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	normalized, err := regional.WithOptions(CallOptions{APIURL: "https://SANDBOX.CN-HANGZHOU.ALIYUNCS.COM:443/"})
	if err != nil || normalized.region != "cn-hangzhou" {
		t.Fatal("equivalent regional origin refused", err)
	}
	switched, err := regional.WithOptions(CallOptions{APIURL: "https://sandbox.ap-southeast-1.aliyuncs.com", Credential: exampleRAM{}})
	if err != nil || switched.sandboxEndpoint != "https://api.ap-southeast-1.e2b.fc.aliyuncs.com" {
		t.Fatal("incorrect regional gateway", err)
	}
	keyRegion, err := regional.WithOptions(CallOptions{APIURL: "https://sandbox.ap-southeast-1.aliyuncs.com", APIKey: "singapore-key", APIKeyTeamID: "singapore-team"})
	if err != nil || keyRegion.sandboxEndpoint != "https://api.ap-southeast-1.e2b.fc.aliyuncs.com" || !keyRegion.useTeamKeyResources || keyRegion.credential != nil || len(keyRegion.headers) != 0 {
		t.Fatal("a new region and Team Key should select only the destination gateway", err)
	}
	if _, err = keyRegion.Team.List(t.Context(), ListTeamsRequest{}); !errors.Is(err, errRAMCredential) {
		t.Error("key-only regional view attempted native signing")
	}
	if _, err = NewClient(Config{Endpoint: source.URL, APIURL: other.URL}); err == nil {
		t.Error("conflicting origin aliases accepted")
	}
	if _, err = NewClient(Config{Endpoint: source.URL, Domain: "test.example", SandboxEndpoint: "https://api.other.example"}); err == nil {
		t.Error("conflicting sandbox origins accepted")
	}
}

func TestCallOptionsProxyBypassAndBoundInstance(t *testing.T) {
	var direct, proxied, envdCalls atomic.Int32
	data := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		envdCalls.Add(1)
		if r.URL.Path != "/health" || r.Header.Get("X-Access-Token") != "test-envd" || r.Header.Get("X-API-Key") != "" || r.Header.Get("X-Control") != "" {
			t.Error("unexpected data credentials, headers or route")
		}
		w.WriteHeader(204)
	}))
	defer data.Close()
	serveMetrics := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sandboxes/instance/metrics" || r.Header.Get("X-API-Key") != "team-key" {
			t.Error("unexpected metric endpoint or credential")
		}
		io.WriteString(w, "[]")
	}
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { direct.Add(1); serveMetrics(w, r) }))
	defer origin.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxied.Add(1)
		if !r.URL.IsAbs() {
			t.Error("proxy received a relative URL")
		}
		serveMetrics(w, r)
	}))
	defer proxy.Close()
	var log bytes.Buffer
	base, err := NewClient(Config{APIURL: origin.URL, SandboxEndpoint: origin.URL, APIKey: "team-key", APIKeyTeamID: "team", Proxy: proxy.URL, Logger: slog.New(slog.NewTextHandler(&log, nil))})
	if err != nil {
		t.Fatal(err)
	}
	view, err := base.WithOptions(CallOptions{Proxy: Ptr(""), Debug: Ptr(true), Retries: Ptr(0)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.Sandbox.GetMetrics(t.Context(), "instance", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := view.Sandbox.GetMetrics(t.Context(), "instance", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := base.Sandbox.GetMetrics(t.Context(), "instance", nil); err != nil {
		t.Fatal(err)
	}
	if direct.Load() != 1 || proxied.Load() != 2 {
		t.Fatalf("proxy bypass leaked: %d direct, %d proxied", direct.Load(), proxied.Load())
	}
	sb, err := view.Sandbox.FromConnection(&SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "instance", TeamID: Ptr("team"), Domain: Ptr("example.test"), AccessToken: Ptr("test-envd")}}, DataConnection{URL: data.URL, Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	sbview, err := sb.WithOptions(CallOptions{APIHeaders: http.Header{"X-Control": {"one"}}, RequestTimeout: Ptr(3 * time.Second)})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := sbview.IsRunning(t.Context()); err != nil || !ok {
		t.Fatalf("bound envd read: %v", err)
	}
	if envdCalls.Load() != 1 || !strings.Contains(log.String(), "status=204") || strings.Contains(log.String(), "test-envd") || sb.client.headers.Get("X-Control") != "" {
		t.Error("bound client configuration was not isolated")
	}
	if _, err := sbview.GetMetrics(t.Context(), &GetMetricsOptions{APIParams: APIParams{Debug: Ptr(true)}}); err != nil || direct.Load() != 1 {
		t.Fatal("single metrics debug must preserve its documented behavior", err)
	}
}

func TestBoundMetricsLookupOnlyReadsTheKnownTeam(t *testing.T) {
	t.Setenv("E2B_API_KEY", "")
	t.Setenv("E2B_API_URL", "")
	t.Setenv("E2B_DOMAIN", "")
	var listed, described, metrics atomic.Int32
	var empty atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Error("a metrics read attempted to write a management key")
		}
		switch r.Header.Get("X-Acs-Action") {
		case "ListApiKeys":
			listed.Add(1)
			if r.URL.Query().Get("teamID") != "team" || r.Header.Get("X-API-Key") != "" {
				t.Error("unexpected key lookup Team")
			}
			if empty.Load() {
				io.WriteString(w, `{"apiKeys":[],"pageNumber":1,"pageSize":100,"total":0}`)
				return
			}
			io.WriteString(w, `{"apiKeys":[{"teamID":"team","apiKeyID":"one","status":"active"}],"pageNumber":1,"pageSize":100,"total":1}`)
		case "DescribeApiKey":
			described.Add(1)
			io.WriteString(w, `{"apiKey":{"teamID":"team","apiKeyID":"one","status":"active","apiKeyValue":"e2b_fixture_metric"}}`)
		case "":
			metrics.Add(1)
			if r.Header.Get("X-API-Key") != "e2b_fixture_metric" || r.URL.Path != "/sandboxes/instance/metrics" || r.Header.Get("Authorization") != "" {
				t.Error("unexpected metric route or auth")
			}
			io.WriteString(w, "[]")
		default:
			t.Error("unexpected signed action")
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, Credential: exampleRAM{}, CreateAPIKeyIfMissing: true})
	if err != nil {
		t.Fatal(err)
	}
	sb, err := c.Sandbox.FromConnection(&SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "instance", TeamID: Ptr("team"), AccessToken: Ptr("test-envd")}}, DataConnection{URL: server.URL, Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = sb.GetMetrics(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if listed.Load() != 1 || described.Load() != 1 || metrics.Load() != 1 {
		t.Fatalf("expected one list, describe and metrics read: %d/%d/%d", listed.Load(), described.Load(), metrics.Load())
	}
	if _, err = c.Sandbox.GetMetrics(t.Context(), "instance", nil); err == nil || listed.Load() != 1 {
		t.Error("the by-ID call guessed a Team")
	}
	empty.Store(true)
	if _, err = sb.GetMetrics(t.Context(), nil); err == nil || listed.Load() != 2 || described.Load() != 1 || metrics.Load() != 1 {
		t.Error("expected a read-only missing key failure")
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

func TestInjectedHTTPTimeoutCapsMatchingOriginRetries(t *testing.T) {
	for _, operation := range []string{"POP", "Connect", "Team", "TemplateDefault"} {
		t.Run(operation, func(t *testing.T) {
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
			opts := Config{Endpoint: "https://pop.invalid", SandboxEndpoint: "https://gateway.invalid", Credential: exampleRAM{}, APIKey: "key", APIKeyTeamID: "team", APIClient: api}
			if operation == "POP" || operation == "TemplateDefault" {
				opts.Endpoint = server.URL
			} else {
				opts.SandboxEndpoint = server.URL
			}
			c, err := NewClient(opts)
			if err != nil {
				t.Fatal(err)
			}
			view := CallOptions{Proxy: Ptr("")}
			if operation != "TemplateDefault" {
				view.Retries = Ptr(3)
			}
			c, err = c.WithOptions(view)
			if err != nil {
				t.Fatal(err)
			}
			for _, status := range []int{429, 403} {
				switch operation {
				case "POP":
					_, err = c.Team.GetInfo(t.Context(), GetTeamRequest{TeamID: "team"})
				case "TemplateDefault":
					_, err = c.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "team", TemplateID: "template"})
				case "Connect":
					_, err = c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "team", SandboxID: "instance"})
				case "Team":
					_, err = c.Template.ListAvailable(t.Context(), ListAvailableTemplatesRequest{TeamID: "team"})
				}
				var rejection *APIError
				if !errors.As(err, &rejection) || rejection.StatusCode != status {
					t.Fatalf("expected %d, got %v after %d requests", status, err, calls.Load())
				}
			}
			if calls.Load() != 2 {
				t.Fatalf("expected two requests, got %d", calls.Load())
			}
		})
	}
}

func TestTemplateDefaultRetryUsesRemainingHTTPTimeout(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		// Within the full 1.5s read timeout, but past the remaining 0.5s.
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer server.Close()
	cfg, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &server.URL}})
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPIClient(cfg, APIClientOptions{Timeout: &HTTPTimeout{Read: Ptr(1500 * time.Millisecond)}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}, APIClient: api})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "team", TemplateID: "template"})
	if !errors.Is(err, context.DeadlineExceeded) || calls.Load() != 2 {
		t.Fatalf("expected deadline during the second attempt, got %v after %d calls", err, calls.Load())
	}
}
