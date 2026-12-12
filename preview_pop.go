package sandbox

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/native"
)

const previewPOPVersion = "2026-08-20"
const maxPreviewPageNumber = 10_000

type nativePOPCall func(context.Context, string, string, string, string, url.Values, map[string]any) (wireResponse, error)

type previewPOPRequest struct {
	op    native.Operation
	path  string
	query url.Values
	body  map[string]any
}

func invokePreviewPOP(ctx context.Context, send nativePOPCall, endpoint, action string, path map[string]string, query url.Values, body map[string]any) (wireResponse, error) {
	op, ok := native.Lookup(action)
	if !ok {
		return wireResponse{}, fmt.Errorf("unknown preview POP action %q", action)
	}
	if team, ok := path["teamId"]; ok && strings.TrimSpace(team) == "" {
		return wireResponse{}, fmt.Errorf("TeamID must be nonempty")
	}
	switch action {
	case "CreateTemplate", "GetTemplate", "ListTemplates", "UpdateTemplate", "DeleteTemplate":
		return invokePreviewTemplate(ctx, send, op, path, query, body, false)
	}
	req, err := makePreviewPOPRequest(op, endpoint, action, path, query, body)
	if err != nil {
		return wireResponse{}, err
	}
	switch action {
	case "UpdateApiKey", "ResetApiKey", "DeleteApiKey":
		// The current mutation URL contains only the immutable Key ID. The
		// caller's Team must match an independently returned record before use.
		if team := path["teamId"]; team != "" {
			checked, err := invokePreviewPOP(ctx, send, endpoint, "DescribeApiKey", path, nil, nil)
			if err != nil {
				return checked, err
			}
			if stringField(obj(checked.Body["apiKey"]), "teamId") != team {
				return checked, &ContractError{Action: "DescribeApiKey", Field: "$.apiKey.teamID",
					RequestID: checked.Metadata.RequestID, StatusCode: checked.Metadata.StatusCode}
			}
		}
	}
	r, err := req.send(ctx, send)
	if err != nil {
		return r, err
	}
	if err = guardPreviewScope(action, path, r.Body); err != nil {
		return r, err
	}
	data, err := op.Project(r.Body)
	if err != nil {
		return r, &ContractError{Action: action, Field: err.Error()}
	}
	if key, ok := data["apiKey"].(map[string]any); ok {
		for _, k := range []string{"ipWhitelist", "ipBlacklist"} {
			if _, exists := key[k]; !exists {
				if v, found := r.Body[k]; found {
					key[k] = v
				}
			}
		}
	}
	r.Metadata.EnvelopeFields = previewSubset(r.Body, "success", "httpStatusCode", "ipWhitelist", "ipBlacklist")
	if action == "ListTeams" || action == "ListApiKeys" {
		if err := req.completeNumberedPage(&r, data); err != nil {
			return r, err
		}
	}
	r.Body = data
	return r, nil
}

func (req previewPOPRequest) send(ctx context.Context, send nativePOPCall) (wireResponse, error) {
	if req.body != nil {
		if field, err := native.Validate("body_"+req.op.Action, req.body); err != nil {
			return wireResponse{}, &ControlValidationError{Operation: req.op.Action, Direction: "request", Field: "$.body" + field}
		}
	}
	r, err := send(ctx, req.op.Action, previewPOPVersion, req.op.Method, req.path, req.query, req.body)
	if err != nil {
		return r, err
	}
	if id, ok := r.Body["requestId"].(string); ok && strings.TrimSpace(id) != "" {
		r.Metadata.RequestID = id
	}
	status := r.Metadata.StatusCode
	ok := slices.Contains(req.op.Statuses, status) || status == 201 && strings.HasPrefix(req.op.Action, "Create") && slices.Contains(req.op.Statuses, 200)
	if !ok {
		return r, &ContractError{Action: req.op.Action, Field: "$.status"}
	}
	if r.Body == nil {
		return r, &ContractError{Action: req.op.Action, Field: "$.body"}
	}
	codeVal, hasCode := r.Body["code"]
	if !hasCode {
		codeVal, hasCode = r.Body["Code"]
	}
	code, _ := codeVal.(string)
	embedded, _ := native.Int(r.Body["httpStatusCode"])
	if (req.op.ReceiptCode != "" && hasCode && code != req.op.ReceiptCode) || (req.op.Success && r.Body["success"] == false) || (req.op.HTTPStatusCode && embedded >= 400 && embedded <= 599) {
		return r, newAPIError(r.Metadata, r.Body, "")
	}
	schemaStatus := status
	if !slices.Contains(req.op.Statuses, status) {
		schemaStatus = 200
	}
	name := "res_" + req.op.Action + "_" + strconv.Itoa(schemaStatus)
	validation := r.Body
	if id, present := r.Body["requestId"]; r.Metadata.RequestID != "" && id != r.Metadata.RequestID {
		validation = maps.Clone(r.Body)
		validation["requestId"] = r.Metadata.RequestID
		if present {
			r.Body = validation
		}
	}
	if field, err := native.Validate(name, validation); err != nil {
		return r, &ContractError{Action: req.op.Action, Field: "$" + field}
	}
	return r, nil
}

