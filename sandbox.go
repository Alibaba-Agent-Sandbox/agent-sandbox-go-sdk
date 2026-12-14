package sandbox

import (
	"cmp"
	"context"
	"errors"
	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Sandbox is one existing instance and its data connection. SandboxID identifies the
// instance even when a data service is temporarily unavailable.
type Sandbox struct {
	*Runtime
	SandboxID   string
	TeamID      string
	Result      *SandboxConnectionResult
	client      *Client
	reconnectMu *sync.Mutex
}

func (s *Sandbox) String() string   { return "Sandbox(" + s.SandboxID + ")" }
func (s *Sandbox) GoString() string { return s.String() }

func (c *Client) bindSandbox(ctx context.Context, r wireResponse, action, team string, expected *string) (*Sandbox, error) {
	failure := func(field, id string) *ContractError {
		return &ContractError{Action: action, Field: field, SandboxID: id, RequestID: r.Metadata.RequestID, StatusCode: r.Metadata.StatusCode}
	}
	raw := obj(r.Body["sandbox"])
	id := stringField(raw, "sandboxId")
	actualTeam := stringField(raw, "teamId")
	if !printableToken(id) || expected != nil && *expected != id || actualTeam != team {
		return nil, failure("sandbox identity", "")
	}
	result, err := c.decodeConnection(r)
	if err != nil {
		return nil, errors.Join(failure("sandbox", id), err)
	}
	domain := stringField(raw, "domain")
	token := stringField(raw, "accessToken")
	traffic := stringField(raw, "trafficAccessToken")
	verifiedDomain, envdURL := c.automaticRoute(id, domain)
	version := stringField(raw, "envdVersion")
	data := c.connection
	if data.URL == "" {
		data.URL = envdURL
	}
	if data.DirectURL == "" {
		data.DirectURL = envdURL
	}
	if _, _, valid := envdVersionParts(version); valid {
		data.Version = version
	}
	runtime := newRuntime(c.httpClient, id, verifiedDomain, data.Version, "", token, traffic)
	runtime.configDomain = domain
	handle := &Sandbox{Runtime: runtime, SandboxID: id, TeamID: team, Result: result, client: c, reconnectMu: new(sync.Mutex)}
	if data.URL == "" && data.DirectURL == "" {
		return handle, nil
	}
	handle, err = handle.bindData(data, true)
	if err != nil {
		return nil, errors.Join(failure("data connection", id), err)
	}
	if data.URL != "" && data.Version == "" && printableToken(token) {
		if discovered := c.healthVersion(ctx, handle.Runtime); discovered != "" {
			data.Version = discovered
			return handle.bindData(data, true)
		}
	}
	return handle, nil
}

func (c *Client) healthVersion(ctx context.Context, runtime *Runtime) string {
	limit := 5 * time.Second
	if c.readTimeout > 0 && c.readTimeout < limit {
		limit = c.readTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", runtime.origin+"/health", nil)
	if err != nil {
		return ""
	}
	req.Header.Set("X-Access-Token", runtime.token)
	if c.connection.URL != "" {
		req.Header.Set("E2b-Sandbox-Id", runtime.instanceID)
		req.Header.Set("E2b-Sandbox-Port", "49983")
	}
	if runtime.userAgent != "" {
		req.Header.Set("User-Agent", runtime.userAgent)
	}
	resp, err := runtime.http.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	values := resp.Header.Values("X-Envd-Version")
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || len(values) != 1 {
		return ""
	}
	v := values[0]
	if v == "0.6.1-microsandbox-20260602" {
		return "0.6.1"
	}
	// Recognize stable versions and only the vendor build attested above.
	if _, pre, ok := envdVersionParts(v); len(v) > 128 || !ok || pre || strings.Contains(v, "+") {
		return ""
	}
	return v
}

// Only the original control origin or its region can authenticate an automatic route.
func (c *Client) automaticRoute(id, domain string) (string, string) {
	if !instanceID.MatchString(id) || !instanceID.MatchString("49983-"+id) {
		return "", ""
	}
	m := instanceDomain.FindStringSubmatch(strings.ToLower(domain))
	// A private gateway must never select a public data route automatically.
	regional := len(m) > 0 && c.region != "" && (m[1] == c.region || strings.TrimSuffix(m[1], "-vpc") == c.region)
	if regional || (strings.Contains(domain, ".") && !strings.Contains(domain, ":") && strings.EqualFold(strings.TrimSuffix(c.endpoint, ":443"), "https://api."+domain)) {
		return domain, "https://49983-" + id + "." + domain
	}
	return "", ""
}

// FromConnection builds a handle from an existing service receipt and explicit
// envd connection information without making a network request. TeamID for
// bound control calls is taken only from the receipt.
func (service SandboxService) FromConnection(connection *SandboxConnectionResult, data DataConnection) (*Sandbox, error) {
	if connection == nil || !printableToken(connection.Sandbox.SandboxID) {
		return nil, errors.New("sandbox: an existing connection with a valid SandboxID is required")
	}
	info := connection.Sandbox
	handle := &Sandbox{
		SandboxID: info.SandboxID, TeamID: pointerValue(info.TeamID), Result: connection, client: service.c, reconnectMu: new(sync.Mutex),
		Runtime: &Runtime{instanceID: info.SandboxID},
	}
	view, err := service.c.connectionView(&data, nil)
	if err != nil {
		return nil, err
	}
	handle.client = view
	return handle.bindData(view.connection, false)
}

func (s *Sandbox) bindData(connection DataConnection, bound bool) (*Sandbox, error) {
	if _, _, ok := envdVersionParts(connection.Version); !ok && !(bound && connection.Version == "") {
		return nil, errors.New("sandbox: invalid envd version")
	}
	if s.Result == nil || s.Result.Sandbox.SandboxID != s.Runtime.instanceID || s.SandboxID != s.Runtime.instanceID {
		return nil, errors.New("sandbox: connection receipt and instance handle identify different instances")
	}
	info := s.Result.Sandbox
	if info.TeamID != nil && *info.TeamID != s.TeamID {
		return nil, errors.New("sandbox: connection receipt and instance handle identify different Teams")
	}
	domain := strings.TrimSuffix(strings.ToLower(pointerValue(info.Domain)), ".")
	hostDomain, receiptPort, _ := strings.Cut(domain, ":")
	hostDomain = strings.TrimSuffix(hostDomain, ".")
	region := ""
	if issued := instanceDomain.FindStringSubmatch(hostDomain); issued != nil {
		region = strings.TrimSuffix(issued[1], "-vpc")
	}

	matched := false
	checked := func(raw string, direct bool) (string, error) {
		if raw == "" {
			return "", nil
		}
		u, err := dataOrigin(raw)
		if err != nil {
			return "", err
		}
		host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
		label, suffix, hasSuffix := strings.Cut(host, ".")
		regional := instanceDomain.FindStringSubmatch(suffix)
		if regional != nil {
			location := strings.TrimSuffix(regional[1], "-vpc")
			if region != "" && region != location {
				return "", errors.New("sandbox: data origin identifies a different region")
			}
			region = location
		}
		if hasSuffix && (suffix == hostDomain || regional != nil) {
			switch {
			case label == "49983-"+strings.ToLower(s.SandboxID):
				matched = matched || (u.Scheme == "https" && suffix == hostDomain &&
					cmp.Or(u.Port(), "443") == cmp.Or(receiptPort, "443"))
			case routedPort.MatchString(label):
				return "", errors.New("sandbox: data origin identifies a different instance or port")
			case direct && label == "sandbox":
				// A shared request gateway needs instance headers that a file link cannot carry.
				if s.client.inheritedDirect {
					return "", nil
				}
				return "", errors.New("sandbox: DirectURL requires an instance-specific file origin")
			}
		}
		return u.String(), nil
	}
	addr, err := checked(connection.URL, false)
	if err != nil {
		return nil, err
	}
	direct := ""
	if connection.DirectURL != "" {
		direct, err = checked(connection.DirectURL, true)
		if err != nil {
			return nil, err
		}
	}
	knownDomain := s.Runtime.domain
	// Only a new offline handle derives its business route from an explicit instance address.
	if !bound && matched {
		knownDomain = domain
	}
	clone := *s
	clone.Runtime = newRuntime(s.client.httpClient, s.SandboxID, knownDomain, connection.Version, addr, pointerValue(info.AccessToken), pointerValue(info.TrafficAccessToken), s.client)
	clone.Runtime.configDomain = pointerValue(info.Domain)
	clone.Runtime.directOrigin = direct
	return &clone, nil
}

var routedPort = regexp.MustCompile(`^[0-9]+-[^.]+$`)

// AllocateL4Endpoint obtains a TCP endpoint for this instance.
func (s *Sandbox) AllocateL4Endpoint(ctx context.Context, internalPort int32, protocol *string) (*L4EndpointInfo, error) {
	return s.client.Sandbox.AllocateL4Endpoint(ctx, AllocateSandboxL4EndpointRequest{TeamID: s.TeamID, SandboxID: s.SandboxID, InternalPort: internalPort, Protocol: protocol})
}

// GetInfo looks up this instance using its original Team.
func (s *Sandbox) GetInfo(ctx context.Context) (*SandboxInfo, error) {
	return s.client.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: s.TeamID, SandboxID: s.SandboxID})
}

