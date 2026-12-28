package sandbox

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMetricsUseTeamGatewayWithoutEnvd(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.RequestURI != "/sandboxes/instance/metrics" ||
			r.Header.Get("X-API-Key") != "metrics-only" || r.Header.Get("X-Access-Token") != "" {
			t.Error("unexpected metrics request")
		}
		w.Header().Set("X-Request-ID", "metrics-id")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":404,"message":"missing"}`))
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "metrics-only", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	receipt := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "instance", TeamID: Ptr("team"), AccessToken: Ptr("instance-only")}}
	sb, err := client.Sandbox.FromConnection(receipt, DataConnection{Version: "0.1.4"})
	if err != nil {
		t.Fatal(err)
	}
	for _, runtime := range []*Runtime{sb.Runtime, nil} {
		sb.Runtime = runtime
		_, err = sb.GetMetrics(t.Context(), &GetMetricsOptions{APIParams: APIParams{Debug: Ptr(false)}})
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound || apiErr.RequestID != "metrics-id" {
			t.Fatalf("want the gateway error, got %v", err)
		}
	}
	if _, err := (&Sandbox{}).GetMetrics(t.Context(), nil); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
}

func TestMetricsEnvironmentKeyRequiresTheSelectedGateway(t *testing.T) {
	const pop = "sandbox-vpc.cn-hangzhou.aliyuncs.com"
	const gateway = "https://api.cn-hangzhou-vpc.sandbox.aliyuncs.com"
	t.Setenv("E2B_DEBUG", "")
	t.Setenv("E2B_API_KEY", "ambient-key")
	t.Setenv("E2B_API_URL", "")
	t.Setenv("E2B_DOMAIN", "")
	var calls int
	hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.String() != gateway+"/sandboxes/instance/metrics" || req.Header.Get("X-API-Key") != "ambient-key" || req.Header.Get("X-Access-Token") != "" {
			t.Fatal("unexpected metrics route or credentials")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("[]")), Request: req}, nil
	})}
	client, err := NewClient(Config{Endpoint: pop, SandboxEndpoint: gateway, HTTPClient: hc})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Sandbox.GetMetrics(t.Context(), "instance", nil); err == nil {
		t.Error("key without an endpoint succeeded")
	}
	t.Setenv("E2B_DOMAIN", "cn-hangzhou.sandbox.aliyuncs.com")
	if _, err := client.Sandbox.GetMetrics(t.Context(), "instance", nil); err == nil {
		t.Error("key from a different endpoint succeeded")
	}
	if calls != 0 {
		t.Error("a mismatched key was sent")
	}
	t.Setenv("E2B_DOMAIN", "cn-hangzhou-vpc.sandbox.aliyuncs.com")
	if _, err := client.Sandbox.GetMetrics(t.Context(), "instance", nil); err != nil || calls != 1 {
		t.Fatalf("matching environment origin: %d requests, %v", calls, err)
	}
	offline, err := client.Sandbox.FromConnection(
		&SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "instance"}},
		DataConnection{Version: "0.6.1"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := offline.GetMetrics(t.Context(), nil); err == nil || calls != 1 {
		t.Error("a handle without a known Team reused the environment key")
	}

	unselected, err := NewClient(Config{Endpoint: pop})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("missing configured gateway used the environment endpoint")
		io.WriteString(w, "[]")
	}))
	defer server.Close()
	t.Setenv("E2B_API_URL", server.URL)
	if _, err := unselected.Sandbox.GetMetrics(t.Context(), "instance", nil); err == nil {
		t.Error("required a selected metrics gateway")
	}
}

func TestMetricsSendOnePathSegment(t *testing.T) {
	paths := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.RequestURI
		_, _ = w.Write([]byte("[]"))
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "metrics-only", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	opts := &GetMetricsOptions{APIParams: APIParams{Debug: Ptr(false)}}
	for id, encoded := range map[string]string{".": "%2E", "..": "%2E%2E", "%2E": "%252E", "a/b?c#d%20": "a%2Fb%3Fc%23d%2520"} {
		if _, err := c.Sandbox.GetMetrics(t.Context(), id, opts); err != nil {
			t.Fatal(err)
		}
		if got := <-paths; got != "/sandboxes/"+encoded+"/metrics" {
			t.Fatal(got)
		}
	}
	if _, err := c.Sandbox.GetMetrics(t.Context(), "", opts); err == nil || len(paths) != 0 {
		t.Fatal("missing path segment")
	}
}

