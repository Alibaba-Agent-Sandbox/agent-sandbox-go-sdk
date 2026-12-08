package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/native"
	"maps"
	"math"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// TemplateManagement gives the current operation on a multi-size template.
type TemplateManagement struct {
	State       string
	OperationID string
}

// TemplateOperationIncomplete reports physical writes that may have reached the
// service. Template IDs include usable receipts even if saving progress failed.
type TemplateOperationIncomplete struct {
	OperationID string
	ClientToken string
	SandboxID   string
	TemplateID  string // Known default template ID for a native batch, or a physical ID for an individual failed operation.
	Members     []TemplateProfile
	Cause       error
}

func (e *TemplateOperationIncomplete) Error() string {
	if e.OperationID == "" {
		return fmt.Sprintf("sandbox: template operation is incomplete: %v", e.Cause)
	}
	return fmt.Sprintf("sandbox: template operation %s is incomplete: %v", e.OperationID, e.Cause)
}
func (e *TemplateOperationIncomplete) Unwrap() error { return e.Cause }

func (c *Client) registry(team string) profileRegistry {
	return profileRegistry{store: c.profileStore, endpoint: c.endpoint, team: team}
}

// A physical name marks a candidate only. Without an ID-bearing receipt the
// SDK cannot distinguish a missing acknowledgement from a separate template.
func (c *Client) guardUncertainProfile(ctx context.Context, team, id, name string) error {
	if !physicalProfileName.MatchString(name) {
		return nil
	}
	if c.profileStore == nil {
		return &UnsupportedError{Action: "Template", Reason: "membership of this unmarked template requires its original profile store"}
	}
	families, err := c.registry(team).Families(ctx)
	if err != nil {
		return err
	}
	for _, f := range families {
		for _, m := range f.Members {
			if m.TemplateID == id {
				return errors.New("sandbox: template ownership changed during lookup; retry using the original template ID")
			}
			if m.CloudName == name && m.TemplateID == "" && (m.OperationState == "in_flight" || m.OperationState == "unknown") {
				return partial(f, errors.New("no recorded ID for the physical write"))
			}
		}
	}
	return nil
}
func memberView(m profileMember) TemplateProfile {
	p := TemplateProfile{TemplateSize: TemplateSize{float32(m.CPU), int32(m.MemorySize)}, TemplateID: m.TemplateID, OperationState: m.OperationState}
	if len(m.Error) != 0 {
		p.Error = &TemplateProfileError{}
		if v, ok := m.Error["code"]; ok {
			p.Error.Code = &v
		}
		if v, ok := m.Error["request_id"]; ok {
			p.Error.RequestID = &v
		}
	}
	return p
}
func profileViews(f *profileFamily) []TemplateProfile {
	out := make([]TemplateProfile, len(f.Members))
	for i, m := range f.Members {
		out[i] = memberView(m)
	}
	return out
}
func partial(f *profileFamily, cause error) *TemplateOperationIncomplete {
	return &TemplateOperationIncomplete{OperationID: f.OperationID, ClientToken: f.Token, Members: profileViews(f), Cause: cause}
}