// Kill releases this instance.
func (s *Sandbox) Kill(ctx context.Context) (*OperationSuccessResult, error) {
	return s.client.Sandbox.Kill(ctx, DeleteSandboxRequest{TeamID: s.TeamID, SandboxID: s.SandboxID})
}

// Pause suspends this instance. A nil memory option uses the service default.
func (s *Sandbox) Pause(ctx context.Context, memory *bool) (*OperationSuccessResult, error) {
	return s.client.Sandbox.Pause(ctx, PauseSandboxRequest{TeamID: s.TeamID, SandboxID: s.SandboxID, Memory: memory})
}

// Update changes this instance's configuration. If specified, request IDs must match the handle.
func (s *Sandbox) Update(ctx context.Context, req UpdateSandboxRequest) (*SandboxInfo, error) {
	if err := s.checkIDs(req.TeamID, req.SandboxID); err != nil {
		return nil, err
	}
	req.TeamID, req.SandboxID = s.TeamID, s.SandboxID
	return s.client.Sandbox.Update(ctx, req)
}

// Connect refreshes this handle in its original Team and returns the same pointer.
// Finish concurrent uses of this handle before refreshing its exported data fields.
// A previously saved Commands, Files or PTY value keeps its original connection.
// Client.Sandbox.Connect is available when an independent handle is needed.
func (s *Sandbox) Connect(ctx context.Context, req ConnectSandboxRequest) (*Sandbox, error) {
	if ctx == nil {
		return nil, errors.New("sandbox: nil context")
	}
	if err := s.checkIDs(req.TeamID, req.SandboxID); err != nil {
		return nil, err
	}
	req.TeamID, req.SandboxID = s.TeamID, s.SandboxID
	ctx = context.WithValue(ctx, boundReconnectKey{}, true)
	s.reconnectMu.Lock()
	defer s.reconnectMu.Unlock()
	if req.Connection != nil && req.Connection.RequestTimeout != nil {
		timeout := *req.Connection.RequestTimeout
		if timeout < 0 {
			return nil, errors.New("sandbox: RequestTimeout cannot be negative")
		}
		ctx = envd.WithRequestTimeout(ctx, timeout)
		opts := *req.Connection
		opts.RequestTimeout = nil
		req.Connection = &opts
	}
	view := *s.client
	view.Resources = newResources(&view)
	next, err := view.Sandbox.Connect(ctx, req)
	if err != nil {
		return nil, err
	}
	s.Runtime, s.Result, s.client = next.Runtime, next.Result, next.client
	return s, nil
}
func (s *Sandbox) checkIDs(team, id string) error {
	if team != "" && team != s.TeamID || id != "" && id != s.SandboxID {
		return errors.New("sandbox: resource IDs differ from the instance handle")
	}
	return nil
}
