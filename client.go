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
	"sync"
	"time"

	"github.com/aliyun/credentials-go/credentials"
)

// CredentialProvider is implemented by the Alibaba Cloud Go credentials SDK.
type CredentialProvider interface {
	GetCredential() (*credentials.CredentialModel, error)
}

// Client is safe for concurrent use. Resource methods take a context per call.
type Client struct {
	Resources
	endpoint, region, sandboxEndpoint string
	httpClient                        *http.Client
	controlHTTP                       *http.Client
	readTimeout                       time.Duration
	credential                        CredentialProvider
	apiKey, keyTeam                   string
	profileStore                      TemplateProfileStore
	createKey                         bool
	keyState                          *keyState
	target                            bool
	headers                           http.Header
}

type keyState struct {
	sync.Mutex
	attempted map[string]bool
	created   map[string]issuedKey
}
type issuedKey struct{ id, value string }

var regionalPOP = regexp.MustCompile(`^sandbox\.([a-z0-9-]+)\.aliyuncs\.com$`)
var regionalGateway = regexp.MustCompile(`^api\.([a-z0-9-]+)\.(?:e2b\.fc|sandbox)\.aliyuncs\.com$`)
var instanceDomain = regexp.MustCompile(`^([a-z0-9-]+)\.(?:e2b\.fc|sandbox)\.aliyuncs\.com$`)
var instanceID = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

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

func newClient(config Config, target bool) (*Client, error) {
	u, err := origin(config.Endpoint)
	if err != nil {
		return nil, err
	}
	var hc http.Client
	if config.HTTPClient != nil {
		hc = *config.HTTPClient
	}
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	hc.Jar = nil
	c := &Client{endpoint: u.String(), httpClient: &hc, credential: config.Credential, apiKey: config.APIKey, keyTeam: config.APIKeyTeamID, createKey: config.CreateAPIKeyIfMissing, target: target, profileStore: config.TemplateProfileStore, keyState: &keyState{attempted: map[string]bool{}, created: map[string]issuedKey{}}}
	c.controlHTTP, c.readTimeout, err = controlHTTPClient(&hc, config.RequestTimeout)
	if err != nil {
		return nil, err
	}
	if c.credential == nil {
		c.credential, err = credentials.NewCredential(nil)
		if err != nil {
			return nil, fmt.Errorf("sandbox: configure RAM credentials: %w", err)
		}
	}
	if m := regionalPOP.FindStringSubmatch(u.Host); u.Scheme == "https" && len(m) > 0 {
		c.region = m[1]
		c.sandboxEndpoint = "https://api." + m[1] + ".e2b.fc.aliyuncs.com"
	}
	if config.SandboxEndpoint != "" {
		gw, err := origin(config.SandboxEndpoint)
		if err != nil {
			return nil, err
		}
		c.sandboxEndpoint = gw.String()
		if m := regionalGateway.FindStringSubmatch(gw.Host); gw.Scheme == "https" && len(m) > 0 {
			if c.region != "" && c.region != m[1] {
				return nil, errors.New("sandbox: control endpoints are in different regions")
			}
			c.region = m[1]
		} else {
			c.region = ""
		}
	}
	if (c.apiKey == "") != (c.keyTeam == "") || c.apiKey != "" && (!printableToken(c.apiKey) || strings.TrimSpace(c.keyTeam) == "") {
		return nil, errors.New("sandbox: configure APIKey and APIKeyTeamID together")
	}
	if c.apiKey != "" && c.createKey {
		return nil, errors.New("sandbox: explicit key and automatic key creation are mutually exclusive")
	}
	if c.sandboxEndpoint == "" && (c.apiKey != "" || c.createKey) {
		return nil, errors.New("sandbox: set SandboxEndpoint for a custom control origin")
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
	h := c.headers.Clone()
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
			"transfer-encoding", "connection", "x-api-key", "x-access-token", "e2b-traffic-access-token",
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
	view := *c
	view.headers = h
	view.Resources = newResources(&view)
	return &view, nil
}

var headerName = regexp.MustCompile("^[!#$%&'*+.^_\x60|~A-Za-z0-9-]+$")

// ResponseMetadata preserves the observed HTTP status and request ID.
type ResponseMetadata struct {
	StatusCode     int
	RequestID      string
	Headers        http.Header
	EnvelopeFields map[string]any
}
type wireResponse struct {
	Body        map[string]any
	Metadata    ResponseMetadata
	EnvdVersion string
	profiles    map[string][]TemplateProfile
	management  map[string]*TemplateManagement
	errorFields map[string]string
	nextToken   string
}

// APIError identifies an error returned by a cloud service.
type APIError struct {
	StatusCode               int
	Code, Message, RequestID string
	Headers                  http.Header
	Details                  any
	AccessDeniedDetail       any
}

func (e *APIError) Error() string {
	return fmt.Sprintf("sandbox: cloud request failed (HTTP %d)", e.StatusCode)
}

// UnsupportedError identifies a requested option the selected service cannot honor.
type UnsupportedError struct{ Action, Reason string }

func (e *UnsupportedError) Error() string { return "sandbox: " + e.Action + ": " + e.Reason }

// ContractError reports an invalid service response. A confirmed SandboxID may
// be used to look up a creation whose response could not be fully decoded.
type ContractError struct{ Action, Field, SandboxID string }

func (e *ContractError) Error() string {
	return fmt.Sprintf("sandbox: invalid %s response at %s", e.Action, e.Field)
}

func (c *Client) call(ctx context.Context, action string, path map[string]string, query url.Values, body map[string]any, beforeSandboxSend func() error) (wireResponse, error) {
	if ctx == nil {
		return wireResponse{}, errors.New("sandbox: nil context")
	}
	if err := ctx.Err(); err != nil {
		return wireResponse{}, err
	}
	if c.target {
		method, pattern, ok := targetRoute(action)
		if !ok {
			return wireResponse{}, fmt.Errorf("sandbox: unknown control operation %s", action)
		}
		for name, id := range path {
			if id == "" {
				return wireResponse{}, fmt.Errorf("sandbox: empty path field %s", name)
			}
			pattern = strings.ReplaceAll(pattern, "{"+name+"}", escapeID(id))
		}
		return c.pop(ctx, action, "2026-12-15", method, pattern, query, body)
	}
	switch action {
	case "CreateSandbox", "ConnectSandbox", "ListSandboxes", "GetSandbox", "UpdateSandbox", "PauseSandbox", "DeleteSandbox", "AllocateSandboxL4Endpoint":
		return c.previewSandbox(ctx, action, path, query, body, beforeSandboxSend)
	}
	return c.previewPOP(ctx, action, path, query, body)
}

func escapeID(id string) string {
	if id == "." || id == ".." {
		return strings.Repeat("%2E", len(id))
	}
	return strings.ReplaceAll(url.QueryEscape(id), "+", "%20")
}
