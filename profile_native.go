package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/native"
)

const (
	profileSetTag   = "abx-profile-set"
	profileSizesTag = "abx-profile-sizes"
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
		parts[i] = s.encoded("x")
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
	if (id != "" || manifest != "") && (!nativeSetID.MatchString(id) || manifest == "") {
		err = errors.New("sandbox: invalid template profile identification or size list")
	}
	return
}

func nativeMember(row map[string]any) (*nativeTemplateSet, int, error) {
	return nativeMemberAt(row, "GetTemplate", "$.template")
}

func (p controlRequest) listedMember(r wireResponse, row map[string]any, index int) (*nativeTemplateSet, int, error) {
	set, i, err := nativeMemberAt(row, p.action, fmt.Sprintf("$.templates[%d]", index))
	return set, i, p.receiptError(r, err)
}

func hasProfileMarker(row map[string]any) bool {
	// A user tag with the same key is insufficient to claim ownership.
	tags, _ := row["resourceTags"].([]any)
	return row["templateType"] == "default" && slices.ContainsFunc(tags, func(raw any) bool {
		tag := obj(raw)
		return tag["tagKey"] == profileSetTag && nativeSetID.MatchString(stringField(tag, "tagValue"))
	})
}

func hasValidProfileTags(row map[string]any) bool {
	if !hasProfileMarker(row) {
		return false
	}
	id, manifest, _, err := profileTags(row)
	if err != nil || id == "" || manifest == "" {
		return false
	}
	seen := map[TemplateSize]bool{}
	var prev TemplateSize
	for i, spec := range strings.Split(manifest, ".") {
		c, m, ok := strings.Cut(spec, "x")
		var size TemplateSize
		ec := json.Unmarshal([]byte(strings.Replace(c, "p", ".", 1)), &size.CPU)
		mem, em := strconv.ParseInt(m, 10, 32)
		size.MemorySize = int32(mem)
		if !ok || ec != nil || em != nil || seen[size] || size.encoded("x") != spec {
			return false
		}
		if i > 1 && (prev.CPU > size.CPU || prev.CPU == size.CPU && prev.MemorySize > size.MemorySize) {
			return false
		}
		seen[size] = true
		prev = size
	}
	return true
}

