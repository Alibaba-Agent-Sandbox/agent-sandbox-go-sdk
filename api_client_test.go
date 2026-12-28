package sandbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestConnectionConfigResolvesEveryAPIParam(t *testing.T) {
	t.Setenv("E2B_DOMAIN", "env.example")
	t.Setenv("E2B_API_URL", "")
	t.Setenv("E2B_USER_AGENT_SOURCE", "ci")
	t.Setenv("E2B_DEBUG", "false")
	t.Setenv("E2B_SANDBOX_URL", "")
	t.Setenv("E2B_API_KEY", "environment")
	on, off, empty := true, false, ""
	protected := http.Header{"X-Only-Envd": {"true"}}
	cfg, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{Headers: http.Header{"X-Test": {"parent"}}}, Logger: slog.Default(), ExtraSandboxHeaders: protected})
	if err != nil {
		t.Fatal(err)
	}
	tag := "test-integration"
	SetIntegration(&tag)
	defer SetIntegration(nil)
	zero, offRetries := time.Duration(0), 0
	proxy, sandboxURL, apiURL := "http://proxy.example", "https://envd.example", "https://api.example"
	got := cfg.GetAPIParams(APIParams{
		Domain: &empty, Debug: &off, APIKey: &empty, APIURL: &apiURL, ValidateAPIKey: &off, Retries: &offRetries,
		Proxy: ProxyURL(proxy), SandboxURL: &sandboxURL, RequestTimeout: &zero, Headers: http.Header{"X-Test": {"old"}},
		APIHeaders: http.Header{"X-Test": {"override"}},
	})
	if got.Domain != "" || got.Debug || *got.APIKey != "" || *got.ValidateAPIKey || got.APIURL != apiURL || got.Retries != 0 || got.RequestTimeout != nil || got.Proxy.URL != proxy || *got.SandboxURL != sandboxURL || got.Logger != slog.Default() || got.Headers.Get("X-Test") != "override" || !strings.Contains(got.Headers.Get("User-Agent"), tag) {
		t.Fatal("per-call overrides differ")
	}
	original := cfg.GetAPIParams(APIParams{})
	if original.Domain != "env.example" || original.APIURL != "https://api.env.example" || *original.APIKey != "environment" || original.Headers.Get("X-Test") != "parent" || *cfg.GetRequestTimeout(nil) != time.Minute || original.Retries != 3 || original.SandboxURL == nil || *original.SandboxURL != "" {
		t.Fatal("original config values changed")
	}
	casePreserved := cfg.GetAPIParams(APIParams{Headers: http.Header{"Color": {"a"}, "color": {"b"}}}).Headers
	if casePreserved["Color"][0] != "a" || casePreserved["color"][0] != "b" {
		t.Fatal("connection option header keys changed")
	}
	if cfg.SandboxHeaders().Get("X-Only-Envd") != "true" || original.Headers.Get("X-Only-Envd") != "" {
		t.Fatal("instance header scope")
	}
	if cfg.GetSandboxURL("id", "") != "https://49983-id.env.example" || cfg.GetSandboxURL("id", "e2b.dev") != "https://sandbox.e2b.dev" || cfg.GetSandboxDirectURL("id", "e2b.dev") != "https://49983-id.e2b.dev" || cfg.GetHost("id", "zone", 8080) != "8080-id.zone" {
		t.Fatal("routing mismatch")
	}
	vol := NewVolumeConnectionConfig(VolumeAPIParams{Domain: &sandboxURL, Token: &sandboxURL})
	v := vol.GetAPIParams(VolumeAPIParams{Domain: &empty, Debug: &on, APIURL: &apiURL, Token: &empty, Proxy: ProxyURL(proxy), RequestTimeout: &zero, Headers: http.Header{"X-Vol": {"test"}}, Logger: slog.Default()})
	if v.Domain != "" || !v.Debug || v.APIURL != apiURL || *v.Token != "" || v.Proxy.URL != proxy || v.RequestTimeout != nil || v.Headers.Get("X-Vol") != "test" || v.Logger != slog.Default() || *vol.GetRequestTimeout(nil) != time.Minute {
		t.Fatal("volume parameter mismatch")
	}
}

