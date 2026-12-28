package sandbox

import (
	"context"

	"fmt"
	"maps"
	"net/url"
	"strings"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/native"
)

var previewRuntimeNames = map[string]string{"cpu": "cpu", "memorySize": "memorySize", "diskSize": "diskSize", "allowInternetAccess": "internetAccess", "egressVpcConfig": "vpcConfig", "allowedVpcs": "vpcBindings", "logConfig": "logConfig"}
var previewBuildFields = []string{"image", "acrInstanceId", "registryType", "osType", "steps", "startCommand", "readyCommand"}

func invokePreviewTemplate(ctx context.Context, send nativePOPCall, op native.Operation, path map[string]string, query url.Values, body map[string]any, memberVerified bool) (wireResponse, error) {
	team := path["teamId"]
	if (team != "" || op.Action != "CreateTemplate") && strings.TrimSpace(team) == "" {
		return wireResponse{}, fmt.Errorf("TeamID must be nonempty")
	}
	id := path["templateId"]
	req := previewPOPRequest{op: op, path: op.Path, query: make(url.Values)}
	for k, values := range query {
		req.query[k] = values
	}
	if op.Action != "CreateTemplate" {
		req.query.Set("teamID", team)
	}
	if strings.Contains(req.path, "{templateID}") {
		if id == "" {
			return wireResponse{}, fmt.Errorf("TemplateID must be nonempty")
		}
		req.path = strings.ReplaceAll(req.path, "{templateID}", escapeID(id))
	}
	if req.query.Has("resourceTags") {
		tags, err := previewTags(req.query.Get("resourceTags"))
		if err != nil {
			return wireResponse{}, err
		}
		raw, err := previewQueryJSON(tags)
		if err != nil {
			return wireResponse{}, err
		}
		req.query.Set("resourceTags", raw)
	}
	if op.Action == "ListTemplates" {
		return previewTemplatePage(ctx, send, req, team)
	}
	req.body = body
	if op.Action != "CreateTemplate" && !memberVerified {
		detail := req
		detail.op, _ = native.Lookup("GetTemplate")
		detail.body = nil
		r, err := detail.send(ctx, send)
		if err != nil {
			return r, err
		}
		if err := previewTemplateIdentity(op.Action, r.Body, team, id); err != nil {
			return r, err
		}
		if op.Action == "GetTemplate" {
			out := previewReceipt(r.Body)
			out["template"] = previewTemplateRecord(r.Body)
			r.Body = out
			return r, nil
		}
	}
	r, err := req.send(ctx, send)
	if err != nil {
		return r, err
	}
	out := previewReceipt(r.Body)
	if op.Action != "DeleteTemplate" {
		actual, _ := r.Body["templateID"].(string)
		if strings.TrimSpace(actual) == "" || (op.Action == "UpdateTemplate" && actual != id) {
			return r, &ContractError{Action: op.Action, Field: "$.templateID"}
		}
		out["template"] = map[string]any{"templateId": actual}
	}
	r.Body = out
	return r, nil
}

func previewTemplateBody(action, team string, public map[string]any) (map[string]any, error) {
	create := action == "CreateTemplate"
	kind := public["templateType"]
	ordinary := kind == nil || kind == "default"
	values := obj(public["runtimeConfig"])
	req := map[string]any{}
	if qos, ok := public["qos"]; !create && ok {
		req["plan"] = qos
	}
	if create {
		req["name"] = public["name"]
		if team != "" {
			req["teamID"] = team
		}
	}
	if !ordinary {
		req["templateType"] = kind
	}
	if v, exists := public["resourceTags"]; exists {
		tags, err := previewTags(v)
		if err != nil {
			return nil, err
		}
		req["resourceTags"] = tags
	}
	runtime := map[string]any{}
	for k, v := range values {
		if k == "sandboxConfig" {
			continue
		}
		if k == "lifecycleHookConfig" {
			runtime[k] = v
			continue
		}
		key, ok := previewRuntimeNames[k]
		if !ok {
			return nil, fmt.Errorf("unrecognized template runtime field %s", k)
		}
		runtime[key] = v
	}
	build, _ := public["buildConfig"].(map[string]any)
	sandbox := previewSubset(build, previewBuildFields...)
	if generation, set := obj(values["sandboxConfig"])["generation"]; set {
		sandbox["generation"] = generation
	} else if create && ordinary {
		sandbox["generation"] = 2
	}
	registry, hasRegistry := build["registryConfig"]
	netKey := "networkConfig"
	if create {
		netKey = "vpcConfig"
	}
	if config, ok := build[netKey]; ok {
		if hasRegistry && registry == nil {
			return nil, &UnsupportedError{Action: action, Reason: "NetworkConfig cannot be combined with a null RegistryConfig"}
		}
		merged := map[string]any{}
		maps.Copy(merged, obj(registry))
		merged["networkConfig"] = config
		sandbox["registryConfig"] = merged
	} else if hasRegistry {
		sandbox["registryConfig"] = registry
	}
	if len(sandbox) > 0 || keyPresent(values, "sandboxConfig") {
		runtime["sandboxConfig"] = sandbox
	}
	if raw, ok := public["runtimeConfig"]; !create && ok && raw == nil {
		if len(runtime) > 0 {
			return nil, &UnsupportedError{Action: action, Reason: "source image fields cannot be combined with a null RuntimeConfig"}
		}
		req["runtimeConfig"] = nil
	} else if values != nil || len(runtime) > 0 {
		req["runtimeConfig"] = runtime
	}
	if actions := previewSubset(build, "copy", "envdInject", "installStorageClients"); len(actions) > 0 {
		req["buildConfig"] = actions
	} else if raw, ok := public["buildConfig"]; ok && len(build) == 0 {
		req["buildConfig"] = raw
	}
	return req, nil
}

