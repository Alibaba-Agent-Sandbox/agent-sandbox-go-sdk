package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/native"
)

const (
	profileSetTag       = "abx-profile-set"
	profileSizesTag     = "abx-profile-sizes"
	profileDefaultMeta  = "abx:profile-default"
	profilePhysicalMeta = "abx:profile-physical"
	profileNameMeta     = "abx:profile-name"
)

var nativeSetID = regexp.MustCompile(`^[0-9a-f]{32}$`)

type nativeTemplateSet struct {
	id, name, manifest string
	members            []TemplateProfile // default first, then in ascending size order
	rows               []map[string]any
}

func manifestFor(sizes []TemplateSize) string {
	parts := make([]string, len(sizes))
	for i, s := range sizes {
		parts[i] = strings.Replace(s.String(), "/", "x", 1)
	}
	return strings.Join(parts, ".")
}

func profileTags(row map[string]any) (id, manifest string, user []any, err error) {
	tags, _ := row["resourceTags"].([]any)
	for _, raw := range tags {
		t := obj(raw)
		var dst *string
		switch t["tagKey"] {
		case profileSetTag:
			dst = &id
		case profileSizesTag:
			dst = &manifest
		default:
			user = append(user, raw)
			continue
		}
		value := stringField(t, "tagValue")
		if *dst != "" || value == "" {
			return "", "", nil, errors.New("sandbox: invalid template profile tags")
		}
		*dst = value
	}
	if (id != "" || manifest != "") && (!nativeSetID.MatchString(id) || manifest == "" || len(manifest) > 128) {
		err = errors.New("sandbox: invalid template profile identification or size list")
	}
	return
}

func nativeMember(row map[string]any) (*nativeTemplateSet, int, error) {
	id, manifest, _, err := profileTags(row)
	if err != nil || id == "" {
		return nil, 0, err
	}
	cloudName := stringField(row, "name")
	match := physicalProfileName.FindStringSubmatch(cloudName)
	if row["templateType"] != "default" || len(match) == 0 {
		return nil, 0, errors.New("sandbox: tagged template has an unexpected type or name")
	}
	set := &nativeTemplateSet{id: id, name: match[1], manifest: manifest}
	runtime := obj(row["runtimeConfig"])
	actualCPU, hasCPU := wholeProfileCPU(runtime["cpu"])
	actualMemory, hasMemory := numberAsInt(runtime["memorySize"])
	seen := map[TemplateSize]bool{}
	index := -1
	for i, spec := range strings.Split(manifest, ".") {
		c, m, ok := strings.Cut(spec, "x")
		cpu, ec := strconv.ParseInt(c, 10, 64)
		mem, em := strconv.ParseInt(m, 10, 32)
		size := TemplateSize{float32(cpu), int32(mem)}
		if !ok || ec != nil || em != nil || cpu <= 0 || int64(size.CPU) != cpu || mem <= 0 || seen[size] || strings.Replace(size.String(), "/", "x", 1) != spec {
			return nil, 0, errors.New("sandbox: invalid sizes on managed template")
		}
		if i > 1 {
			prev := set.members[i-1].TemplateSize
			if prev.CPU > size.CPU || prev.CPU == size.CPU && prev.MemorySize > size.MemorySize {
				return nil, 0, errors.New("sandbox: template sizes are not in canonical order")
			}
		}
		seen[size] = true
		name, err := profileName(set.name, size, i == 0)
		if err != nil {
			return nil, 0, err
		}
		member := TemplateProfile{TemplateSize: size, OperationState: "missing", unavailable: true}
		if name == cloudName {
			if !hasCPU || !hasMemory || actualCPU != cpu || actualMemory != mem {
				return nil, 0, errors.New("sandbox: managed template size differs from the cloud configuration")
			}
			index = i
			member.TemplateID = stringField(row, "templateId")
			member.OperationState, member.unavailable = "done", false
			if status := obj(row["status"]); status != nil {
				member.Status, err = decodeTemplateStatus(status)
				if err != nil {
					return nil, 0, err
				}
			}
		}
		set.members = append(set.members, member)
		set.rows = append(set.rows, nil)
	}
	if index == -1 {
		return nil, 0, errors.New("sandbox: template is outside its declared sizes")
	}
	set.rows[index] = row
	return set, index, nil
}

