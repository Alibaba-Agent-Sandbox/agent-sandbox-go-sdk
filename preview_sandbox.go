package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

func unsupportedFields(action string, values map[string]any, allowed ...string) error {
	for name := range values {
		if !slices.Contains(allowed, name) {
			return &UnsupportedError{action, "unsupported field " + name}
		}
	}
	return nil
}
func numberAsInt(v any) (int64, bool) {
	switch n := v.(type) {
	case json.Number:
		i, e := n.Int64()
		return i, e == nil
	case int:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		if math.Trunc(n) == n && n >= math.MinInt64 && n < math.MaxInt64 {
			return int64(n), true
		}
	}
	return 0, false
}
func keyPresent(m map[string]any, k string) bool { _, ok := m[k]; return ok }
func encodeValue(v any) string                   { b, _ := json.Marshal(v); return string(b) }

const replacementsHeader = "fc.sandbox.network.header-value-replacements"

func legacyNetwork(values map[string]any) map[string]any {
	if values == nil {
		return nil
	}
	out := maps.Clone(values)
	if rawRules := obj(out["rules"]); rawRules != nil {
		clonedRules := make(map[string]any, len(rawRules))
		for host, entry := range rawRules {
			rules, ok := entry.([]any)
			if !ok {
				clonedRules[host] = entry
				continue
			}
			clonedList := make([]any, len(rules))
			for i, rule := range rules {
				ruleMap := obj(rule)
				if ruleMap == nil {
					clonedList[i] = rule
					continue
				}
				ruleCopy := maps.Clone(ruleMap)
				if rawTr := obj(ruleCopy["transform"]); rawTr != nil {
					tr := maps.Clone(rawTr)
					rawHeaders := obj(tr["headers"])
					var h map[string]any
					if rawHeaders != nil {
						h = maps.Clone(rawHeaders)
					}
					if v, ok := tr["headerValueReplacements"]; ok {
						if h == nil {
							h = map[string]any{}
						}
						h[replacementsHeader] = encodeValue(v)
						delete(tr, "headerValueReplacements")
					}
					if v, ok := tr["tlsSkipVerify"]; ok {
						if h == nil {
							h = map[string]any{}
						}
						h["fc.sandbox.network.tls-skip-verify"] = fmt.Sprint(v)
						delete(tr, "tlsSkipVerify")
					}
					if h != nil {
						tr["headers"] = h
					}
					ruleCopy["transform"] = tr
				}
				clonedList[i] = ruleCopy
			}
			clonedRules[host] = clonedList
		}
		out["rules"] = clonedRules
	}
	if v, ok := out["allowInternetAccess"]; ok {
		out["allow_internet_access"] = v
		delete(out, "allowInternetAccess")
	}
	return out
}

// legacyOAuth attaches the configuration to the gateway's identity rule. The
// destination host/header supplied by the caller selects a user-delegated provider.
func legacyOAuth(oauth, network map[string]any) error {
	headers := map[string]any{}
	if entries, ok := oauth["m2m"].([]any); ok {
		providers := map[string]any{}
		for _, value := range entries {
			entry := obj(value)
			name := stringField(entry, "provider")
			if _, duplicate := providers[name]; duplicate {
				return errors.New("sandbox: duplicate OAuth M2M provider")
			}
			opts := maps.Clone(entry)
			delete(opts, "provider")
			providers[name] = opts
		}
		headers["fc.sandbox.identity.oauth.m2m.options"] = encodeValue(providers)
	}
	for field, suffix := range map[string]string{"userId": "userId", "jwt": "jwt", "authorizationState": "state", "callbackUrl": "callbackUrl"} {
		if v, ok := oauth[field]; ok {
			headers["fc.sandbox.identity.oauth.userFederation."+suffix] = v
		}
	}
	if len(headers) > 0 {
		rules := maps.Clone(obj(network["rules"]))
		if rules == nil {
			rules = map[string]any{}
		}
		items, _ := rules["@fc.sandbox.identity"].([]any)
		rules["@fc.sandbox.identity"] = append(slices.Clone(items), map[string]any{"transform": map[string]any{"headers": headers}})
		network["rules"] = rules
	}
	return nil
}

