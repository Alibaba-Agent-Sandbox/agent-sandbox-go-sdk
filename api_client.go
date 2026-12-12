package sandbox

import (
	"context"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// APIClient supplies the HTTP connection for one control origin. A single Go
// HTTP client serves concurrent and sequential calls.
type APIClient struct {
	explicitSandboxURL string
	origin             *url.URL
	state              atomic.Pointer[apiClientState]
}

type APIClientOptions struct {
	Transport       http.RoundTripper
	Headers         http.Header
	Cookies         map[string]string
	Timeout         *HTTPTimeout
	FollowRedirects bool
}

type apiClientState struct {
	ownsTransport  bool
	source         *http.Client
	client         *http.Client
	headers        http.Header
	rawContentType string
	key            string
	timeout        *HTTPTimeout
	logger         *slog.Logger
}

func NewAPIClient(config *ConnectionConfig, options ...APIClientOptions) (*APIClient, error) {
	if config == nil || len(options) > 1 {
		return nil, errors.New("sandbox: expected one connection configuration and at most one HTTP configuration")
	}
	p := config.GetAPIParams(APIParams{})
	u, err := origin(p.APIURL)
	if err != nil {
		return nil, err
	}
	var o APIClientOptions
	if len(options) > 0 {
		o = options[0]
	}
	inputHeaders := mergeConfigHeaders(p.Headers, o.Headers)
	var rawContentType string
	for name, values := range inputHeaders {
		if !strings.EqualFold(name, "Content-Type") {
			continue
		}
		if len(values) != 1 || rawContentType != "" {
			return nil, errors.New("sandbox: expected one Content-Type")
		}
		if _, _, err := mime.ParseMediaType(values[0]); err != nil {
			return nil, err
		}
		rawContentType = values[0]
		delete(inputHeaders, name)
	}
	headers, err := validatedAPIHeaders(nil, inputHeaders)
	if err != nil {
		return nil, err
	}
	raw := &http.Client{Transport: o.Transport}
	ownsTransport := o.Transport == nil && p.Proxy != nil
	if ownsTransport {
		raw.Transport, err = p.Proxy.transport(nil)
		if err != nil {
			return nil, err
		}
	}
	if !o.FollowRedirects {
		raw.CheckRedirect = stopAPIRedirect
	}
	a := &APIClient{origin: u, explicitSandboxURL: config.explicitSandboxURL}
	timeout := o.Timeout
	if timeout == nil {
		timeout = uniformHTTPTimeout(p.RequestTimeout)
	}
	initial := apiClientState{ownsTransport: ownsTransport, source: raw, headers: headers, rawContentType: rawContentType, timeout: timeout, key: overrideValue(p.APIKey, ""), logger: p.Logger}
	return a.view(initial, nil, o.Cookies)
}

func stopAPIRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// GetHTTPClient returns the underlying client, including one supplied with SetHTTPClient.
func (a *APIClient) GetHTTPClient() *http.Client { return a.state.Load().client }

// SetHTTPClient borrows client and returns the receiver. The caller owns its transport.
func (a *APIClient) SetHTTPClient(client *http.Client) *APIClient {
	if client == nil {
		client = &http.Client{}
	}
	previous := a.state.Swap(&apiClientState{client: client, source: client})
	if previous != nil && previous.ownsTransport && previous.client != client {
		previous.client.CloseIdleConnections()
	}
	return a
}

// WithHeaders returns an independent view with additional application headers.
func (a *APIClient) WithHeaders(headers http.Header) (*APIClient, error) {
	state := *a.state.Load()
	var err error
	state.headers, err = validatedAPIHeaders(state.headers, headers)
	if err != nil {
		return nil, err
	}
	return a.view(state, state.client.Jar, nil)
}

func (a *APIClient) WithCookies(cookies map[string]string) (*APIClient, error) {
	state := *a.state.Load()
	return a.view(state, state.client.Jar, cookies)
}

func (a *APIClient) WithTimeout(timeout HTTPTimeout) (*APIClient, error) {
	state := *a.state.Load()
	state.timeout = &timeout
	return a.view(state, state.client.Jar, nil)
}

func (a *APIClient) view(state apiClientState, baseJar http.CookieJar, cookies map[string]string) (*APIClient, error) {
	timeout, err := state.timeout.validated()
	if err != nil {
		return nil, err
	}
	state.timeout = timeout
	client := *state.source
	if timeout != nil {
		client.Timeout = 0
	}
	jar := forkAPIJar(baseJar)
	for name, value := range cookies {
		cookie := &http.Cookie{Name: name, Value: value, Path: "/"}
		if err := cookie.Valid(); err != nil {
			return nil, errors.New("sandbox: invalid HTTP cookie")
		}
		jar.SetCookies(a.origin, []*http.Cookie{cookie})
	}
	client.Jar = jar
	base := client.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	client.Transport = apiRoundTripper{ownsTransport: state.ownsTransport, base: base, origin: a.origin, headers: state.headers, rawContentType: state.rawContentType, key: state.key, timeout: timeout, logger: state.logger}
	state.client = &client
	view := &APIClient{origin: a.origin, explicitSandboxURL: a.explicitSandboxURL}
	view.state.Store(&state)
	return view, nil
}

// net/http.CookieJar exposes cookies for one URL at a time. Keep the last
// Set-Cookie for each scoped name so that a view can take an independent
// snapshot, including cookies limited to paths below the API root.
type cookieEntry struct {
	url    url.URL
	cookie http.Cookie
}
type apiCookieJar struct {
	mu            sync.Mutex
	borrowed      http.CookieJar
	local, shadow *cookiejar.Jar
	entries       map[[3]string]cookieEntry
}

func forkAPIJar(source http.CookieJar) *apiCookieJar {
	local, _ := cookiejar.New(nil)
	shadow, _ := cookiejar.New(nil)
	j := &apiCookieJar{borrowed: source, local: local, shadow: shadow, entries: make(map[[3]string]cookieEntry)}
	if parent, ok := source.(*apiCookieJar); ok {
		parent.mu.Lock()
		defer parent.mu.Unlock()
		j.borrowed = parent.borrowed
		for _, entry := range parent.entries {
			j.set(&entry.url, entry.cookie)
		}
	}
	return j
}

func (j *apiCookieJar) Cookies(u *url.URL) []*http.Cookie {
	j.mu.Lock()
	defer j.mu.Unlock()
	local := j.local.Cookies(u)
	if j.borrowed == nil {
		return local
	}
	masked := make(map[string]bool)
	for _, c := range j.shadow.Cookies(u) {
		masked[c.Name] = true
	}
	all := slices.Clone(j.borrowed.Cookies(u))
	all = slices.DeleteFunc(all, func(c *http.Cookie) bool { return masked[c.Name] })
	return append(all, local...)
}

func (j *apiCookieJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, c := range cookies {
		j.set(u, *c)
	}
}

func (j *apiCookieJar) set(u *url.URL, c http.Cookie) {
	host := strings.TrimPrefix(strings.ToLower(c.Domain), ".")
	if host == "" {
		host = strings.ToLower(u.Hostname())
	}
	path := c.Path
	if !strings.HasPrefix(path, "/") {
		path = "/"
		if i := strings.LastIndexByte(u.Path, '/'); i > 0 {
			path = u.Path[:i]
		}
	}
	key := [3]string{host, path, c.Name}
	if c.MaxAge > 0 {
		c.Expires = time.Now().Add(time.Duration(c.MaxAge) * time.Second)
		c.MaxAge = 0
	}
	j.local.SetCookies(u, []*http.Cookie{&c})
	if j.borrowed != nil {
		// A deletion in the view also hides the matching borrowed cookie. The
		// caller's own Jar continues to manage its original cookie and expiry.
		mask := c
		mask.Value = ""
		mask.Expires = time.Time{}
		mask.MaxAge = 0
		j.shadow.SetCookies(u, []*http.Cookie{&mask})
	}
	if j.borrowed == nil && (c.MaxAge < 0 || !c.Expires.IsZero() && !c.Expires.After(time.Now())) {
		delete(j.entries, key)
	} else {
		j.entries[key] = cookieEntry{url: *u, cookie: c}
	}
}

type apiRoundTripper struct {
	ownsTransport  bool
	base           http.RoundTripper
	origin         *url.URL
	headers        http.Header
	rawContentType string
	key            string
	timeout        *HTTPTimeout
	logger         *slog.Logger
}

// Only the SDK's private pools may be drained through a derived client.
func (t apiRoundTripper) CloseIdleConnections() {
	if t.ownsTransport {
		if pool, ok := t.base.(interface{ CloseIdleConnections() }); ok {
			pool.CloseIdleConnections()
		}
	}
}

func (t apiRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if !sameAPIOrigin(t.origin, req.URL) {
		return nil, errors.New("sandbox: request is outside this API client's configured origin")
	}
	req = req.Clone(req.Context())
	if _, signed := req.Context().Value(apiRequestKey{}).(*apiClientState); !signed {
		mergeMissingHeaders(req.Header, t.headers)
		if _, present := req.Header["Content-Type"]; t.rawContentType != "" && !present {
			req.Header.Set("Content-Type", t.rawContentType)
		}
		if t.key != "" && req.Header.Get("X-API-Key") == "" {
			req.Header.Set("X-API-Key", t.key)
		}
	}
	resp, err := t.timeout.roundTrip(t.base, req)
	if t.logger != nil && resp != nil {
		t.logger.Debug("sandbox HTTP response", "method", req.Method, "host", req.URL.Hostname(), "status", resp.StatusCode)
	}
	return resp, err
}

func sameAPIOrigin(a, b *url.URL) bool {
	canonicalPort := func(u *url.URL) string {
		if port := u.Port(); port != "" {
			return port
		}
		if u.Scheme == "https" {
			return "443"
		}
		return "80"
	}
	return a.Scheme == b.Scheme && strings.EqualFold(a.Hostname(), b.Hostname()) && canonicalPort(a) == canonicalPort(b)
}

func mergeMissingHeaders(to, from http.Header) {
	for k, vs := range from {
		if _, ok := to[k]; !ok {
			to[k] = slices.Clone(vs)
		}
	}
}

type apiRequestKey struct{}

// Capture one transport and cookie snapshot before signing. A concurrent setter
// cannot redirect a prepared request to a replacement client.
func (a *APIClient) prepare(req *http.Request, limit *time.Duration) *http.Request {
	if a == nil || !sameAPIOrigin(a.origin, req.URL) {
		return req
	}
	state := a.state.Load()
	mergeMissingHeaders(req.Header, state.headers)
	if jar := state.client.Jar; jar != nil {
		for _, cookie := range jar.Cookies(req.URL) {
			req.AddCookie(cookie)
		}
	}
	if limit != nil {
		override := *state
		scoped := *state.client
		transport := scoped.Transport
		if transport == nil {
			transport = http.DefaultTransport
		}
		if existing, ok := transport.(apiRoundTripper); ok {
			transport = existing.base
		}
		bounds := uniformHTTPTimeout(limit)
		if *limit == 0 {
			bounds = nil
		}
		scoped.Transport = apiRoundTripper{base: transport, origin: a.origin, timeout: bounds, logger: state.logger}
		scoped.Timeout = 0
		override.client = &scoped
		state = &override
	}
	return req.WithContext(context.WithValue(req.Context(), apiRequestKey{}, state))
}

func apiRequestClient(req *http.Request, fallback *http.Client) (*http.Client, *apiClientState) {
	state, _ := req.Context().Value(apiRequestKey{}).(*apiClientState)
	if state == nil {
		return fallback, nil
	}
	client := *state.client
	client.Jar = nil // The exact cookies have already been applied before signing.
	client.CheckRedirect = stopAPIRedirect
	return &client, state
}

// The E2B rate-limit retry budget uses the shortest configured HTTP phase.
// With no phase limit it bounds the retry window to one minute.
func (a *APIClient) retryWindow() time.Duration {
	state := a.state.Load()
	limit := state.client.Timeout
	if t := state.timeout; t != nil {
		for _, phase := range []*time.Duration{t.Connect, t.Read, t.Write, t.Pool} {
			if phase != nil && (limit == 0 || *phase < limit) {
				limit = *phase
				if limit == 0 {
					return 0
				}
			}
		}
	}
	if limit == 0 {
		return time.Minute
	}
	return limit
}

// An explicit per-call proxy replaces the connection pool for this call.
// The origin's cookies, request headers and timeout settings still apply.
func (a *APIClient) withProxyTransport(transport http.RoundTripper) (*APIClient, error) {
	state := *a.state.Load()
	raw := *state.source
	raw.Transport = transport
	state.ownsTransport = true
	state.source = &raw
	derived, err := a.view(state, nil, nil)
	if err != nil {
		return nil, err
	}
	derived.state.Load().client.Jar = state.client.Jar
	return derived, nil
}

func (a *APIClient) matchesEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && sameAPIOrigin(a.origin, u)
}