// Look up only templates carrying the same creation marker. A matching physical
// name alone cannot authorize a write to a different template.
func (c *Client) nativeTemplateSet(ctx context.Context, team string, seed map[string]any) (*nativeTemplateSet, error) {
	set, _, err := nativeMember(seed)
	if err != nil || set == nil {
		return set, err
	}
	query := url.Values{"resourceTags": {fmt.Sprintf(`[{"tagKey":"%s","tagValue":"%s"}]`, profileSetTag, set.id)}}
	return set, set.discover(ctx, c, team, query, false)
}

func (s *nativeTemplateSet) discover(ctx context.Context, c *Client, team string, query url.Values, checkConflicts bool) error {
	query.Set("maxResults", "100")
	p := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: query}
	names := map[string]bool{}
	for i, m := range s.members {
		name, _ := profileName(s.name, m.TemplateSize, i == 0)
		names[name] = true
	}
	seen := map[string]bool{}
	for {
		r, err := p.profileRead(ctx, c)
		if err != nil {
			return err
		}
		for _, raw := range r.Body["templates"].([]any) {
			row := obj(raw)
			sameName := names[stringField(row, "name")]
			id, _, _, err := profileTags(row)
			if !sameName && id != s.id {
				continue
			}
			if err != nil {
				return err
			}
			if id != s.id {
				if checkConflicts {
					return errors.New("sandbox: a physical template name belongs to a different creation")
				}
				continue
			}
			other, i, err := nativeMember(row)
			if err != nil {
				return err
			}
			if s.name != other.name || s.manifest != other.manifest || (s.rows[i] != nil && s.members[i].TemplateID != other.members[i].TemplateID) {
				return errors.New("sandbox: conflicting members for this template; check their original IDs")
			}
			if s.rows[i] == nil {
				s.members[i], s.rows[i] = other.members[i], row
			}
		}
		token := stringField(r.Body, "nextToken")
		if token == "" {
			return nil
		}
		if seen[token] {
			return &ContractError{Action: p.action, Field: "nextToken"}
		}
		seen[token] = true
		query.Set("nextToken", token)
	}
}

func (s *nativeTemplateSet) allTags(filters []map[string]string) bool {
	for _, row := range s.rows {
		if row == nil {
			return false
		}
		tags, _ := row["resourceTags"].([]any)
		if !matchesProfileTags(tags, filters) {
			return false
		}
	}
	return true
}

func (s *nativeTemplateSet) project(r wireResponse) (wireResponse, error) {
	if s.rows[0] == nil {
		return r, &TemplateOperationIncomplete{Members: s.members, Cause: errors.New("default template is not visible")}
	}
	row := maps.Clone(s.rows[0])
	_, _, user, _ := profileTags(row)
	if user == nil {
		user = []any{}
	}
	row["name"], row["resourceTags"] = s.name, user
	r.Body["template"] = row
	rid := s.members[0].TemplateID
	r.profiles = map[string][]TemplateProfile{rid: s.members}
	state := "active"
	for _, m := range s.members {
		if m.unavailable {
			state = "incomplete"
			break
		}
	}
	r.management = map[string]*TemplateManagement{rid: {State: state}}
	return r, nil
}

func isProfileMetadata(key string) bool {
	return key == profileDefaultMeta || key == profilePhysicalMeta || key == profileNameMeta
}

func writePhysicalTemplate(ctx context.Context, c *Client, p controlRequest) (wireResponse, error) {
	op, _ := native.Lookup(p.action)
	return invokePreviewTemplate(ctx, c.pop, op, p.path, p.query, p.body, nil, true)
}