func legacyCreate(b map[string]any) (map[string]any, error) {
	out := map[string]any{"secure": true}
	if v, ok := b["templateName"].(string); ok {
		out["templateName"] = v
	} else {
		var source string
		for _, k := range []string{"templateId", "snapshotId", "snapshotName"} {
			if v, ok := b[k].(string); ok {
				source = v
				break
			}
		}
		out["templateID"] = source
	}
	for _, k := range []string{"envVars", "timeout", "volumeMounts", "secure", "mcp", "autoPauseMemory"} {
		if v, ok := b[k]; ok {
			out[k] = v
		}
	}
	action := stringField(b, "onTimeout")
	switch action {
	case "pause_filesystem":
		if b["autoPauseMemory"] == true {
			return nil, &ControlValidationError{"CreateSandbox", "request", "$.body.autoPauseMemory"}
		}
		out["autoPause"], out["autoPauseMemory"] = true, false
	case "pause", "kill":
		out["autoPause"] = action == "pause"
	}
	if v, ok := b["autoResume"]; ok {
		out["autoResume"] = map[string]any{"enabled": v}
	}
	meta := maps.Clone(obj(b["metadata"]))
	if meta == nil {
		meta = map[string]any{}
	}
	if layers, ok := b["layerTemplateMounts"].([]any); ok {
		mounts := make([]map[string]any, 0, len(layers))
		for _, v := range layers {
			m := obj(v)
			mounts = append(mounts, map[string]any{"mountPath": m["mountDir"], "layerTemplates": m["layerTemplates"]})
		}
		meta["layerTemplateMounts"] = encodeValue(mounts)
	}
	for k, suffix := range map[string]string{"ingressVpcConfig": "portforwardvpc", "egressVpcConfig": "vpc"} {
		if v, ok := b[k]; ok {
			meta["fc.sandbox.network."+suffix] = encodeValue(v)
		}
	}
	if v, ok := b["sandboxId"]; ok {
		meta["fc.sandbox.id"] = v
	}
	rawNetwork := obj(b["network"])
	explicitEmptyNetwork := rawNetwork != nil && len(rawNetwork) == 0
	network := legacyNetwork(rawNetwork)
	if allow, ok := network["allow_internet_access"]; ok {
		out["allow_internet_access"] = allow
		delete(network, "allow_internet_access")
	}
	iam := obj(b["iam"])
	if tokens, present := iam["tokens"]; present {
		out["iam"] = map[string]any{"tokens": tokens}
	} else if iam != nil && len(iam) == 0 {
		out["iam"] = map[string]any{}
	}
	if id := obj(iam["managedIdentity"]); id != nil {
		if oauth := obj(id["oauth"]); oauth != nil {
			if network == nil {
				network = map[string]any{}
			}
			if err := legacyOAuth(oauth, network); err != nil {
				return nil, err
			}
		}
		for k, suffix := range map[string]string{"name": "name", "sessionPolicy": "role.policy", "roleDomains": "role.domains", "failStrategy": "role.failStrategy"} {
			if v, ok := id[k]; ok {
				if k == "sessionPolicy" || k == "roleDomains" {
					v = encodeValue(v)
				}
				meta["fc.sandbox.identity."+suffix] = v
			}
		}
	}
	if len(meta) != 0 || b["metadata"] != nil {
		out["metadata"] = meta
	} else if keyPresent(b, "metadata") {
		out["metadata"] = nil
	}
	if len(network) > 0 || explicitEmptyNetwork {
		out["network"] = network
	} else if keyPresent(b, "network") && b["network"] == nil {
		out["network"] = nil
	}
	return out, nil
}

