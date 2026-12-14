package sandbox

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// ProxyConfig describes the HTTP, HTTPS or SOCKS proxy selected for an E2B call.
// Auth belongs to the proxy. HTTP proxy headers are exchanged with the proxy.
type ProxyConfig struct {
	URL     string
	Auth    *url.Userinfo
	Headers http.Header
}

// ProxyURL configures a proxy by address, including optional URL userinfo.
func ProxyURL(address string) *ProxyConfig { return &ProxyConfig{URL: address} }

func (p *ProxyConfig) clone() *ProxyConfig {
	if p == nil {
		return nil
	}
	return &ProxyConfig{URL: p.URL, Auth: p.Auth, Headers: p.Headers.Clone()}
}

func selectProxy(override, fallback *ProxyConfig) *ProxyConfig {
	if override != nil {
		return override.clone()
	}
	return fallback.clone()
}

// transport configures a fixed proxy below credentials, cookies and signing.
func (p *ProxyConfig) transport(base http.RoundTripper) (http.RoundTripper, error) {
	if p.URL == "" {
		return proxyTransport(base, "")
	}
	u, err := url.Parse(p.URL)
	if err != nil || u.Hostname() == "" {
		return nil, errors.New("sandbox: invalid proxy URL")
	}
	switch u.Scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return nil, errors.New("sandbox: unsupported proxy scheme")
	}
	// httpx.Proxy gives credentials embedded in its URL precedence over auth.
	if p.Auth != nil && (u.User == nil || u.User.String() == "") {
		u.User = p.Auth
	}
	if base == nil {
		base = http.DefaultTransport
	}
	from, ok := base.(*http.Transport)
	if !ok {
		return nil, errors.New("sandbox: setting Proxy requires a configurable http.Transport")
	}
	tr := from.Clone()
	tr.Proxy = http.ProxyURL(u)
	tr.GetProxyConnectHeader = nil
	// net/http's Header.Get/Set assume canonical keys; a caller may use a lowercase map literal.
	headers := make(http.Header)
	for key, values := range p.Headers {
		for _, value := range values {
			headers.Add(key, value)
		}
	}
	tr.ProxyConnectHeader = headers
	if len(headers) == 0 || strings.HasPrefix(u.Scheme, "socks") {
		return tr, nil
	}
	return &proxyHeaderTransport{Transport: tr, headers: headers}, nil
}

// For HTTPS net/http places these fields on CONNECT. HTTP forwarding has one
// request to the intermediary; mark each extra hop header for removal by the proxy.
type proxyHeaderTransport struct {
	*http.Transport
	headers http.Header
}

func (t *proxyHeaderTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Scheme != "http" {
		return t.Transport.RoundTrip(r)
	}
	forward := r.Clone(r.Context())
	sourceFields := make(map[string]bool, len(r.Header))
	for name := range r.Header {
		sourceFields[http.CanonicalHeaderKey(name)] = true
	}
	for key, values := range t.headers {
		if strings.EqualFold(key, "Connection") || strings.EqualFold(key, "Proxy-Authorization") {
			continue
		}
		if sourceFields[http.CanonicalHeaderKey(key)] {
			continue // The application value belongs to the origin, including across this hop.
		}
		forward.Header[http.CanonicalHeaderKey(key)] = append([]string(nil), values...)
		forward.Header.Add("Connection", key)
	}
	if v := t.headers.Values("Proxy-Authorization"); len(v) > 0 {
		forward.Header["Proxy-Authorization"] = append([]string(nil), v...)
	}
	return t.Transport.RoundTrip(forward)
}
