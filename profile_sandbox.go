package sandbox

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"strconv"
	"strings"
)

func (c *Client) lookupNativeName(ctx context.Context, team, name string) (map[string]any, error) {
	if name == "" || strings.Contains(name, "/") {
		return nil, errors.New("sandbox: invalid template name")
	}
	page := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: url.Values{"maxResults": {"100"}}}
	var result map[string]any
	seen := map[string]bool{}
	for {
		r, err := page.profileRead(ctx, c)
		if err != nil {
			return nil, err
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
				return nil, err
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
			if result != nil && candidate != stringField(result, "templateId") {
				return nil, errors.New("sandbox: template name matches multiple templates")
			}
			result = row
		}
		token := stringField(r.Body, "nextToken")
		if token == "" {
			break
		}
		if seen[token] {
			return nil, &ContractError{Action: page.action, Field: "nextToken"}
		}
		seen[token] = true
		page.query.Set("nextToken", token)
	}
	if err := validateTemplateID(stringField(result, "templateId")); err != nil {
		return nil, fmt.Errorf("sandbox: no unique ordinary template for this name: %w", err)
	}
	return result, nil
}

func (c *Client) nativeProfileLaunch(ctx context.Context, p controlRequest) (wireResponse, error) {
	team := p.path["teamId"]
	id, name := stringField(p.body, "templateId"), stringField(p.body, "templateName")
	if err := validateSelector(p.profileCPU, p.profileMemory); err != nil {
		return wireResponse{}, err
	}
	explicit := p.profileCPU != nil
	requested := TemplateSize{CPU: pointerValue(p.profileCPU), MemorySize: pointerValue(p.profileMemory)}
	if c.keyTeam != "" && c.keyTeam != team {
		return wireResponse{}, errors.New("sandbox: Team must match the configured credential")
	}
	for k := range obj(p.body["metadata"]) {
		if isProfileMetadata(k) {
			return wireResponse{}, errors.New("sandbox: reserved template profile metadata key")
		}
	}
	if p.body["snapshotName"] != nil || p.body["snapshotId"] != nil {
		if explicit {
			return wireResponse{}, &UnsupportedError{p.action, "snapshot recovery does not accept CPU or MemorySize"}
		}
		return p.physical(ctx, c)
	}
	var seed map[string]any
	var err error
	if name != "" {
		seed, err = c.lookupNativeName(ctx, team, name)
		if err != nil {
			return wireResponse{}, err
		}
		id = stringField(seed, "templateId")
	}
	if err := validateTemplateID(id); err != nil {
		return wireResponse{}, err
	}
	runtimeConfig := obj(seed["runtimeConfig"])
	if seed == nil || explicit && (runtimeConfig["cpu"] == nil || runtimeConfig["memorySize"] == nil) {
		read := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": team, "templateId": id}}
		detail, err := read.profileRead(ctx, c)
		if err != nil {
			api, known := err.(*APIError)
			denied := unsignedCredentialFailure(err) || known && (api.StatusCode == 401 || api.StatusCode == 403)
			if !explicit && name == "" && ((c.apiKey != "" && denied) || known && api.StatusCode == 404 && api.Code == "TemplateNotFound") {
				return p.physical(ctx, c)
			}
			return wireResponse{}, err
		}
		seed = obj(detail.Body["template"])
	}
	if seed["templateType"] != "default" {
		return wireResponse{}, &UnsupportedError{p.action, "launch requires an ordinary template"}
	}
	set, seedIndex, err := nativeMember(seed)
	if err != nil {
		return wireResponse{}, err
	}
	defaultID, physicalID, publicName := id, id, stringField(seed, "name")
	cloudName := publicName
	if set != nil {
		index := 0
		if explicit {
			index, err = templateProfileIndex(set.members, requested)
			if err != nil {
				return wireResponse{}, err
			}
		}
		if seedIndex != 0 || index != 0 {
			if err := set.discover(ctx, c, team, false); err != nil {
				return wireResponse{}, err
			}
		}
		chosen := set.members[index]
		if set.members[0].TemplateID == "" || chosen.TemplateID == "" {
			return wireResponse{}, &TemplateOperationIncomplete{TemplateID: set.members[0].TemplateID, Members: set.members,
				TeamID: team, Endpoint: c.endpoint, Name: set.name, CreationTag: set.id, Cause: errors.New("the default or selected template size is missing")}
		}
		defaultID, physicalID, publicName, cloudName = set.members[0].TemplateID, chosen.TemplateID, set.name, chosen.CloudName
	} else if explicit {
		rt := obj(seed["runtimeConfig"])
		cpu, cok := wholeProfileCPU(rt["cpu"])
		memory, mok := numberAsInt(rt["memorySize"])
		if !cok || !mok {
			return wireResponse{}, errors.New("sandbox: template details did not return the requested CPU or MemorySize")
		}
		if _, err := templateProfileIndex([]TemplateProfile{{TemplateID: id, TemplateSize: TemplateSize{CPU: float32(cpu), MemorySize: int32(memory)}}}, requested); err != nil {
			return wireResponse{}, err
		}
	}
	p.body = maps.Clone(p.body)
	delete(p.body, "templateName")
	p.body["templateId"] = physicalID
	meta := maps.Clone(obj(p.body["metadata"]))
	if meta == nil {
		meta = map[string]any{}
	}
	if publicName != "" {
		meta[profileDefaultMeta], meta[profilePhysicalMeta] = defaultID, physicalID
		p.body["metadata"] = meta
	}
	r, err := p.physical(ctx, c)
	if err != nil {
		return r, err
	}
	row := obj(r.Body["sandbox"])
	raw := stringField(row, "templateId")
	if (set != nil || raw != "") && raw != physicalID && raw != cloudName {
		return r, &ContractError{Action: p.action, Field: "templateID", SandboxID: stringField(row, "sandboxId")}
	}
	if set != nil {
		row["templateId"], row["templateName"] = defaultID, publicName
	}
	return r, nil
}