func (c *Client) createNativeProfiles(ctx context.Context, p controlRequest, sizes []TemplateSize, members []profileMember) (wireResponse, error) {
	if _, ok := p.body["clientToken"]; ok {
		return wireResponse{}, &UnsupportedError{Action: p.action, Reason: "the regional template API does not accept ClientToken"}
	}
	manifest := manifestFor(sizes)
	tags, _ := p.body["resourceTags"].([]any)
	if err := checkUserProfileTags(tags); err != nil {
		return wireResponse{}, err
	}
	if len(manifest) > 128 || len(tags) > 18 {
		return wireResponse{}, errors.New("sandbox: multi-size templates allow 18 user tags and a size list of up to 128 characters")
	}
	id, err := profileIdentifier()
	if err != nil {
		return wireResponse{}, err
	}
	marker := strings.ReplaceAll(id, "-", "")
	req := maps.Clone(p.body)
	req["resourceTags"] = append(slices.Clone(tags), map[string]any{"tagKey": profileSetTag, "tagValue": marker}, map[string]any{"tagKey": profileSizesTag, "tagValue": manifest})
	team, name := p.path["teamId"], stringField(req, "name")
	f := &profileFamily{Name: name, Operation: "create", Members: members, Request: req}
	for i := range f.Members {
		f.Members[i].OperationState = "pending"
		if err := validateProfileRequest(physicalMemberRequest(team, f, f.Members[i])); err != nil {
			return wireResponse{}, err
		}
	}
	if err := c.checkProfileNames(ctx, team, name, members); err != nil {
		return wireResponse{}, err
	}
	var first wireResponse
	for i, m := range f.Members {
		r, err := writePhysicalTemplate(ctx, c, physicalMemberRequest(team, f, m))
		if err != nil {
			return r, nativePartial(profileViews(f), i, r, err)
		}
		f.Members[i].TemplateID = stringField(obj(r.Body["template"]), "templateId")
		f.Members[i].OperationState = "done"
		if i == 0 {
			first = r
		}
	}
	obj(first.Body["template"])["name"] = name
	return first, nil
}

func checkUserProfileTags(tags []any) error {
	for _, v := range tags {
		switch obj(v)["tagKey"] {
		case profileSetTag, profileSizesTag:
			return errors.New("sandbox: reserved template profile tag")
		}
	}
	return nil
}

func nativePartial(members []TemplateProfile, i int, r wireResponse, err error) error {
	markNativeFailure(members, i, r, err)
	return &TemplateOperationIncomplete{Cause: err, Members: members, TemplateID: members[0].TemplateID}
}

func markNativeFailure(members []TemplateProfile, i int, r wireResponse, err error) {
	members[i].OperationState = "unknown"
	if definiteProfileRejection(err) {
		members[i].OperationState = "failed"
	}
	if code := r.errorFields["code"]; code != "" {
		members[i].Error = &TemplateProfileError{Code: Ptr(code), RequestID: Ptr(r.errorFields["request_id"])}
	}
}

func pendingMembers(members []TemplateProfile) []TemplateProfile {
	progress := slices.Clone(members)
	for i := range progress {
		if !progress[i].unavailable {
			progress[i].OperationState = "pending"
		}
	}
	return progress
}

