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

func (c *Client) lookupNativeName(ctx context.Context, team, name string, managedOnly bool) (map[string]any, error) {
	if name == "" {
		return nil, errors.New("sandbox: invalid template name")
	}
	prefixes := []string{"abx_" + name + "_"}
	if !managedOnly {
		prefixes = append([]string{name}, prefixes...)
	}
	var result map[string]any
	for _, prefix := range prefixes {
		page := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: url.Values{"maxResults": {"100"}, "prefix": {prefix}}}
		seen := map[string]bool{}
		for {
			r, err := page.profileRead(ctx, c)
			if err != nil {
				return nil, err
			}
			for _, v := range r.Body["templates"].([]any) {
				row := obj(v)
				if row["templateType"] == "layer" {
					continue
				}
				actual := stringField(row, "name")
				match := physicalProfileName.FindStringSubmatch(actual)
				if actual != name && (len(match) == 0 || match[1] != name || match[4] != "_d") {
					continue
				}
				set, i, err := nativeMember(row)
				if err != nil {
					return nil, err
				}
				if managedOnly && set == nil {
					continue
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
	if !explicit && (name == "" || strings.Contains(name, ":")) {
		return p.physical(ctx, c)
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
		seed, err = c.lookupNativeName(ctx, team, name, false)
		if err != nil {
			var api *APIError
			if !explicit && (unsignedCredentialFailure(err) || errors.As(err, &api) && (api.StatusCode == 401 || api.StatusCode == 403)) {
				return p.physical(ctx, c)
			}
			return wireResponse{}, err
		}
		if seed == nil {
			if !explicit {
				return p.physical(ctx, c)
			}
			return wireResponse{}, errors.New("sandbox: template name must match exactly one ordinary template in the specified Team")
		}
		id = stringField(seed, "templateId")
	}
	runtimeConfig := obj(seed["runtimeConfig"])
	if seed == nil || explicit && (runtimeConfig["cpu"] == nil || runtimeConfig["memorySize"] == nil) {
		read := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": team, "templateId": id}}
		detail, err := read.profileRead(ctx, c)
		if err != nil {
			return wireResponse{}, err
		}
		seed = obj(detail.Body["template"])
	}
	if seed["templateType"] == "layer" {
		return wireResponse{}, &UnsupportedError{p.action, "launch requires an ordinary template"}
	}
	set, seedIndex, err := nativeMember(seed)
	if err != nil {
		return wireResponse{}, err
	}
	if !explicit && set == nil {
		return p.physical(ctx, c)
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
			if err := set.discover(ctx, c, team, false, set.members[seedIndex].CloudName,
				set.members[0].CloudName, set.members[index].CloudName); err != nil {
				return wireResponse{}, err
			}
		}
		chosen := set.members[index]
		if set.members[0].TemplateID == "" || chosen.TemplateID == "" {
			return wireResponse{}, &TemplateOperationError{TemplateID: set.members[0].TemplateID, Cause: errors.New("the default or selected template size is missing")}
		}
		defaultID, physicalID, publicName, cloudName = set.members[0].TemplateID, chosen.TemplateID, set.name, chosen.CloudName
	} else if explicit {
		rt := obj(seed["runtimeConfig"])
		cpu, cok := wholeProfileCPU(rt["cpu"])
		memory, mok := numberAsInt(rt["memorySize"])
		size := TemplateSize{CPU: float32(cpu), MemorySize: int32(memory)}
		if !cok || !mok || int64(size.CPU) != cpu || int64(size.MemorySize) != memory {
			return wireResponse{}, errors.New("sandbox: template details did not return the requested CPU or MemorySize")
		}
		if _, err := templateProfileIndex([]TemplateProfile{{TemplateID: id, TemplateSize: size}}, requested); err != nil {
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
	if _, supplied := meta[profilePhysicalMeta]; publicName != "" && !supplied {
		meta[profilePhysicalMeta] = physicalID
		p.body["metadata"] = meta
	}
	r, err := p.physical(ctx, c)
	if err != nil {
		return r, err
	}
	row := obj(r.Body["sandbox"])
	raw := stringField(row, "templateId")
	if (set != nil || raw != "") && raw != physicalID && raw != cloudName {
		return r, &ContractError{Action: p.action, Field: "templateID", SandboxID: stringField(row, "sandboxId"), TemplateID: physicalID}
	}
	if set != nil {
		r.sourceTemplateID = physicalID
		row["templateId"], row["templateName"] = defaultID, publicName
	}
	return r, nil
}

type sandboxListSource struct {
	id, name  string
	exact     bool
	memberIDs map[string]string
	names     map[string]bool
}

func (c *Client) sandboxListSource(ctx context.Context, team, requested string, allowExact bool) (sandboxListSource, error) {
	q := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": team, "templateId": requested}}
	detail, err := q.profileRead(ctx, c)
	if err != nil {
		var api *APIError
		if allowExact && errors.As(err, &api) && api.StatusCode == 404 && api.Code == "TemplateNotFound" {
			return sandboxListSource{id: requested, exact: true, memberIDs: map[string]string{requested: ""}}, nil
		}
		return sandboxListSource{}, err
	}
	seed := obj(detail.Body["template"])
	set, err := c.nativeTemplateSet(ctx, team, seed)
	if err != nil {
		return sandboxListSource{}, err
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
				return sandboxListSource{}, profileOperationError(set.members, errors.New("one or more template sizes are missing"))
			}
			ids[m.TemplateID] = m.CloudName
			names[m.CloudName] = true
		}
	}
	return sandboxListSource{id: def, name: name, exact: allowExact && set == nil, memberIDs: ids, names: names}, nil
}

func (c *Client) nativeProfileSandboxes(ctx context.Context, p controlRequest) (wireResponse, error) {
	requested := p.query.Get("templateId")
	if !p.query.Has("templateId") {
		if p.templateName != "" || p.query.Has("resourceTags") {
			return c.popSandboxList(ctx, p, p.templateName)
		}
		return p.physical(ctx, c)
	}
	source := p.templateSource
	if source == nil {
		source = &sandboxListSource{}
	}
	if source.memberIDs == nil {
		allowExact := p.templateName == "" && p.query.Get("metadata") == ""
		resolved, err := c.sandboxListSource(ctx, p.path["teamId"], requested, allowExact)
		if err != nil {
			return wireResponse{}, err
		}
		if p.templateName != "" && (resolved.name != p.templateName || requested != resolved.id) {
			return wireResponse{}, &UnsupportedError{p.action, "the template no longer matches the name bound to this continuation"}
		}
		*source = resolved
	}
	if source.exact {
		return c.popSandboxList(ctx, p, "")
	}
	p.query = maps.Clone(p.query)
	p.query.Del("templateId")
	var r wireResponse
	var err error
	fromPOP := p.query.Has("resourceTags") || p.templateName != "" && p.query.Get("metadata") == ""
	if fromPOP {
		r, err = c.popSandboxList(ctx, p, "")
	} else {
		r, err = p.profileRead(ctx, c)
	}
	if err != nil {
		return r, err
	}
	rows := r.Body["sandboxes"].([]any)
	matched := make([]any, 0, len(rows))
	for index, item := range rows {
		row := obj(item)
		raw := stringField(row, "templateId")
		if stringField(row, "snapshotId") != "" || !fromPOP && snapshotName.MatchString(raw) {
			continue
		}
		_, direct := source.memberIDs[raw]
		if !direct {
			if fromPOP {
				if raw == "" && source.names[stringField(row, "templateName")] {
					return r, &ContractError{Action: p.action, Field: fmt.Sprintf("$.sandboxes[%d].templateID", index)}
				}
				continue
			}
			// The instance gateway can report a name. Its recorded physical
			// ID must agree with the independently verified member name.
			pid := stringField(obj(row["metadata"]), profilePhysicalMeta)
			cloud, known := source.memberIDs[pid]
			if !known || raw != cloud {
				if raw == "" || source.names[raw] {
					return r, &UnsupportedError{p.action, fmt.Sprintf("cannot determine the source of sandbox %q for template %q: service returned templateID=%q", stringField(row, "sandboxId"), requested, raw)}
				}
				continue
			}
		}
		row["templateId"] = source.id
		if source.name != "" {
			row["templateName"] = source.name
		}
		matched = append(matched, row)
	}
	limit := 20
	if raw := p.query.Get("maxResults"); raw != "" {
		limit, _ = strconv.Atoi(raw)
	} // validated by prepareControl
	if !fromPOP {
		r.Body["maxResults"] = limit
	}
	r.Body["sandboxes"] = matched
	return r, nil
}