func attachTemplateProfiles(result any, r wireResponse) {
	if len(r.profiles) == 0 {
		return
	}
	attach := func(t *TemplateInfo) {
		t.Profiles = r.profiles[t.TemplateID]
		t.Management = r.management[t.TemplateID]
	}
	switch t := result.(type) {
	case *TemplateGetResult:
		attach(&t.Template)
	case *TemplatePage:
		for i := range t.Templates {
			attach(&t.Templates[i])
		}
	}
}
func addFamily(r *wireResponse, f *profileFamily, profiles []TemplateProfile) {
	if r.profiles == nil {
		r.profiles = map[string][]TemplateProfile{}
		r.management = map[string]*TemplateManagement{}
	}
	r.profiles[f.DefaultID] = profiles
	r.management[f.DefaultID] = &TemplateManagement{f.State, f.OperationID}
}
func (c *Client) withTemplateProfiles(ctx context.Context, p controlRequest) (wireResponse, bool, error) {
	if c.profileStore == nil && p.action != "CreateTemplate" {
		return c.nativeProfileControl(ctx, p)
	}
	switch p.action {
	case "CreateTemplate":
		conf := obj(p.body["runtimeConfig"])
		if p.body["templateType"] == "layer" || conf["cpu"] == nil || conf["memorySize"] == nil {
			break
		}
		r, err := c.createTemplateProfiles(ctx, p)
		return r, true, err
	case "CreateSandbox":
		r, err := c.launchWithProfile(ctx, p)
		return r, true, err
	case "ListTemplates":
		r, err := c.listTemplateProfiles(ctx, p)
		return r, true, err
	case "ListSandboxes", "GetSandbox", "ConnectSandbox":
		r, err := c.readProfileSandboxes(ctx, p)
		return r, true, err
	case "GetTemplate", "UpdateTemplate", "DeleteTemplate":
		reg := c.registry(p.path["teamId"])
		f, err := reg.Lookup(ctx, p.path["templateId"], "", "", "")
		if err != nil {
			return wireResponse{}, true, err
		}
		if f == nil {
			break
		}
		if f.State == "deleted" || f.State == "cancelled" {
			// A deletion replay can return the journal's completion only after
			// the caller proves current read access to this scope.
			if p.action == "DeleteTemplate" {
				if err := c.authorizeProfileRead(ctx, p.path["teamId"]); err != nil {
					return wireResponse{}, true, err
				}
				if f.Operation != "delete" || f.Members[0].Receipt["http_status"] == "" {
					return wireResponse{}, true, errors.New("sandbox: no confirmed delete receipt for this operation")
				}
				return familyReceipt(f), true, nil
			}
			if p.action == "GetTemplate" {
				// Respect service visibility errors even when a previous operation
				// has confirmed deletion. A stale visible row is kept retired.
				r, err := p.physical(ctx, c)
				if err != nil {
					return r, true, err
				}
				return wireResponse{}, true, &APIError{StatusCode: 404, Code: "TemplateNotFound"}
			}
			break
		}
		if p.action == "GetTemplate" {
			r, err := c.getTemplateFamily(ctx, p.path["teamId"], f)
			return r, true, err
		}
		op := "delete"
		if p.action == "UpdateTemplate" {
			op = "update"
			if runtime, ok := p.body["runtimeConfig"]; ok && (runtime == nil || keyPresent(obj(runtime), "cpu") || keyPresent(obj(runtime), "memorySize")) {
				return wireResponse{}, true, errors.New("sandbox: CPU and MemorySize of managed template sizes cannot be changed")
			}
			if err := validateManagedInputs(p); err != nil {
				return wireResponse{}, true, err
			}
		}
		// Require ordinary template-read permission before claiming a batch,
		// including when the caller used the ID of a previously deleted member.
		if _, err := c.getTemplateFamily(ctx, p.path["teamId"], f); err != nil {
			return wireResponse{}, true, err
		}
		f, err = reg.BeginChange(ctx, f.ID, op, p.body)
		if err != nil {
			return wireResponse{}, true, err
		}
		r, err := c.runTemplateOperation(ctx, p.path["teamId"], reg, f)
		return r, true, err
	}
	return wireResponse{}, false, nil
}

// Check both the public name and the physical names; an independently created
// template at any of these names cannot become an unambiguous family member.
func (c *Client) checkProfileNames(ctx context.Context, team, name string, members []profileMember) error {
	taken := map[string]bool{name: true}
	for _, m := range members {
		taken[m.CloudName] = true
	}
	p := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: url.Values{"maxResults": {"100"}}}
	seen := map[string]bool{}
	for {
		r, err := p.profileRead(ctx, c)
		if err != nil {
			return err
		}
		for _, item := range r.Body["templates"].([]any) {
			row := obj(item)
			if match := physicalProfileName.FindStringSubmatch(stringField(row, "name")); c.profileStore == nil && len(match) > 0 && match[1] == name {
				set, _, err := nativeMember(row)
				if err != nil {
					return err
				}
				if set != nil && set.name == name {
					return errors.New("sandbox: a multi-size template already uses this name")
				}
			}
			if taken[stringField(row, "name")] {
				return errors.New("sandbox: a template already uses this name or one of the generated names")
			}
		}
		next := stringField(r.Body, "nextToken")
		if next == "" {
			return nil
		}
		if seen[next] {
			return &ContractError{Action: p.action, Field: "nextToken"}
		}
		seen[next] = true
		p.query.Set("nextToken", next)
	}
}