func (s *nativeTemplateSet) change(ctx context.Context, c *Client, p controlRequest) (wireResponse, error) {
	var r wireResponse
	if s.members[0].unavailable {
		return r, &TemplateOperationIncomplete{Members: s.members, Cause: errors.New("the default physical template is unavailable")}
	}
	team := p.path["teamId"]
	deleting := p.action == "DeleteTemplate"
	if !deleting {
		if rt, ok := p.body["runtimeConfig"]; ok && (rt == nil || keyPresent(obj(rt), "cpu") || keyPresent(obj(rt), "memorySize")) {
			return r, errors.New("sandbox: cannot change the CPU or memory of managed template sizes")
		}
	}
	// A successful unfiltered Team scan can recover members not yet indexed by
	// their tag. A same-name replacement never proves that a missing member
	// belongs to this operation.
	if deleting && slices.ContainsFunc(s.members, func(m TemplateProfile) bool { return m.unavailable }) {
		if err := s.discover(ctx, c, team, url.Values{}, true); err != nil {
			return r, &TemplateOperationIncomplete{Members: pendingMembers(s.members), TemplateID: s.members[0].TemplateID, Cause: err}
		}
	}
	members := pendingMembers(s.members)
	if !deleting && slices.ContainsFunc(members, func(m TemplateProfile) bool { return m.unavailable }) {
		return r, &TemplateOperationIncomplete{Members: members, TemplateID: members[0].TemplateID, Cause: errors.New("not all template sizes are visible for this update")}
	}
	var firstResult wireResponse
	var failure error
	for n := range members {
		i := n
		if deleting {
			i = (n + 1) % len(members)
			if i == 0 && failure != nil {
				break
			}
		}
		m := members[i]
		if m.unavailable {
			continue
		}
		p.path = map[string]string{"teamId": team, "templateId": m.TemplateID}
		read := controlRequest{action: "GetTemplate", path: p.path}
		current, err := read.profileRead(ctx, c)
		if err != nil {
			return r, &TemplateOperationIncomplete{Members: members, TemplateID: members[0].TemplateID, Cause: err}
		}
		found, idx, err := nativeMember(obj(current.Body["template"]))
		if err != nil || found == nil || found.id != s.id || found.name != s.name || found.manifest != s.manifest || idx != i {
			return r, &TemplateOperationIncomplete{Members: members, TemplateID: members[0].TemplateID, Cause: errors.New("template identity or size changed before write")}
		}
		r, err = writePhysicalTemplate(ctx, c, p)
		if err == nil && deleting && stringField(r.Body, "code") != "200" {
			err = &ContractError{Action: p.action, Field: "confirmed delete receipt"}
		}
		if err != nil {
			markNativeFailure(members, i, r, err)
			failure = errors.Join(failure, err)
			var api *APIError
			if members[i].OperationState == "unknown" || errors.As(err, &api) && (api.StatusCode == 401 || api.StatusCode == 403 || api.StatusCode == 429) {
				break
			}
			continue
		}
		if i == 0 {
			firstResult = r
		}
		members[i].OperationState = "done"
	}
	if failure != nil {
		return r, &TemplateOperationIncomplete{Members: members, TemplateID: members[0].TemplateID, Cause: failure}
	}
	if !deleting {
		firstResult.Body["template"] = map[string]any{"templateId": s.members[0].TemplateID, "name": s.name}
	}
	return firstResult, nil
}

func (c *Client) nativeProfileControl(ctx context.Context, p controlRequest) (wireResponse, bool, error) {
	var r wireResponse
	var err error
	team := p.path["teamId"]
	switch p.action {
	case "ListTemplates":
		var filters []map[string]string
		if tags := p.query.Get("resourceTags"); tags != "" {
			if err := json.Unmarshal([]byte(tags), &filters); err != nil {
				return r, true, err
			}
		}
		r, err = profilePage(ctx, c, p, "templates", func(rows []any, _ wireResponse) ([]any, error) {
			out := make([]any, 0, len(rows))
			for _, raw := range rows {
				row := obj(raw)
				set, i, err := nativeMember(row)
				if err != nil {
					return nil, err
				}
				if set != nil {
					if i != 0 {
						continue
					}
					if len(filters) > 0 {
						set, err = c.nativeTemplateSet(ctx, team, row)
						if err != nil {
							return nil, err
						}
						if !set.allTags(filters) {
							continue
						}
					}
					_, _, tags, _ := profileTags(row)
					if tags == nil {
						tags = []any{}
					}
					row["name"], row["resourceTags"] = set.name, tags
				}
				out = append(out, row)
			}
			return out, nil
		})
	case "GetTemplate", "UpdateTemplate", "DeleteTemplate":
		if p.action == "UpdateTemplate" {
			if err := validateProfileRequest(p); err != nil {
				return r, true, err
			}
		}
		read := controlRequest{action: "GetTemplate", path: p.path}
		r, err = read.profileRead(ctx, c)
		if err != nil {
			break
		}
		row := obj(r.Body["template"])
		var set *nativeTemplateSet
		set, err = c.nativeTemplateSet(ctx, team, row)
		if err != nil {
			if set != nil && p.action != "GetTemplate" {
				err = &TemplateOperationIncomplete{TemplateID: set.members[0].TemplateID, Members: pendingMembers(set.members), Cause: err}
			}
			break
		}
		if set == nil {
			if p.action != "GetTemplate" {
				if err = c.guardUncertainProfile(ctx, team, stringField(row, "templateId"), stringField(row, "name")); err == nil {
					if p.action == "UpdateTemplate" && row["templateType"] == "layer" {
						err = &UnsupportedError{p.action, "Layer templates cannot be updated"}
					} else {
						r, err = writePhysicalTemplate(ctx, c, p)
					}
				}
			}
			break
		}
		if p.action == "GetTemplate" {
			if def := set.members[0].TemplateID; def != "" && def != stringField(row, "templateId") {
				read.path = map[string]string{"teamId": team, "templateId": def}
				r, err = read.profileRead(ctx, c)
				if err != nil {
					break
				}
				full := obj(r.Body["template"])
				found, i, e := nativeMember(full)
				if e != nil || found == nil || i != 0 || found.id != set.id || found.name != set.name || found.manifest != set.manifest {
					err = errors.New("sandbox: default template membership changed")
					break
				}
				set.rows[0] = full
				set.members[0] = found.members[0]
			}
			r, err = set.project(r)
		} else {
			r, err = set.change(ctx, c, p)
		}
	case "CreateSandbox":
		r, err = c.nativeProfileLaunch(ctx, p)
	case "GetSandbox", "ConnectSandbox":
		r, err = p.physical(ctx, c)
		if err == nil {
			row := obj(r.Body["sandbox"])
			cache := map[string]*nativeTemplateSet{}
			known := c.verifyNativeSource(ctx, team, row, cache)
			if p.action == "ConnectSandbox" && !known && !completeNativeMetadata(row) && physicalProfileName.MatchString(stringField(row, "templateId")) {
				detail, e := (controlRequest{action: "GetSandbox", path: p.path}).physical(ctx, c)
				if e == nil {
					source := obj(detail.Body["sandbox"])
					if stringField(source, "templateId") == stringField(row, "templateId") && c.verifyNativeSource(ctx, team, source, cache) {
						row["templateId"], row["templateName"] = source["templateId"], source["templateName"]
					}
				}
			}
		}
	case "ListSandboxes":
		r, err = c.nativeProfileSandboxes(ctx, p)
	default:
		return r, false, nil
	}
	return r, true, err
}