func nativeMemberAt(row map[string]any, action, path string) (*nativeTemplateSet, int, error) {
	invalid := func(field string) error { return &ContractError{Action: action, Field: path + "." + field} }
	cloudName := stringField(row, "name")
	match := physicalProfileName.FindStringSubmatch(cloudName)
	if len(match) == 0 || !hasProfileMarker(row) {
		return nil, 0, nil
	}
	id, manifest, _, err := profileTags(row)
	if err != nil || id == "" {
		return nil, 0, invalid("resourceTags")
	}
	set := &nativeTemplateSet{id: id, name: match[1], manifest: manifest}
	runtime := obj(row["runtimeConfig"])
	actualMemory, hasMemory := numberAsInt(runtime["memorySize"])
	seen := map[TemplateSize]bool{}
	index := -1
	for i, spec := range strings.Split(manifest, ".") {
		c, m, ok := strings.Cut(spec, "x")
		var size TemplateSize
		ec := json.Unmarshal([]byte(strings.Replace(c, "p", ".", 1)), &size.CPU)
		mem, em := strconv.ParseInt(m, 10, 32)
		size.MemorySize = int32(mem)
		if !ok || ec != nil || em != nil || seen[size] || size.encoded("x") != spec {
			return nil, 0, invalid("resourceTags")
		}
		if i > 1 {
			prev := set.members[i-1].TemplateSize
			if prev.CPU > size.CPU || prev.CPU == size.CPU && prev.MemorySize > size.MemorySize {
				return nil, 0, invalid("resourceTags")
			}
		}
		seen[size] = true
		name := profileName(set.name, size, i == 0)
		member := TemplateProfile{TemplateSize: size, CloudName: name}
		if name == cloudName {
			if !hasMemory || !size.matchesCPU(fmt.Sprint(runtime["cpu"])) || actualMemory != mem {
				return nil, 0, invalid("runtimeConfig")
			}
			index = i
			member.TemplateID = stringField(row, "templateId")
			if status := obj(row["status"]); status != nil {
				member.Status, err = decodeTemplateStatus(status)
				if err != nil {
					return nil, 0, invalid("status")
				}
			}
		}
		set.members = append(set.members, member)
		set.rows = append(set.rows, nil)
	}
	if index == -1 {
		return nil, 0, invalid("name")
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
	return set, set.discover(ctx, c, team, false, false)
}

func (s *nativeTemplateSet) discover(ctx context.Context, c *Client, team string, checkConflicts, displayOnly bool, selectedNames ...string) error {
	if len(s.members) == 1 {
		return nil
	}
	query := url.Values{"maxResults": {"100"}}
	if !checkConflicts {
		query.Set("resourceTags", fmt.Sprintf(`[{"tagKey":"%s","tagValue":"%s"}]`, profileSetTag, s.id))
	}
	p := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: query}
	names := map[string]bool{}
	namesByID := map[string]string{}
	conflicts := map[string]bool{}
	for _, m := range s.members {
		names[m.CloudName] = true
		if m.TemplateID != "" {
			namesByID[m.TemplateID] = m.CloudName
		}
	}
	seen := map[string]bool{}
	for {
		r, err := p.profileRead(ctx, c)
		if err != nil {
			return err
		}
		for index, raw := range r.Body["templates"].([]any) {
			row := obj(raw)
			name := stringField(row, "name")
			if len(selectedNames) > 0 && !slices.Contains(selectedNames, name) {
				// An unselected size may drift, but cannot share a selected ID.
				memberID := stringField(row, "templateId")
				if !slices.Contains(selectedNames, namesByID[memberID]) {
					namesByID[memberID] = name
					continue
				}
			}
			sameName := names[name]
			id, _, _, err := profileTags(row)
			if !sameName && id != s.id {
				continue
			}
			if err != nil {
				if displayOnly {
					continue
				}
				return resourceContract(p.action, fmt.Sprintf("$.templates[%d].resourceTags", index), r)
			}
			if id != s.id {
				if len(selectedNames) > 0 {
					return errors.New("sandbox: conflicting members for this template")
				}
				if checkConflicts {
					conflicts[stringField(row, "name")] = true
				}
				continue
			}
			if len(selectedNames) == 0 || slices.Contains(selectedNames, name) {
				row, err = c.selectionCandidate(ctx, team, row, s.rows)
				if err != nil {
					var api *APIError
					if displayOnly && errors.As(err, &api) && api.StatusCode == http.StatusNotFound {
						continue
					}
					return err
				}
			}
			other, i, err := p.listedMember(r, row, index)
			if err != nil {
				if displayOnly {
					continue
				}
				return err
			}
			if displayOnly && (other == nil || s.name != other.name || s.manifest != other.manifest) {
				continue
			}
			if other == nil {
				return resourceContract(p.action, fmt.Sprintf("$.templates[%d].name", index), r)
			}
			if s.name != other.name || s.manifest != other.manifest || (s.rows[i] != nil && s.members[i].TemplateID != other.members[i].TemplateID) {
				return errors.New("sandbox: conflicting members for this template; check their original IDs")
			}
			memberID := other.members[i].TemplateID
			if old := namesByID[memberID]; old != "" && old != name {
				return errors.New("sandbox: one physical template ID identifies multiple sizes")
			}
			namesByID[memberID] = name
			if s.rows[i] == nil {
				s.members[i], s.rows[i] = other.members[i], row
			}
		}
		token := stringField(r.Body, "nextToken")
		if token == "" {
			if len(conflicts) > 0 {
				return profileOperationError(s.members, errors.New("a different template uses one or more cloud names"))
			}
			return nil
		}
		if seen[token] {
			return resourceContract(p.action, "nextToken", r)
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

var errProfileSizeNotVisible = errors.New("one or more template sizes are not visible")

func (s *nativeTemplateSet) project(r wireResponse) (wireResponse, error) {
	if s.rows[0] == nil {
		return r, profileOperationError(s.members, errors.New("default template is not visible"))
	}
	for _, member := range s.members {
		if member.TemplateID == "" {
			return r, profileOperationError(s.members, errProfileSizeNotVisible)
		}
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

func writePhysicalTemplate(ctx context.Context, c *Client, p controlRequest) (wireResponse, error) {
	op, _ := native.Lookup(p.action)
	return invokePreviewTemplate(ctx, c.pop, op, p.path, p.query, p.body, true)
}

func (c *Client) createNativeProfiles(ctx context.Context, p controlRequest, sizes []TemplateSize) (wireResponse, error) {
	manifest := manifestFor(sizes)
	tags, _ := p.body["resourceTags"].([]any)
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return wireResponse{}, err
	}
	marker := hex.EncodeToString(nonce[:])
	tags = append(slices.Clone(tags), map[string]any{"tagKey": profileSetTag, "tagValue": marker}, map[string]any{"tagKey": profileSizesTag, "tagValue": manifest})
	team, name := p.path["teamId"], stringField(p.body, "name")
	// All members share the same native inputs except for their name and size.
	p.body = maps.Clone(p.body)
	p.body["resourceTags"] = tags
	wire, err := previewTemplateBody(p.action, team, p.body)
	if err != nil {
		return wireResponse{}, err
	}
	members := make([]TemplateProfile, len(sizes))
	calls := make([]controlRequest, len(sizes))
	for i, size := range sizes {
		cloudName := profileName(name, size, i == 0)
		members[i] = TemplateProfile{TemplateSize: size, CloudName: cloudName}
		call := p
		call.body = maps.Clone(wire)
		runtime := maps.Clone(obj(wire["runtimeConfig"]))
		runtime["cpu"], runtime["memorySize"] = json.Number(size.cpuText()), size.MemorySize
		call.body["name"], call.body["runtimeConfig"] = cloudName, runtime
		calls[i] = call
	}
	if err := c.checkProfileNames(ctx, team, name, members); err != nil {
		return wireResponse{}, err
	}
	creates := make([][]TemplateWriteReceipt, len(sizes))
	var cleanups []TemplateWriteReceipt
	allWrites := func() []TemplateWriteReceipt {
		var writes []TemplateWriteReceipt
		for _, receipts := range creates {
			writes = append(writes, receipts...)
		}
		return append(writes, cleanups...)
	}
	unknownCreate := make([]bool, len(members))
	deleted := map[string]bool{}
	operationError := func(cause error, failedID string) error {
		e := &TemplateOperationError{TemplateID: members[0].TemplateID, FailedTemplateID: failedID, Cause: cause}
		for i, member := range members {
			if unknownCreate[i] {
				e.MissingSizes = append(e.MissingSizes, member.TemplateSize)
				e.CreationMarker = marker
			} else if member.TemplateID != "" && !deleted[member.TemplateID] {
				e.RemainingTemplateIDs = append(e.RemainingTemplateIDs, member.TemplateID)
			}
		}
		return withTemplateWrites(e, allWrites())
	}
	create := func(i int) (wireResponse, error) {
		if err := ctx.Err(); err != nil {
			return wireResponse{}, err
		}
		r, err := writePhysicalTemplate(ctx, c, calls[i])
		if err != nil {
			unknownCreate[i] = !definiteProfileRejection(err)
			creates[i] = addTemplateWrite(creates[i], "CreateTemplate", "", r)
			return r, err
		}
		members[i].TemplateID = stringField(obj(r.Body["template"]), "templateId")
		creates[i] = addTemplateWrite(creates[i], "CreateTemplate", members[i].TemplateID, r)
		return r, nil
	}
	first, err := create(0)
	if err != nil {
		if !unknownCreate[0] {
			return first, err
		}
		return first, operationError(err, "")
	}
	var cause error
	if len(sizes) > 1 {
		failures := make([]error, len(sizes)-1)
		var wg sync.WaitGroup
		for i := 1; i < len(sizes); i++ {
			wg.Go(func() { _, failures[i-1] = create(i) })
		}
		wg.Wait()
		cause = errors.Join(failures...)
	}
	if cause != nil {
		retainDefault := false
		failedID := ""
		for n := range members {
			i := (n + 1) % len(members)
			if ctx.Err() != nil || i == 0 && retainDefault {
				break
			}
			switch {
			case unknownCreate[i]:
				retainDefault = true
			case members[i].TemplateID != "":
				call := controlRequest{action: "DeleteTemplate", path: map[string]string{"teamId": team, "templateId": members[i].TemplateID}}
				r, err := writePhysicalTemplate(ctx, c, call)
				cleanups = addTemplateWrite(cleanups, "DeleteTemplate", members[i].TemplateID, r)
				if err == nil {
					deleted[members[i].TemplateID] = true
					continue
				}
				retainDefault = true
				if failedID == "" {
					failedID = members[i].TemplateID
				}
				cause = errors.Join(cause, err)
			}
		}
		return first, operationError(cause, failedID)
	}
	obj(first.Body["template"])["name"] = name
	first.profiles = members
	first.Metadata.TemplateWrites = allWrites()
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

func (s *nativeTemplateSet) change(ctx context.Context, c *Client, p controlRequest) (wireResponse, error) {
	var r wireResponse
	team := p.path["teamId"]
	deleting := p.action == "DeleteTemplate"
	// A successful unfiltered Team scan can recover members not yet indexed by
	// their tag. A same-name replacement never proves that a missing member
	// belongs to this operation.
	if deleting && slices.ContainsFunc(s.members, func(m TemplateProfile) bool { return m.TemplateID == "" }) {
		if err := s.discover(ctx, c, team, true, false); err != nil {
			return r, err
		}
	}
	members := s.members
	completed := map[string]bool{}
	var writes []TemplateWriteReceipt
	operationError := func(err error) *TemplateOperationError {
		failure := profileOperationError(members, err)
		failure.RemainingTemplateIDs = slices.DeleteFunc(failure.RemainingTemplateIDs, func(id string) bool { return completed[id] })
		return withTemplateWrites(failure, writes)
	}
	if members[0].TemplateID == "" {
		return r, operationError(errors.New("the default physical template is unavailable"))
	}
	if !deleting {
		if rt, ok := p.body["runtimeConfig"]; ok && (rt == nil || keyPresent(obj(rt), "cpu") || keyPresent(obj(rt), "memorySize")) {
			return r, errors.New("sandbox: cannot change the CPU or memory of managed template sizes")
		}
		if slices.ContainsFunc(members, func(m TemplateProfile) bool { return m.TemplateID == "" }) {
			return r, operationError(errors.New("not all template sizes are visible for this update"))
		}
	}
	var firstResult wireResponse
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
			return r, operationError(errors.New("missing sizes have no confirmed deletion receipt; the default template was retained"))
		}
		if err := ctx.Err(); err != nil {
			return r, operationError(err)
		}
		// The list and seed detail already established the Team, creation tags
		// and immutable ID. A write names that exact ID, never a replacement.
		p.path = map[string]string{"teamId": team, "templateId": m.TemplateID}
		var err error
		r, err = writePhysicalTemplate(ctx, c, p)
		writes = addTemplateWrite(writes, p.action, m.TemplateID, r)
		if err != nil {
			failure := operationError(err)
			failure.FailedTemplateID = m.TemplateID
			return r, failure
		}
		completed[m.TemplateID] = true
		if i == 0 {
			firstResult = r
		}
	}
	if !deleting {
		firstResult.Body["template"] = map[string]any{"templateId": s.members[0].TemplateID, "name": s.name}
	}
	firstResult.Metadata.TemplateWrites = writes
	return firstResult, nil
}

func (c *Client) nativeProfileControl(ctx context.Context, p controlRequest) (wireResponse, bool, error) {
	var r wireResponse
	var err error
	team := p.path["teamId"]
	switch p.action {
	case "CreateTemplate":
		size, managed := profileDefault(obj(p.body["runtimeConfig"]))
		name := stringField(p.body, "name")
		if kind := p.body["templateType"]; (kind != nil && kind != "default") || team == "" || name == "" || !managed {
			return r, false, nil
		}
		tags, _ := p.body["resourceTags"].([]any)
		if err := checkUserProfileTags(tags); err != nil {
			return r, true, err
		}
		sizes, err := creationSizes(name, size, os.Getenv(templateProfilesEnv))
		if err != nil {
			return r, true, err
		}
		r, err = c.createNativeProfiles(ctx, p, sizes)
		return r, true, err
	case "ListTemplates":
		r, err = c.templateProfilePage(ctx, p)
	case "GetTemplate", "UpdateTemplate", "DeleteTemplate":
		if p.action == "UpdateTemplate" {
			p.body, err = previewTemplateBody(p.action, team, p.body)
			if err != nil {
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
		set, _, err = nativeMember(row)
		if err != nil {
			if p.action == "GetTemplate" {
				// A malformed SDK marker does not invalidate the physical service record.
				err = nil
			}
			break
		}
		if set != nil {
			err = set.discover(ctx, c, team, false, false)
			if err != nil {
				break
			}
		}
		if set == nil {
			if p.action != "GetTemplate" {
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
					err = &ContractError{Action: "GetTemplate", Field: "$.template.resourceTags"}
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
