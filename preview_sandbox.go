package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var snapshotName = regexp.MustCompile(`^[^/:]+/[_A-Za-z][-_A-Za-z0-9]{0,63}(:[_A-Za-z][-_A-Za-z0-9]{0,63})?$`)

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

func legacyNetwork(values map[string]any, create bool) (map[string]any, error) {
	allowed := []string{"allowInternetAccess", "allowOut", "denyOut", "rules", "httpsPorts"}
	if create {
		allowed = append(allowed, "allowPublicTraffic", "maskRequestHost")
	}
	if e := unsupportedFields("network", values, allowed...); e != nil {
		return nil, e
	}
	for host, entry := range obj(values["rules"]) {
		rules, _ := entry.([]any)
		for _, rule := range rules {
			tr := obj(obj(rule)["transform"])
			if tr == nil {
				continue
			}
			h := obj(tr["headers"])
			if h == nil {
				h = map[string]any{}
			}
			if v, ok := tr["headerValueReplacements"]; ok {
				h["fc.sandbox.network.header-value-replacements"] = encodeValue(v)
				delete(tr, "headerValueReplacements")
			}
			if v, ok := tr["tlsSkipVerify"]; ok {
				_, p, e := net.SplitHostPort(host)
				port, e2 := strconv.Atoi(p)
				if e != nil || e2 != nil || port < 1 || port > 65535 {
					return nil, errors.New("sandbox: TLS rule requires host:port")
				}
				h["fc.sandbox.network.tls-skip-verify"] = fmt.Sprint(v)
				delete(tr, "tlsSkipVerify")
			}
			if len(h) > 0 {
				tr["headers"] = h
			}
		}
	}
	if v, ok := values["allowInternetAccess"]; ok {
		values["allow_internet_access"] = v
		delete(values, "allowInternetAccess")
	}
	return values, nil
}