func (c *Client) authorizeProfileRead(ctx context.Context, team string) error {
	p := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: url.Values{"maxResults": {"1"}}}
	_, err := p.profileRead(ctx, c)
	return err
}

func validateManagedInputs(p controlRequest) error {
	build := obj(p.body["buildConfig"])
	if _, found := obj(obj(build["registryConfig"])["authConfig"])["password"]; found {
		return errors.New("sandbox: explicit registry passwords cannot be stored in a managed template operation")
	}
	return validateProfileRequest(p)
}

func validateProfileRequest(p controlRequest) error {
	body, err := previewTemplateBody(p.action, p.path["teamId"], p.body)
	if err != nil {
		return err
	}
	if field, err := native.Validate("body_"+p.action, body); err != nil {
		return &ControlValidationError{Operation: p.action, Direction: "request", Field: "$.body" + field}
	}
	return nil
}
func (c *Client) createTemplateProfiles(ctx context.Context, p controlRequest) (wireResponse, error) {
	team, name := p.path["teamId"], stringField(p.body, "name")
	conf := obj(p.body["runtimeConfig"])
	cpu, ok := wholeProfileCPU(conf["cpu"])
	memory, mok := numberAsInt(conf["memorySize"])
	if !ok || cpu <= 0 || !mok || memory <= 0 || memory > math.MaxInt32 {
		return wireResponse{}, errors.New("sandbox: invalid default CPU or MemorySize")
	}
	sizes, err := creationSizes(name, TemplateSize{float32(cpu), int32(memory)}, os.Getenv("AGENT_SANDBOX_TEMPLATE_PROFILES_FILE"))
	if err != nil {
		return wireResponse{}, err
	}
	members := make([]profileMember, 0, len(sizes))
	for i, size := range sizes {
		n, err := profileName(name, size, i == 0)
		if err != nil {
			return wireResponse{}, err
		}
		members = append(members, profileMember{CPU: int64(size.CPU), MemorySize: int(size.MemorySize), CloudName: n})
	}
	if c.profileStore == nil {
		return c.createNativeProfiles(ctx, p, sizes, members)
	}
	input := maps.Clone(p.body)
	// encoding/json formats float32 using its shortest round-trippable decimal
	// (e.g. 134217728 as 134217730). Store the exact integer for Python replay.
	input["runtimeConfig"] = maps.Clone(conf)
	obj(input["runtimeConfig"])["cpu"] = members[0].CPU
	delete(input, "clientToken")
	check := p
	check.body = input
	for _, m := range members {
		check.body = maps.Clone(input)
		rt := maps.Clone(conf)
		rt["cpu"], rt["memorySize"] = m.CPU, m.MemorySize
		check.body["runtimeConfig"], check.body["name"] = rt, m.CloudName
		if err := validateManagedInputs(check); err != nil {
			return wireResponse{}, err
		}
	}
	reg := c.registry(team)
	token := stringField(p.body, "clientToken")
	var existing *profileFamily
	if token != "" {
		existing, err = reg.Lookup(ctx, "", "", "", token)
		if err != nil {
			return wireResponse{}, err
		}
	}
	if existing == nil {
		err = c.checkProfileNames(ctx, team, name, members)
	} else {
		err = c.authorizeProfileRead(ctx, team)
	}
	if err != nil {
		return wireResponse{}, err
	}
	f, err := reg.BeginCreate(ctx, name, token, input, members)
	if err != nil {
		return wireResponse{}, err
	}
	return c.runTemplateOperation(ctx, team, reg, f)
}
func definiteProfileRejection(err error) bool {
	var v *APIError
	if errors.As(err, &v) {
		switch v.StatusCode {
		case 400, 401, 403, 404, 409, 413, 422, 429:
			return true
		}
	}
	var input *ControlValidationError
	var unsupported *UnsupportedError
	return errors.As(err, &input) && input.Direction == "request" || errors.As(err, &unsupported)
}
func successDetail(r wireResponse) map[string]string {
	out := map[string]string{"http_status": strconv.Itoa(r.Metadata.StatusCode)}
	for wire, k := range map[string]string{"code": "code", "message": "message", "requestId": "request_id"} {
		if value, ok := r.Body[wire].(string); ok {
			out[k] = value
		}
	}
	if out["request_id"] == "" && r.Metadata.RequestID != "" {
		out["request_id"] = r.Metadata.RequestID
	}
	return out
}