// A unique ordinary template from ListTemplates can be launched by name with
// ListTemplates permission alone. Only a managed source or size selection
// needs the detailed membership and readiness checks on GetTemplate.
func (c *Client) lookupNativeName(ctx context.Context, team, name string) (string, bool, error) {
	if name == "" || strings.Contains(name, "/") {
		return "", false, errors.New("sandbox: invalid template name")
	}
	page := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: url.Values{"maxResults": {"100"}}}
	var id string
	var managed bool
	seen := map[string]bool{}
	for {
		r, err := page.profileRead(ctx, c)
		if err != nil {
			return "", false, err
		}
		for _, v := range r.Body["templates"].([]any) {
			row := obj(v)
			if row["templateType"] != "default" {
				continue
			}
			actual := stringField(row, "name")
			match := physicalProfileName.FindStringSubmatch(actual)
			if actual != name && (len(match) == 0 || match[1] != name) {
				continue
			}
			set, i, err := nativeMember(row)
			if err != nil {
				return "", false, err
			}
			if set != nil {
				if i != 0 {
					continue
				}
				actual = set.name
			}
			if actual != name {
				continue
			}
			candidate := stringField(row, "templateId")
			if id != "" && candidate != id {
				return "", false, errors.New("sandbox: template name matches multiple templates")
			}
			id, managed = candidate, set != nil
		}
		token := stringField(r.Body, "nextToken")
		if token == "" {
			break
		}
		if seen[token] {
			return "", false, &ContractError{Action: page.action, Field: "nextToken"}
		}
		seen[token] = true
		page.query.Set("nextToken", token)
	}
	if err := validateTemplateID(id); err != nil {
		return "", false, fmt.Errorf("sandbox: no unique ordinary template for this name: %w", err)
	}
	return id, managed, nil
}

