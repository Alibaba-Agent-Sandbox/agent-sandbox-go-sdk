// Package sandbox provides Go clients for Alibaba Cloud Agent Sandbox.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/credentials-go/credentials"
)

// CredentialProvider is implemented by the Alibaba Cloud Go credentials SDK.
// When the same provider is passed to separate NewClient calls, the provider
// must support concurrent use across those clients and return stable results.
// With one client and its header views, a result may be reused on the next lookup.
type CredentialProvider interface {
	GetCredential() (*credentials.CredentialModel, error)
}

// Client is safe for concurrent use. Resource methods take a context per call.
type Client struct {
	apiClient           *APIClient
	baseHTTP            *http.Client
	connection          DataConnection
	retries             int
	retriesSet          bool
	debug               bool
	directProxy         bool
	inheritedDirect     bool
	useTeamKeyResources bool
	envdAuthDisabled    bool
	Resources
	endpoint, region, sandboxEndpoint string
	httpClient                        *http.Client
	controlHTTP                       *http.Client
	readTimeout                       time.Duration
	credential                        CredentialProvider
	credentialGate                    chan struct{} // shared with clients returned by WithAPIHeaders
	apiKey, keyTeam                   string
	headers                           http.Header
}

var regionalPOP = regexp.MustCompile(`^sandbox(-vpc)?\.([a-z0-9-]+)\.aliyuncs\.com$`)
var regionalGateway = regexp.MustCompile(`^api\.([a-z0-9-]+)\.(?:e2b\.fc|sandbox)\.aliyuncs\.com$`)
var instanceDomain = regexp.MustCompile(`^([a-z0-9-]+)\.(?:e2b\.fc|sandbox)\.aliyuncs\.com$`)
var instanceID = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_-]*$`)

func matchInstanceDomain(host string) []string {
	return instanceDomain.FindStringSubmatch(strings.ToLower(host))
}

func origin(raw string) (*url.URL, error) {
	if raw == "" || strings.ContainsAny(raw, "?#\\ \t\r\n") {
		return nil, errors.New("sandbox: invalid endpoint")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("sandbox: endpoint must be an origin")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback())) {
		return nil, errors.New("sandbox: endpoint requires HTTPS")
	}
	u.Path = ""
	return u, nil
}

// An envd connection uses an explicit absolute origin. Regional control
// endpoints also accept a bare hostname, but data URLs are used with instance tokens.
func dataOrigin(raw string) (*url.URL, error) {
	if !strings.Contains(raw, "://") {
		return nil, errors.New("sandbox: envd URL requires a scheme")
	}
	return origin(raw)
}

// NewClient creates a preview client without contacting the service.
func NewClient(config Config) (*Client, error) {
	endpoint, gateway, region, err := regionalOrigins(config.Endpoint, config.APIURL, config.SandboxEndpoint, config.Domain)
	if err != nil {
		return nil, err
	}
	var hc http.Client
	if config.HTTPClient != nil {
		hc = *config.HTTPClient
	}
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	hc.Jar = nil
	c := &Client{
		endpoint: endpoint, sandboxEndpoint: gateway, region: region,
		baseHTTP: &hc, credential: config.Credential, credentialGate: make(chan struct{}, 1),
		apiKey: config.APIKey, keyTeam: config.APIKeyTeamID,
		useTeamKeyResources: config.APIKey != "" && config.Credential == nil,
		debug:               config.Debug,
	}
	if c.credential == nil {
		c.credential, err = credentials.NewCredential(nil)
		if err != nil {
			return nil, fmt.Errorf("sandbox: configure RAM credentials: %w", err)
		}
	}
	if !validTeamBinding(c.apiKey, c.keyTeam) {
		return nil, errors.New("sandbox: configure APIKey and APIKeyTeamID together")
	}
	if c.sandboxEndpoint == "" && c.apiKey != "" {
		return nil, errors.New("sandbox: set SandboxEndpoint for a custom control origin")
	}
	if config.APIClient != nil && !config.APIClient.matchesEndpoint(c.endpoint) && !config.APIClient.matchesEndpoint(c.sandboxEndpoint) {
		return nil, errors.New("sandbox: APIClient must match a configured control origin")
	}
	c.apiClient = config.APIClient
	sandboxURL := config.SandboxURL
	if sandboxURL == "" && config.APIClient != nil {
		sandboxURL = config.APIClient.explicitSandboxURL
	}
	opts := CallOptions{SandboxURL: &sandboxURL, Retries: config.Retries, RequestTimeout: config.RequestTimeout, APIHeaders: config.APIHeaders, Logger: config.Logger}
	if config.Proxy != "" {
		opts.Proxy = &config.Proxy
	}
	if err := c.applyTransportOptions(opts, true); err != nil {
		return nil, err
	}
	c.Resources = newResources(c)
	return c, nil
}

func printableToken(s string) bool {
	if s == "" {
		return false
	}
	for _, b := range []byte(s) {
		if b < '!' || b > '~' {
			return false
		}
	}
	return true
}

// WithAPIHeaders returns a client view that adds application headers to control calls.
// Credential and transport headers are owned by the SDK. Instance traffic is unaffected.
func (c *Client) WithAPIHeaders(headers http.Header) (*Client, error) {
	h, err := validatedAPIHeaders(c.headers, headers)
	if err != nil {
		return nil, err
	}
	view := *c
	view.headers = h
	view.Resources = newResources(&view)
	return &view, nil
}

func validatedAPIHeaders(current, headers http.Header) (http.Header, error) {
	h := current.Clone()
	if h == nil {
		h = make(http.Header)
	}
	seen := make(map[string]bool, len(headers))
	for k, values := range headers {
		lower := strings.ToLower(k)
		if !headerName.MatchString(k) || len(values) != 1 || seen[lower] {
			return nil, errors.New("sandbox: invalid or duplicate control header")
		}
		seen[lower] = true
		if strings.HasPrefix(lower, "x-acs-signature-") || strings.HasPrefix(lower, "x-acs-content-") {
			return nil, errors.New("sandbox: reserved control header")
		}
		switch lower {
		case "authorization", "proxy-authorization", "host", "cookie", "content-type", "content-length",
			"transfer-encoding", "connection", "idempotency-key", "x-api-key", "x-access-token", "e2b-traffic-access-token",
			"e2b-sandbox-id", "e2b-sandbox-port",
			"x-acs-action", "x-acs-version", "x-acs-date", "x-acs-security-token", "x-acs-accesskey-id",
			"x-acs-bearer-token", "x-acs-credentials-provider", "x-acs-zero-trust-idtoken", "x-acs-ram-auth-context":
			return nil, errors.New("sandbox: reserved control header")
		}
		value := values[0]
		if value != strings.Trim(value, " \t") {
			return nil, errors.New("sandbox: control header has leading or trailing whitespace")
		}
		for _, b := range []byte(value) {
			if b != '\t' && b < 32 || b > 126 {
				return nil, errors.New("sandbox: invalid control header value")
			}
		}
		h.Set(k, value)
	}
	return h, nil
}

var headerName = regexp.MustCompile("^[!#$%&'*+.^_\x60|~A-Za-z0-9-]+$")

// TemplateWriteReceipt identifies one HTTP response during a multi-size template write.
type TemplateWriteReceipt struct {
	Action, TemplateID, RequestID string
	StatusCode                    int
}

// ResponseMetadata preserves the observed HTTP status and request ID.
type ResponseMetadata struct {
	TemplateWrites []TemplateWriteReceipt
	StatusCode     int
	RequestID      string
	Headers        http.Header
	EnvelopeFields map[string]any
}
type wireResponse struct {
	regionalSandboxItems bool
	sandboxExtensions    []map[string]any
	sourceTemplateID     string
	teamKey              string
	Body                 map[string]any
	Metadata             ResponseMetadata
	envdAuthDisabled     bool
	EnvdVersion          string
	profiles             []TemplateProfile
	nextTokenPresent     bool
	nextToken            string
}

// APIError identifies an error returned by a cloud service.
type APIError struct {
	// RawCode preserves the JSON business code (string or json.Number) independently of the HTTP status.
	RawCode                  any
	StatusCode               int
	Code, Message, RequestID string
	// ErrorCode is the gateway's independent error_code, if supplied.
	ErrorCode string
	// SandboxID is the creation receipt's instance ID when consistent with the request.
	SandboxID          string
	Headers            http.Header
	Details            any
	AccessDeniedDetail any
}

func (e *APIError) Error() string {
	return fmt.Sprintf("sandbox: cloud request failed (HTTP %d)", e.StatusCode)
}

// ShouldRetry returns the service's retry hint and whether it was explicit.
func (e *APIError) ShouldRetry() (retry bool, known bool) {
	allTrue := true
	for _, header := range e.Headers.Values("Should-Retry") {
		for _, value := range strings.Split(header, ",") {
			switch strings.ToLower(strings.TrimSpace(value)) {
			case "false":
				return false, true
			case "true":
				known = true
			default:
				allTrue = false
			}
		}
	}
	return known && allTrue, known && allTrue
}

// UnsupportedError identifies a requested option the selected service cannot honor.
type UnsupportedError struct{ Action, Reason string }

func (e *UnsupportedError) Error() string { return "sandbox: " + e.Action + ": " + e.Reason }

// ContractError reports an invalid service response or a receipt that cannot be
// bound to the supplied data connection. A confirmed SandboxID allows cleanup.
type ContractError struct {
	Action, Field, SandboxID, TemplateID string
	RequestID                            string
	StatusCode                           int
}

func (e *ContractError) Error() string {
	if e.Field == "data connection" {
		return fmt.Sprintf("sandbox: cannot bind %s receipt to the configured data connection", e.Action)
	}
	return fmt.Sprintf("sandbox: invalid %s response at %s", e.Action, e.Field)
}

func (c *Client) call(ctx context.Context, req controlRequest) (wireResponse, error) {
	action, path, query, body := req.action, req.path, req.query, req.body
	if ctx == nil {
		return wireResponse{}, errors.New("sandbox: nil context")
	}
	if err := ctx.Err(); err != nil {
		return wireResponse{}, err
	}
	if c.useTeamKeyResources && (action == "CreateSnapshot" || action == "ListSnapshots" || action == "DeleteSnapshot") {
		return c.teamSnapshot(ctx, action, path, query, body)
	}
	if route := controlRoutes[action]; route.regionalMethod != "" {
		pattern := route.regionalPath
		for name, id := range path {
			if id == "" {
				return wireResponse{}, fmt.Errorf("sandbox: empty path field %s", name)
			}
			pattern = strings.ReplaceAll(pattern, "{"+name+"}", escapeID(id))
		}
		return c.regionalPOP(ctx, action, route.regionalMethod, pattern, query, body)
	}
	switch action {
	case "CreateSandbox", "ConnectSandbox", "ListSandboxes", "GetSandbox", "UpdateSandbox", "PauseSandbox", "DeleteSandbox", "AllocateSandboxL4Endpoint", "AppendSandboxMounts":
		return c.previewSandbox(ctx, action, path, query, body, req.idempotencyKey, req.teamKey)
	}
	return invokePreviewPOP(ctx, c.pop, action, path, query, body)
}

func escapeID(id string) string {
	if id == "." || id == ".." {
		return strings.Repeat("%2E", len(id))
	}
	return strings.ReplaceAll(url.QueryEscape(id), "+", "%20")
}