// legacyOAuth attaches the configuration to the gateway's identity rule. The
// destination host/header supplied by the caller selects a user-delegated provider.
func legacyOAuth(oauth, network map[string]any) error {
	if err := unsupportedFields("CreateSandbox", oauth, "m2m", "userFederation", "userId", "jwt", "authorizationState", "callbackUrl"); err != nil {
		return err
	}
	headers := map[string]any{}
	if entries, ok := oauth["m2m"].([]any); ok {
		providers := map[string]any{}
		for _, value := range entries {
			entry := obj(value)
			if err := unsupportedFields("CreateSandbox", entry, "provider", "scopes", "customParameters"); err != nil {
				return err
			}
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
	rules := obj(network["rules"])
	entries, _ := oauth["userFederation"].([]any)
	for _, value := range entries {
		entry := obj(value)
		if err := unsupportedFields("CreateSandbox", entry, "provider"); err != nil {
			return err
		}
		ref := "${fc.sandbox.identity.oauth.userFederation:" + stringField(entry, "provider") + "}"
		found := false
		for host, values := range rules {
			if host == "@fc.sandbox.identity" {
				continue
			}
			items, _ := values.([]any)
			for _, item := range items {
				for _, text := range obj(obj(obj(item)["transform"])["headers"]) {
					v, _ := text.(string)
					if strings.Contains(v, ref) {
						found = true
					}
				}
			}
		}
		if !found {
			return errors.New("sandbox: UserFederation requires the provider reference in a destination network rule")
		}
	}
	for field, suffix := range map[string]string{"userId": "userId", "jwt": "jwt", "authorizationState": "state", "callbackUrl": "callbackUrl"} {
		if v, ok := oauth[field]; ok {
			headers["fc.sandbox.identity.oauth.userFederation."+suffix] = v
		}
	}
	if len(headers) > 0 {
		if rules == nil {
			rules = map[string]any{}
			network["rules"] = rules
		}
		items, _ := rules["@fc.sandbox.identity"].([]any)
		rules["@fc.sandbox.identity"] = append(items, map[string]any{"transform": map[string]any{"headers": headers}})
	}
	return nil
}

func legacyCreate(b map[string]any) (map[string]any, error) {
	if e := unsupportedFields("CreateSandbox", b, "templateId", "templateName", "snapshotId", "snapshotName", "timeout", "onTimeout", "autoResume", "autoPauseMemory", "envVars", "metadata", "network", "iam", "sandboxId", "ingressVpcConfig", "egressVpcConfig", "volumeMounts", "secure", "layerTemplateMounts", "mcp"); e != nil {
		return nil, e
	}
	out := map[string]any{"secure": true}
	var source string
	for _, k := range []string{"templateId", "templateName", "snapshotId", "snapshotName"} {
		if v, ok := b[k].(string); ok {
			source = v
			break
		}
	}
	for _, k := range []string{"envVars", "timeout", "volumeMounts", "secure", "mcp", "autoPauseMemory"} {
		if v, ok := b[k]; ok {
			out[k] = v
		}
	}
	action := stringField(b, "onTimeout")
	switch action {
	case "pause_filesystem":
		out["autoPause"], out["autoPauseMemory"] = true, false
	case "pause", "kill":
		out["autoPause"] = action == "pause"
	}
	if v, ok := b["autoResume"]; ok {
		if v == true && action != "pause" && action != "pause_filesystem" {
			return nil, &UnsupportedError{"CreateSandbox", "AutoResume requires OnTimeout=pause"}
		}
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
	iam := obj(b["iam"])
	if tokens, present := iam["tokens"]; present {
		out["iam"] = map[string]any{"tokens": tokens}
	} else if iam != nil && len(iam) == 0 {
		out["iam"] = map[string]any{}
	}
	if id := obj(iam["managedIdentity"]); id != nil {
		if e := unsupportedFields("CreateSandbox", id, "name", "sessionPolicy", "roleDomains", "failStrategy", "oauth"); e != nil {
			return nil, e
		}
		if oauth := obj(id["oauth"]); oauth != nil {
			network := obj(b["network"])
			if network == nil {
				network = map[string]any{}
				b["network"] = network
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
	if len(meta) != 0 || keyPresent(b, "metadata") {
		out["metadata"] = meta
	}
	if v := obj(b["network"]); v != nil {
		n, err := legacyNetwork(v, true)
		if err != nil {
			return nil, err
		}
		if allow, ok := n["allow_internet_access"]; ok {
			out["allow_internet_access"] = allow
			delete(n, "allow_internet_access")
		}
		out["network"] = n
	}
	out["templateID"] = source
	return out, nil
}

func (c *Client) previewSandbox(ctx context.Context, action string, p map[string]string, q url.Values, b map[string]any) (wireResponse, error) {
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
		if !instanceID.MatchString(id) {
			return r, errors.New("sandbox: invalid sandbox ID")
		}
		path += "/" + id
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
		limit := q.Get("maxResults")
		if limit == "" {
			limit = "20"
		}
		query.Set("limit", limit)
		for _, field := range []string{"metadata", "order", "startedAfter"} {
			if q.Has(field) {
				query.Set(field, q.Get(field))
			}
		}
		if t := q.Get("nextToken"); t != "" {
			query.Set("nextToken", t)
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
			body, err = legacyNetwork(obj(b["network"]), false)
		default:
			return r, &UnsupportedError{action, "provide one timeout or one network update"}
		}
	case "AllocateSandboxL4Endpoint":
		path += "/fc-l4-ip"
		body = b
		if body == nil {
			body = map[string]any{}
		}
		protocol := strings.ToLower(stringField(body, "protocol"))
		if protocol == "" {
			protocol = "tcp"
		}
		body["protocol"] = protocol
	}
	if err != nil {
		return r, err
	}
	req, _, err := c.request(ctx, method, c.sandboxEndpoint+path, query, body)
	if err != nil {
		return r, err
	}
	key := c.apiKey
	if key == "" {
		key, err = c.teamKey(ctx, team)
		if err != nil {
			return r, err
		}
	}
	req.Header.Set("X-API-Key", key)

	var data any
	if (method == http.MethodGet || action == "ConnectSandbox") && c.retries > 0 {
		r, err = c.readAttempts(ctx, func(current context.Context) (wireResponse, error) {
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
	if err != nil {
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
		if !conn && m != nil && e == nil {
			if v, ok := m["envdAccessToken"]; ok {
				row["envdAccessToken"] = v
			}
		}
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
		for _, v := range rows {
			item, e := sandboxRecord(obj(v), "", team, false, false)
			if e != nil {
				return r, e
			}
			items = append(items, item)
		}
		r.Body = map[string]any{"sandboxes": items}
		if t := r.nextToken; t != "" {
			r.Body["nextToken"] = t
		}
	case "AllocateSandboxL4Endpoint":
		want, wok := numberAsInt(b["internalPort"])
		got, gok := numberAsInt(m["internalPort"])
		port, pok := numberAsInt(m["port"])
		if status != 200 || !printableToken(stringField(m, "host")) || !wok || !gok || want != got || !pok || port < 1 || port > 65535 || m["protocol"] != "tcp" {
			return r, bad("endpoint")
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
		if status != 204 || data != nil {
			return r, bad("receipt")
		}
		r.Body = map[string]any{"sandbox": map[string]any{}}
	}
	return r, nil
}

func sandboxRecord(m map[string]any, expected, team string, connection, authDisabled bool) (map[string]any, error) {
	id := stringField(m, "sandboxID")
	if !instanceID.MatchString(id) || expected != "" && expected != id {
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
	if !connection && stringField(m, "state") == "" {
		return nil, bad("state")
	}
	for _, k := range []string{"state", "startedAt", "endAt"} {
		if m[k] != nil {
			row[k] = m[k]
		}
	}
	for _, key := range []string{"snapshotID", "snapshotId"} {
		if snapshot := stringField(m, key); snapshot != "" {
			row["snapshotId"] = snapshot
			break
		}
	}
	if v, ok := m["templateID"].(string); ok {
		row["templateId"] = v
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
		if _, ok := numberAsInt(v); !ok {
			return nil, bad("cpuCount")
		}
		row["cpu"] = v
	}
	for old, new := range map[string]string{"memoryMB": "memorySize", "diskSizeMB": "diskSize"} {
		if v := m[old]; v != nil {
			n, ok := numberAsInt(v)
			if !ok || n < 0 {
				return nil, bad(old)
			}
			if n <= math.MaxInt32 && (n*1048576)%1000000 == 0 && n*1048576/1000000 <= math.MaxInt32 {
				row[new] = n * 1048576 / 1000000
			}
		}
	}
	for _, k := range []string{"clientID", "alias", "envdVersion", "memoryMB", "diskSizeMB", "accountID", "userID", "sandboxIdleTimeoutInSeconds", "secure"} {
		if v, exists := m[k]; exists {
			switch v.(type) {
			case string, bool, json.Number, int, int32, int64, float64, nil:
				row[k] = v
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
			if !named || !located || name == "" || !strings.HasPrefix(path, "/") {
				return nil, bad("volumeMounts")
			}
			public = append(public, map[string]any{"name": name, "path": path})
		}
		row["volumeMounts"] = public
	}
	network := map[string]any{}
	for _, k := range []string{"allowPublicTraffic", "maskRequestHost", "allowOut", "denyOut"} {
		if v := obj(m["network"])[k]; v != nil {
			network[k] = v
		}
	}
	if rules, ok := obj(m["network"])["rules"]; ok {
		network["rules"] = rules
	}
	if !connection {
		if domain, present := m["domain"]; present {
			row["sandboxDomain"] = domain
		}
		rawNetwork := obj(m["network"])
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
	}
	if m["allowInternetAccess"] != nil {
		network["allowInternetAccess"] = m["allowInternetAccess"]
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