func (c *Client) previewSandbox(ctx context.Context, action string, p map[string]string, q url.Values, b map[string]any, idempotencyKey *string, resolvedKey ...string) (wireResponse, error) {
	var r wireResponse
	team, id := p["teamId"], p["sandboxId"]
	if strings.TrimSpace(team) == "" || c.apiKey != "" && c.keyTeam != team {
		return r, errors.New("sandbox: Team must match the configured credential")
	}
	if c.sandboxEndpoint == "" {
		return r, &UnsupportedError{action, "a custom control origin requires SandboxEndpoint"}
	}
	method, path := "POST", "/sandboxes"
	if id != "" {
		path += "/" + escapeID(id)
	}
	query := url.Values{}
	var body map[string]any
	var err error
	switch action {
	case "ListSandboxes":
		for name := range q {
			if name != "nextToken" && name != "state" && name != "maxResults" && name != "metadata" && name != "order" && name != "startedAfter" {
				return r, &UnsupportedError{action, "unsupported filter " + name}
			}
		}
		if states, ok := q["state"]; ok {
			query.Set("state", strings.Join(states, ","))
		}
		if q.Has("maxResults") {
			query.Set("limit", q.Get("maxResults"))
		}
		for _, field := range []string{"metadata", "order", "startedAfter", "nextToken"} {
			if q.Has(field) {
				query.Set(field, q.Get(field))
			}
		}
		method, path = "GET", "/v2/sandboxes"
	case "CreateSandbox":
		body, err = legacyCreate(b)
	case "AppendSandboxMounts":
		path += "/fc-volume-mounts"
		body = b
	case "GetSandbox":
		method = "GET"
	case "DeleteSandbox":
		method = "DELETE"
	case "PauseSandbox", "ConnectSandbox":
		body = b
		if body == nil {
			body = map[string]any{}
		}
		if action == "PauseSandbox" {
			path += "/pause"
		} else {
			path += "/connect"
		}
	case "UpdateSandbox":
		switch {
		case len(b) == 1 && keyPresent(b, "timeout"):
			path += "/timeout"
			body = b
		case len(b) == 1 && keyPresent(b, "network"):
			method = "PUT"
			path += "/network"
			body = legacyNetwork(obj(b["network"]))
		default:
			return r, &UnsupportedError{action, "update Timeout and Network in separate calls"}
		}
	case "AllocateSandboxL4Endpoint":
		path += "/fc-l4-ip"
		body = b
	}
	if err != nil {
		return r, err
	}
	req, _, err := c.request(ctx, method, c.sandboxEndpoint+path, query, body)
	if err != nil {
		return r, err
	}
	key := c.apiKey
	if key == "" && len(resolvedKey) > 0 {
		key = resolvedKey[0]
	}
	if key == "" {
		key, err = c.teamKey(ctx, team)
		if err != nil {
			return r, err
		}
	}
	req.Header.Set("X-API-Key", key)
	if action == "CreateSandbox" && idempotencyKey != nil {
		req.Header.Set("Idempotency-Key", *idempotencyKey)
	}

	var data any
	if (method == http.MethodGet || action == "ConnectSandbox") && c.retries > 0 {
		r, err = c.readAttempts(ctx, c.sandboxEndpoint, func(current context.Context) (wireResponse, error) {
			attempt, _, e := c.request(current, method, c.sandboxEndpoint+path, query, body)
			if e != nil {
				return wireResponse{}, e
			}
			attempt.Header.Set("X-API-Key", key)
			var receipt wireResponse
			receipt, data, e = c.do(attempt)
			return receipt, e
		})
	} else {
		r, data, err = c.do(req)
	}
	r.teamKey = key
	if err != nil {
		var api *APIError
		if action == "CreateSandbox" && errors.As(err, &api) {
			api.SandboxID = createErrorSandboxID(obj(data), b, team)
		}
		return r, err
	}
	status, m := r.Metadata.StatusCode, obj(data)
	bad := func(field string) error { return &ContractError{Action: action, Field: field} }
	switch action {
	case "CreateSandbox", "ConnectSandbox", "GetSandbox":
		conn := action != "GetSandbox"
		if status != 200 && !(conn && status == 201) {
			return r, bad("status")
		}
		expected := id
		if action == "CreateSandbox" {
			expected = stringField(b, "sandboxId")
		}
		secure, supplied := m["secure"]
		if !supplied {
			secure = b["secure"]
			if action == "ConnectSandbox" {
				secure = !c.envdAuthDisabled
			}
		}
		r.envdAuthDisabled = (secure == false)
		row, e := sandboxRecord(m, expected, team, conn, r.envdAuthDisabled)
		if e != nil {
			// A validated instance ID can still be returned with an invalid data
			// connection. Keep the reported source to check whether it can be recorded.
			var invalid *ContractError
			if action == "CreateSandbox" && errors.As(e, &invalid) && invalid.SandboxID != "" {
				invalid.TemplateID = stringField(m, "templateID")
				r.Body = map[string]any{"sandbox": map[string]any{"templateId": m["templateID"]}}
			}
			return r, e
		}
		extra := gatewayExtraFields(m)
		if !conn {
			if token, present := m["envdAccessToken"]; present {
				extra["envdAccessToken"] = token
			}
		}
		r.sandboxExtensions = []map[string]any{extra}
		r.Body = map[string]any{"sandbox": row}
		for _, k := range []string{"code", "message", "requestId"} {
			if v, ok := m[k].(string); ok {
				r.Body[k] = v
			}
		}
		if conn {
			r.EnvdVersion = stringField(m, "envdVersion")
			if !printableToken(r.EnvdVersion) {
				invalid := &ContractError{Action: action, Field: "envdVersion", SandboxID: stringField(row, "sandboxId")}
				if action == "CreateSandbox" {
					invalid.TemplateID = stringField(row, "templateId")
				}
				return r, invalid
			}
		}
	case "ListSandboxes":
		rows, ok := data.([]any)
		if !ok || status != 200 {
			return r, bad("list")
		}
		items := make([]any, 0, len(rows))
		r.sandboxExtensions = make([]map[string]any, 0, len(rows))
		for _, v := range rows {
			item, e := sandboxRecord(obj(v), "", team, false, false)
			if e != nil {
				return r, e
			}
			items = append(items, item)
			r.sandboxExtensions = append(r.sandboxExtensions, gatewayExtraFields(obj(v)))
		}
		r.Body = map[string]any{"sandboxes": items}
		if r.nextTokenPresent {
			r.Body["nextToken"] = r.nextToken
		}
	case "AllocateSandboxL4Endpoint":
		if status != 200 {
			return r, bad("endpoint")
		}
		if _, ok := m["host"].(string); !ok {
			return r, bad("$.host")
		}
		for _, field := range []string{"port", "internalPort"} {
			if n, ok := numberAsInt(m[field]); !ok || n < math.MinInt32 || n > math.MaxInt32 {
				return r, bad("$." + field)
			}
		}
		if _, ok := m["protocol"].(string); !ok {
			return r, bad("$.protocol")
		}
		r.Body = map[string]any{"endpoint": m}
	case "PauseSandbox", "DeleteSandbox", "AppendSandboxMounts":
		if status == 204 && data == nil {
			r.Body = map[string]any{}
		} else if status == 200 && m != nil {
			r.Body = m
		} else {
			return r, bad("receipt")
		}
	case "UpdateSandbox":
		if (status == 204 && data == nil) || (status == 200 && m != nil && len(m) == 0) {
			r.Body = map[string]any{"sandbox": map[string]any{}}
		} else if status == 200 && m != nil {
			row, e := sandboxRecord(m, id, team, false, false)
			if e != nil {
				return r, e
			}
			extra := gatewayExtraFields(m)
			if token, present := m["envdAccessToken"]; present {
				extra["envdAccessToken"] = token
			}
			r.sandboxExtensions = []map[string]any{extra}
			r.Body = map[string]any{"sandbox": row}
		} else {
			return r, bad("receipt")
		}
	}
	return r, nil
}

