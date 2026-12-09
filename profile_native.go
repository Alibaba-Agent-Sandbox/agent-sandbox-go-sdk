package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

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
		member := TemplateProfile{TemplateSize: size, CloudName: name, OperationState: "missing"}
		if name == cloudName {
			if !hasCPU || !hasMemory || actualCPU != cpu || actualMemory != mem {
				return nil, 0, errors.New("sandbox: managed template size differs from the cloud configuration")
			}
			index = i
			member.TemplateID = stringField(row, "templateId")
			member.OperationState = "done"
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
	conflicts := map[string]bool{}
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
					conflicts[stringField(row, "name")] = true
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
			if len(conflicts) > 0 {
				progress := pendingMembers(s.members)
				for i := range progress {
					if conflicts[progress[i].CloudName] {
						progress[i].OperationState = "failed"
						progress[i].Error = &TemplateProfileError{Code: Ptr("TemplateIdentityConflict"), Message: "a different template now uses this cloud name"}
					}
				}
				return &TemplateOperationIncomplete{TeamID: team, Endpoint: c.endpoint, CreationTag: s.id, Name: s.name, TemplateID: s.members[0].TemplateID, Members: progress, Cause: errors.New("a different template uses one or more cloud names")}
			}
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
	r.profiles = s.members
	return r, nil
}

func isProfileMetadata(key string) bool {
	return key == profileDefaultMeta || key == profilePhysicalMeta || key == profileNameMeta
}

func writePhysicalTemplate(ctx context.Context, c *Client, p controlRequest) (wireResponse, error) {
	op, _ := native.Lookup(p.action)
	return invokePreviewTemplate(ctx, c.pop, op, p.path, p.query, p.body, true)
}

