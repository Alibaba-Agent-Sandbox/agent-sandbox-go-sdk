package sandbox

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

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
