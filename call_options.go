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
	APIURL, SandboxEndpoint, Domain string
	// SandboxURL changes the envd origin; a pointer to an empty string restores automatic instance routing.
	SandboxURL           *string
	Credential           CredentialProvider
	APIKey, APIKeyTeamID string
	APIHeaders           http.Header
	RequestTimeout       *time.Duration
	Proxy                *string
	Logger               *slog.Logger
	Debug                *bool
	Retries              *int
}

func standardHTTPS(u *url.URL) bool {
	return u.Scheme == "https" && (u.Port() == "" || u.Port() == "443")
}

func officialPOPRegion(address string) string {
	u, err := origin(address)
	if err != nil || !standardHTTPS(u) {
		return ""
	}
	if match := regionalPOP.FindStringSubmatch(strings.ToLower(u.Hostname())); match != nil {
		return strings.TrimSuffix(match[2], "-vpc")
	}
	return ""
}

func regionalOrigins(endpoint, apiURL, gateway, domain string) (pop, instance, region string, err error) {
	if endpoint == "" {
		endpoint = apiURL
	}
	u, err := origin(endpoint)
	if err != nil {
		return "", "", "", err
	}
	if apiURL != "" && !sameMetricOrigin(apiURL, endpoint) {
		return "", "", "", errors.New("sandbox: Endpoint and APIURL select different origins")
	}
	popRegion := ""
	if m := regionalPOP.FindStringSubmatch(strings.ToLower(u.Hostname())); standardHTTPS(u) && len(m) > 0 {
		popRegion = m[2]
		if m[1] == "" && !strings.HasSuffix(popRegion, "-vpc") {
			region = popRegion
			instance = "https://api." + region + ".e2b.fc.aliyuncs.com"
		}
	}
	if domain != "" {
		if strings.ContainsAny(domain, "/?#@\\ \t\r\n") {
			return "", "", "", errors.New("sandbox: invalid gateway domain")
		}
		fromDomain := "https://api." + domain
		if gateway != "" && !sameMetricOrigin(gateway, fromDomain) {
			return "", "", "", errors.New("sandbox: Domain and SandboxEndpoint select different origins")
		}
		gateway = fromDomain
	}
	if gateway != "" {
		gw, err := origin(gateway)
		if err != nil {
			return "", "", "", err
		}
		instance = gw.String()
		if m := regionalGateway.FindStringSubmatch(strings.ToLower(gw.Hostname())); standardHTTPS(gw) && len(m) > 0 {
			gr := strings.TrimSuffix(m[1], "-vpc")
			if popRegion != "" && strings.TrimSuffix(popRegion, "-vpc") != gr {
				return "", "", "", errors.New("sandbox: control endpoints are in different regions")
			}
			region = m[1]
		} else {
			region = ""
		}
	}
	return u.String(), instance, region, nil
}

func equalOrEmptyOrigin(a, b string) bool {
	return a == b || sameMetricOrigin(a, b)
}

func (c *Client) hasSelectedGateway() bool {
	if c.sandboxEndpoint == "" {
		return false
	}
	_, implicit, _, _ := regionalOrigins(c.endpoint, "", "", "")
	return !sameMetricOrigin(c.sandboxEndpoint, implicit)
}

func validTeamBinding(key, team string) bool {
	return key == "" && team == "" || printableToken(key) && strings.TrimSpace(team) != ""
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
	pop, gw := o.APIURL, o.SandboxEndpoint
	if pop == "" {
		pop = c.endpoint
	}
	popChanged := !sameMetricOrigin(c.endpoint, pop)
	popRegion := officialPOPRegion(pop)
	sameRegion := popRegion != "" && popRegion == officialPOPRegion(c.endpoint)
	explicitGateway := gw != "" || o.Domain != ""
	if !explicitGateway && (!popChanged || sameRegion && c.hasSelectedGateway()) {
		gw = c.sandboxEndpoint
	}
	var err error
	v.endpoint, v.sandboxEndpoint, v.region, err = regionalOrigins(pop, "", gw, o.Domain)
	if err != nil {
		return nil, err
	}
	gatewayChanged := !equalOrEmptyOrigin(c.sandboxEndpoint, v.sandboxEndpoint)
	if popChanged && o.Credential == nil && o.APIKey == "" {
		return nil, errors.New("sandbox: a different POP origin requires an explicit Credential or a bound Team key")
	}
	if !validTeamBinding(o.APIKey, o.APIKeyTeamID) {
		return nil, errors.New("sandbox: configure APIKey and APIKeyTeamID together")
	}
	reuseRAM := !popChanged && c.apiKey == "" && c.credential != nil && !c.useTeamKeyResources
	localRAM := (o.Credential != nil || reuseRAM) && sameRegion && popRegion == strings.TrimSuffix(v.region, "-vpc")
	if gatewayChanged && explicitGateway && o.APIKey == "" && !localRAM {
		return nil, errors.New("sandbox: a different explicit sandbox gateway requires its APIKey and APIKeyTeamID")
	}
	if popChanged || gatewayChanged || o.Credential != nil {
		v.apiKey, v.keyTeam = "", ""
	}
	if o.APIKey != "" {
		if v.sandboxEndpoint == "" {
			return nil, errors.New("sandbox: configure SandboxEndpoint for this Team key")
		}
		v.apiKey, v.keyTeam = o.APIKey, o.APIKeyTeamID
	}
	if o.Credential != nil {
		v.credential = o.Credential
	} else if o.APIKey != "" {
		// This explicit selector authorizes only the named Team Key.
		v.credential = nil
	}
	newIdentity := v.apiKey != c.apiKey || v.keyTeam != c.keyTeam ||
		((o.Credential != nil || o.APIKey != "") && !sameCredentialProvider(v.credential, c.credential))
	reset := popChanged || gatewayChanged || newIdentity
	if reset {
		v.headers, v.apiClient = nil, nil
		// A caller-supplied transport may contain origin authentication, including mTLS.
		v.baseHTTP = &http.Client{CheckRedirect: stopAPIRedirect}
		v.connection.URL, v.connection.DirectURL, v.connection.Version = "", "", ""
		v.envdAuthDisabled, v.inheritedDirect = false, false
	}
	if o.APIKey != "" || o.Credential != nil {
		v.useTeamKeyResources = o.APIKey != "" && o.Credential == nil
	} else if v.apiKey == "" {
		v.useTeamKeyResources = false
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
	if !sameMetricOrigin(c.endpoint, s.client.endpoint) || !equalOrEmptyOrigin(c.sandboxEndpoint, s.client.sandboxEndpoint) || (o.APIKey != "" && o.APIKeyTeamID != s.TeamID) {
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
		view.configDomain, view.directOrigin, view.authDisabled = r.configDomain, direct, r.authDisabled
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
