package sandbox

import (
	"context"

	"fmt"
	"maps"
	"net/url"
	"strconv"
	"strings"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/native"
)

var previewRuntimeNames = map[string]string{"cpu": "cpu", "memorySize": "memorySize", "diskSize": "diskSize", "allowInternetAccess": "internetAccess", "egressVpcConfig": "vpcConfig", "allowedVpcs": "vpcBindings", "logConfig": "logConfig"}
var previewBuildFields = []string{"image", "osType", "steps", "startCommand", "readyCommand"}

func invokePreviewTemplate(ctx context.Context, send nativePOPCall, op native.Operation, path map[string]string, query url.Values, body map[string]any, guard func(map[string]any) error, memberVerified bool) (wireResponse, error) {
	team := path["teamId"]
	if strings.TrimSpace(team) == "" {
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
	if op.Action == "CreateTemplate" || op.Action == "UpdateTemplate" {
		b, err := previewTemplateBody(op.Action, team, body)
		if err != nil {
			return wireResponse{}, err
		}
		req.body = b
	}
	if op.Action != "CreateTemplate" && !memberVerified {
		detail := req
		detail.op, _ = native.Lookup("GetTemplate")
		detail.body = nil
		r, err := detail.send(ctx, send)
		if err != nil {
			return r, err
		}
		kind, err := previewTemplateIdentity(op.Action, r.Body, team, id)
		if err != nil {
			return r, err
		}
		if kind == "" {
			return r, &UnsupportedError{Action: op.Action, Reason: "template is outside the supported template generation"}
		}
		if guard != nil && kind == "default" {
			if e := guard(r.Body); e != nil {
				return r, e
			}
		}
		if op.Action == "UpdateTemplate" && kind == "layer" {
			return r, &UnsupportedError{Action: op.Action, Reason: "Layer templates cannot be updated"}
		}
		if op.Action == "GetTemplate" {
			out := previewReceipt(r.Body)
			out["template"] = previewTemplateRecord(r.Body, kind)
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
	layer := public["templateType"] == "layer"
	if _, ok := public["clientToken"]; ok {
		return nil, &UnsupportedError{Action: action, Reason: "ClientToken is unavailable for template creation"}
	}
	if v, ok := public["qos"]; ok && !(layer && v == nil) {
		return nil, &UnsupportedError{Action: action, Reason: "template QoS override is unavailable"}
	}
	if !create && hasPreviewNull(public) {
		return nil, &UnsupportedError{Action: action, Reason: "the current template service cannot clear overrides with null"}
	}
	req := map[string]any{}
	if create {
		req["name"], req["teamID"] = public["name"], team
	}
	if layer {
		req["templateType"] = "layer"
	}
	if v, exists := public["resourceTags"]; exists {
		tags, err := previewTags(v)
		if err != nil {
			return nil, err
		}
		req["resourceTags"] = tags
	}
	values, _ := public["runtimeConfig"].(map[string]any)
	runtime := map[string]any{}
	for k, v := range values {
		key, ok := previewRuntimeNames[k]
		if !ok {
			return nil, fmt.Errorf("unrecognized template runtime field %s", k)
		}
		if k != "allowedVpcs" || v != nil {
			runtime[key] = v
		}
	}
	build, _ := public["buildConfig"].(map[string]any)
	sandbox := previewSubset(build, previewBuildFields...)
	if create && !layer {
		sandbox["generation"] = 2
	}
	registry, _ := build["registryConfig"].(map[string]any)
	registry = maps.Clone(registry)
	netKey := "networkConfig"
	if create {
		netKey = "vpcConfig"
	}
	if config, ok := build[netKey]; ok {
		if registry == nil {
			registry = map[string]any{}
		}
		registry["networkConfig"] = config
	}
	if registry != nil {
		sandbox["registryConfig"] = registry
	}
	if len(sandbox) > 0 {
		runtime["sandboxConfig"] = sandbox
	}
	if values != nil || len(runtime) > 0 {
		req["runtimeConfig"] = runtime
	}
	if v, ok := build["installStorageClients"]; ok {
		req["buildConfig"] = map[string]any{"installStorageClients": v}
	}
	return req, nil
}

func hasPreviewNull(v any) bool {
	switch val := v.(type) {
	case nil:
		return true
	case map[string]any:
		for _, child := range val {
			if hasPreviewNull(child) {
				return true
			}
		}
	case []any:
		for _, child := range val {
			if hasPreviewNull(child) {
				return true
			}
		}
	}
	return false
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
	return previewSubset(in, "code", "message", "requestId")
}

func previewTemplateIdentity(action string, row map[string]any, team, id string) (string, error) {
	actual, ok := row["templateID"].(string)
	if !ok || strings.TrimSpace(actual) == "" || (id != "" && actual != id) {
		return "", &ContractError{Action: action, Field: "$.templateID"}
	}
	if row["teamID"] != team {
		return "", &ContractError{Action: action, Field: "$.teamID"}
	}
	if row["templateType"] == "layer" {
		return "layer", nil
	}
	runtime, _ := row["runtimeConfig"].(map[string]any)
	sandbox, _ := runtime["sandboxConfig"].(map[string]any)
	generation, _ := native.Int(sandbox["generation"])
	if (row["templateType"] == nil || row["templateType"] == "" || row["templateType"] == "default") && generation == 2 {
		return "default", nil
	}
	return "", nil
}

func previewTemplateRecord(row map[string]any, kind string) map[string]any {
	record := previewSubset(row, "name", "teamName", "createdTime", "resourceTags")
	record["templateId"] = row["templateID"]
	record["teamId"] = row["teamID"]
	record["templateType"] = kind
	if v, ok := row["resourceGroupID"]; ok {
		record["resourceGroupId"] = v
	}
	if status, ok := row["status"].(map[string]any); ok {
		s := previewSubset(status, "state", "finishedAt")
		if reason, ok := status["reason"].(map[string]any); ok {
			s["reason"] = previewSubset(reason, "message", "step")
		}
		record["status"] = s
	}
	runtime, _ := row["runtimeConfig"].(map[string]any)
	if kind == "default" && runtime != nil {
		public := map[string]any{}
		for k, old := range previewRuntimeNames {
			if v, ok := runtime[old]; ok {
				public[k] = v
			}
		}
		record["runtimeConfig"] = public
	}
	sandbox, _ := runtime["sandboxConfig"].(map[string]any)
	build := previewSubset(sandbox, previewBuildFields...)
	stored, _ := row["buildConfig"].(map[string]any)
	if v, ok := stored["installStorageClients"]; ok {
		build["installStorageClients"] = v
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

// The old list mixes generations. Ask for only the still-needed count on each
// native page so a resumable token never skips a supported entry.
func previewTemplatePage(ctx context.Context, send nativePOPCall, req previewPOPRequest, team string) (wireResponse, error) {
	limit := 20
	if req.query.Has("maxResults") {
		n, err := strconv.Atoi(req.query.Get("maxResults"))
		if err != nil || n < 1 || n > 100 {
			return wireResponse{}, fmt.Errorf("MaxResults must be between 1 and 100")
		}
		limit = n
	}
	items := make([]any, 0, limit)
	seen := map[string]bool{req.query.Get("nextToken"): true}
	for {
		remaining := limit - len(items)
		req.query.Set("maxResults", strconv.Itoa(remaining))
		r, err := req.send(ctx, send)
		if err != nil {
			return r, err
		}
		rows, ok := r.Body["templates"].([]any)
		if !ok || len(rows) > remaining {
			return r, &ContractError{Action: req.op.Action, Field: "$.templates"}
		}
		for _, item := range rows {
			row, ok := item.(map[string]any)
			if !ok {
				return r, &ContractError{Action: req.op.Action, Field: "$.templates[]"}
			}
			kind, err := previewTemplateIdentity(req.op.Action, row, team, "")
			if err != nil {
				return r, err
			}
			if kind != "" {
				items = append(items, previewTemplateRecord(row, kind))
			}
		}
		next := ""
		if v, ok := r.Body["nextToken"]; ok && v != nil {
			next, ok = v.(string)
			if !ok {
				return r, &ContractError{Action: req.op.Action, Field: "$.nextToken"}
			}
		}
		if next != "" && seen[next] {
			return r, &ContractError{Action: req.op.Action, Field: "$.nextToken"}
		}
		if next == "" || len(items) == limit {
			out := previewReceipt(r.Body)
			out["templates"], out["maxResults"] = items, limit
			if next != "" {
				out["nextToken"] = next
			}
			r.Body = out
			return r, nil
		}
		seen[next] = true
		req.query.Set("nextToken", next)
	}
}
