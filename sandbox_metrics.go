package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd"
)

// SandboxMetrics contains one sample from the Team-key instance monitoring endpoint.
type SandboxMetrics struct {
	CPUCount   int64     `json:"cpuCount"`
	CPUUsedPct float64   `json:"cpuUsedPct"`
	DiskTotal  int64     `json:"diskTotal"`
	DiskUsed   int64     `json:"diskUsed"`
	MemTotal   int64     `json:"memTotal"`
	MemUsed    int64     `json:"memUsed"`
	MemCache   int64     `json:"memCache"`
	Timestamp  time.Time `json:"timestamp"`
}

// GetMetricsOptions sets the sample window and E2B request options.
type GetMetricsOptions struct {
	APIParams
	Start, End *time.Time
}

func (c *Client) metricBinding() (endpoint, key, team string) {
	return c.sandboxEndpoint, c.apiKey, c.keyTeam
}

func metricEnvironmentURL() string {
	if u := os.Getenv("E2B_API_URL"); u != "" {
		return u
	}
	if domain := os.Getenv("E2B_DOMAIN"); domain != "" {
		return "https://api." + domain
	}
	return ""
}

func sameMetricOrigin(a, b string) bool {
	left, err := origin(a)
	if err != nil {
		return false
	}
	right, err := origin(b)
	return err == nil && sameAPIOrigin(left, right)
}

// GetMetrics reads samples for the given ID, including a terminated instance's retained history.
func (s SandboxService) GetMetrics(ctx context.Context, sandboxID string, options *GetMetricsOptions) ([]SandboxMetrics, error) {
	return s.c.getMetrics(ctx, sandboxID, "", options)
}

// GetMetrics reads samples for this instance and checks the bound runtime's version.
func (s *Sandbox) GetMetrics(ctx context.Context, options *GetMetricsOptions) ([]SandboxMetrics, error) {
	if s.Runtime == nil {
		return nil, ErrDataUnavailable
	}
	if !s.Runtime.supports("0.1.5") {
		return nil, &EnvdVersionError{"instance metrics", "0.1.5", s.Runtime.version}
	}
	if !s.Runtime.supports("0.2.4") && s.client.connection.Logger != nil {
		s.client.connection.Logger.Warn("This envd version does not provide disk metrics")
	}
	return s.client.getMetrics(ctx, s.SandboxID, s.TeamID, options)
}

