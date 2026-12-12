package sandbox

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

// APIParams contains the E2B connection overrides. A nil pointer keeps the
// configured value. Headers is the legacy spelling and APIHeaders takes precedence.
type APIParams struct {
	RequestTimeout *time.Duration
	Retries        *int
	Headers        http.Header
	APIHeaders     http.Header
	APIKey         *string
	ValidateAPIKey *bool
	Domain         *string
	APIURL         *string
	Debug          *bool
	Proxy          *ProxyConfig
	SandboxURL     *string
}

type ConnectionConfigOptions struct {
	APIParams
	Logger              *slog.Logger
	ExtraSandboxHeaders http.Header
	// EnvdPort selects the port in generated direct URLs. Zero uses 49983.
	EnvdPort int
}

// ResolvedAPIParams is a copy of the options for one call. It can contain
// sensitive values such as an API key or proxy credentials.
type ResolvedAPIParams struct {
	APIKey         *string
	ValidateAPIKey *bool
	APIURL, Domain string
	Debug          bool
	RequestTimeout *time.Duration
	Headers        http.Header
	Proxy          *ProxyConfig
	SandboxURL     *string
	Logger         *slog.Logger
	Retries        int
}

type ConnectionConfig struct {
	explicitSandboxURL string
	params             ResolvedAPIParams
	builtUserAgent     bool
	source             string
	sandboxHeaders     http.Header
	boundDirectURL     *string
	envdPort           int
}

var integrationName atomic.Pointer[string]
var userAgentSource = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,31}$")

// SetIntegration sets the integration name in SDK-built User-Agent headers.
func SetIntegration(integration *string) { integrationName.Store(cloneValue(integration)) }

func configUserAgent(source string) string {
	value := "agent-sandbox-go-sdk"
	if name := integrationName.Load(); name != nil && *name != "" {
		value += " " + *name
	}
	if source != "" {
		value += " source/" + source
	}
	return value
}

func cloneValue[T any](v *T) *T {
	if v == nil {
		return nil
	}
	value := *v
	return &value
}

func overrideValue[T any](v *T, fallback T) T {
	if v != nil {
		return *v
	}
	return fallback
}

func fallbackEnv(v *string, variable, fallback string) string {
	if v != nil && *v != "" {
		return *v
	}
	if value := os.Getenv(variable); value != "" {
		return value
	}
	return fallback
}

func mergeConfigHeaders(parts ...http.Header) http.Header {
	h := make(http.Header)
	for _, part := range parts {
		for key, values := range part {
			h[key] = append([]string(nil), values...)
		}
	}
	return h
}

func resolveConfigTimeout(current, override *time.Duration) *time.Duration {
	if override == nil {
		return cloneValue(current)
	}
	if *override == 0 {
		return nil
	}
	return cloneValue(override)
}

func configDomain(v *string) string { return fallbackEnv(v, "E2B_DOMAIN", "e2b.app") }
func configDebug(v *bool) bool {
	return overrideValue(v, strings.EqualFold(os.Getenv("E2B_DEBUG"), "true"))
}

