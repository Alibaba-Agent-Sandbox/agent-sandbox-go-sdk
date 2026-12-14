package sandbox

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"time"
)

// CallOptions selects settings for calls made through a derived client.
// An omitted value inherits the current view. A zero retry count disables
// retries, a zero timeout removes the SDK deadline, and an empty proxy URL
// explicitly bypasses configured and environment proxies.
type CallOptions struct {
	APIURL string
	// SandboxURL changes the envd origin; a pointer to an empty string restores automatic instance routing.
	SandboxURL     *string
	Credential     CredentialProvider
	APIHeaders     http.Header
	RequestTimeout *time.Duration
	Proxy          *string
	Logger         *slog.Logger
	Debug          *bool
	Retries        *int
}

func popRegion(u *url.URL) string {
	if m := regionalPOP.FindStringSubmatch(strings.ToLower(u.Hostname())); u.Scheme == "https" && (u.Port() == "" || u.Port() == "443") && len(m) > 0 {
		if m[1] != "" && !strings.HasSuffix(m[2], "-vpc") {
			return m[2] + "-vpc"
		}
		return m[2]
	}
	return ""
}

// Providers are allowed to be noncomparable values. If identity cannot be
// established, the view starts with fresh credential state.
func sameCredentialProvider(a, b CredentialProvider) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return reflect.ValueOf(a).Comparable() && reflect.ValueOf(b).Comparable() && a == b
}

// WithOptions returns an independent client for one call or a group of calls.
// Its resources, paginators and newly created handles inherit the selected settings.
func (c *Client) WithOptions(o CallOptions) (*Client, error) {
	v := *c
	reset := o.Credential != nil && !sameCredentialProvider(c.credential, o.Credential)
	if o.APIURL != "" {
		u, err := origin(o.APIURL)
		if err != nil {
			return nil, err
		}
		if !sameMetricOrigin(c.endpoint, o.APIURL) {
			if o.Credential == nil {
				return nil, errors.New("sandbox: a different POP origin requires an explicit Credential")
			}
			reset = true
		}
		v.endpoint, v.region = u.String(), popRegion(u)
	}
	if o.Credential != nil {
		v.credential = o.Credential
	}
	if reset {
		// An injected client, its cookies and origin credentials belong to the original identity.
		v.headers, v.apiClient = nil, nil
		v.baseHTTP = &http.Client{CheckRedirect: stopAPIRedirect}
		v.connection.URL, v.connection.DirectURL, v.connection.Version = "", "", ""
		v.inheritedDirect = false
	}
	if err := v.applyTransportOptions(o, reset); err != nil {
		return nil, err
	}
	v.Resources = newResources(&v)
	return &v, nil
}

// All options apply to a new client or a private copy of the existing client.
func (v *Client) applyTransportOptions(o CallOptions, reset bool) error {
	if o.SandboxURL != nil {
		if *o.SandboxURL != "" {
			if _, err := dataOrigin(*o.SandboxURL); err != nil {
				return err
			}
		}
		v.connection.URL, v.connection.DirectURL = *o.SandboxURL, *o.SandboxURL
		v.inheritedDirect = *o.SandboxURL != ""
	}
	if o.Retries != nil {
		if *o.Retries < 0 {
			return errors.New("sandbox: Retries cannot be negative")
		}
		v.retries, v.retriesSet = *o.Retries, true
	}
	if o.RequestTimeout != nil {
		if *o.RequestTimeout < 0 {
			return errors.New("sandbox: RequestTimeout cannot be negative")
		}
		v.connection.RequestTimeout = cloneValue(o.RequestTimeout)
	}
	if o.APIHeaders != nil {
		var err error
		v.headers, err = validatedAPIHeaders(v.headers, o.APIHeaders)
		if err != nil {
			return err
		}
	}
	if o.Logger != nil {
		v.connection.Logger = o.Logger
	}
	if o.Debug != nil {
		v.debug = *o.Debug
	}
	if o.Proxy != nil {
		v.connection.Proxy = *o.Proxy
		v.directProxy = *o.Proxy == ""
	}
	if reset || o.Proxy != nil || o.RequestTimeout != nil {
		if err := v.configureHTTP(); err != nil {
			return err
		}
	}
	if o.Proxy != nil {
		return v.configureAPIProxy(*o.Proxy)
	}
	return nil
}

// WithOptions returns a view of the same instance using the selected control
// and data transport settings. Its original endpoint and Team identity stay bound.
func (s *Sandbox) WithOptions(o CallOptions) (*Sandbox, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("sandbox: an existing client-bound instance is required")
	}
	if s.reconnectMu != nil {
		s.reconnectMu.Lock()
		defer s.reconnectMu.Unlock()
	}
	c, err := s.client.WithOptions(o)
	if err != nil {
		return nil, err
	}
	if !sameMetricOrigin(c.endpoint, s.client.endpoint) {
		return nil, errors.New("sandbox: a bound instance keeps its control origins and Team; reconnect by ID on the selected client")
	}
	v := *s
	v.client, v.reconnectMu = c, new(sync.Mutex)
	if r := s.Runtime; r != nil {
		domain, addr, direct := r.domain, r.origin, r.directOrigin
		if o.SandboxURL != nil {
			if *o.SandboxURL != "" {
				conn := c.connection
				conn.Version = r.version
				return v.bindData(conn, true)
			}
			domain, addr = c.automaticRoute(r.instanceID, r.configDomain)
			direct = addr
		}
		view := newRuntime(c.httpClient, r.instanceID, domain, r.version, addr, r.token, r.trafficToken, c)
		view.configDomain, view.directOrigin = r.configDomain, direct
		v.Runtime = view
	}
	return &v, nil
}

func (c *Client) configureAPIProxy(proxy string) error {
	if c.apiClient == nil {
		return nil
	}
	transport, err := proxyTransport(c.apiClient.state.Load().source.Transport, proxy)
	if err != nil {
		return err
	}
	c.apiClient, err = c.apiClient.withProxyTransport(transport)
	return err
}

func proxyTransport(base http.RoundTripper, address string) (*http.Transport, error) {
	if base == nil {
		base = http.DefaultTransport
	}
	tr, ok := base.(*http.Transport)
	if !ok {
		return nil, errors.New("sandbox: setting Proxy requires a configurable http.Transport")
	}
	var proxy *url.URL
	if address != "" {
		var err error
		proxy, err = url.Parse(address)
		if err != nil || proxy.Hostname() == "" {
			return nil, errors.New("sandbox: invalid proxy URL")
		}
		switch proxy.Scheme {
		case "http", "https", "socks5", "socks5h":
		default:
			return nil, errors.New("sandbox: unsupported proxy scheme")
		}
	}
	transport := tr.Clone()
	transport.Proxy = http.ProxyURL(proxy)
	return transport, nil
}