func TestAPIClientControlViewsAndOrigin(t *testing.T) {
	var mu sync.Mutex
	var observed []http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		observed = append(observed, r.Header.Clone())
		mu.Unlock()
		if r.Header.Get("X-Slow") != "" {
			select {
			case <-r.Context().Done():
				return
			case <-time.After(time.Second):
			}
		}
		w.Header().Set("X-Acs-Request-Id", "controlled-request")
		w.WriteHeader(403)
		fmt.Fprint(w, "{\"code\":\"Denied\"}")
	}))
	defer server.Close()
	foreign := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("origin received foreign request") }))
	defer foreign.Close()
	scope, _ := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &server.URL}})
	api, err := NewAPIClient(scope)
	if err != nil {
		t.Fatal(err)
	}
	injected := server.Client()
	jar, _ := cookiejar.New(nil)
	target, _ := url.Parse(server.URL)
	jar.SetCookies(target, []*http.Cookie{{Name: "base", Value: "original"}})
	injected.Jar = jar
	if api.SetHTTPClient(injected).GetHTTPClient() != injected {
		t.Fatal("borrowed client identity lost")
	}
	child, err := api.WithHeaders(http.Header{"X-Child": {"test"}})
	if err != nil {
		t.Fatal(err)
	}
	child, err = child.WithCookies(map[string]string{"session": "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = child.GetHTTPClient().Get(foreign.URL); err == nil {
		t.Fatal("wrong origin accepted")
	}
	if _, err = NewClient(Config{Endpoint: foreign.URL, Credential: exampleRAM{}, APIClient: child}); err == nil {
		t.Fatal("mismatched binding accepted")
	}
	view, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}, APIClient: child})
	if err != nil {
		t.Fatal(err)
	}
	base, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}, APIClient: api})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []*Client{view, base} {
		_, err = c.Team.GetInfo(context.Background(), GetTeamRequest{TeamID: "fixture"})
		var cloud *APIError
		if !errors.As(err, &cloud) || cloud.StatusCode != 403 || cloud.RequestID != "controlled-request" {
			t.Fatalf("unexpected error %T", err)
		}
	}
	mu.Lock()
	if len(observed) != 2 {
		t.Fatal("unexpected request count")
	}
	h, parent := observed[0], observed[1]
	mu.Unlock()
	if !strings.HasPrefix(h.Get("Authorization"), "ACS3-HMAC-SHA256 ") || h.Get("X-API-Key") != "" || h.Get("X-Child") != "test" || !strings.Contains(h.Get("Cookie"), "session=fixture") || !strings.Contains(h.Get("Cookie"), "base=original") || parent.Get("X-Child") != "" || parent.Get("Cookie") != "base=original" {
		t.Fatal("independent signed HTTP defaults changed")
	}
	slow, _ := child.WithHeaders(http.Header{"X-Slow": {"true"}})
	short := 20 * time.Millisecond
	bounded, _ := slow.WithTimeout(HTTPTimeout{Read: &short})
	c, _ := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}, APIClient: bounded})
	before := time.Now()
	_, err = c.Team.GetInfo(context.Background(), GetTeamRequest{TeamID: "fixture"})
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(before) >= 900*time.Millisecond {
		t.Fatalf("read timeout did not interrupt the call: %v", err)
	}
}

func TestAPIClientPoolTimeoutDoesNotAbortActiveCall(t *testing.T) {
	entered := make(chan struct{})
	unblock := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/first" {
			close(entered)
			<-unblock
		}
		w.WriteHeader(204)
	}))
	defer server.Close()
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxConnsPerHost = 1
	defer tr.CloseIdleConnections()
	cfg, _ := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &server.URL}})
	pool := 40 * time.Millisecond
	api, err := NewAPIClient(cfg, APIClientOptions{Transport: tr, Timeout: &HTTPTimeout{Pool: &pool}})
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() {
		resp, err := api.GetHTTPClient().Get(server.URL + "/first")
		if err == nil {
			resp.Body.Close()
		}
		finished <- err
	}()
	<-entered
	resp, err := api.GetHTTPClient().Get(server.URL + "/second")
	close(unblock)
	if resp != nil {
		resp.Body.Close()
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("queued request: %v", err)
	}
	if err := <-finished; err != nil {
		t.Fatalf("first request: %v", err)
	}
}

