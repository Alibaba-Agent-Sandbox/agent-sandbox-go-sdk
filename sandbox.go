package sandbox

import (
	"cmp"
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd"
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

func (c *Client) bindSandbox(r wireResponse, action, team string) (*Sandbox, error) {
	raw := obj(r.Body["sandbox"])
	id := stringField(raw, "sandboxId")
	result, err := c.decodeConnection(r)
	if err != nil {
		return nil, errors.Join(&ContractError{Action: action, Field: "sandbox", SandboxID: id}, err)
	}
	domain := stringField(raw, "domain")
	token := stringField(raw, "accessToken")
	traffic := stringField(raw, "trafficAccessToken")
	verifiedDomain, envdURL := c.automaticRoute(id, domain)
	data := c.connection
	if data.URL == "" {
		data.URL = envdURL
	}
	if data.DirectURL == "" {
		data.DirectURL = envdURL
		if sameRegionPrivateEnvd(id, data.URL, verifiedDomain) {
			data.DirectURL = data.URL
		}
	}
	if issued := r.EnvdVersion; issued != "" {
		if data.Version != "" && data.Version != issued {
			return nil, &ContractError{Action: action, Field: "envdVersion", SandboxID: id}
		}
		data.Version = issued
	}
	runtime := newRuntime(c.httpClient, id, verifiedDomain, data.Version, "", token, traffic)
	runtime.authDisabled = r.envdAuthDisabled
	handle := &Sandbox{Runtime: runtime, SandboxID: id, TeamID: team, Result: result, client: c, reconnectMu: new(sync.Mutex)}
	if data.URL == "" && data.DirectURL == "" {
		return handle, nil
	}
	handle, err = handle.bindData(data, true)
	if err != nil {
		return nil, errors.Join(&ContractError{Action: action, Field: "data connection", SandboxID: id}, err)
	}
	return handle, nil
}

// Only the original control origin or its region can authenticate an automatic route.
func (c *Client) automaticRoute(id, domain string) (string, string) {
	if !instanceID.MatchString(id) {
		return "", ""
	}
	m := matchInstanceDomain(domain)
	if len(m) > 0 && c.region == m[1]+"-vpc" {
		privateDomain := c.region + ".sandbox.aliyuncs.com"
		if sameMetricOrigin(c.sandboxEndpoint, "https://api."+privateDomain) {
			// A replay can report the public suffix saved on the first request.
			return privateDomain, "https://49983-" + id + "." + privateDomain
		}
	}
	// An automatic private route must never fall back to a public origin.
	regional := len(m) > 0 && c.region != "" && (m[1] == c.region || strings.TrimSuffix(m[1], "-vpc") == c.region)
	if regional || (!strings.Contains(domain, ":") && strings.EqualFold(strings.TrimSuffix(c.sandboxEndpoint, ":443"), "https://api."+domain)) {
		return domain, "https://49983-" + id + "." + domain
	}
	return "", ""
}

func sameRegionPrivateEnvd(id, raw, automaticDomain string) bool {
	public := matchInstanceDomain(automaticDomain)
	if public == nil {
		return false
	}
	u, err := dataOrigin(raw)
	if err != nil || !standardHTTPS(u) {
		return false
	}
	label, suffix, _ := strings.Cut(strings.TrimSuffix(strings.ToLower(u.Hostname()), "."), ".")
	private := matchInstanceDomain(suffix)
	return label == "49983-"+strings.ToLower(id) && private != nil && private[1] == public[1]+"-vpc"
}

// FromConnection builds a handle from an existing service receipt and explicit
// envd connection information without making a network request. TeamID for
// bound control calls is taken only from the receipt.
func (service SandboxService) FromConnection(connection *SandboxConnectionResult, data DataConnection) (*Sandbox, error) {
	if connection == nil || !instanceID.MatchString(connection.Sandbox.SandboxID) {
		return nil, errors.New("sandbox: an existing connection with a valid SandboxID is required")
	}
	info := connection.Sandbox
	handle := &Sandbox{
		SandboxID: info.SandboxID, TeamID: val(info.TeamID), Result: connection, client: service.c, reconnectMu: new(sync.Mutex),
		Runtime: &Runtime{instanceID: info.SandboxID},
	}
	if secure, ok := info.ExtraFields["secure"].(bool); ok && !secure {
		handle.Runtime.authDisabled = true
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
	if issued, _ := info.ExtraFields["envdVersion"].(string); issued != "" && issued != connection.Version {
		return nil, errors.New("sandbox: version differs from the instance receipt")
	}
	domain := strings.TrimSuffix(strings.ToLower(val(info.Domain)), ".")
	hostDomain, receiptPort, _ := strings.Cut(domain, ":")
	hostDomain = strings.TrimSuffix(hostDomain, ".")
	region := ""
	if issued := matchInstanceDomain(hostDomain); issued != nil {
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
		regional := matchInstanceDomain(suffix)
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
	clone.Runtime = newRuntime(s.client.httpClient, s.SandboxID, knownDomain, connection.Version, addr, val(info.AccessToken), val(info.TrafficAccessToken), s.client)
	clone.Runtime.authDisabled = s.Runtime.authDisabled
	clone.Runtime.configDomain = val(info.Domain)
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

// AppendMounts appends the supplied mounts to this running sandbox.
func (s *Sandbox) AppendMounts(ctx context.Context, req AppendSandboxMountsRequest) (*OperationSuccessResult, error) {
	if err := s.checkIDs(req.TeamID, req.SandboxID); err != nil {
		return nil, err
	}
	req.SandboxID, req.TeamID = s.SandboxID, s.TeamID
	return s.client.Sandbox.AppendMounts(ctx, req)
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
	view.envdAuthDisabled = s.Runtime.authDisabled
	view.Resources = newResources(&view)
	next, err := view.Sandbox.Connect(ctx, req)
	if err != nil {
		return nil, err
	}
	if s.Result != nil && next.Result != nil {
		if prevName, ok := s.Result.Sandbox.TemplateName.Get(); ok && prevName != "" {
			if m := physicalProfileName.FindStringSubmatch(val(next.Result.Sandbox.TemplateID)); len(m) > 0 && m[1] == prevName {
				next.Result.Sandbox.TemplateID = s.Result.Sandbox.TemplateID
				next.Result.Sandbox.TemplateName = s.Result.Sandbox.TemplateName
			}
		}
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