func (c *Client) createNativeProfiles(ctx context.Context, p controlRequest, sizes []TemplateSize) (wireResponse, error) {
	manifest := manifestFor(sizes)
	tags, _ := p.body["resourceTags"].([]any)
	if len(manifest) > 128 || len(tags) > 18 {
		return wireResponse{}, errors.New("sandbox: multi-size templates allow 18 user tags and a size list of up to 128 characters")
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return wireResponse{}, err
	}
	marker := hex.EncodeToString(nonce[:])
	tags = append(slices.Clone(tags), map[string]any{"tagKey": profileSetTag, "tagValue": marker}, map[string]any{"tagKey": profileSizesTag, "tagValue": manifest})
	team, name := p.path["teamId"], stringField(p.body, "name")
	members := make([]TemplateProfile, len(sizes))
	calls := make([]controlRequest, len(sizes))
	for i, size := range sizes {
		cloudName, err := profileName(name, size, i == 0)
		if err != nil {
			return wireResponse{}, err
		}
		members[i] = TemplateProfile{TemplateSize: size, CloudName: cloudName, OperationState: "pending"}
		call := p
		call.body = maps.Clone(p.body)
		runtime := maps.Clone(obj(p.body["runtimeConfig"]))
		runtime["cpu"], runtime["memorySize"] = int64(size.CPU), size.MemorySize
		call.body["name"], call.body["resourceTags"], call.body["runtimeConfig"] = cloudName, tags, runtime
		if err := validateProfileRequest(call); err != nil {
			return wireResponse{}, err
		}
		calls[i] = call
	}
	if err := c.checkProfileNames(ctx, team, name, members); err != nil {
		return wireResponse{}, err
	}
	partial := &TemplateOperationIncomplete{TeamID: team, Endpoint: c.endpoint, Name: name, CreationTag: marker, Members: members}
	create := func(i int) (wireResponse, error) {
		if err := ctx.Err(); err != nil {
			return wireResponse{}, err
		}
		r, err := writePhysicalTemplate(ctx, c, calls[i])
		if err != nil {
			markNativeFailure(members, i, r, err)
			return r, err
		}
		members[i].TemplateID = stringField(obj(r.Body["template"]), "templateId")
		members[i].OperationState = "done"
		return r, nil
	}
	first, err := create(0)
	if err != nil {
		if members[0].OperationState != "unknown" {
			return first, err
		}
		partial.Cause = err
		return first, partial
	}
	partial.TemplateID = members[0].TemplateID
	// Submit up to three requests together and wait for their receipts. Once a
	// batch fails, later sizes stay pending and their requests are never sent.
	for start := 1; start < len(sizes); start += 3 {
		if err := ctx.Err(); err != nil {
			partial.Cause = err
			break
		}
		end := min(start+3, len(sizes))
		failures := make([]error, end-start)
		var wg sync.WaitGroup
		for i := start; i < end; i++ {
			wg.Go(func() { _, failures[i-start] = create(i) })
		}
		wg.Wait()
		if partial.Cause = errors.Join(failures...); partial.Cause != nil {
			break
		}
	}
	if partial.Cause != nil {
		retainDefault := false
		for n := range members {
			i := (n + 1) % len(members)
			if ctx.Err() != nil || i == 0 && retainDefault {
				break
			}
			switch members[i].OperationState {
			case "unknown":
				retainDefault = true
			case "done":
				call := controlRequest{action: "DeleteTemplate", path: map[string]string{"teamId": team, "templateId": members[i].TemplateID}}
				r, err := writePhysicalTemplate(ctx, c, call)
				if err == nil && stringField(r.Body, "code") != "200" {
					err = &ContractError{Action: call.action, Field: "confirmed delete receipt"}
				}
				if err == nil {
					members[i].CleanupState = "done"
					continue
				}
				retainDefault = true
				members[i].CleanupState, members[i].CleanupError = profileFailure(r, err)
				partial.Cause = errors.Join(partial.Cause, err)
			}
		}
		return first, partial
	}
	obj(first.Body["template"])["name"] = name
	first.profiles = members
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

func profileFailure(r wireResponse, err error) (string, *TemplateProfileError) {
	state := "unknown"
	if definiteProfileRejection(err) {
		state = "failed"
	}
	e := &TemplateProfileError{Message: err.Error()}
	if code, ok := r.errorFields["code"]; ok {
		e.Code = &code
	}
	if id, ok := r.errorFields["request_id"]; ok {
		e.RequestID = &id
	} else if r.Metadata.RequestID != "" {
		e.RequestID = &r.Metadata.RequestID
	}
	var api *APIError
	if errors.As(err, &api) && api.Message != "" {
		e.Message = api.Message
	}
	return state, e
}

func markNativeFailure(members []TemplateProfile, i int, r wireResponse, err error) {
	members[i].OperationState, members[i].Error = profileFailure(r, err)
}

func pendingMembers(members []TemplateProfile) []TemplateProfile {
	progress := slices.Clone(members)
	for i := range progress {
		if progress[i].TemplateID != "" {
			progress[i].OperationState = "pending"
		}
	}
	return progress
}

func (s *nativeTemplateSet) change(ctx context.Context, c *Client, p controlRequest) (wireResponse, error) {
	var r wireResponse
	if s.members[0].TemplateID == "" {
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
	if deleting && slices.ContainsFunc(s.members, func(m TemplateProfile) bool { return m.TemplateID == "" }) {
		if err := s.discover(ctx, c, team, url.Values{}, true); err != nil {
			return r, err
		}
	}
	members := pendingMembers(s.members)
	if !deleting && slices.ContainsFunc(members, func(m TemplateProfile) bool { return m.TemplateID == "" }) {
		return r, &TemplateOperationIncomplete{Members: members, TemplateID: members[0].TemplateID, Cause: errors.New("not all template sizes are visible for this update")}
	}
	var firstResult wireResponse
	incomplete := func(err error) error {
		return &TemplateOperationIncomplete{Members: members, TemplateID: members[0].TemplateID, TeamID: team, Endpoint: c.endpoint, Name: s.name, CreationTag: s.id, Cause: err}
	}
	for n := range members {
		i := n
		if deleting {
			i = (n + 1) % len(members)
		}
		m := members[i]
		if m.TemplateID == "" {
			continue
		}
		if deleting && i == 0 && slices.ContainsFunc(members, func(m TemplateProfile) bool { return m.TemplateID == "" }) {
			return r, incomplete(errors.New("missing sizes have no confirmed deletion receipt; the default template was retained"))
		}
		if err := ctx.Err(); err != nil {
			return r, incomplete(err)
		}
		// The list and seed detail already established the Team, creation tags
		// and immutable ID. A write names that exact ID, never a replacement.
		p.path = map[string]string{"teamId": team, "templateId": m.TemplateID}
		var err error
		r, err = writePhysicalTemplate(ctx, c, p)
		if err == nil && deleting && stringField(r.Body, "code") != "200" {
			err = &ContractError{Action: p.action, Field: "confirmed delete receipt"}
		}
		if err != nil {
			markNativeFailure(members, i, r, err)
			return r, incomplete(err)
		}
		members[i].OperationState = "done"
		if i == 0 {
			firstResult = r
		}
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
	case "CreateTemplate":
		tags, _ := p.body["resourceTags"].([]any)
		if err := checkUserProfileTags(tags); err != nil {
			return r, true, err
		}
		conf := obj(p.body["runtimeConfig"])
		if p.body["templateType"] == "layer" || conf["cpu"] == nil || conf["memorySize"] == nil {
			return r, false, nil
		}
		r, err = c.createTemplateProfiles(ctx, p)
	case "ListTemplates":
		r, err = c.templateProfilePage(ctx, p)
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
			break
		}
		if set == nil {
			if p.action == "UpdateTemplate" && row["templateType"] == "layer" {
				err = &UnsupportedError{p.action, "Layer templates cannot be updated"}
			} else if p.action != "GetTemplate" {
				r, err = writePhysicalTemplate(ctx, c, p)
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
	case "ListSandboxes":
		r, err = c.nativeProfileSandboxes(ctx, p)
	default:
		return r, false, nil
	}
	return r, true, err
}
