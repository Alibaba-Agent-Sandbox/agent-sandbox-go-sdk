package sandbox

import (
	"context"
	"errors"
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

func (c *Client) bindSandbox(ctx context.Context, r wireResponse, team, expected string) (*Sandbox, error) {
	raw := obj(r.Body["sandbox"])
	id := stringField(raw, "sandboxId")
	actualTeam := stringField(raw, "teamId")
	if !instanceID.MatchString(id) || expected != "" && expected != id || actualTeam != "" && actualTeam != team {
		return nil, &ContractError{Action: "connect", Field: "sandbox identity"}
	}
	result, err := c.decodeConnection(r)
	if err != nil {
		return nil, errors.Join(&ContractError{Action: "connect", Field: "sandbox", SandboxID: id}, err)
	}
	domain := stringField(raw, "domain")
	token := stringField(raw, "accessToken")
	traffic := stringField(raw, "trafficAccessToken")
	verifiedDomain, envdURL := "", ""
	if m := instanceDomain.FindStringSubmatch(domain); len(m) > 0 && m[1] == c.region {
		verifiedDomain = domain
		envdURL = "https://49983-" + id + "." + domain
	}
	version := ""
	if envdURL != "" && printableToken(token) {
		version = c.healthVersion(ctx, envdURL, token)
	}
	return &Sandbox{Runtime: newRuntime(c.httpClient, id, verifiedDomain, version, envdURL, token, traffic), SandboxID: id, TeamID: team, Result: result, client: c, reconnectMu: new(sync.Mutex)}, nil
}

func (c *Client) healthVersion(ctx context.Context, addr, token string) string {
	limit := 5 * time.Second
	if c.readTimeout > 0 && c.readTimeout < limit {
		limit = c.readTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", addr+"/health", nil)
	if err != nil {
		return ""
	}
	req.Header.Set("X-Access-Token", token)
	resp, err := c.httpClient.Do(req)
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

// DataConnection supplies the trusted envd addresses for an existing instance.
// DirectURL is the optional instance-specific origin used in signed file URLs.
type DataConnection struct{ URL, Version, DirectURL string }

// FromConnection builds a handle from an existing service receipt and explicit
// envd connection information without making a network request. TeamID for
// bound control calls is taken only from the receipt.
func (service SandboxService) FromConnection(connection *SandboxConnectionResult, data DataConnection) (*Sandbox, error) {
	if connection == nil || !instanceID.MatchString(connection.Sandbox.SandboxID) {
		return nil, errors.New("sandbox: an existing connection with a valid SandboxID is required")
	}
	info := connection.Sandbox
	handle := &Sandbox{
		SandboxID: info.SandboxID, TeamID: pointerValue(info.TeamID), Result: connection, client: service.c, reconnectMu: new(sync.Mutex),
		Runtime: &Runtime{instanceID: info.SandboxID},
	}
	return handle.BindData(data)
}

// BindData attaches an explicit data connection to the same cloud instance.
// It performs no network request.
func (s *Sandbox) BindData(connection DataConnection) (*Sandbox, error) {
	if _, _, ok := envdVersionParts(connection.Version); !ok {
		return nil, errors.New("sandbox: invalid envd version")
	}
	if s.Runtime.version != "" && s.Runtime.version != connection.Version {
		return nil, errors.New("sandbox: version differs from the instance receipt")
	}
	info := s.Result.Sandbox
	domain := strings.TrimSuffix(strings.ToLower(pointerValue(info.Domain)), ".")

	matched := false
	checked := func(raw string, direct bool) (string, error) {
		u, err := origin(raw)
		if err != nil {
			return "", err
		}
		host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
		if label, yes := strings.CutSuffix(host, "."+domain); domain != "" && yes {
			switch {
			case label == "49983-"+strings.ToLower(s.SandboxID):
				matched = true
			case routedPort.MatchString(label), direct && label == "sandbox":
				return "", errors.New("sandbox: data origin identifies a different instance or port")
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
	if matched {
		knownDomain = domain
	}
	// A sparse receipt still identifies the control resource and may expose a port host.
	if domain == "" || !printableToken(pointerValue(info.AccessToken)) {
		addr = ""
	}
	clone := *s
	clone.Runtime = newRuntime(s.client.httpClient, s.SandboxID, knownDomain, connection.Version, addr, pointerValue(info.AccessToken), pointerValue(info.TrafficAccessToken))
	if direct != "" {
		clone.Runtime.directOrigin = direct
	}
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
	if err := s.checkIDs(req.TeamID, req.SandboxID); err != nil {
		return nil, err
	}
	req.TeamID, req.SandboxID = s.TeamID, s.SandboxID
	s.reconnectMu.Lock()
	defer s.reconnectMu.Unlock()
	next, err := s.client.Sandbox.Connect(ctx, req)
	if err != nil {
		return nil, err
	}
	s.Runtime, s.Result = next.Runtime, next.Result
	return s, nil
}
func (s *Sandbox) checkIDs(team, id string) error {
	if team != "" && team != s.TeamID || id != "" && id != s.SandboxID {
		return errors.New("sandbox: resource IDs differ from the instance handle")
	}
	return nil
}