func makePreviewPOPRequest(op native.Operation, endpoint, action string, path map[string]string, query url.Values, body map[string]any) (previewPOPRequest, error) {
	req := previewPOPRequest{op: op, path: op.Path, query: make(url.Values)}
	if body != nil {
		req.body = make(map[string]any)
	}
	values := make(map[string]any, len(body)+len(path)+len(query))
	maps.Copy(values, body)
	for k, v := range path {
		values[k] = v
	}
	for k, vs := range query {
		if len(vs) != 1 {
			return req, fmt.Errorf("%s: %s expects one query value", action, k)
		}
		values[k] = vs[0]
	}
	if action == "CreateSnapshot" {
		for _, k := range []string{"clientToken", "snapshotRetention"} {
			if _, found := values[k]; found {
				return req, &UnsupportedError{Action: action, Reason: "the current snapshot API cannot set " + k}
			}
		}
	}
	if v, ok := values["name"]; ok {
		for _, name := range []string{"Team", "ApiKey", "Volume"} {
			if strings.Contains(action, name) {
				delete(values, "name")
				values[map[string]string{"Team": "teamName", "ApiKey": "apiKeyName", "Volume": "volumeName"}[name]] = v
				break
			}
		}
	}
	if strings.HasSuffix(action, "TeamQuota") {
		values["tagValue"] = values["teamId"]
		delete(values, "teamId")
		if v, ok := values["memorySize"]; ok {
			n, valid := native.Int(v)
			if !valid || (n != -1 && (n < 0 || n%1024 != 0)) {
				return req, &UnsupportedError{Action: action, Reason: "MemorySize must be expressible in whole GB"}
			}
			if n != -1 {
				n /= 1024
			}
			delete(values, "memorySize")
			values["memoryGB"] = n
		}
		if v, ok := values["cpu"]; ok {
			n, valid := native.Int(v)
			if !valid {
				return req, &UnsupportedError{Action: action, Reason: "CPU quota must be a whole number"}
			}
			values["cpu"] = n
		}
	}
	if action == "CreateVolume" || action == "UpdateVolume" {
		mount := map[string]any{}
		for _, k := range []string{"role", "vpcConfig"} {
			if v, ok := values[k]; ok {
				mount[k] = v
				delete(values, k)
			}
		}
		if len(mount) > 0 {
			values["mountConfig"] = mount
		}
		for _, k := range []string{"agenticFsVolumeConfig", "juiceFsVolumeConfig"} {
			if value, ok := values[k]; ok {
				old, ok := value.(map[string]any)
				if !ok {
					return req, fmt.Errorf("invalid %s", k)
				}
				converted := map[string]any{}
				for field, v := range old {
					key := native.WireName(field)
					if k == "juiceFsVolumeConfig" && field == "name" {
						key = "volumeName"
					}
					converted[key] = v
				}
				values[k] = converted
			}
		}
	}
	if action == "CreateSnapshot" || action == "ListSnapshots" {
		if v, found := values["resourceTags"]; found {
			tags, err := previewTags(v)
			if err != nil {
				return req, err
			}
			values["resourceTags"] = tags
		}
	}
	switch action {
	case "ListTeams", "ListApiKeys":
		number, size, err := previewNumberedPage(endpoint, action, path, query)
		if err != nil {
			return req, err
		}
		delete(values, "nextToken")
		delete(values, "maxResults")
		if number > 0 {
			values["pageNumber"] = number
		}
		if size > 0 {
			values["pageSize"] = size
		}
	}
	switch action {
	case "DescribeApiKey", "UpdateApiKey", "ResetApiKey", "DeleteApiKey":
		delete(values, "teamId")
	}
	for key, v := range values {
		wire := native.WireName(key)
		switch op.Locations[wire] {
		case "path":
			segment, ok := v.(string)
			if !ok || segment == "" {
				return req, fmt.Errorf("invalid path parameter %s", key)
			}
			req.path = strings.ReplaceAll(req.path, "{"+wire+"}", escapeID(segment))
		case "query":
			switch value := v.(type) {
			case string:
				req.query.Set(wire, value)
			default:
				b, err := previewQueryJSON(v)
				if err != nil {
					return req, err
				}
				req.query.Set(wire, b)
			}
		case "body":
			if req.body == nil {
				req.body = make(map[string]any)
			}
			req.body[wire] = v
		default:
			return req, &UnsupportedError{Action: action, Reason: "the current service does not accept " + key}
		}
	}
	if strings.ContainsAny(req.path, "{}") {
		return req, fmt.Errorf("missing path parameter for %s", action)
	}
	return req, nil
}

