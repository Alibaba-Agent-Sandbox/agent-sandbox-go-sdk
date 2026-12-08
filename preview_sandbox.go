package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var snapshotName = regexp.MustCompile(`^[^/:]+/[_A-Za-z][-_A-Za-z0-9]{0,63}(:[_A-Za-z][-_A-Za-z0-9]{0,63})?$`)
var uuidText = regexp.MustCompile(`(?i)^(?:urn:uuid:)?\{?(?:[0-9a-f]{32}|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\}?$`)
var listStates = []string{"running", "paused", "snapshotting", "snapshot_failed", "terminated"}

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
	allowed := []string{"allowInternetAccess", "allowOut", "denyOut", "rules"}
	if create {
		allowed = append(allowed, "allowPublicTraffic", "maskRequestHost")
	}
	if e := unsupportedFields("network", values, allowed...); e != nil {
		return nil, e
	}
	for host, entry := range obj(values["rules"]) {
		if strings.EqualFold(host, "@fc.sandbox.identity") {
			return nil, errors.New("sandbox: reserved network rule")
		}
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
			for key := range h {
				if strings.HasPrefix(strings.ToLower(key), "fc.sandbox.") {
					return nil, errors.New("sandbox: reserved transformation header")
				}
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
func validateTemplateID(id string) error {
	if id == "" || strings.Contains(id, "/") {
		return errors.New("sandbox: expected a template ID")
	}
	if uuidText.MatchString(id) {
		return &UnsupportedError{"CreateSandbox", "the current service can interpret a UUID template ID as a snapshot"}
	}
	return nil
}
func (c *Client) resolveTemplateName(ctx context.Context, team, name string) (string, error) {
	if name == "" || strings.Contains(name, "/") {
		return "", errors.New("sandbox: invalid template name")
	}
	pager, err := c.Template.Pages(ListTemplatesRequest{TeamID: team, MaxResults: Ptr(int32(100))})
	if err != nil {
		return "", err
	}
	id := ""
	for {
		page, err := pager.NextPage(ctx)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		for _, row := range page.Templates {
			if row.Name == nil || *row.Name != name || row.TemplateType == nil || *row.TemplateType != "default" {
				continue
			}
			if id != "" && id != row.TemplateID {
				return "", errors.New("sandbox: template name matches multiple templates")
			}
			id = row.TemplateID
		}
	}
	if err := validateTemplateID(id); err != nil {
		return "", fmt.Errorf("sandbox: no unique ordinary template for this name: %w", err)
	}
	return id, nil
}
func (c *Client) legacyCreate(ctx context.Context, team string, b map[string]any) (map[string]any, error) {
	if e := unsupportedFields("CreateSandbox", b, "templateId", "templateName", "snapshotId", "snapshotName", "timeout", "onTimeout", "autoResume", "envVars", "metadata", "network", "iam", "sandboxId", "ingressVpcConfig", "egressVpcConfig", "volumeMounts"); e != nil {
		return nil, e
	}
	out := map[string]any{"secure": true}
	var source, lookupName string
	switch {
	case keyPresent(b, "snapshotId"):
		return nil, &UnsupportedError{"CreateSandbox", "use a qualified snapshot name to restore on this service"}
	case keyPresent(b, "snapshotName"):
		source = stringField(b, "snapshotName")
		if !snapshotName.MatchString(source) {
			return nil, errors.New("sandbox: expected snapshot name Team/name[:tag]")
		}
		for _, k := range []string{"envVars", "volumeMounts", "ingressVpcConfig", "egressVpcConfig", "iam"} {
			if keyPresent(b, k) {
				return nil, &UnsupportedError{"CreateSandbox", "snapshot recovery cannot override " + k}
			}
		}
	case keyPresent(b, "templateName"):
		lookupName = stringField(b, "templateName")
	default:
		source = stringField(b, "templateId")
		if err := validateTemplateID(source); err != nil {
			return nil, err
		}
	}
	for _, k := range []string{"envVars", "timeout", "volumeMounts"} {
		if v, ok := b[k]; ok {
			out[k] = v
		}
	}
	if n, ok := numberAsInt(out["timeout"]); ok {
		if n == 0 {
			delete(out, "timeout")
		} else if n < 60 {
			out["timeout"] = 60
		}
	}
	action := stringField(b, "onTimeout")
	if action != "" {
		if action != "pause" && action != "kill" {
			return nil, &UnsupportedError{"CreateSandbox", "only full-memory pause is available"}
		}
		out["autoPause"] = action == "pause"
	}
	if v, ok := b["autoResume"]; ok {
		if v == true && action != "pause" {
			return nil, &UnsupportedError{"CreateSandbox", "AutoResume requires OnTimeout=pause"}
		}
		out["autoResume"] = map[string]any{"enabled": v}
	}
	meta := obj(b["metadata"])
	if meta == nil {
		meta = map[string]any{}
	}
	for k := range meta {
		if strings.HasPrefix(k, "fc.sandbox.") || k == "layerTemplateMounts" {
			return nil, errors.New("sandbox: reserved metadata key")
		}
	}
	for k, suffix := range map[string]string{"ingressVpcConfig": "portforwardvpc", "egressVpcConfig": "vpc"} {
		if v, ok := b[k]; ok {
			meta["fc.sandbox.network."+suffix] = encodeValue(v)
		}
	}
	if v, ok := b["sandboxId"]; ok {
		meta["fc.sandbox.id"] = v
	}
	if id := obj(obj(b["iam"])["managedIdentity"]); id != nil {
		if e := unsupportedFields("CreateSandbox", id, "name", "sessionPolicy", "roleDomains", "failStrategy"); e != nil {
			return nil, e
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
	if len(meta) != 0 {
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
	if lookupName != "" {
		var err error
		source, err = c.resolveTemplateName(ctx, team, lookupName)
		if err != nil {
			return nil, err
		}
	}
	out["templateID"] = source
	return out, nil
}

func (c *Client) previewSandbox(ctx context.Context, action string, p map[string]string, q url.Values, b map[string]any, beforeSend func() error) (wireResponse, error) {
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
			if name != "nextToken" && name != "state" && name != "maxResults" {
				return r, &UnsupportedError{action, "unsupported filter " + name}
			}
		}
		states, ok := q["state"]
		if !ok {
			states = listStates
		}
		if len(states) == 0 {
			return r, &UnsupportedError{action, "empty state filter"}
		}
		for _, s := range states {
			if !slices.Contains(listStates, s) {
				return r, &UnsupportedError{action, "unknown current state " + s}
			}
		}
		limit := q.Get("maxResults")
		if limit == "" {
			limit = "20"
		}
		query.Set("limit", limit)
		query.Set("state", strings.Join(states, ","))
		if t := q.Get("nextToken"); t != "" {
			query.Set("nextToken", t)
		}
		method, path = "GET", "/v2/sandboxes"
	case "CreateSandbox":
		body, err = c.legacyCreate(ctx, team, b)
	case "GetSandbox":
		method = "GET"
	case "DeleteSandbox":
		method = "DELETE"
	case "PauseSandbox", "ConnectSandbox":
		if b["memory"] == false {
			return r, &UnsupportedError{action, "the current service supports full-memory pause only"}
		}
		body = b
		if body == nil {
			body = map[string]any{}
		}
		if action == "PauseSandbox" {
			path += "/pause"
		} else {
			path += "/connect"
			if _, ok := body["timeout"]; !ok {
				body["timeout"] = 300
			}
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
	if action != "CreateSandbox" {
		if n, ok := numberAsInt(body["timeout"]); ok && n < 60 {
			body["timeout"] = 60
		}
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
	if beforeSend != nil {
		if err := beforeSend(); err != nil {
			return r, err
		}
	}
	r, data, err := c.do(req)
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
		row, e := sandboxRecord(m, expected, team, conn)
		if e != nil {
			// A validated instance ID can still be returned with an invalid data
			// connection. Keep the reported source to check whether it can be recorded.
			var invalid *ContractError
			if action == "CreateSandbox" && errors.As(e, &invalid) && invalid.SandboxID != "" {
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
				return r, &ContractError{Action: action, Field: "envdVersion", SandboxID: stringField(row, "sandboxId")}
			}
		}
	case "ListSandboxes":
		rows, ok := data.([]any)
		if !ok || status != 200 {
			return r, bad("list")
		}
		items := make([]any, 0, len(rows))
		for _, v := range rows {
			item, e := sandboxRecord(obj(v), "", team, false)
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
	case "PauseSandbox", "DeleteSandbox":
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

func sandboxRecord(m map[string]any, expected, team string, connection bool) (map[string]any, error) {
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
		filtered := map[string]any{}
		for k, value := range v {
			if !strings.HasPrefix(k, "fc.sandbox.") && k != "layerTemplateMounts" {
				filtered[k] = value
			}
		}
		row["metadata"] = filtered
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
	for _, k := range []string{"clientID", "alias", "envdVersion", "memoryMB", "diskSizeMB"} {
		if v, exists := m[k]; exists {
			_, isString := v.(string)
			_, isInt := numberAsInt(v)
			if v == nil || isString || isInt {
				row[k] = v
			}
		}
	}
	network := map[string]any{}
	for _, k := range []string{"allowPublicTraffic", "maskRequestHost", "allowOut", "denyOut"} {
		if v := obj(m["network"])[k]; v != nil {
			network[k] = v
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