func (c *Client) getMetrics(ctx context.Context, id, team string, options *GetMetricsOptions) ([]SandboxMetrics, error) {
	if ctx == nil {
		return nil, errors.New("sandbox: nil context")
	}
	var opts GetMetricsOptions
	if options != nil {
		opts = *options
	}
	if opts.Debug != nil && *opts.Debug || opts.Debug == nil && strings.EqualFold(os.Getenv("E2B_DEBUG"), "true") {
		return []SandboxMetrics{}, nil
	}
	base, boundKey, boundTeam := c.metricBinding()
	envURL := metricEnvironmentURL()
	address := base
	if address == "" {
		address = envURL
	}
	if opts.Domain != nil && *opts.Domain != "" {
		address = "https://api." + *opts.Domain
	}
	if opts.APIURL != nil && *opts.APIURL != "" {
		address = *opts.APIURL
	}
	u, err := origin(address)
	if err != nil {
		return nil, errors.New("sandbox: get metrics requires a regional Team-key API origin")
	}
	same := sameMetricOrigin(address, base)
	key := overrideValue(opts.APIKey, "")
	if key == "" && same && (team == "" || team == boundTeam) {
		key = boundKey
	}
	if key == "" && (sameMetricOrigin(envURL, address) || (envURL == "" && same)) {
		candidate := os.Getenv("E2B_API_KEY")
		if !same || team == "" || team == boundTeam || candidate != boundKey {
			key = candidate
		}
	}
	if key == "" && same && team != "" && boundKey == "" && c.credential != nil {
		lookup := *c
		lookup.createKey = false
		lookup.Resources = newResources(&lookup)
		lookupCtx := ctx
		if opts.RequestTimeout != nil {
			lookupCtx, err = WithRequestTimeout(ctx, *opts.RequestTimeout)
			if err != nil {
				return nil, err
			}
		}
		key, err = lookup.teamKey(lookupCtx, team)
		if err != nil {
			return nil, err
		}
	}
	if !printableToken(key) {
		return nil, errors.New("sandbox: get metrics requires a Team API key for the selected endpoint")
	}
	params := opts.APIParams
	params.APIURL, params.APIKey = &address, &key
	baseParams := APIParams{}
	view := *c
	if same {
		if c.retriesSet {
			baseParams.Retries = &c.retries
		}
		baseParams.RequestTimeout, baseParams.APIHeaders = c.connection.RequestTimeout, c.headers
		if c.connection.Proxy != "" {
			baseParams.Proxy = ProxyURL(c.connection.Proxy)
		}
	} else {
		view.baseHTTP = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		view.connection = DataConnection{}
		view.directProxy = false
	}
	baseConfig, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: baseParams, Logger: view.connection.Logger})
	if err != nil {
		return nil, err
	}
	settings := baseConfig.GetAPIParams(params)
	if settings.Retries < 0 {
		return nil, errors.New("sandbox: retries must be nonnegative")
	}
	timeout := time.Duration(0)
	if settings.RequestTimeout != nil {
		timeout = *settings.RequestTimeout
	}
	view.retries, view.connection.RequestTimeout = settings.Retries, &timeout
	scoped := view.apiClient != nil && view.apiClient.matchesEndpoint(u.String())
	useViewTimeout := scoped && opts.RequestTimeout == nil && baseParams.RequestTimeout == nil
	if useViewTimeout {
		view.connection.RequestTimeout = nil
	}
	if opts.Proxy != nil && opts.Proxy.URL == "" {
		view.directProxy = true
	}
	view.connection.Proxy = "" // The resolved proxy (including auth and headers) is applied once below.
	if settings.Proxy != nil && settings.Proxy.URL != "" {
		view.directProxy = false
		source := *view.baseHTTP
		if scoped {
			// Preserve the injected pool's origin TLS and dial settings where possible.
			if injected, ok := view.apiClient.state.Load().source.Transport.(*http.Transport); ok {
				source.Transport = injected
			}
		}
		if _, ok := source.Transport.(*http.Transport); !ok {
			// Opaque caller transports cannot switch proxies for an individual call.
			source.Transport = nil
		}
		source.Transport, err = settings.Proxy.transport(source.Transport)
		if err != nil {
			return nil, err
		}
		defer source.CloseIdleConnections()
		view.baseHTTP = &source
	}
	view.headers = nil
	// Validate the caller's additional headers independently of library-owned User-Agent fields.
	headers, err := view.WithAPIHeaders(settings.Headers)
	if err != nil {
		return nil, err
	}
	view.headers = headers.headers
	if err := view.configureHTTP(); err != nil {
		return nil, err
	}
	if scoped && opts.Proxy != nil && opts.Proxy.URL == "" {
		if err := view.configureAPIProxy(""); err != nil {
			return nil, err
		}
	}
	if scoped && settings.Proxy != nil && settings.Proxy.URL != "" {
		view.apiClient, err = view.apiClient.withProxyTransport(view.httpClient.Transport)
		if err != nil {
			return nil, err
		}
	}
	query := url.Values{}
	for field, t := range map[string]*time.Time{"start": opts.Start, "end": opts.End} {
		if t != nil {
			seconds := t.Unix()
			if seconds < 0 && t.Nanosecond() != 0 {
				seconds++ // E2B truncates seconds toward zero, also for pre-epoch times.
			}
			query.Set(field, strconv.FormatInt(seconds, 10))
		}
	}
	retryView := view
	if useViewTimeout {
		budget := view.apiClient.retryWindow()
		retryView.connection.RequestTimeout = &budget
		timeout = 0 // HTTP phases and the caller's context govern the first attempt.
	}
	ctx, cancel := envd.RequestContext(ctx, &timeout)
	defer cancel()
	var payload any
	_, err = retryView.readAttempts(ctx, func(ctx context.Context) (wireResponse, error) {
		req, _, err := view.request(ctx, http.MethodGet, u.String()+"/sandboxes/"+escapeID(id)+"/metrics", query, nil)
		if err != nil {
			return wireResponse{}, err
		}
		req.Header.Set("X-API-Key", key)
		response, result, err := view.do(req)
		payload = result
		return response, err
	})
	if err != nil {
		return nil, err
	}
	if payload == nil {
		return []SandboxMetrics{}, nil
	}
	rows, ok := payload.([]any)
	if !ok {
		return nil, &ContractError{Action: "GetMetrics", Field: "sample array"}
	}
	for _, row := range rows {
		for _, field := range []string{"timestamp", "timestampUnix", "cpuCount", "cpuUsedPct", "memCache", "memUsed", "memTotal", "diskUsed", "diskTotal"} {
			if obj(row)[field] == nil {
				return nil, &ContractError{Action: "GetMetrics", Field: field}
			}
		}
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	var result []SandboxMetrics
	if err := json.Unmarshal(encoded, &result); err != nil {
		return nil, err
	}
	return result, nil
}