func previewSubset(src map[string]any, keys ...string) map[string]any {
	out := map[string]any{}
	for _, key := range keys {
		if v, ok := src[key]; ok {
			out[key] = v
		}
	}
	return out
}

func previewReceipt(in map[string]any) map[string]any {
	return previewSubset(in, "code", "message", "requestId", "success", "httpStatusCode")
}

func previewTemplateIdentity(action string, row map[string]any, team, id string) error {
	actual, ok := row["templateID"].(string)
	if !ok || strings.TrimSpace(actual) == "" || (id != "" && actual != id) {
		return &ContractError{Action: action, Field: "$.templateID"}
	}
	if row["teamID"] != team {
		return &ContractError{Action: action, Field: "$.teamID"}
	}
	return nil
}

func previewTemplateRecord(row map[string]any) map[string]any {
	record := previewSubset(row, "name", "teamName", "createdTime", "resourceTags", "templateType")
	if kind, present := record["templateType"]; !present || kind == "" {
		record["templateType"] = "default"
	}
	record["templateId"] = row["templateID"]
	record["teamId"] = row["teamID"]
	if v, ok := row["resourceGroupID"]; ok {
		record["resourceGroupId"] = v
	}
	if status, ok := row["status"].(map[string]any); ok {
		record["status"] = status
	}
	runtime, _ := row["runtimeConfig"].(map[string]any)
	if runtime != nil {
		public := map[string]any{}
		for k, old := range previewRuntimeNames {
			if v, ok := runtime[old]; ok {
				public[k] = v
			}
		}
		if generation, ok := obj(runtime["sandboxConfig"])["generation"]; ok {
			public["sandboxConfig"] = map[string]any{"generation": generation}
		}
		record["runtimeConfig"] = public
	}
	sandbox, _ := runtime["sandboxConfig"].(map[string]any)
	build := previewSubset(sandbox, previewBuildFields...)
	maps.Copy(build, previewSubset(sandbox, "registryType", "acrInstanceId"))
	stored, _ := row["buildConfig"].(map[string]any)
	maps.Copy(build, previewSubset(stored, "installStorageClients", "envdInject"))
	if copyConfig, ok := stored["copy"].(map[string]any); ok {
		build["copy"] = previewSubset(copyConfig, "enabled", "image", "acrInstanceId", "registryType")
	}
	registry, _ := sandbox["registryConfig"].(map[string]any)
	if net, ok := registry["networkConfig"].(map[string]any); ok {
		build["networkConfig"] = previewSubset(net, "vpcId", "vSwitchId", "securityGroupId")
	}
	if len(build) > 0 {
		record["buildConfig"] = build
	}
	return record
}

// Filter one native page at a time. The caller follows its cursor and retries
// a failed read without replaying earlier pages.
func previewTemplatePage(ctx context.Context, send nativePOPCall, req previewPOPRequest, team string) (wireResponse, error) {
	r, err := req.send(ctx, send)
	if err != nil {
		return r, err
	}
	rows, ok := r.Body["templates"].([]any)
	if !ok {
		return r, &ContractError{Action: req.op.Action, Field: "$.templates"}
	}
	items := make([]any, 0, len(rows))
	for i, item := range rows {
		row, ok := item.(map[string]any)
		if !ok {
			return r, &ContractError{Action: req.op.Action, Field: fmt.Sprintf("$.templates[%d]", i)}
		}
		if err := previewTemplateIdentity(req.op.Action, row, team, ""); err != nil {
			if ce, ok := err.(*ContractError); ok {
				ce.Field = fmt.Sprintf("$.templates[%d]%s", i, strings.TrimPrefix(ce.Field, "$"))
			}
			return r, err
		}
		items = append(items, previewTemplateRecord(row))
	}
	out := previewReceipt(r.Body)
	out["templates"] = items
	if size, ok := r.Body["maxResults"]; ok {
		out["maxResults"] = size
	}
	if raw := r.Body["nextToken"]; raw != nil {
		next, ok := raw.(string)
		if !ok {
			return r, &ContractError{Action: req.op.Action, Field: "$.nextToken"}
		}
		out["nextToken"] = next
	}
	r.Body = out
	return r, nil
}