func TestAPIClientNeverDecoratesEnvdOnTheSameOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" || r.Header.Get("X-Access-Token") != "instance-token" ||
			r.Header.Get("X-API-Key") != "" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || r.Header.Get("X-Control") != "" {
			t.Error("unexpected data request or credential")
		}
		w.WriteHeader(204)
	}))
	defer server.Close()
	cfg, _ := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &server.URL, APIKey: Ptr("control-only")}})
	api, err := NewAPIClient(cfg, APIClientOptions{Headers: http.Header{"X-Control": {"only"}}, Cookies: map[string]string{"session": "fixture"}})
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}, APIClient: api})
	if err != nil {
		t.Fatal(err)
	}
	receipt := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "fixture", TeamID: Ptr("team"), Domain: Ptr("sandbox.example"),
		AccessToken: Ptr("instance-token"), TrafficAccessToken: Ptr("traffic-only")}}
	sb, err := client.Sandbox.FromConnection(receipt, DataConnection{URL: server.URL, Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := sb.IsRunning(t.Context()); !ok || err != nil {
		t.Fatal(ok, err)
	}
}

func TestAPIClientGatewayOptionsStayWithBoundPreviewOrigin(t *testing.T) {
	var popHeaders, gatewayHeaders http.Header
	handler := func(headers *http.Header) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			*headers = r.Header.Clone()
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, "{\"code\":\"Denied\"}")
		}
	}
	pop := httptest.NewServer(handler(&popHeaders))
	defer pop.Close()
	gateway := httptest.NewServer(handler(&gatewayHeaders))
	defer gateway.Close()
	cfg, _ := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &gateway.URL, APIKey: Ptr("other-key")}})
	api, err := NewAPIClient(cfg, APIClientOptions{Cookies: map[string]string{"scope": "gateway"}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewClient(Config{Endpoint: pop.URL, SandboxEndpoint: gateway.URL, APIKey: "selected-team-key",
		APIKeyTeamID: "team", Credential: exampleRAM{}, APIClient: api})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = c.Team.GetInfo(t.Context(), GetTeamRequest{TeamID: "team"})
	_, _ = c.Sandbox.GetInfo(t.Context(), GetSandboxRequest{SandboxID: "id", TeamID: "team"})
	if popHeaders.Get("Authorization") == "" || popHeaders.Get("Cookie") != "" || popHeaders.Get("X-API-Key") != "" ||
		gatewayHeaders.Get("Authorization") != "" || gatewayHeaders.Get("Cookie") != "scope=gateway" || gatewayHeaders.Get("X-API-Key") != "selected-team-key" {
		t.Fatal("control origin isolation")
	}
}

func TestAPIClientIsolatesReceivedPathCookies(t *testing.T) {
	origin := "https://fixture.example"
	cfg, _ := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &origin}})
	parent, _ := NewAPIClient(cfg)
	u, _ := url.Parse(origin + "/private/path")
	jar := parent.GetHTTPClient().Jar
	jar.SetCookies(u, []*http.Cookie{{Name: "session", Value: "before", Path: "/private"}})
	child, err := parent.WithCookies(map[string]string{"view": "child"})
	if err != nil {
		t.Fatal(err)
	}
	jar.SetCookies(u, []*http.Cookie{{Name: "session", Value: "after", Path: "/private"}})
	find := func(h http.CookieJar, key string) string {
		for _, c := range h.Cookies(u) {
			if c.Name == key {
				return c.Value
			}
		}
		return ""
	}
	if find(child.GetHTTPClient().Jar, "session") != "before" || find(jar, "session") != "after" || find(jar, "view") != "" {
		t.Fatal("view cookie leaked or changed")
	}
	child.GetHTTPClient().Jar.SetCookies(u, []*http.Cookie{{Name: "session", Path: "/private", MaxAge: -1}})
	if find(child.GetHTTPClient().Jar, "session") != "" || find(jar, "session") != "after" {
		t.Fatal("view deletion changed parent")
	}
}

func TestAPIClientContentTypeOnlyAppliesToDirectCalls(t *testing.T) {
	seen := make(chan string, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.Header.Get("Content-Type")
		http.Error(w, `{"code":"ExampleDenied","message":"denied"}`, http.StatusForbidden)
	}))
	defer server.Close()
	config, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &server.URL}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := NewAPIClient(config, APIClientOptions{Headers: http.Header{"Content-Type": {"text/plain"}}})
	if err != nil {
		t.Fatal(err)
	}
	view, err := raw.WithCookies(map[string]string{"view": "test"})
	if err != nil {
		t.Fatal(err)
	}
	for _, contentType := range []string{"", "text/csv"} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		if contentType != "" {
			request.Header.Set("Content-Type", contentType)
		}
		res, err := view.GetHTTPClient().Do(request)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		want := contentType
		if want == "" {
			want = "text/plain"
		}
		if got := <-seen; got != want {
			t.Fatalf("raw content type = %q, want %q", got, want)
		}
	}
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}, APIClient: view})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Volume.Create(t.Context(), CreateVolumeRequest{TeamID: "team", Name: "content-type-fixture"})
	if err == nil {
		t.Fatal("expected service refusal")
	}
	if got := <-seen; !strings.HasPrefix(got, "application/json") {
		t.Fatalf("altered signed Content-Type: %q", got)
	}
}

func TestExplicitDirectAPIClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	cfg, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &server.URL, Proxy: ProxyURL("")}})
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPIClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer api.GetHTTPClient().CloseIdleConnections()
	res, err := api.GetHTTPClient().Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatal(res.StatusCode)
	}

	// Go already bypasses environment proxies for loopback. Check an inherited
	// fixed proxy too, so falling back to the original transport would fail.
	base := &http.Transport{Proxy: http.ProxyURL(&url.URL{Scheme: "http", Host: "127.0.0.1:1"})}
	direct, err := ProxyURL("").transport(base)
	if err != nil {
		t.Fatal(err)
	}
	if proxy, err := direct.(*http.Transport).Proxy(res.Request); err != nil || proxy != nil {
		t.Fatal("inherited a proxy", err)
	}
}