func createErrorSandboxID(reply, request map[string]any, team string) string {
	for _, field := range []string{"teamID", "teamId"} {
		if value := reply[field]; value != nil && value != team {
			return ""
		}
	}
	rawID, present := reply["sandboxID"]
	if !present {
		rawID = reply["sandboxId"]
	}
	id, _ := rawID.(string)
	if requested, supplied := request["sandboxId"]; supplied && id != requested {
		return ""
	}
	return id
}

// gatewayExtraFields preserves extensions outside the fields adapted below.
// Credentials and raw authentication/network containers have dedicated handling.
func gatewayExtraFields(raw map[string]any) map[string]any {
	out := maps.Clone(raw)
	if out == nil {
		out = map[string]any{}
	}
	for _, key := range []string{
		"sandboxID", "teamID", "teamId", "templateID", "templateName", "resourceTags", "snapshotID", "snapshotId",
		"state", "startedAt", "endAt", "metadata", "network", "lifecycle",
		"domain", "allowInternetAccess", "volumeMounts",
		"envdAccessToken", "accessToken", "trafficAccessToken", "apiKey", "accessKeyId", "accessKeySecret",
		"securityToken", "token", "password", "iam", "oauth", "envVars",
	} {
		delete(out, key)
	}
	return out
}

func sandboxRecord(m map[string]any, expected, team string, connection, authDisabled bool) (map[string]any, error) {
	id := stringField(m, "sandboxID")
	if id == "" || expected != "" && expected != id {
		return nil, &ContractError{Action: "Sandbox", Field: "sandboxID"}
	}
	row := map[string]any{"sandboxId": id}
	for _, k := range []string{"teamId", "teamID"} {
		if v := m[k]; v != nil {
			if v != team {
				return nil, &ContractError{Action: "Sandbox", Field: k}
			}
			row["teamId"] = team
		}
	}
	bad := func(field string) error { return &ContractError{Action: "Sandbox", Field: field, SandboxID: id} }
	if _, ok := m["state"].(string); !connection && !ok {
		return nil, bad("state")
	}
	for _, k := range []string{"state", "startedAt", "endAt"} {
		if m[k] != nil {
			row[k] = m[k]
		}
	}
	for _, key := range []string{"snapshotID", "snapshotId"} {
		if snapshot, ok := m[key].(string); ok {
			row["snapshotId"] = snapshot
			break
		}
	}
	if v, ok := m["templateID"].(string); ok {
		row["templateId"] = v
	}
	for _, key := range []string{"templateName", "resourceTags"} {
		if value, present := m[key]; present {
			row[key] = value
		}
	}
	if !connection && m["templateID"] != nil {
		if _, ok := m["templateID"].(string); !ok {
			return nil, bad("templateID")
		}
	}
	for _, k := range []string{"metadata", "network", "lifecycle"} {
		if m[k] != nil && obj(m[k]) == nil {
			return nil, bad(k)
		}
	}
	if v := obj(m["metadata"]); v != nil {
		row["metadata"] = v
	}
	if v := m["cpuCount"]; v != nil {
		row["cpu"] = v
	}
	for old, new := range map[string]string{"memoryMB": "memorySize", "diskSizeMB": "diskSize"} {
		if v := m[old]; v != nil {
			n, ok := numberAsInt(v)
			if !ok {
				return nil, bad(old)
			}
			// The hosted gateway and POP report the same allocation in MB.
			if math.MinInt32 <= n && n <= math.MaxInt32 {
				row[new] = n
			}
		}
	}
	if raw, found := m["volumeMounts"]; !connection && found {
		mounts, ok := raw.([]any)
		if !ok {
			return nil, bad("volumeMounts")
		}
		public := make([]any, 0, len(mounts))
		for _, item := range mounts {
			mount := obj(item)
			name, named := mount["name"].(string)
			path, located := mount["path"].(string)
			if !named || !located {
				return nil, bad("volumeMounts")
			}
			public = append(public, map[string]any{"name": name, "path": path})
		}
		row["volumeMounts"] = public
	}
	network := map[string]any{}
	rawNetwork := obj(m["network"])
	for _, k := range []string{"allowPublicTraffic", "maskRequestHost", "allowOut", "denyOut"} {
		if v := rawNetwork[k]; v != nil {
			network[k] = v
		}
	}
	if rules, ok := rawNetwork["rules"]; ok {
		network["rules"] = rules
	}
	if domain, present := m["domain"]; !connection && present {
		row["sandboxDomain"] = domain
	}
	if ports, present := rawNetwork["httpsPorts"]; present {
		network["httpsPorts"] = ports
	}
	if proxy, present := rawNetwork["egressProxy"]; present {
		if proxy != nil {
			fields, ok := proxy.(map[string]any)
			if !ok {
				return nil, bad("network.egressProxy")
			}
			proxy = previewSubset(fields, "address", "username")
		}
		network["egressProxy"] = proxy
	}
	if value, present := m["allowInternetAccess"]; present {
		network["allowInternetAccess"] = value
	}
	if len(network) > 0 {
		row["network"] = network
	}
	for _, k := range []string{"onTimeout", "autoResume"} {
		if v := obj(m["lifecycle"])[k]; v != nil {
			row[k] = v
		}
	}
	if connection {
		for old, new := range map[string]string{"domain": "domain", "envdAccessToken": "accessToken"} {
			if old == "envdAccessToken" && m[old] == nil && authDisabled {
				continue
			}
			s := stringField(m, old)
			if !printableToken(s) {
				return nil, bad(old)
			}
			row[new] = s
		}
		if token := m["trafficAccessToken"]; token != nil {
			if _, ok := token.(string); !ok {
				return nil, bad("trafficAccessToken")
			}
			row["trafficAccessToken"] = token
		}
	}
	return row, nil
}