func (c *Client) nativeProfileLaunch(ctx context.Context, p controlRequest) (wireResponse, error) {
	team := p.path["teamId"]
	id, name := stringField(p.body, "templateId"), stringField(p.body, "templateName")
	explicit := p.profileCPU != nil || p.profileMemory != nil
	if err := validateSelector(p.profileCPU, p.profileMemory); err != nil {
		return wireResponse{}, err
	}
	if c.keyTeam != "" && c.keyTeam != team {
		return wireResponse{}, errors.New("sandbox: Team must match the configured credential")
	}
	if p.body["snapshotName"] != nil || p.body["snapshotId"] != nil {
		if explicit {
			return wireResponse{}, &UnsupportedError{p.action, "snapshot recovery does not accept CPU or MemorySize"}
		}
		return p.physical(ctx, c)
	}
	if name == "" && !explicit && id == "base" {
		return p.physical(ctx, c)
	}
	if name != "" {
		var managed bool
		var err error
		id, managed, err = c.lookupNativeName(ctx, team, name)
		if err != nil {
			return wireResponse{}, err
		}
		p.body = maps.Clone(p.body)
		delete(p.body, "templateName")
		p.body["templateId"] = id
		if !managed && !explicit {
			return p.physical(ctx, c)
		}
	}
	if err := validateTemplateID(id); err != nil {
		return wireResponse{}, err
	}
	read := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": team, "templateId": id}}
	detail, err := read.profileRead(ctx, c)
	if err != nil {
		var api *APIError
		hasAPIError := errors.As(err, &api)
		unknownTemplate := hasAPIError && api.StatusCode == 404 && api.Code == "TemplateNotFound"
		keyFallback := c.apiKey != "" && (errors.Is(err, errRAMCredential) || hasAPIError && (api.StatusCode == 401 || api.StatusCode == 403))
		if !explicit && name == "" && (unknownTemplate || keyFallback) {
			return p.physical(ctx, c)
		}
		return wireResponse{}, err
	}
	set, err := c.nativeTemplateSet(ctx, team, obj(detail.Body["template"]))
	if err != nil {
		return wireResponse{}, err
	}
	p.body = maps.Clone(p.body)
	delete(p.body, "templateName")
	p.body["templateId"] = id
	if set == nil {
		if obj(detail.Body["template"])["templateType"] != "default" {
			return wireResponse{}, &UnsupportedError{p.action, "launch requires an ordinary template"}
		}
		if explicit {
			if physicalProfileName.MatchString(stringField(obj(detail.Body["template"]), "name")) {
				return wireResponse{}, &UnsupportedError{p.action, "membership of this unmarked template cannot be verified"}
			}
			runtime := obj(obj(detail.Body["template"])["runtimeConfig"])
			cpu, cok := wholeProfileCPU(runtime["cpu"])
			mem, mok := numberAsInt(runtime["memorySize"])
			if p.profileCPU != nil && (!cok || *p.profileCPU != float32(cpu)) || p.profileMemory != nil && (!mok || *p.profileMemory != int32(mem)) {
				return wireResponse{}, fmt.Errorf("sandbox: requested size does not match the fixed template; available (vCPU/MB): %d/%d", cpu, mem)
			}
		}
		return p.physical(ctx, c)
	}
	for _, m := range set.members {
		if m.unavailable || m.Status == nil || m.Status.State != "ready" {
			return wireResponse{}, fmt.Errorf("sandbox: template size %s is missing or not ready", m.TemplateSize)
		}
	}
	chosen, err := selectTemplateProfile(set.members, p.profileCPU, p.profileMemory)
	if err != nil {
		return wireResponse{}, err
	}
	p.body["templateId"] = chosen.TemplateID
	meta := maps.Clone(obj(p.body["metadata"]))
	for k := range meta {
		if isProfileMetadata(k) {
			return wireResponse{}, errors.New("sandbox: reserved template profile metadata key")
		}
	}
	if meta == nil {
		meta = map[string]any{}
	}
	meta[profileDefaultMeta], meta[profilePhysicalMeta], meta[profileNameMeta] = set.members[0].TemplateID, chosen.TemplateID, set.name
	p.body["metadata"] = meta
	submitted := false
	p.beforeSandboxSend = func() error { submitted = true; return nil }
	r, err := p.physical(ctx, c)
	if err != nil {
		if !submitted || definiteProfileRejection(err) {
			return r, err
		}
		var malformed *ContractError
		if errors.As(err, &malformed) && malformed.SandboxID != "" {
			return r, err
		}
		return r, &TemplateOperationIncomplete{Cause: err, TemplateID: chosen.TemplateID}
	}
	row := obj(r.Body["sandbox"])
	physical := set.rowFor(chosen.TemplateID)
	if raw := stringField(row, "templateId"); raw != chosen.TemplateID && raw != stringField(physical, "name") {
		return r, &TemplateOperationIncomplete{Cause: errors.New("sandbox response reports a different template"), SandboxID: stringField(row, "sandboxId"), TemplateID: chosen.TemplateID}
	}
	set.projectSource(row)
	row["templateId"], row["templateName"] = set.members[0].TemplateID, set.name
	return r, nil
}

