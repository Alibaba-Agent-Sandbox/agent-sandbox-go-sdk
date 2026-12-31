package sandbox

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"strings"
)

func (c *Client) selectionCandidate(ctx context.Context, team string, row map[string]any, known []map[string]any) (map[string]any, error) {
	if rt := obj(row["runtimeConfig"]); rt["cpu"] != nil && rt["memorySize"] != nil {
		return row, nil
	}
	for _, prior := range known {
		if prior["templateId"] == row["templateId"] && prior["name"] == row["name"] {
			row["runtimeConfig"] = prior["runtimeConfig"]
			return row, nil
		}
	}
	read := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": team, "templateId": stringField(row, "templateId")}}
	detail, err := read.profileRead(ctx, c)
	if err != nil {
		return nil, err
	}
	item := obj(detail.Body["template"])
	if item["name"] != row["name"] {
		return nil, resourceContract(read.action, "$.template.name", detail)
	}
	return item, nil
}

func (c *Client) lookupNativeName(ctx context.Context, team, name string, managedOnly, selectingSize bool) (map[string]any, error) {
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
			for index, v := range r.Body["templates"].([]any) {
				row := obj(v)
				if !selectingSize && row["templateType"] == "layer" {
					continue
				}
				actual := stringField(row, "name")
				match := physicalProfileName.FindStringSubmatch(actual)
				managedDefault := len(match) > 0 && match[1] == name && match[4] == "_d" && hasProfileMarker(row)
				if actual != name && !managedDefault {
					continue
				}
				if selectingSize || (managedDefault && hasValidProfileTags(row)) {
					row, err = c.selectionCandidate(ctx, team, row, nil)
					if err != nil {
						var api *APIError
						if !selectingSize && errors.As(err, &api) && api.StatusCode == http.StatusNotFound {
							continue
						}
						return nil, err
					}
				}
				set, i, err := page.listedMember(r, row, index)
				if err != nil {
					if managedOnly || !selectingSize {
						continue
					}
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
				return nil, resourceContract(page.action, "nextToken", r)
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
	hasName := keyPresent(p.body, "templateName")
	if (p.profileCPU == nil) != (p.profileMemory == nil) {
		return wireResponse{}, errors.New("sandbox: CPU and MemorySize must be supplied together")
	}
	if p.profileCPU != nil && (math.IsInf(*p.profileCPU, 0) || math.IsNaN(*p.profileCPU)) {
		return wireResponse{}, errors.New("sandbox: CPU must be a JSON number")
	}
	explicit := p.profileCPU != nil
	if c.keyTeam != "" && c.keyTeam != team {
		return wireResponse{}, errors.New("sandbox: Team must match the configured credential")
	}
	if p.body["snapshotName"] != nil || p.body["snapshotId"] != nil {
		if explicit {
			return wireResponse{}, &UnsupportedError{p.action, "snapshot recovery does not accept CPU or MemorySize"}
		}
		return p.physical(ctx, c)
	}
	if strings.TrimSpace(team) == "" || c.apiKey != "" && c.keyTeam != team {
		return wireResponse{}, errors.New("sandbox: Team must match the configured credential")
	}
	if c.sandboxEndpoint == "" {
		return wireResponse{}, &UnsupportedError{p.action, "a custom control origin requires SandboxEndpoint"}
	}
	if _, err := legacyCreate(p.body); err != nil {
		return wireResponse{}, err
	}
	keyed := p.idempotencyKey != nil
	var seed map[string]any
	var detail wireResponse
	var err error
	if !explicit {
		if !hasName {
			return p.physical(ctx, c)
		}
		if !keyed {
			r1, err1 := p.physical(ctx, c)
			if err1 == nil {
				return r1, nil
			}
			var api1 *APIError
			if !errors.As(err1, &api1) || api1.StatusCode != http.StatusNotFound || r1.teamKey == "" || name == "" || c.useTeamKeyResources {
				return r1, err1
			}
			var err2 error
			seed, err2 = c.lookupNativeName(ctx, team, name, true, false)
			if err2 != nil {
				var api2 *APIError
				if unsignedCredentialFailure(err2) || errors.As(err2, &api2) && (api2.StatusCode == http.StatusUnauthorized || api2.StatusCode == http.StatusForbidden || api2.StatusCode == http.StatusBadRequest) {
					return r1, err1
				}
				return wireResponse{}, err2
			}
			if seed == nil {
				return r1, err1
			}
			p.teamKey = r1.teamKey
			id = stringField(seed, "templateId")
		} else {
			if name == "" || c.useTeamKeyResources {
				return p.physical(ctx, c)
			}
			seed, err = c.lookupNativeName(ctx, team, name, true, false)
			if err != nil {
				var api *APIError
				if unsignedCredentialFailure(err) || errors.As(err, &api) && api.StatusCode == http.StatusBadRequest {
					return p.physical(ctx, c)
				}
				return wireResponse{}, err
			}
			if seed == nil {
				return p.physical(ctx, c)
			}
			id = stringField(seed, "templateId")
		}
	} else if hasName {
		seed, err = c.lookupNativeName(ctx, team, name, false, true)
		if err != nil {
			return wireResponse{}, err
		}
		if seed == nil {
			return wireResponse{}, errors.New("sandbox: template name must match exactly one template in the specified Team")
		}
		id = stringField(seed, "templateId")
	}
	if seed == nil {
		read := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": team, "templateId": id}}
		detail, err = read.profileRead(ctx, c)
		if err != nil {
			return wireResponse{}, err
		}
		seed = obj(detail.Body["template"])
	}
	set, seedIndex, err := nativeMember(seed)
	if err != nil {
		return detail, err
	}
	if !explicit && set == nil {
		return p.physical(ctx, c)
	}
	defaultID, physicalID, publicName := id, id, stringField(seed, "name")
	cloudName := publicName
	if set != nil {
		index := 0
		if explicit {
			index, err = templateProfileIndex(set.members, *p.profileCPU, *p.profileMemory)
			if err != nil {
				return wireResponse{}, err
			}
		}
		if seedIndex != 0 || index != 0 {
			if err := set.discover(ctx, c, team, false, false, set.members[seedIndex].CloudName,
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
		// Compare the original decimal CPU so a larger integer cannot round to a match.
		cpu, cok := new(big.Rat).SetString(fmt.Sprint(rt["cpu"]))
		wanted, _ := new(big.Rat).SetString(fmt.Sprint(*p.profileCPU))
		memory, mok := numberAsInt(rt["memorySize"])
		if !cok || !mok {
			return wireResponse{}, errors.New("sandbox: template details did not return the requested CPU or MemorySize")
		}
		if cpu.Cmp(wanted) != 0 || memory != int64(*p.profileMemory) {
			return wireResponse{}, fmt.Errorf("sandbox: no matching template size; available (vCPU/MB): %v/%d", rt["cpu"], memory)
		}
	}
	p.body = maps.Clone(p.body)
	delete(p.body, "templateName")
	p.body["templateId"] = physicalID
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
		return sandboxListSource{}, q.receiptError(detail, err)
	}
	def, name := stringField(seed, "templateId"), stringField(seed, "name")
	ids := map[string]string{def: name}
	names := map[string]bool{name: true}
	if set != nil {
		def, name = set.members[0].TemplateID, set.name
		ids = map[string]string{}
		names = map[string]bool{}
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
	requested := p.templateAnchor
	if requested == "" {
		if p.query.Has("templateId") || p.query.Has("templateName") || p.query.Has("resourceTags") {
			return c.popSandboxList(ctx, p)
		}
		return p.physical(ctx, c)
	}
	source := p.templateSource
	if source == nil {
		source = &sandboxListSource{}
	}
	if source.memberIDs == nil {
		name := p.query.Get("templateName")
		resolved, err := c.sandboxListSource(ctx, p.path["teamId"], requested, name == "")
		if err != nil {
			return wireResponse{}, err
		}
		if name != "" && (resolved.name != name || requested != resolved.id) {
			return wireResponse{}, &UnsupportedError{p.action, "the template no longer matches the name bound to this continuation"}
		}
		*source = resolved
	}
	if source.exact {
		return c.popSandboxList(ctx, p)
	}
	p.query = maps.Clone(p.query)
	p.query.Del("templateId")
	p.query.Del("templateName")
	r, err := c.popSandboxList(ctx, p)
	if err != nil {
		return r, err
	}
	rows := r.Body["sandboxes"].([]any)
	matched := make([]any, 0, len(rows))
	for index, item := range rows {
		row := obj(item)
		raw := stringField(row, "templateId")
		if stringField(row, "snapshotId") != "" {
			continue
		}
		if _, direct := source.memberIDs[raw]; !direct {
			if raw == "" && source.names[stringField(row, "templateName")] {
				return r, &ContractError{Action: p.action, Field: fmt.Sprintf("$.sandboxes[%d].templateID", index)}
			}
			continue
		}
		matched = append(matched, row)
	}
	r.Body["sandboxes"] = matched
	return r, nil
}
