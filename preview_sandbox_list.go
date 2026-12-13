package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
)

var nativeSandboxInfoFields = func() map[string]bool {
	fields := map[string]bool{}
	typ := reflect.TypeFor[SandboxInfo]()
	for i := range typ.NumField() {
		key, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
		if key != "" && key != "-" {
			fields[key] = true
		}
	}
	return fields
}()

// Native ListSandboxes selects by the stored cloud name, including the names of
// archived templates. Its listing does not carry E2B metadata.
func (c *Client) popSandboxList(ctx context.Context, p controlRequest, name string) (wireResponse, error) {
	query := url.Values{"teamID": {p.path["teamId"]}}
	if name != "" {
		query.Set("templateName", name)
	}
	if id := p.query.Get("templateId"); id != "" {
		query.Set("templateID", id)
	}
	for _, key := range []string{"maxResults", "nextToken", "order", "startedAfter"} {
		if p.query.Has(key) {
			query.Set(key, p.query.Get(key))
		}
	}
	if !query.Has("maxResults") {
		query.Set("maxResults", "20")
	}
	states := p.query["state"]
	if len(states) == 0 {
		states = []string{"running", "paused"}
	}
	query.Set("state", strings.Join(states, ","))
	if tags := p.query.Get("resourceTags"); tags != "" {
		var src []ResourceTag
		if err := json.Unmarshal([]byte(tags), &src); err != nil {
			return wireResponse{}, err
		}
		wireTags := make([]map[string]string, 0, len(src))
		for _, tag := range src {
			wireTags = append(wireTags, map[string]string{"key": tag.TagKey, "value": tag.TagValue})
		}
		encoded, err := json.Marshal(wireTags)
		if err != nil {
			return wireResponse{}, err
		}
		query.Set("resourceTags", string(encoded))
	}
	result, err := c.pop(ctx, "ListSandboxes", previewPOPVersion, http.MethodGet, "/pop/"+previewPOPVersion+"/sandboxes", query, nil)
	if err != nil {
		return result, err
	}
	raw := result.Body
	if id := stringField(raw, "requestId"); id != "" {
		result.Metadata.RequestID = id
	}
	value, hasCode := raw["code"]
	if !hasCode {
		value, hasCode = raw["Code"]
	}
	validCode := !hasCode || value == "" || value == json.Number("200") || value == "200" || value == "OK" || value == "Success"
	if !validCode || raw["success"] == false {
		return result, newAPIError(result.Metadata, raw, "")
	}
	if n, ok := numberAsInt(raw["httpStatusCode"]); ok && n >= 400 {
		return result, newAPIError(result.Metadata, raw, "")
	}
	items, ok := raw["sandboxes"].([]any)
	if result.Metadata.StatusCode != http.StatusOK || !ok {
		return result, &ContractError{Action: p.action, Field: "$.sandboxes"}
	}
	rows := make([]any, 0, len(items))
	itemExtras := make([]map[string]any, 0, len(items))
	for i, v := range items {
		source := obj(v)
		path := fmt.Sprintf("$.sandboxes[%d].", i)
		if stringField(source, "teamID") != p.path["teamId"] {
			return result, &ContractError{Action: p.action, Field: path + "teamID"}
		}
		if stringField(source, "sandboxID") == "" {
			return result, &ContractError{Action: p.action, Field: path + "sandboxID"}
		}
		if name != "" && stringField(source, "templateName") != name {
			return result, &ContractError{Action: p.action, Field: path + "templateName"}
		}
		if id := query.Get("templateID"); id != "" && stringField(source, "templateID") != id {
			return result, &ContractError{Action: p.action, Field: path + "templateID"}
		}
		row, extras := map[string]any{}, map[string]any{}
		for key, value := range source {
			wire := key
			switch key {
			case "teamID":
				wire = "teamId"
			case "sandboxID":
				wire = "sandboxId"
			case "templateID":
				wire = "templateId"
			case "snapshotID":
				wire = "snapshotId"
			case "domain":
				wire = "sandboxDomain"
			}
			if nativeSandboxInfoFields[wire] {
				row[wire] = value
			} else {
				extras[key] = value
			}
		}
		if query.Has("templateID") && stringField(row, "snapshotId") != "" {
			continue
		}
		itemExtras = append(itemExtras, extras)
		if network := obj(row["network"]); network != nil {
			if proxy := obj(network["egressProxy"]); proxy != nil {
				network["egressProxy"] = previewSubset(proxy, "address", "username")
			}
		}
		rows = append(rows, row)
	}
	body := previewSubset(raw, "code", "message", "requestId", "maxResults", "nextToken")
	result.Metadata.EnvelopeFields = map[string]any{}
	for key, v := range raw {
		if _, known := body[key]; !known && key != "sandboxes" {
			result.Metadata.EnvelopeFields[key] = v
		}
	}
	if token, present := body["nextToken"]; present && token == nil {
		result.Metadata.EnvelopeFields["nextToken"] = nil
	}
	if code, numeric := body["code"].(json.Number); numeric {
		result.Metadata.EnvelopeFields["code"] = code
		body["code"] = code.String()
	}
	body["sandboxes"] = rows
	if err := validateControl(p.action, "preview response", body); err != nil {
		return result, err
	}
	for i, item := range rows {
		for key, value := range itemExtras[i] {
			obj(item)[key] = value
		}
	}
	result.regionalSandboxItems = true
	result.Body = body
	return result, nil
}

func (p *pager[T]) executeListPage(ctx context.Context, client *Client) (wireResponse, error) {
	req := &p.request
	if req.action != "ListSandboxes" {
		return req.execute(ctx, client)
	}
	if req.query.Get("resourceTags") == "[]" {
		req.query.Del("resourceTags")
	}
	team, name := req.path["teamId"], req.templateName
	tags, metadata := req.query.Has("resourceTags"), req.query.Get("metadata") != ""
	if tags && metadata {
		return wireResponse{}, &UnsupportedError{req.action, "metadata and resource tags cannot be used in the same list"}
	}
	if metadata && client.keyTeam != "" && client.keyTeam != team {
		return wireResponse{}, errors.New("sandbox: Team must match the configured credential")
	}
	if req.templateSource == nil && (name != "" || req.query.Has("templateId")) {
		req.templateSource = &sandboxListSource{}
	}
	if name != "" && metadata && !req.query.Has("templateId") {
		row, err := client.lookupNativeName(ctx, team, name, false)
		if err != nil {
			return wireResponse{}, err
		}
		if row == nil {
			return wireResponse{}, errors.New("sandbox: no ordinary template in this Team matches the template name")
		}
		req.query.Set("templateId", stringField(row, "templateId"))
	}
	result, err := req.execute(ctx, client)
	if err != nil || name == "" || req.query.Has("templateId") || req.query.Get("nextToken") != "" || stringField(result.Body, "nextToken") != "" {
		return result, err
	}
	if rows, ok := result.Body["sandboxes"].([]any); !ok || len(rows) != 0 {
		return result, nil
	}
	// An empty native page is authoritative for ordinary names. A visible SDK
	// managed default can additionally identify the other physical sizes.
	row, err := client.lookupNativeName(ctx, team, name, true)
	if err != nil {
		var api *APIError
		if unsignedCredentialFailure(err) || errors.As(err, &api) && (api.StatusCode == 401 || api.StatusCode == 403) {
			return result, nil
		}
		return wireResponse{}, err
	}
	if row == nil {
		return result, nil
	}
	req.query.Set("templateId", stringField(row, "templateId"))
	return req.execute(ctx, client)
}
