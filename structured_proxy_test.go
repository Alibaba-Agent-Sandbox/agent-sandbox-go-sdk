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
	"strings"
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
			selector := &ProxyConfig{URL: proxy.URL, Auth: url.UserPassword("user", "fixture"), Headers: http.Header{"X-Proxy-Route": {"choice"}, "X-Trace-Label": {"proxy-value"}}}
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
			api, err := NewAPIClient(cfg, APIClientOptions{Transport: origin.Client().Transport, Headers: http.Header{"X-Trace-Label": {"direct-value"}}})
			if err != nil {
				t.Fatal(err)
			}
			r, err := api.GetHTTPClient().Get(origin.URL + "/standalone")
			if err != nil {
				t.Fatal(err)
			}
			r.Body.Close()
			mu.Lock()
			direct := len(atOrigin) == 1 && len(atProxy) == 0
			mu.Unlock()
			if !direct {
				t.Fatal("explicit constructor transport must keep its direct route")
			}
			applied := cfg.GetAPIParams(APIParams{}).Proxy
			bound, err := NewClient(Config{Endpoint: origin.URL, Credential: exampleRAM{}, APIClient: api})
			if err != nil {
				t.Fatal(err)
			}
			_, err = bound.Sandbox.GetMetrics(context.Background(), "id", &GetMetricsOptions{APIParams: APIParams{APIURL: &origin.URL, APIKey: Ptr("selected-team"), Proxy: applied, APIHeaders: http.Header{"x-trace-label": {"method-value"}}}})
			if err != nil {
				t.Fatal(err)
			}
			want := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:fixture"))
			if scheme == "http" {
				// The constructor configures a proxy when it owns the pool; lowercase
				// Proxy-Authorization is a valid header even without URL credentials.
				configured := cfg.GetAPIParams(APIParams{}).Proxy
				configured.Auth = nil
				configured.Headers["proxy-authorization"] = []string{want}
				ownedConfig, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{
					APIURL: &origin.URL, APIKey: Ptr("selected-team"), Proxy: configured, APIHeaders: http.Header{"X-Trace-Label": {"configured-value"}},
				}})
				if err != nil {
					t.Fatal(err)
				}
				owned, err := NewAPIClient(ownedConfig)
				if err != nil {
					t.Fatal(err)
				}
				defer owned.GetHTTPClient().CloseIdleConnections()
				response, err := owned.GetHTTPClient().Get(origin.URL + "/default-proxy")
				if err != nil {
					t.Fatal(err)
				}
				response.Body.Close()
			}
			mu.Lock()
			defer mu.Unlock()
			expectedProxy := 1
			if scheme == "http" {
				expectedProxy++
			}
			if len(atProxy) != expectedProxy || len(atOrigin) != expectedProxy+1 {
				t.Fatalf("proxy=%d origin=%d", len(atProxy), len(atOrigin))
			}
			for i, h := range atProxy {
				wantLabel := "proxy-value" // CONNECT has a separate proxy hop.
				if scheme == "http" {
					wantLabel = []string{"method-value", "configured-value"}[i]
					hops := strings.ToLower(strings.Join(h.Values("Connection"), ","))
					if !strings.Contains(hops, "x-proxy-route") || strings.Contains(hops, "x-trace-label") {
						t.Fatal("forward proxy marked the wrong hop headers")
					}
				}
				if h.Get("X-Trace-Label") != wantLabel || h.Get("Proxy-Authorization") != want || h.Get("X-Proxy-Route") != "choice" || (scheme == "https" && h.Get("X-API-Key") != "") {
					t.Fatalf("wrong proxy fields on request %d", i)
				}
			}
			for i, h := range atOrigin {
				if h.Get("X-Trace-Label") != []string{"direct-value", "method-value", "configured-value"}[i] || h.Get("Proxy-Authorization") != "" || h.Get("X-Proxy-Route") != "" || h.Get("X-API-Key") != "selected-team" {
					t.Fatalf("wrong origin fields on request %d", i)
				}
			}
		})
	}
}

func TestAPIClientCloseIdleConnectionsRespectsPoolOwnership(t *testing.T) {
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.RemoteAddr)
	}))
	defer peer.Close()
	cfg, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{
		APIURL: &peer.URL, Proxy: ProxyURL(peer.URL),
	}})
	if err != nil {
		t.Fatal(err)
	}
	address := func(client *http.Client) string {
		response, err := client.Get(peer.URL)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		b, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	owner, err := NewAPIClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.GetHTTPClient().CloseIdleConnections()
	sibling, err := owner.WithHeaders(http.Header{"X-Child": {"view"}})
	if err != nil {
		t.Fatal(err)
	}
	first := address(owner.GetHTTPClient())
	if got := address(sibling.GetHTTPClient()); got != first {
		t.Fatal("owned pool was not reused")
	}
	sibling.GetHTTPClient().CloseIdleConnections()
	if got := address(owner.GetHTTPClient()); got == first {
		t.Fatal("owned idle connection was not closed")
	}

	raw := peer.Client()
	borrowed, err := NewAPIClient(cfg, APIClientOptions{Transport: raw.Transport})
	if err != nil {
		t.Fatal(err)
	}
	first = address(raw)
	if got := address(borrowed.GetHTTPClient()); got != first {
		t.Fatal("explicit transport was not reused")
	}
	borrowed.GetHTTPClient().CloseIdleConnections()
	if got := address(raw); got != first {
		t.Fatal("constructor closed an external transport")
	}
	view, err := owner.SetHTTPClient(raw).WithHeaders(http.Header{"X-Child": {"view"}})
	if err != nil {
		t.Fatal(err)
	}
	view.GetHTTPClient().CloseIdleConnections()
	if got := address(raw); got != first {
		t.Fatal("view closed the client supplied through the setter")
	}
}
