package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"syscall"
	"time"
)

// The native create API accepts a template ID. The two SDK selectors never
// travel to it. A successful selection owns exactly one native create call.
func (c *Client) launchWithProfile(ctx context.Context, p controlRequest) (wireResponse, error) {
	team := p.path["teamId"]
	if c.keyTeam != "" && c.keyTeam != team {
		return wireResponse{}, errors.New("sandbox: Team must match the configured credential")
	}
	if err := validateSelector(p.profileCPU, p.profileMemory); err != nil {
		return wireResponse{}, err
	}
	explicit := p.profileCPU != nil || p.profileMemory != nil
	if p.body["snapshotName"] != nil || p.body["snapshotId"] != nil {
		if explicit {
			return wireResponse{}, errors.New("sandbox: snapshot recovery does not accept CPU or MemorySize")
		}
		return p.physical(ctx, c)
	}
	id, name := stringField(p.body, "templateId"), stringField(p.body, "templateName")
	if name != "" {
		var err error
		id, err = c.resolveTemplateName(ctx, team, name)
		if err != nil {
			return wireResponse{}, err
		}
	}
	var family *profileFamily
	var unconfirmed bool
	reg := c.registry(team)
	if c.profileStore != nil {
		var err error
		family, unconfirmed, err = reg.launchSource(ctx, id)
		if err != nil {
			return wireResponse{}, err
		}
	}
	if family == nil && (physicalProfileName.MatchString(id) || physicalProfileName.MatchString(name)) {
		return wireResponse{}, &UnsupportedError{p.action, "use the public name or a physical template ID"}
	}
	if family == nil && !explicit {
		if name == "" && unconfirmed {
			// The service may have created a template whose ID has not yet
			// reached the shared store. Read an unknown ID only in that window.
			detail, err := c.Template.GetInfo(ctx, GetTemplateRequest{TeamID: team, TemplateID: id})
			if err != nil {
				return wireResponse{}, err
			}
			if detail.Template.Management != nil {
				return wireResponse{}, errors.New("sandbox: template ownership changed during lookup; retry using the original template ID")
			}
			if detail.Template.Name != nil {
				if err := c.guardUncertainProfile(ctx, team, id, *detail.Template.Name); err != nil {
					return wireResponse{}, err
				}
			}
		}
		if name != "" {
			p.body = maps.Clone(p.body)
			delete(p.body, "templateName")
			p.body["templateId"] = id
		}
		return p.physical(ctx, c)
	}
	if family != nil && family.State != "active" {
		return wireResponse{}, fmt.Errorf("sandbox: managed template is %s", family.State)
	}
	choice, _, err := c.Template.resolveSize(ctx, ResolveTemplateIDRequest{TeamID: team, TemplateID: id, CPU: p.profileCPU, MemorySize: p.profileMemory}, true)
	if err != nil {
		return wireResponse{}, err
	}
	p.body = maps.Clone(p.body)
	delete(p.body, "templateName")
	p.body["templateId"] = choice.TemplateID
	if family == nil {
		return p.physical(ctx, c)
	}
	// Resolve credentials and validate the public input before checking that
	// no update or deletion has started since reading the build states.
	submitted := false
	p.beforeSandboxSend = func() error {
		if err := reg.CheckLaunch(ctx, family.ID, family.OperationID); err != nil {
			return err
		}
		submitted = true
		return nil
	}
	r, err := p.physical(ctx, c)
	partialLaunch := func(sandboxID string, problem error) (wireResponse, error) {
		e := partial(family, problem)
		e.SandboxID, e.TemplateID = sandboxID, choice.TemplateID
		return r, e
	}
	if err != nil {
		if !submitted {
			return r, err
		}
		var malformed *ContractError
		if errors.As(err, &malformed) && malformed.SandboxID != "" {
			if row := obj(r.Body["sandbox"]); row != nil && sourceConsistent(row, expectedSource(family, choice.TemplateID)) {
				if saveErr := reg.RecordInstance(ctx, family.ID, choice.TemplateID, malformed.SandboxID); saveErr != nil {
					return partialLaunch(malformed.SandboxID, errors.Join(err, saveErr))
				}
			}
			return r, err
		}
		if definiteProfileRejection(err) {
			return r, err
		}
		return partialLaunch("", err)
	}
	row := obj(r.Body["sandbox"])
	sandboxID := stringField(row, "sandboxId")
	if !sourceConsistent(row, expectedSource(family, choice.TemplateID)) {
		return partialLaunch(sandboxID, errors.New("sandbox: returned template differs from the selected template"))
	}
	if err := reg.RecordInstance(ctx, family.ID, choice.TemplateID, sandboxID); err != nil {
		return partialLaunch(sandboxID, err)
	}
	row["templateId"], row["templateName"] = family.DefaultID, family.Name
	return r, nil
}

