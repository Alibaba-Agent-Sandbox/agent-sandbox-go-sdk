package sandbox

import (
	"context"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sync"
	"testing"
)

func TestStructuredProxyOnHTTPSAndHTTP(t *testing.T) {
	for _, scheme := range []string{"https", "http"} {
		t.Run(scheme, func(t *testing.T) {
			var mu sync.Mutex
			var atProxy, atOrigin []http.Header
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				atOrigin = append(atOrigin, r.Header.Clone())
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, "[]")
			})
			start := httptest.NewTLSServer
			if scheme == "http" {
				start = httptest.NewServer
			}
			origin := start(handler)
			defer origin.Close()
			addr, _ := url.Parse(origin.URL)
			forward := httputil.NewSingleHostReverseProxy(addr)
			proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				atProxy = append(atProxy, r.Header.Clone())
				mu.Unlock()
				if r.Method != http.MethodConnect {
					if r.URL.Host != addr.Host {
						http.Error(w, "wrong origin", 403)
						return
					}
					forward.ServeHTTP(w, r)
					return
				}
				if r.Host != addr.Host {
					http.Error(w, "unexpected target", 403)
					return
				}
				upstream, err := net.Dial("tcp", addr.Host)
				if err != nil {
					http.Error(w, "dial", 502)
					return
				}
				defer upstream.Close()
				conn, rw, err := w.(http.Hijacker).Hijack()
				if err != nil {
					return
				}
				defer conn.Close()
				_, _ = rw.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n")
				if err := rw.Flush(); err != nil {
					return
				}
				go func() { _, _ = io.Copy(upstream, conn); upstream.Close() }()
				_, _ = io.Copy(conn, upstream)
			}))
			defer proxy.Close()
			selector := &ProxyConfig{URL: proxy.URL, Auth: url.UserPassword("user", "fixture"), Headers: http.Header{"X-Proxy-Route": {"choice"}}}
			cfg, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &origin.URL, APIKey: Ptr("selected-team"), Proxy: selector}})
			if err != nil {
				t.Fatal(err)
			}
			volume := NewVolumeConnectionConfig(VolumeAPIParams{Proxy: selector})
			selector.Headers.Set("X-Proxy-Route", "mutated")
			for _, p := range []*ProxyConfig{cfg.GetAPIParams(APIParams{}).Proxy, volume.GetAPIParams(VolumeAPIParams{}).Proxy} {
				password, ok := p.Auth.Password()
				if p.URL != proxy.URL || p.Headers.Get("X-Proxy-Route") != "choice" || p.Auth.Username() != "user" || !ok || password != "fixture" {
					t.Fatal("incomplete proxy result")
				}
				p.Headers.Set("X-Proxy-Route", "another")
			}
			api, err := NewAPIClient(cfg, APIClientOptions{Transport: origin.Client().Transport})
			if err != nil {
				t.Fatal(err)
			}
			r, err := api.GetHTTPClient().Get(origin.URL + "/standalone")
			if err != nil {
				t.Fatal(err)
			}
			r.Body.Close()
			applied := cfg.GetAPIParams(APIParams{}).Proxy
			// The per-call proxy also works after replacing the API client with a caller-owned pool.
			api.SetHTTPClient(origin.Client())
			bound, err := NewClient(Config{Endpoint: origin.URL, Credential: exampleRAM{}, APIClient: api})
			if err != nil {
				t.Fatal(err)
			}
			_, err = bound.Sandbox.GetMetrics(context.Background(), "id", &GetMetricsOptions{APIParams: APIParams{APIURL: &origin.URL, APIKey: Ptr("selected-team"), Proxy: applied}})
			if err != nil {
				t.Fatal(err)
			}
			want := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:fixture"))
			mu.Lock()
			defer mu.Unlock()
			if len(atProxy) != 2 || len(atOrigin) != 2 {
				t.Fatalf("proxy=%d origin=%d", len(atProxy), len(atOrigin))
			}
			for i, h := range atProxy {
				if h.Get("Proxy-Authorization") != want || h.Get("X-Proxy-Route") != "choice" || (scheme == "https" && h.Get("X-API-Key") != "") {
					t.Fatalf("wrong proxy fields on request %d", i)
				}
			}
			for i, h := range atOrigin {
				if h.Get("Proxy-Authorization") != "" || h.Get("X-Proxy-Route") != "" || h.Get("X-API-Key") != "selected-team" {
					t.Fatalf("wrong origin fields on request %d", i)
				}
			}
		})
	}
}