func NewConnectionConfig(options ConnectionConfigOptions) (*ConnectionConfig, error) {
	o := options.APIParams
	if options.EnvdPort < 0 || options.EnvdPort > 65535 {
		return nil, errors.New("sandbox: envd port must be between 1 and 65535")
	}
	retries := overrideValue(o.Retries, 3)
	if retries < 0 {
		return nil, errors.New("sandbox: retries cannot be negative")
	}
	domain, debug := configDomain(o.Domain), configDebug(o.Debug)
	apiURL := "https://api." + domain
	if debug {
		apiURL = "http://localhost:3000"
	}
	key := cloneValue(o.APIKey)
	if key == nil || *key == "" {
		key = nil
		if value, ok := os.LookupEnv("E2B_API_KEY"); ok {
			key = &value
		}
	}
	explicitURL := cloneValue(o.SandboxURL)
	if explicitURL == nil || *explicitURL == "" {
		explicitURL = nil
		if value, ok := os.LookupEnv("E2B_SANDBOX_URL"); ok {
			explicitURL = &value
		}
	}
	source := os.Getenv("E2B_USER_AGENT_SOURCE")
	if !userAgentSource.MatchString(source) {
		source = ""
	}
	headers := mergeConfigHeaders(o.Headers, o.APIHeaders)
	built := headers.Values("User-Agent") == nil
	if built {
		headers.Set("User-Agent", configUserAgent(source))
	}
	timeout := 60 * time.Second
	return &ConnectionConfig{
		explicitSandboxURL: overrideValue(o.SandboxURL, ""),
		params: ResolvedAPIParams{
			Domain: domain, Debug: debug, APIKey: key, ValidateAPIKey: cloneValue(o.ValidateAPIKey),
			APIURL: fallbackEnv(o.APIURL, "E2B_API_URL", apiURL), SandboxURL: explicitURL, Proxy: o.Proxy.clone(),
			RequestTimeout: resolveConfigTimeout(&timeout, o.RequestTimeout), Headers: headers, Retries: retries, Logger: options.Logger,
		}, envdPort: options.EnvdPort, source: source, builtUserAgent: built, sandboxHeaders: mergeConfigHeaders(http.Header{"User-Agent": headers.Values("User-Agent")}, options.ExtraSandboxHeaders),
	}, nil
}

// ConnectionConfig returns a local snapshot of this instance's active envd binding.
func (s *Sandbox) ConnectionConfig() (*ConnectionConfig, error) {
	if s == nil || s.reconnectMu == nil {
		return nil, ErrDataUnavailable
	}
	s.reconnectMu.Lock()
	defer s.reconnectMu.Unlock()
	r := s.Runtime
	if err := r.available(); err != nil {
		return nil, err
	}
	domain := r.configDomain
	if domain == "" {
		addr, err := origin(r.origin)
		if err != nil {
			return nil, err
		}
		domain = addr.Hostname()
	}
	var proxy *ProxyConfig
	if s.client.connection.Proxy != "" {
		proxy = ProxyURL(s.client.connection.Proxy)
	}
	headers := make(http.Header)
	r.headers(headers)
	publicHeaders := make(http.Header)
	if r.userAgent != "" {
		publicHeaders.Set("User-Agent", r.userAgent)
	}
	timeout := time.Minute
	return &ConnectionConfig{
		params: ResolvedAPIParams{
			APIURL: r.origin, Domain: domain, SandboxURL: Ptr(r.origin), Headers: publicHeaders,
			RequestTimeout: resolveConfigTimeout(&timeout, r.requestTimeout), Proxy: proxy,
			Logger: s.client.connection.Logger, Retries: s.client.retries,
		},
		sandboxHeaders: headers, boundDirectURL: Ptr(r.directOrigin),
	}, nil
}

// Configuration headers and proxy URLs can contain credentials.
func (ConnectionConfig) String() string     { return "ConnectionConfig" }
func (c ConnectionConfig) GoString() string { return c.String() }

// SandboxHeaders returns the instance headers independently of control headers.
func (c *ConnectionConfig) SandboxHeaders() http.Header { return c.sandboxHeaders.Clone() }

func (c *ConnectionConfig) GetRequestTimeout(override *time.Duration) *time.Duration {
	return resolveConfigTimeout(c.params.RequestTimeout, override)
}

func (c *ConnectionConfig) GetAPIParams(o APIParams) ResolvedAPIParams {
	p := c.params
	p.Domain, p.Debug, p.APIURL = overrideValue(o.Domain, p.Domain), overrideValue(o.Debug, p.Debug), overrideValue(o.APIURL, p.APIURL)
	p.APIKey, p.Proxy, p.SandboxURL = optionPointer(o.APIKey, p.APIKey), selectProxy(o.Proxy, p.Proxy), optionPointer(o.SandboxURL, p.SandboxURL)
	p.ValidateAPIKey = optionPointer(o.ValidateAPIKey, p.ValidateAPIKey)
	p.Retries = overrideValue(o.Retries, p.Retries)
	overrides := mergeConfigHeaders(o.Headers, o.APIHeaders)
	p.Headers = mergeConfigHeaders(p.Headers, overrides)
	if c.builtUserAgent && overrides.Values("User-Agent") == nil {
		p.Headers.Set("User-Agent", configUserAgent(c.source))
	}
	p.RequestTimeout = c.GetRequestTimeout(o.RequestTimeout)
	return p
}