func (c *Client) readProfileSandboxes(ctx context.Context, p controlRequest) (wireResponse, error) {
	if p.action == "ListSandboxes" {
		return c.listProfileSandboxes(ctx, p)
	}
	r, err := p.physical(ctx, c)
	if err != nil {
		return r, err
	}
	row := obj(r.Body["sandbox"])
	src, err := c.registry(p.path["teamId"]).Instance(ctx, stringField(row, "sandboxId"))
	// Missing source metadata must not prevent access to an existing sandbox.
	if err == nil && src != nil && sourceConsistent(row, *src) {
		row["templateId"], row["templateName"] = src.DefaultID, src.Name
	}
	return r, nil
}

func (reg profileRegistry) launchSource(ctx context.Context, id string) (*profileFamily, bool, error) {
	families, err := reg.Families(ctx)
	if err != nil {
		return nil, false, err
	}
	unconfirmed := false
	for _, f := range families {
		for _, m := range f.Members {
			if m.TemplateID != "" && m.TemplateID == id {
				return f, false, nil
			}
			if f.State == "creating" && m.TemplateID == "" && (m.OperationState == "in_flight" || m.OperationState == "unknown") {
				unconfirmed = true
			}
		}
	}
	return nil, unconfirmed, nil
}
func expectedSource(f *profileFamily, id string) profileSource {
	src := profileSource{DefaultID: f.DefaultID, PhysicalID: id, Name: f.Name, FamilyID: f.ID}
	for _, m := range f.Members {
		if m.TemplateID == id {
			src.PhysicalName = m.CloudName
			break
		}
	}
	return src
}

// Some preview gateways return the template name instead of the physical ID.
// An explicit unrelated value contradicts the stored source.
func sourceConsistent(row map[string]any, source profileSource) bool {
	id := stringField(row, "templateId")
	return id == "" || id == source.PhysicalID || id == source.PhysicalName
}

func profilePage(ctx context.Context, c *Client, p controlRequest, field string, filter func([]any, wireResponse) ([]any, error)) (wireResponse, error) {
	q := make(url.Values)
	for k, v := range p.query {
		q[k] = append([]string(nil), v...)
	}
	p.query = q
	limit := 20
	if s := q.Get("maxResults"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return wireResponse{}, errors.New("sandbox: maxResults must be positive")
		}
		limit = n
	}
	items := make([]any, 0)
	seen := map[string]bool{q.Get("nextToken"): true}
	for {
		q.Set("maxResults", strconv.Itoa(limit-len(items)))
		r, err := p.profileRead(ctx, c)
		if err != nil {
			return r, err
		}
		raw, ok := r.Body[field].([]any)
		if !ok || len(raw) > limit-len(items) {
			return r, &ContractError{Action: p.action, Field: field}
		}
		visible, err := filter(raw, r)
		if err != nil {
			return r, err
		}
		items = append(items, visible...)
		token := stringField(r.Body, "nextToken")
		if token != "" && seen[token] {
			return r, &ContractError{Action: p.action, Field: "nextToken"}
		}
		if len(items) == limit || token == "" {
			r.Body[field] = items
			r.Body["maxResults"] = limit
			return r, nil
		}
		seen[token] = true
		q.Set("nextToken", token)
	}
}

// A registered family can include sandbox receipts spanning multiple physical
// IDs and no longer present templates. Only a recorded instance ID is proof.
func (c *Client) listProfileSandboxes(ctx context.Context, p controlRequest) (wireResponse, error) {
	reg := c.registry(p.path["teamId"])
	var family *profileFamily
	if id := p.query.Get("templateId"); id != "" {
		var err error
		family, err = reg.Lookup(ctx, id, "", "", "")
		if err != nil {
			return wireResponse{}, err
		}
		if family == nil {
			return wireResponse{}, &UnsupportedError{p.action, "this service cannot reliably filter by an unregistered template ID"}
		}
		p.query = maps.Clone(p.query)
		p.query.Del("templateId")
	}
	filter := func(raw []any, r wireResponse) ([]any, error) {
		ids := make([]string, 0, len(raw))
		for _, value := range raw {
			ids = append(ids, stringField(obj(value), "sandboxId"))
		}
		sources, err := reg.Instances(ctx, ids)
		if err != nil && family != nil {
			return nil, err
		}
		out := make([]any, 0, len(raw))
		for i, value := range raw {
			row := obj(value)
			source, found := sources[ids[i]]
			if found && !sourceConsistent(row, source) {
				if family != nil && family.ID == source.FamilyID {
					return nil, &UnsupportedError{p.action, "the reported instance template contradicts its recorded source"}
				}
				found = false
			}
			if found {
				row["templateId"], row["templateName"] = source.DefaultID, source.Name
			}
			if family != nil && !found {
				seenID := stringField(row, "templateId")
				unresolved := seenID == "" || seenID == family.Name
				for _, m := range family.Members {
					unresolved = unresolved || seenID == m.CloudName || seenID == m.TemplateID
				}
				if unresolved {
					return nil, &UnsupportedError{p.action, "cannot verify the origin of an instance for this template filter"}
				}
			}
			if family == nil || found && family.ID == source.FamilyID {
				out = append(out, row)
			}
		}
		return out, nil
	}
	return profilePage(ctx, c, p, "sandboxes", filter)
}