// The default member supplies the public receipt. Other members' receipts are
// retained separately so retries never imply that a second write occurred.
func familyReceipt(f *profileFamily) wireResponse {
	ack := f.Members[0].Receipt
	body := map[string]any{}
	for k, wire := range map[string]string{"code": "code", "message": "message", "request_id": "requestId"} {
		if value, ok := ack[k]; ok {
			body[wire] = value
		}
	}
	status, _ := strconv.Atoi(ack["http_status"])
	return wireResponse{Body: body, Metadata: ResponseMetadata{StatusCode: status, RequestID: ack["request_id"]}}
}
func physicalMemberRequest(team string, f *profileFamily, m profileMember) controlRequest {
	p := controlRequest{path: map[string]string{"teamId": team}, query: make(url.Values), body: maps.Clone(f.Request)}
	switch f.Operation {
	case "create":
		p.action = "CreateTemplate"
		p.body["name"] = m.CloudName
		rt := maps.Clone(obj(p.body["runtimeConfig"]))
		rt["cpu"], rt["memorySize"] = m.CPU, m.MemorySize
		p.body["runtimeConfig"] = rt
	case "update":
		p.action = "UpdateTemplate"
		p.path["templateId"] = m.TemplateID
	case "delete", "cancel":
		p.action = "DeleteTemplate"
		p.path["templateId"] = m.TemplateID
		p.body = nil
	}
	return p
}
func settled(f *profileFamily) bool {
	return f.State == "active" || f.State == "cancelled" || f.State == "deleted"
}

// Physical writes are claimed once. A missing acknowledgement leaves the
// member unknown, so a second SDK (including another language) cannot replay it.
func (c *Client) runTemplateOperation(ctx context.Context, team string, reg profileRegistry, f *profileFamily) (wireResponse, error) {

	indexes := make([]int, 0, len(f.Members))
	deleting := f.Operation == "delete" || f.Operation == "cancel"
	for i := range f.Members {
		if i != 0 || !deleting {
			indexes = append(indexes, i)
		}
	}
	if deleting {
		indexes = append(indexes, 0)
	}
	var first error
	for _, i := range indexes {
		if settled(f) {
			break
		}
		if i == 0 && deleting {
			for _, m := range f.Members[1:] {
				if m.OperationState != "done" {
					return wireResponse{}, partial(f, errors.Join(first, errors.New("remaining sizes must finish before deleting the default size")))
				}
			}
		}
		m := f.Members[i]
		if m.OperationState == "done" {
			continue
		}
		if m.OperationState == "in_flight" || m.OperationState == "unknown" {
			return wireResponse{}, partial(f, errors.New("a physical write has an unconfirmed result"))
		}
		if f.Operation != "create" {
			if _, err := c.getPhysicalMember(ctx, team, m); err != nil {
				return wireResponse{}, partial(f, err)
			}
		}
		claimed, err := reg.Claim(ctx, f.ID, f.OperationID, i)
		if err != nil {
			return wireResponse{}, partial(f, err)
		}
		if !claimed {
			continue
		}
		p := physicalMemberRequest(team, f, m)
		op, _ := native.Lookup(p.action)
		r, problem := invokePreviewTemplate(ctx, c.pop, op, p.path, p.query, p.body, nil, true)
		if problem == nil && p.action == "DeleteTemplate" && stringField(r.Body, "code") != "200" {
			problem = &ContractError{Action: p.action, Field: "confirmed delete receipt"}
		}
		id := m.TemplateID
		outcome := "done"
		if problem == nil {
			if p.action == "CreateTemplate" {
				id = stringField(obj(r.Body["template"]), "templateId")
			}
		} else if definiteProfileRejection(problem) {
			outcome = "failed"
		} else {
			outcome = "unknown"
		}
		detail := r.errorFields
		if problem == nil {
			detail = successDetail(r)
		}
		next, saveErr := reg.Finish(ctx, f.ID, f.OperationID, i, outcome, id, detail)
		if saveErr != nil {
			e := partial(f, errors.Join(problem, saveErr))
			e.TemplateID = id
			e.Members[i].TemplateID = id
			e.Members[i].OperationState = "unknown"
			return wireResponse{}, e
		}
		f = next
		if problem != nil {
			first = errors.Join(first, problem)
			var api *APIError
			if outcome == "unknown" || i == 0 || errors.As(problem, &api) && (api.StatusCode == 401 || api.StatusCode == 403 || api.StatusCode == 429) {
				e := partial(f, first)
				e.TemplateID = id
				return wireResponse{}, e
			}
		}
	}
	if !settled(f) || first != nil {
		if first == nil {
			first = errors.New("not all physical writes have a confirmed result")
		}
		return wireResponse{}, partial(f, first)
	}
	if f.Operation == "cancel" && f.DefaultID == "" {
		return wireResponse{}, nil
	}
	if f.Members[0].Receipt["http_status"] == "" {
		return wireResponse{}, partial(f, errors.New("default template has no recorded receipt"))
	}
	receipt := familyReceipt(f)
	if !deleting {
		receipt.Body["template"] = map[string]any{"templateId": f.DefaultID, "name": f.Name}
	}
	return receipt, nil
}