func (s *nativeTemplateSet) rowFor(id string) map[string]any {
	for i, m := range s.members {
		if m.TemplateID == id {
			return s.rows[i]
		}
	}
	return nil
}

func completeNativeMetadata(row map[string]any) bool {
	meta := obj(row["metadata"])
	return stringField(meta, profilePhysicalMeta) != "" && stringField(meta, profileDefaultMeta) != "" && logicalName.MatchString(stringField(meta, profileNameMeta))
}

// The metadata supplied to the E2B creation API can also be written by other
// clients. Verify it against the identified physical cloud template and its set.
func (s *nativeTemplateSet) projectSource(row map[string]any) bool {
	meta := obj(row["metadata"])
	physical := stringField(meta, profilePhysicalMeta)
	if physical == "" || s.members[0].TemplateID == "" || stringField(meta, profileDefaultMeta) != s.members[0].TemplateID || stringField(meta, profileNameMeta) != s.name {
		return false
	}
	member := s.rowFor(physical)
	if member == nil {
		return false
	}
	raw := stringField(row, "templateId")
	if raw != physical && raw != stringField(member, "name") {
		return false
	}
	for _, key := range []string{profileDefaultMeta, profilePhysicalMeta, profileNameMeta} {
		delete(meta, key)
	}
	row["templateId"], row["templateName"] = s.members[0].TemplateID, s.name
	return true
}

func (c *Client) verifyNativeSource(ctx context.Context, team string, row map[string]any, cache map[string]*nativeTemplateSet) bool {
	meta := obj(row["metadata"])
	physical := stringField(meta, profilePhysicalMeta)
	if !completeNativeMetadata(row) {
		return false
	}
	set, cached := cache[physical]
	if !cached {
		read := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": team, "templateId": physical}}
		detail, err := read.profileRead(ctx, c)
		if err == nil {
			set, err = c.nativeTemplateSet(ctx, team, obj(detail.Body["template"]))
		}
		if err != nil {
			set = nil
		}
		cache[physical] = set
		if set != nil {
			for _, m := range set.members {
				if m.TemplateID != "" {
					cache[m.TemplateID] = set
				}
			}
		}
	}
	return set != nil && set.projectSource(row)
}

func (c *Client) nativeProfileSandboxes(ctx context.Context, p controlRequest) (wireResponse, error) {
	requested := p.query.Get("templateId")
	if requested == "" {
		r, err := p.profileRead(ctx, c)
		if err != nil {
			return r, err
		}
		cache := map[string]*nativeTemplateSet{}
		for _, v := range r.Body["sandboxes"].([]any) {
			c.verifyNativeSource(ctx, p.path["teamId"], obj(v), cache)
		}
		return r, nil
	}
	q := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": p.path["teamId"], "templateId": requested}}
	detail, err := q.profileRead(ctx, c)
	if err != nil {
		return wireResponse{}, err
	}
	set, err := c.nativeTemplateSet(ctx, p.path["teamId"], obj(detail.Body["template"]))
	if err != nil {
		return wireResponse{}, err
	}
	if set == nil || set.members[0].TemplateID == "" {
		return wireResponse{}, &UnsupportedError{p.action, "the service cannot reliably filter by this template ID"}
	}
	p.query = maps.Clone(p.query)
	p.query.Del("templateId")
	r, err := p.profileRead(ctx, c)
	if err != nil {
		return r, err
	}
	rows := r.Body["sandboxes"].([]any)
	matched := make([]any, 0, len(rows))
	for _, raw := range rows {
		row := obj(raw)
		physical := stringField(row, "templateId")
		if set.projectSource(row) {
			matched = append(matched, row)
			continue
		}
		for i, m := range set.members {
			if physical == "" || (m.TemplateID != "" && physical == m.TemplateID) || (set.rows[i] != nil && stringField(set.rows[i], "name") == physical) {
				return r, &UnsupportedError{p.action, "cannot verify the origin of an instance for this template filter"}
			}
		}
	}
	r.Body["sandboxes"] = matched
	return r, nil
}