func previewQueryJSON(v any) (string, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(b.String(), "\n"), nil
}

func previewTags(input any) ([]any, error) {
	var rows []map[string]string
	var raw []byte
	if s, ok := input.(string); ok {
		raw = []byte(s)
	} else {
		var err error
		raw, err = json.Marshal(input)
		if err != nil {
			return nil, err
		}
	}
	if err := json.Unmarshal(raw, &rows); err != nil || rows == nil {
		return nil, fmt.Errorf("resourceTags must be a list of string-valued objects")
	}
	result := make([]any, len(rows))
	for i, row := range rows {
		tag := map[string]any{}
		result[i] = tag
		for key, v := range row {
			switch key {
			case "tagKey":
				tag["key"] = v
			case "tagValue":
				tag["value"] = v
			default:
				return nil, fmt.Errorf("unknown resourceTags field")
			}
		}
	}
	return result, nil
}

func previewNumberedPage(endpoint, action string, path map[string]string, query url.Values) (number, size int, err error) {
	if query.Has("maxResults") {
		size, err = strconv.Atoi(query.Get("maxResults"))
		if err != nil || size < 1 || size > 100 {
			return 0, 0, &UnsupportedError{Action: action, Reason: "MaxResults must be between 1 and 100"}
		}
	}
	number = 1
	if query.Has("pageNumber") {
		if query.Has("nextToken") {
			return 0, 0, &UnsupportedError{Action: action, Reason: "specify either PageNumber or NextToken"}
		}
		number, err = strconv.Atoi(query.Get("pageNumber"))
		if err != nil || number < 1 || number > maxPreviewPageNumber {
			return 0, 0, &UnsupportedError{Action: action, Reason: "PageNumber must be between 1 and 10000"}
		}
	}
	if query.Has("nextToken") {
		page := query.Get("nextToken")
		minimum := 1
		if strings.HasPrefix(page, "preview-go.") {
			// Earlier SDKs included the query fingerprint and the next page number.
			filters := url.Values{}
			for k, v := range query {
				if k != "nextToken" && k != "maxResults" && k != "pageNumber" {
					if k == "qos" {
						k = "plan"
					}
					filters[k] = v
				}
			}
			scope, _ := json.Marshal([]any{endpoint, action, path, filters.Encode(), size})
			prefix := fmt.Sprintf("preview-go.%x.", sha256.Sum256(scope))
			var ok bool
			if page, ok = strings.CutPrefix(page, prefix); !ok {
				return 0, 0, &UnsupportedError{Action: action, Reason: "this continuation belongs to a different query"}
			}
			minimum = 2
		}
		number, err = strconv.Atoi(page)
		if err != nil || strconv.Itoa(number) != page || number < minimum || number > maxPreviewPageNumber {
			return 0, 0, &UnsupportedError{Action: action, Reason: "NextToken must be a page number from 1 to 10000 or a continuation from the same query"}
		}
	}
	return number, size, nil
}