func (c *Client) getPhysicalMember(ctx context.Context, team string, m profileMember) (wireResponse, error) {
	p := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": team, "templateId": m.TemplateID}, query: make(url.Values)}
	r, err := p.profileRead(ctx, c)
	if err != nil {
		return r, err
	}
	row := obj(r.Body["template"])
	if row["name"] != m.CloudName || row["templateType"] != "default" {
		return r, &ContractError{Action: p.action, Field: "registered member identity"}
	}
	rt := obj(row["runtimeConfig"])
	cpu, cok := wholeProfileCPU(rt["cpu"])
	mem, mok := numberAsInt(rt["memorySize"])
	if !cok || !mok || cpu != int64(m.CPU) || mem != int64(m.MemorySize) {
		return r, &ContractError{Action: p.action, Field: "registered member size"}
	}
	return r, nil
}

func (c *Client) getTemplateFamily(ctx context.Context, team string, f *profileFamily) (wireResponse, error) {
	if f.DefaultID == "" {
		return wireResponse{}, partial(f, errors.New("default template creation has no receipt"))
	}
	profiles := profileViews(f)
	var base wireResponse
	var anchor *ResponseMetadata
	for i, m := range f.Members {
		if m.TemplateID == "" || (f.Operation == "delete" || f.Operation == "cancel") && m.OperationState == "done" {
			profiles[i].unavailable = true
			continue
		}
		r, err := c.getPhysicalMember(ctx, team, m)
		if err != nil {
			var api *APIError
			if errors.As(err, &api) && api.StatusCode == 404 {
				profiles[i].unavailable = true
				continue // Invisibility is not a delete acknowledgement.
			}
			return wireResponse{}, err
		}
		anchor = &r.Metadata
		if status := obj(obj(r.Body["template"])["status"]); status != nil {
			profiles[i].Status, err = decodeTemplateStatus(status)
			if err != nil {
				return wireResponse{}, err
			}
		}
		if i == 0 {
			base = r
		}
	}
	if anchor == nil {
		if f.State != "deleting" && f.State != "cancelling" {
			return wireResponse{}, partial(f, errors.New("none of the recorded physical templates is visible"))
		}
		// The default deletion may have completed without a usable receipt.
		// Authorize the Team read before exposing recorded progress.
		check := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: url.Values{"maxResults": {"1"}}}
		r, err := check.profileRead(ctx, c)
		if err != nil {
			return wireResponse{}, err
		}
		anchor = &r.Metadata
	}
	if base.Body == nil {
		base = wireResponse{Metadata: *anchor, Body: map[string]any{"template": map[string]any{"templateId": f.DefaultID, "teamId": team, "templateType": "default"}}}
	}
	obj(base.Body["template"])["name"] = f.Name
	addFamily(&base, f, profiles)
	return base, nil
}
func decodeTemplateStatus(row map[string]any) (*PublicTemplateStatusInfo, error) {
	raw, err := json.Marshal(row)
	if err != nil {
		return nil, err
	}
	var status PublicTemplateStatusInfo
	if err = json.Unmarshal(raw, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// GetTemplateOperationRequest identifies one cloud operation by ID or create token.
type GetTemplateOperationRequest struct{ TeamID, OperationID, ClientToken string }

// TemplateOperation contains the current progress and provides recovery on a new client.
type TemplateOperation struct {
	TemplateManagement
	ClientToken    string
	Members        []TemplateProfile
	client         *Client
	team, familyID string
}

func (s TemplateService) GetOperation(ctx context.Context, req GetTemplateOperationRequest) (*TemplateOperation, error) {
	both := req.OperationID != "" && req.ClientToken != ""
	neither := strings.TrimSpace(req.OperationID) == "" && strings.TrimSpace(req.ClientToken) == ""
	if strings.TrimSpace(req.TeamID) == "" || both || neither {
		return nil, errors.New("sandbox: provide TeamID and one of OperationID or ClientToken")
	}
	if s.c.profileStore == nil {
		return nil, &UnsupportedError{"GetOperation", "a shared cloud TemplateProfileStore is required"}
	}
	if err := s.c.authorizeProfileRead(ctx, req.TeamID); err != nil {
		return nil, err
	}
	reg := s.c.registry(req.TeamID)
	f, err := reg.Lookup(ctx, "", "", req.OperationID, req.ClientToken)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, errors.New("sandbox: no matching template operation")
	}
	return &TemplateOperation{TemplateManagement: TemplateManagement{f.State, f.OperationID}, ClientToken: f.Token, Members: profileViews(f), client: s.c, team: req.TeamID, familyID: f.ID}, nil
}

// TemplateOperationResult is the reply from the original create, update or
// delete. The concrete types are *TemplateCreateResult, *TemplateUpdateResult
// and *OperationSuccessResult.
type TemplateOperationResult interface{ templateOperationResult() }

func (*TemplateCreateResult) templateOperationResult()   {}
func (*TemplateUpdateResult) templateOperationResult()   {}
func (*OperationSuccessResult) templateOperationResult() {}

func (o *TemplateOperation) Resume(ctx context.Context) (TemplateOperationResult, error) {
	return o.continueOperation(ctx, false)
}
func (o *TemplateOperation) Cancel(ctx context.Context) (*OperationSuccessResult, error) {
	r, err := o.continueOperation(ctx, true)
	if err != nil || r == nil {
		return nil, err
	}
	return r.(*OperationSuccessResult), nil
}
func (o *TemplateOperation) continueOperation(ctx context.Context, cancel bool) (TemplateOperationResult, error) {
	reg := o.client.registry(o.team)
	if err := o.client.authorizeProfileRead(ctx, o.team); err != nil {
		return nil, err
	}
	f, err := reg.Lookup(ctx, "", "", o.OperationID, "")
	if err != nil {
		return nil, err
	}
	if f == nil || f.ID != o.familyID || f.OperationID != o.OperationID {
		return nil, errors.New("sandbox: template operation has been superseded")
	}
	if cancel {
		f, err = reg.BeginChange(ctx, f.ID, "cancel", nil)
		if err != nil {
			return nil, err
		}
	}
	receipt, err := o.client.runTemplateOperation(ctx, o.team, reg, f)
	if err != nil {
		return nil, err
	}
	switch f.Operation {
	case "create":
		return decodeControl[TemplateCreateResult](receipt, "")
	case "update":
		return decodeControl[TemplateUpdateResult](receipt, "")
	default:
		if f.Operation == "cancel" && f.DefaultID == "" {
			return nil, nil
		}
		return decodeControl[OperationSuccessResult](receipt, "")
	}
}