// A source recorded by this SDK can be used only when it agrees with the
// template ID or cloud name returned independently by the instance service.
func sourceMetadata(row map[string]any) (physical, def string) {
	meta := obj(row["metadata"])
	return stringField(meta, profilePhysicalMeta), stringField(meta, profileDefaultMeta)
}

func stripProfileMetadata(row map[string]any) {
	physical, def := sourceMetadata(row)
	if physical == "" || def == "" {
		return
	}
	meta := obj(row["metadata"])
	delete(meta, profilePhysicalMeta)
	delete(meta, profileDefaultMeta)
}

func (c *Client) nativeProfileSandboxes(ctx context.Context, p controlRequest) (wireResponse, error) {
	requested := p.query.Get("templateId")
	if requested == "" {
		return p.profileRead(ctx, c)
	}
	team := p.path["teamId"]
	q := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": team, "templateId": requested}}
	detail, err := q.profileRead(ctx, c)
	if err != nil {
		return wireResponse{}, err
	}
	seed := obj(detail.Body["template"])
	set, err := c.nativeTemplateSet(ctx, team, seed)
	if err != nil {
		return wireResponse{}, err
	}
	def, name := stringField(seed, "templateId"), stringField(seed, "name")
	ids := map[string]string{def: name}
	names := map[string]bool{name: true}
	if set != nil {
		def, name = set.members[0].TemplateID, set.name
		ids = map[string]string{}
		names = map[string]bool{name: true}
		for _, m := range set.members {
			if m.TemplateID == "" {
				return wireResponse{}, &TemplateOperationIncomplete{TemplateID: def, Members: set.members, Cause: errors.New("one or more template sizes are missing")}
			}
			ids[m.TemplateID] = m.CloudName
			names[m.CloudName] = true
		}
	}
	p.query = maps.Clone(p.query)
	p.query.Del("templateId")
	r, err := p.profileRead(ctx, c)
	if err != nil {
		return r, err
	}
	rows := r.Body["sandboxes"].([]any)
	matched := make([]any, 0, len(rows))
	for _, item := range rows {
		row := obj(item)
		raw := stringField(row, "templateId")
		if stringField(row, "snapshotId") != "" || snapshotName.MatchString(raw) {
			continue
		}
		pid, d := sourceMetadata(row)
		_, direct := ids[raw]
		cloud, known := ids[pid]
		if direct || known && raw == cloud && d == def {
			row["templateId"] = def
			if name != "" {
				row["templateName"] = name
			}
			matched = append(matched, row)
		} else if raw == "" || names[raw] {
			return r, &UnsupportedError{p.action, fmt.Sprintf("cannot determine the source of sandbox %q for template %q: service returned templateID=%q", stringField(row, "sandboxId"), requested, raw)}
		}
	}
	limit := 20
	if raw := p.query.Get("maxResults"); raw != "" {
		limit, _ = strconv.Atoi(raw)
	} // validated by prepareControl
	r.Body["maxResults"] = limit
	r.Body["sandboxes"] = matched
	return r, nil
}