func optionPointer[T any](v, defaultValue *T) *T {
	if v != nil {
		return cloneValue(v)
	}
	return cloneValue(defaultValue)
}

func (c *ConnectionConfig) GetHost(sandboxID, sandboxDomain string, port int) string {
	if c.params.Debug {
		return fmt.Sprintf("localhost:%d", port)
	}
	return fmt.Sprintf("%d-%s.%s", port, sandboxID, sandboxDomain)
}

func (c *ConnectionConfig) GetSandboxDirectURL(sandboxID, sandboxDomain string) string {
	if c.boundDirectURL != nil {
		return *c.boundDirectURL
	}
	if c.params.SandboxURL != nil && *c.params.SandboxURL != "" {
		return *c.params.SandboxURL
	}
	scheme := "https://"
	if c.params.Debug {
		scheme = "http://"
	}
	port := c.envdPort
	if port == 0 {
		port = 49983
	}
	return scheme + c.GetHost(sandboxID, sandboxDomain, port)
}

func (c *ConnectionConfig) GetSandboxURL(sandboxID, sandboxDomain string) string {
	if c.params.SandboxURL != nil && *c.params.SandboxURL != "" {
		return *c.params.SandboxURL
	}
	if c.params.Debug {
		return c.GetSandboxDirectURL(sandboxID, sandboxDomain)
	}
	if sandboxDomain == "" {
		sandboxDomain = c.params.Domain
	}
	switch sandboxDomain {
	case "e2b.app", "e2b.dev", "e2b.pro", "e2b-staging.dev":
		return "https://sandbox." + sandboxDomain
	}
	return c.GetSandboxDirectURL(sandboxID, sandboxDomain)
}

// VolumeAPIParams configures a volume content connection independently of the
// regional POP Volume resource.
type VolumeAPIParams struct {
	Domain, APIURL, Token *string
	Proxy                 *ProxyConfig
	Debug                 *bool
	RequestTimeout        *time.Duration
	Headers               http.Header
	Logger                *slog.Logger
}

type ResolvedVolumeAPIParams struct {
	Domain, APIURL string
	Token          *string
	Proxy          *ProxyConfig
	Debug          bool
	RequestTimeout *time.Duration
	Headers        http.Header
	Logger         *slog.Logger
}

type VolumeConnectionConfig struct{ params ResolvedVolumeAPIParams }

func NewVolumeConnectionConfig(o VolumeAPIParams) *VolumeConnectionConfig {
	domain, debug := configDomain(o.Domain), configDebug(o.Debug)
	apiURL := "https://api." + domain
	if debug {
		apiURL = "http://localhost:8080"
	}
	timeout := time.Minute
	headers := mergeConfigHeaders(o.Headers)
	headers.Set("User-Agent", "agent-sandbox-go-sdk")
	return &VolumeConnectionConfig{ResolvedVolumeAPIParams{
		Domain: domain, APIURL: fallbackEnv(o.APIURL, "E2B_VOLUME_API_URL", apiURL), Token: cloneValue(o.Token), Proxy: o.Proxy.clone(), Debug: debug,
		Headers: headers, Logger: o.Logger, RequestTimeout: resolveConfigTimeout(&timeout, o.RequestTimeout),
	}}
}

func (c *VolumeConnectionConfig) GetRequestTimeout(override *time.Duration) *time.Duration {
	return resolveConfigTimeout(c.params.RequestTimeout, override)
}

func (c *VolumeConnectionConfig) GetAPIParams(o VolumeAPIParams) ResolvedVolumeAPIParams {
	p := c.params
	p.Domain, p.Debug, p.APIURL = overrideValue(o.Domain, p.Domain), overrideValue(o.Debug, p.Debug), overrideValue(o.APIURL, p.APIURL)
	p.Token, p.Proxy = optionPointer(o.Token, p.Token), selectProxy(o.Proxy, p.Proxy)
	p.Headers = mergeConfigHeaders(p.Headers, o.Headers)
	if o.Logger != nil {
		p.Logger = o.Logger
	}
	p.RequestTimeout = c.GetRequestTimeout(o.RequestTimeout)
	return p
}