func TestAPIClientMetricsRespectOriginViewsAndExplicitOverrides(t *testing.T) {
	const sample = `[{"timestamp":"2026-12-11T10:00:00Z","timestampUnix":1796983200,"cpuCount":1.5,"cpuUsedPct":7.25,"diskTotal":16,"diskUsed":4,"memTotal":32,"memUsed":11,"memCache":3}]`
	type capture struct {
		path, host string
		headers    http.Header
	}
	var mu sync.Mutex
	start := func(calls *[]capture) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			*calls = append(*calls, capture{r.URL.Path, r.URL.Host, r.Header.Clone()})
			first := len(*calls) == 1 && r.Header.Get("X-Scope") != ""
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if first {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(429)
				_, _ = w.Write([]byte(`{"code":"rate","message":"slow"}`))
				return
			}
			if strings.Contains(r.URL.Path, "/slow/") {
				select {
				case <-r.Context().Done():
					return
				case <-time.After(150 * time.Millisecond):
				}
			}
			_, _ = w.Write([]byte(sample))
		}))
	}
	var same, other, proxied []capture
	server, foreign, proxy := start(&same), start(&other), start(&proxied)
	defer server.Close()
	defer foreign.Close()
	defer proxy.Close()
	cfg, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &server.URL, APIKey: Ptr("standalone")}})
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPIClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	raw := server.Client()
	api.SetHTTPClient(raw)
	view, err := api.WithCookies(map[string]string{"team": "scoped"})
	if err != nil {
		t.Fatal(err)
	}
	view, err = view.WithHeaders(http.Header{"X-Scope": {"view"}})
	if err != nil {
		t.Fatal(err)
	}
	view, err = view.WithTimeout(HTTPTimeout{Read: Ptr(50 * time.Millisecond)})
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}, APIClient: view})
	if err != nil {
		t.Fatal(err)
	}
	opts := &GetMetricsOptions{APIParams: APIParams{APIURL: &server.URL, APIKey: Ptr("team-one"), Retries: Ptr(1)}}
	read := func(id string) ([]SandboxMetrics, error) {
		return client.Sandbox.GetMetrics(context.Background(), id, opts)
	}
	if data, err := read("sandbox"); err != nil || len(data) != 1 || data[0].CPUCount != 1.5 || data[0].CPUUsedPct != 7.25 {
		t.Fatalf("retry or metrics decode: %v, %v", data, err)
	}
	if _, err := read("slow"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("injected read timeout did not expire: %v", err)
	}
	opts.RequestTimeout = Ptr(time.Second)
	if data, err := read("slow"); err != nil || len(data) != 1 || data[0].MemUsed != 11 {
		t.Fatalf("explicit timeout did not override HTTP phase: %v, %v", data, err)
	}
	opts.APIURL, opts.APIKey, opts.RequestTimeout = &foreign.URL, Ptr("team-two"), nil
	if _, err := read("other"); err != nil {
		t.Fatal(err)
	}
	opts.APIURL, opts.APIKey, opts.Proxy = &server.URL, Ptr("team-one"), ProxyURL(proxy.URL)
	if _, err := read("proxy"); err != nil {
		t.Fatal(err)
	}
	response, err := raw.Get(server.URL + "/alive")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	mu.Lock()
	defer mu.Unlock()
	if len(same) != 5 || len(other) != 1 || len(proxied) != 2 {
		t.Fatalf("origin/retry counts %d %d %d", len(same), len(other), len(proxied))
	}
	for _, c := range append(same[:4:4], proxied...) {
		if c.headers.Get("X-Scope") != "view" || c.headers.Get("Cookie") != "team=scoped" || c.headers.Get("X-API-Key") != "team-one" || c.headers.Get("Authorization") != "" {
			t.Fatal("missing same-origin request fields")
		}
	}
	if proxied[0].host == "" || other[0].headers.Get("X-API-Key") != "team-two" || other[0].headers.Get("Cookie") != "" || other[0].headers.Get("X-Scope") != "" || same[4].headers.Get("Cookie") != "" {
		t.Fatal("foreign origin or borrowed HTTP client inherited view credentials")
	}
}