func (req previewPOPRequest) completeNumberedPage(r *wireResponse, data map[string]any) error {
	number, nok := native.Int(r.Body["pageNumber"])
	size, sok := native.Int(r.Body["pageSize"])
	total, tok := native.Int(r.Body["total"])
	items, _ := data[req.op.Items].([]any)
	requestedPage := req.query.Get("pageNumber")
	if requestedPage == "" {
		requestedPage = "1"
	}
	if !nok || !sok || !tok || total < 0 || size <= 0 || strconv.FormatInt(number, 10) != requestedPage ||
		(req.query.Has("pageSize") && strconv.FormatInt(size, 10) != req.query.Get("pageSize")) || int64(len(items)) > max(int64(0), min(size, total-(number-1)*size)) {
		return &ContractError{Action: req.op.Action, Field: "$.pagination"}
	}
	if r.Metadata.EnvelopeFields == nil {
		r.Metadata.EnvelopeFields = map[string]any{}
	}
	maps.Copy(r.Metadata.EnvelopeFields, map[string]any{"pageNumber": number, "pageSize": size, "total": total})
	data["maxResults"] = size
	if number*size < total && number < maxPreviewPageNumber {
		data["nextToken"] = strconv.FormatInt(number+1, 10)
	} else {
		delete(data, "nextToken")
	}
	return nil
}

func guardPreviewScope(action string, path map[string]string, payload map[string]any) error {
	team := path["teamId"]
	checkKey := func(value any) error {
		row, ok := value.(map[string]any)
		if !ok {
			return &ContractError{Action: action, Field: "$.apiKey"}
		}
		if returned, present := row["teamID"]; present && team != "" && returned != team {
			return &ContractError{Action: action, Field: "$.apiKey.teamID"}
		}
		if id, ok := path["apiKeyId"]; ok && row["apiKeyID"] != id {
			return &ContractError{Action: action, Field: "$.apiKey.apiKeyID"}
		}
		return nil
	}
	if strings.Contains(action, "ApiKey") {
		switch action {
		case "ListApiKeys":
			rows, ok := payload["apiKeys"].([]any)
			if !ok {
				return &ContractError{Action: action, Field: "$.apiKeys"}
			}
			for _, row := range rows {
				if err := checkKey(row); err != nil {
					return err
				}
			}
		case "DeleteApiKey":
		default:
			if err := checkKey(payload["apiKey"]); err != nil {
				return err
			}
		}
	}
	if team == "" {
		return nil
	}
	for _, k := range []string{"team", "volume", "snapshot", "quota"} {
		row, ok := payload[k].(map[string]any)
		if !ok {
			continue
		}
		teamKey := "teamID"
		if k == "quota" {
			teamKey = "tagValue"
		}
		if v, present := row[teamKey]; present && v != team {
			return &ContractError{Action: action, Field: "$." + k + "." + teamKey}
		}
		for _, id := range []string{"volumeId", "snapshotId", "templateId"} {
			if expected, found := path[id]; found {
				if value, exists := row[native.WireName(id)]; exists && value != expected {
					return &ContractError{Action: action, Field: "$." + k + "." + id}
				}
			}
		}
	}
	for _, k := range []string{"volumes", "snapshots"} {
		rows, _ := payload[k].([]any)
		for _, item := range rows {
			row, ok := item.(map[string]any)
			if _, present := row["teamID"]; !ok || (present && row["teamID"] != team) {
				return &ContractError{Action: action, Field: "$." + k + "[].teamID"}
			}
		}
	}
	return nil
}