func (c *Client) listTemplateProfiles(ctx context.Context, p controlRequest) (wireResponse, error) {
	reg := c.registry(p.path["teamId"])
	families, err := reg.Families(ctx)
	if err != nil {
		return wireResponse{}, err
	}
	byID := map[string]*profileFamily{}
	byName := map[string]*profileFamily{}
	for _, f := range families {
		for _, m := range f.Members {
			if m.TemplateID != "" {
				byID[m.TemplateID] = f
			} else if f.State == "creating" && (m.OperationState == "unknown" || m.OperationState == "in_flight") {
				byName[m.CloudName] = f
			}
		}
	}
	views := make(map[string]*profileFamily)
	filter := func(raw []any, _ wireResponse) ([]any, error) {
		out := make([]any, 0, len(raw))
		for _, val := range raw {
			row := obj(val)
			id := stringField(row, "templateId")
			f := byID[id]
			if f == nil {
				if pending := byName[stringField(row, "name")]; pending != nil {
					return nil, partial(pending, errors.New("cannot identify a template whose creation receipt was lost"))
				}
				out = append(out, row)
				continue
			}
			if id != f.DefaultID || f.State == "creating" || f.State == "cancelled" || f.State == "cancelling" || f.State == "deleted" {
				continue
			}
			if row["name"] != f.Members[0].CloudName || row["templateType"] != "default" {
				return nil, &ContractError{Action: p.action, Field: "registered template identity"}
			}
			// The default physical row matched the POP filter. Require every
			// remaining member to have the same requested business tags.
			if tags := p.query.Get("resourceTags"); tags != "" && tags != "[]" {
				ok, err := c.allProfileTags(ctx, p.path["teamId"], f, tags)
				if err != nil {
					return nil, err
				}
				if !ok {
					continue
				}
			}
			row["name"] = f.Name
			out = append(out, row)
			views[f.DefaultID] = f
		}
		return out, nil
	}
	r, err := profilePage(ctx, c, p, "templates", filter)
	if err == nil {
		for _, f := range views {
			addFamily(&r, f, nil)
		}
	}
	return r, err
}
func (c *Client) allProfileTags(ctx context.Context, team string, f *profileFamily, query string) (bool, error) {
	var filters []map[string]string
	if err := json.Unmarshal([]byte(query), &filters); err != nil {
		return false, err
	}
	for _, m := range f.Members {
		if m.TemplateID == "" || (f.Operation == "delete" || f.Operation == "cancel") && m.OperationState == "done" {
			continue
		}
		r, err := c.getPhysicalMember(ctx, team, m)
		if err != nil {
			return false, err
		}
		row := obj(r.Body["template"])

		tags, _ := row["resourceTags"].([]any)
		if !matchesProfileTags(tags, filters) {
			return false, nil
		}
	}
	return true, nil
}

func matchesProfileTags(tags []any, filters []map[string]string) bool {
	for _, filter := range filters {
		if !slices.ContainsFunc(tags, func(v any) bool {
			tag := obj(v)
			for k, val := range filter {
				if tag[k] != val {
					return false
				}
			}
			return true
		}) {
			return false
		}
	}
	return true
}

// Only read-only requests can be re-issued. Context cancellation bounds both
// each request and the server-advertised Retry-After delay.
func (p controlRequest) profileRead(ctx context.Context, c *Client) (wireResponse, error) {
	if ctx == nil {
		return wireResponse{}, errors.New("sandbox: nil context")
	}
	if c.readTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.readTimeout)
		defer cancel()
	}
	for attempt := 1; ; attempt++ {
		r, err := p.physical(ctx, c)
		var api *APIError
		transient := transientProfileRead(err)
		if errors.As(err, &api) {
			transient = api.StatusCode == 429 || api.StatusCode == 502 || api.StatusCode == 503 || api.StatusCode == 504
		}
		if err == nil || attempt == 3 || ctx.Err() != nil || !transient {
			return r, err
		}
		delay := time.Duration(attempt) * time.Second
		after := ""
		if api != nil {
			after = api.Headers.Get("Retry-After")
		}
		if seconds, e := strconv.ParseInt(after, 10, 32); e == nil {
			delay = max(delay, time.Duration(seconds)*time.Second)
		} else if date, e := http.ParseTime(after); e == nil {
			delay = max(delay, time.Until(date))
		}
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= delay {
			return r, errors.Join(err, context.DeadlineExceeded)
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return r, ctx.Err()
		case <-timer.C:
		}
	}
}

func transientProfileRead(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) {
		return false
	}
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return dns.Timeout() || dns.Temporary()
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ETIMEDOUT)
}
