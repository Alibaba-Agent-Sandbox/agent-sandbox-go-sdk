package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

func TestPreviewSandboxMethods(t *testing.T) {
	const team = "test-team"
	const id = "test-instance"
	const key = "test-fixture"
	base := map[string]any{"sandboxID": id, "teamID": team, "domain": "cn-test.e2b.fc.aliyuncs.com", "envdVersion": "0.6.1", "envdAccessToken": "fixture-envd", "state": "running", "templateID": "tmpl", "metadata": map[string]string{"userKey": "ok", "fc.sandbox.private": "hidden"}}
	base["lifecycle"] = map[string]any{"onTimeout": "future"}
	base["volumeMounts"] = []any{
		map[string]any{"name": "reports", "path": "/mnt/reports", "unusedToken": "hidden"},
		map[string]any{"name": "", "path": "relative/path"},
	}
	var calls atomic.Int32
	serve := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("X-API-Key") != key || r.Header.Get("Authorization") != "" {
			t.Error("incorrect control credentials")
		}
		w.Header().Set("Should-Retry", "false")
		w.Header().Set("Set-Cookie", "secret fixture")
		w.Header().Set("X-Request-Id", "header")
		var body map[string]any
		if r.ContentLength > 0 {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /sandboxes":
			if body["templateID"] != "tmpl" || body["secure"] != true {
				t.Error("incorrect create form")
			}
			w.WriteHeader(201)
			_ = json.NewEncoder(w).Encode(base)
		case "GET /v2/sandboxes":
			if q := r.URL.Query(); !q.Has("nextToken") || q.Get("nextToken") != "" {
				t.Error("explicitly empty nextToken lost", q)
			}
			w.Header().Set("X-Next-Token", "next")
			_ = json.NewEncoder(w).Encode([]any{base})
		case "GET /sandboxes/" + id, "POST /sandboxes/" + id + "/connect":
			_ = json.NewEncoder(w).Encode(base)
		case "POST /sandboxes/" + id + "/timeout":
			if body["timeout"] != float64(25) {
				t.Error("expected service minimum")
			}
			w.WriteHeader(204)
		case "POST /sandboxes/" + id + "/pause", "DELETE /sandboxes/" + id:
			w.WriteHeader(204)
		case "POST /sandboxes/" + id + "/fc-l4-ip":
			if _, supplied := body["protocol"]; supplied || body["internalPort"] != float64(80) {
				t.Errorf("changed omitted protocol or port: %v", body)
			}
			fmt.Fprint(w, `{"host":"host.test","port":2048,"internalPort":80,"protocol":"tcp"}`)
		default:
			t.Errorf("unexpected request %v %v", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer serve.Close()
	c, err := NewClient(Config{Endpoint: serve.URL, SandboxEndpoint: serve.URL, APIKey: key, APIKeyTeamID: team})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sb, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: team, TemplateID: Ptr("tmpl")})
	if err != nil {
		t.Fatal(err)
	}
	if sb.SandboxID != id || sb.Result.ResponseMetadata.StatusCode != 201 || sb.Result.ResponseMetadata.Headers.Get("Should-Retry") != "false" || sb.Result.ResponseMetadata.Headers.Get("Set-Cookie") != "" {
		t.Fatal("create receipt or public headers differ")
	}
	page, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: team, State: []string{"running"}, NextToken: Some("")})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Sandboxes) != 1 || page.NextToken == nil || *page.NextToken != "next" || page.ResponseMetadata.Headers.Get("X-Next-Token") != "" {
		t.Fatal("pagination or public headers differ")
	}
	info, err := sb.GetInfo(ctx)
	if err != nil || info.Metadata["userKey"] != "ok" || info.Metadata["fc.sandbox.private"] != "hidden" {
		t.Fatal(info, err)
	}
	for _, mounts := range [][]SandboxVolumeMountInfo{info.VolumeMounts, page.Sandboxes[0].VolumeMounts} {
		if len(mounts) != 2 || mounts[0].Name != "reports" || mounts[0].Path != "/mnt/reports" || len(mounts[0].ExtraFields) != 0 {
			t.Fatal("missing or unfiltered named volume mount")
		}
		if mounts[1].Name != "" || mounts[1].Path != "relative/path" {
			t.Fatal("service mount values changed", mounts[1])
		}
	}
	if _, err = sb.Update(ctx, UpdateSandboxRequest{Timeout: Ptr(25)}); err != nil {
		t.Fatal(err)
	}
	if _, err = sb.Pause(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if pointerValue(sb.Result.Sandbox.OnTimeout) != "future" || pointerValue(info.OnTimeout) != "future" || pointerValue(page.Sandboxes[0].OnTimeout) != "future" {
		t.Fatal("new lifecycle action lost in preview response")
	}
	old := sb.Commands
	connected, err := sb.Connect(ctx, ConnectSandboxRequest{})
	if err != nil || connected != sb || old == sb.Commands {
		t.Fatal("did not refresh bound instance", err)
	}
	if pointerValue(connected.Result.Sandbox.OnTimeout) != "future" {
		t.Fatal("new lifecycle action lost after connect")
	}
	_, err = c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: team, TemplateID: Ptr("tmpl"), OnTimeout: Ptr("future")})
	var invalid *ControlValidationError
	if !errors.As(err, &invalid) {
		t.Fatal(err)
	}
	if _, err = sb.AllocateL4Endpoint(ctx, 80, nil); err != nil {
		t.Fatal(err)
	}
	receipt, err := sb.Kill(ctx)
	if err != nil || receipt.Code != nil {
		t.Fatal(receipt, err)
	}
	_, err = c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: "other", SandboxID: id})
	if err == nil || calls.Load() != 8 {
		t.Fatal("unexpected Team or control request count", calls.Load())
	}
	if _, err = c.Sandbox.FromConnection(sb.Result, DataConnection{URL: "https://49983-foreign.cn-test.e2b.fc.aliyuncs.com", Version: "0.6.1"}); err == nil {
		t.Fatal("accepted a different instance")
	}
	bound, err := c.Sandbox.FromConnection(sb.Result, DataConnection{URL: serve.URL, DirectURL: serve.URL, Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	download, err := bound.DownloadURL("/fixture", nil)
	if err != nil || !strings.HasPrefix(download, serve.URL+"/files?") {
		t.Fatal("direct file origin", err)
	}
	if bound.SandboxID != sb.SandboxID || calls.Load() != 8 {
		t.Fatal("manual binding changed identity or made a request")
	}
}

func TestPreviewKeyExpiry(t *testing.T) {
	k := APIKeyInfo{TeamID: Ptr("t"), APIKeyID: Ptr("k"), Status: Ptr("active")}
	for _, tt := range []struct {
		expire string
		valid  bool
	}{{"2099-09-09t01:02:03.1234567890z", true}, {"2099-09-09T01:02:03+24:00", false}, {"2099-09-09T01:02:03+00:60", false}} {
		k.ExpireTime = Ptr(tt.expire)
		isActive, err := validTeamKey(k, "t")
		if isActive != tt.valid || (err == nil) != tt.valid {
			t.Errorf("expiry %s = %v,%v", tt.expire, isActive, err)
		}
	}
}
func TestSandboxMetadataAndContractError(t *testing.T) {
	for _, field := range []string{"metadata", "network", "lifecycle", "templateID", "volumeMounts"} {
		_, err := sandboxRecord(map[string]any{"sandboxID": "test", "state": "running", field: true}, "test", "team", false, false)
		var ce *ContractError
		if !errors.As(err, &ce) || ce.Field != field {
			t.Fatal(field, err)
		}
	}
	row, err := sandboxRecord(map[string]any{"sandboxID": "test", "state": "running", "alias": map[string]any{"secret": "x"}}, "test", "team", false, false)
	if err != nil || row["alias"] != nil {
		t.Fatal("untyped extra field", err)
	}
}

func TestManualSparseReceiptKeepsControlIdentity(t *testing.T) {
	c, err := NewClient(Config{Endpoint: "sandbox.cn-test.aliyuncs.com"})
	if err != nil {
		t.Fatal(err)
	}
	r := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "fixture", Domain: Ptr("cn-test.e2b.fc.aliyuncs.com")}}
	sb, err := c.Sandbox.FromConnection(r, DataConnection{URL: "https://49983-fixture.cn-test.e2b.fc.aliyuncs.com", Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	host, err := sb.GetHost(8080)
	if err != nil || host != "8080-fixture.cn-test.e2b.fc.aliyuncs.com" {
		t.Fatal(host, err)
	}
	if _, err = sb.IsRunning(context.Background()); !errors.Is(err, ErrDataUnavailable) {
		t.Fatalf("missing token: %v", err)
	}
	if sb.TeamID != "" {
		t.Fatal("invented Team")
	}
}

func TestL4EndpointUsesRequestAndResponseValuesIndependently(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		w.Header().Set("X-Request-ID", "l4-request")
		switch body["protocol"] {
		case "Future-V2":
			fmt.Fprint(w, `{"host":"测试.example","port":0,"internalPort":8080,"protocol":"gateway-v2"}`)
		case "MissingHost":
			fmt.Fprint(w, `{"port":0,"internalPort":8080,"protocol":"tcp"}`)
		case "MissingPort":
			fmt.Fprint(w, `{"host":"host.test","port":null,"internalPort":80,"protocol":"tcp"}`)
		case "StringPort":
			fmt.Fprint(w, `{"host":"host.test","port":2048,"internalPort":"80","protocol":"tcp"}`)
		case "Overflow":
			fmt.Fprint(w, `{"host":"host.test","port":2147483648,"internalPort":80,"protocol":"tcp"}`)
		case "Underflow":
			fmt.Fprint(w, `{"host":"host.test","port":2048,"internalPort":-2147483649,"protocol":"tcp"}`)
		case "Malformed":
			fmt.Fprint(w, `{"host":"host.test","port":2048,"internalPort":80,"protocol":7}`)
		case "Unknown":
			w.WriteHeader(400)
			fmt.Fprint(w, `{"code":"InvalidProtocol"}`)
		default:
			t.Errorf("protocol changed: %v", body["protocol"])
			w.WriteHeader(500)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	allocate := func(protocol string) (*L4EndpointInfo, error) {
		return c.Sandbox.AllocateL4Endpoint(t.Context(), AllocateSandboxL4EndpointRequest{TeamID: "t", SandboxID: "s", InternalPort: 80, Protocol: &protocol})
	}
	endpoint, err := allocate("Future-V2")
	if err != nil || endpoint.Host != "测试.example" || endpoint.Port != 0 || endpoint.InternalPort != 8080 || endpoint.Protocol != "gateway-v2" || endpoint.ResponseMetadata.RequestID != "l4-request" {
		t.Fatal(endpoint, err)
	}
	for protocol, field := range map[string]string{
		"Malformed": "$.protocol", "MissingHost": "$.host", "MissingPort": "$.port", "StringPort": "$.internalPort",
		"Overflow": "$.port", "Underflow": "$.internalPort",
	} {
		var invalid *ContractError
		if _, err := allocate(protocol); !errors.As(err, &invalid) || invalid.Field != field || invalid.RequestID != "l4-request" {
			t.Fatal(protocol, err)
		}
	}
	var api *APIError
	if _, err := allocate("Unknown"); !errors.As(err, &api) || api.StatusCode != 400 || api.Code != "InvalidProtocol" || api.RequestID != "l4-request" {
		t.Fatal(err)
	}
}

func TestSandboxServiceEvaluatesNetworkAndMountInputs(t *testing.T) {
	var sent []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		sent = append(sent, body)
		w.Header().Set("X-Request-ID", "rejected")
		w.WriteHeader(400)
		fmt.Fprint(w, `{"code":"InvalidInput"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	rules := map[string][]HTTPHeaderRule{
		"example.test":      {{Transform: &HTTPHeaderTransform{TLSSkipVerify: Ptr(true)}}},
		"[2001:db8::1]:443": {{Transform: &HTTPHeaderTransform{TLSSkipVerify: Ptr(false)}}},
		"other.test:443":    {{Transform: &HTTPHeaderTransform{Headers: map[string]string{"X-Test": "ok"}}}},
	}
	_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "t", TemplateID: Ptr("tmpl"), Network: &SandboxNetworkCreate{Rules: rules}, VolumeMounts: []SandboxVolumeMount{{Name: "work", Path: "/mnt/.cache"}}})
	var api *APIError
	if !errors.As(err, &api) || api.RequestID != "rejected" || len(sent) != 1 {
		t.Fatal(err)
	}
	if obj(sent[0]["volumeMounts"].([]any)[0])["path"] != "/mnt/.cache" {
		t.Fatal(sent)
	}
	actual := obj(obj(sent[0]["network"])["rules"])
	for host, expected := range map[string]string{"example.test": "true", "[2001:db8::1]:443": "false", "other.test:443": ""} {
		rule := obj(actual[host].([]any)[0])
		value, ok := obj(obj(rule["transform"])["headers"])["fc.sandbox.network.tls-skip-verify"]
		if ok != (expected != "") || ok && value != expected {
			t.Fatal(host, value)
		}
	}
	_, err = c.Sandbox.AllocateL4Endpoint(t.Context(), AllocateSandboxL4EndpointRequest{TeamID: "t", SandboxID: "s", InternalPort: 49983, Protocol: Ptr("")})
	if !errors.As(err, &api) || len(sent) != 2 || sent[1]["protocol"] != "" || sent[1]["internalPort"] != float64(49983) {
		t.Fatal(err, sent)
	}
}

func TestPublicGatewaySandboxSelectorsAndOptions(t *testing.T) {
	const team = "team"
	var requests []map[string]any
	const jwtHeader = "fc.sandbox.identity.oauth.userFederation.jwt"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if r.ContentLength > 0 {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
		}
		requests = append(requests, body)
		w.Header().Set("X-Request-ID", "from-gateway")
		switch r.Method + " " + r.URL.Path {
		case "POST /sandboxes", "POST /sandboxes/created/connect":
			if !strings.HasSuffix(r.URL.Path, "/connect") {
				w.WriteHeader(201)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"sandboxID": "created", "domain": "cn-test.e2b.fc.aliyuncs.com",
				"secure": false, "requestId": "  ", "envdVersion": "0.6.1", "accountID": "tenant", "userID": "user"})
		case "PUT /sandboxes/created/network", "POST /sandboxes/created/fc-volume-mounts":
			if strings.HasSuffix(r.URL.Path, "/fc-volume-mounts") && len(body) == 0 {
				w.WriteHeader(400)
				fmt.Fprint(w, `{"code":"InvalidMounts"}`)
				return
			}
			w.WriteHeader(204)
		case "GET /v2/sandboxes":
			q := r.URL.Query()
			filter, err := url.ParseQuery(q.Get("metadata"))
			if err != nil || filter.Get("a + &=/") != "测试 X=Y&Z" || q.Has("state") {
				t.Error("incorrect metadata or default state", q)
			}
			if !q.Has("nextToken") {
				w.Header().Set("X-Next-Token", "next+")
			} else if q.Get("nextToken") != "next+" {
				t.Error(q)
			}
			fmt.Fprint(w, `[{"sandboxID":"created","state":"running","sandboxIdleTimeoutInSeconds":0,"memoryMB":2048,"diskSizeMB":15360,"accountID":"tenant","userID":"user","metadata":{"abx:profile-physical":"actual"}}]`)
		case "GET /sandboxes/created":
			fmt.Fprint(w, `{"sandboxID":"created","state":"running","envdAccessToken":"instance-only","memoryMB":2048,"diskSizeMB":15625,"network":{"rules":{"example.test":[{"transform":{"headers":{"X":"a"}}}]}}}`)
		case "POST /sandboxes/created/pause":
			w.WriteHeader(403)
			fmt.Fprint(w, `{"code":"Denied","details":{"authorizations":[{"providerName":"delegate","authorizationUrl":"https://example.test/consent"}]}}`)
		default:
			t.Error("unexpected route", r.URL)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: team})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	const uuid = "77121e9d-88d4-4bae-aef4-6d6ec715262e"
	for _, tc := range []struct {
		req   CreateSandboxRequest
		field string
		want  string
	}{
		{CreateSandboxRequest{SnapshotID: Ptr(uuid)}, "templateID", uuid},
		{CreateSandboxRequest{SnapshotID: Ptr("opaque-id")}, "templateID", "opaque-id"},
		{CreateSandboxRequest{SnapshotName: Ptr("Team/name:tag")}, "templateID", "Team/name:tag"},
		{CreateSandboxRequest{TemplateID: Ptr(uuid)}, "templateID", uuid},
		{CreateSandboxRequest{TemplateID: Ptr("qual/looks")}, "templateID", "qual/looks"},
		{CreateSandboxRequest{TemplateName: Ptr("ordinary")}, "templateName", "ordinary"},
		{CreateSandboxRequest{TemplateName: Ptr("ordinary:tag")}, "templateName", "ordinary:tag"},
		{CreateSandboxRequest{TemplateName: Ptr("registry.example.com/team/image")}, "templateName", "registry.example.com/team/image"},
		{CreateSandboxRequest{TemplateName: Ptr("registry.example.com/team/image:v1")}, "templateName", "registry.example.com/team/image:v1"},
		{CreateSandboxRequest{TemplateID: Ptr("")}, "templateID", ""},
		{CreateSandboxRequest{TemplateName: Ptr("")}, "templateName", ""},
	} {
		tc.req.TeamID, tc.req.Timeout = team, Ptr(int32(0))
		sb, err := c.Sandbox.Create(ctx, tc.req)
		if err != nil {
			t.Fatal(err)
		}
		body := requests[len(requests)-1]
		other := "templateName"
		if tc.field == "templateName" {
			other = "templateID"
		}
		if !keyPresent(body, tc.field) || body[tc.field] != tc.want || keyPresent(body, other) || body["timeout"] != float64(0) || body["secure"] != true || sb.Result.ResponseMetadata.RequestID != "from-gateway" || pointerValue(sb.Result.RequestID) != "from-gateway" {
			t.Fatal(tc.field, tc.want, body, sb.Result)
		}
	}
	ref := "Bearer ${fc.sandbox.identity.oauth.userFederation:delegate}"
	raw := map[string]string{"fc.sandbox.auth.role": "role", "fc.sandbox.storage.agenticfs": `{"mountPoints":[]}`, "abx:profile-physical": "external"}
	sb, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: team, TemplateID: Ptr("ordinary"), Secure: Ptr(false), Metadata: raw,
		Network: &SandboxNetworkCreate{Rules: map[string][]HTTPHeaderRule{"service.example:443": {{Transform: &HTTPHeaderTransform{Headers: map[string]string{"Authorization": ref}}}}}},
		IAM: &SandboxIdentity{ManagedIdentity: &ManagedIdentity{Name: "identity", OAuth: &OAuthConfiguration{
			M2m: []OAuthProvider{{Provider: "agent", Scopes: []string{"read"}, CustomParameters: map[string]any{"audience": "business"}}},
			Jwt: Ptr("fixture-jwt"), AuthorizationState: Ptr("state"), CallbackURL: Ptr("https://example.test/return"),
		}}}, LayerTemplateMounts: []LayerTemplateMount{{MountDir: "/opt/l", LayerTemplates: []LayerTemplateRef{{LayerTemplateID: "layer"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if sb.Result.Sandbox.ExtraFields["accountID"] != "tenant" || sb.Result.Sandbox.ExtraFields["userID"] != "user" {
		t.Fatal(sb.Result.Sandbox.ExtraFields)
	}
	body := requests[len(requests)-1]
	metadata := obj(body["metadata"])
	for k, v := range raw {
		if metadata[k] != v {
			t.Fatal(k, metadata)
		}
	}
	var layers []map[string]any
	if err := json.Unmarshal([]byte(stringField(metadata, "layerTemplateMounts")), &layers); err != nil || layers[0]["mountPath"] != "/opt/l" {
		t.Fatal(layers, err)
	}
	rules := obj(obj(body["network"])["rules"])
	ruleHeaders := func(key string) map[string]any { return obj(obj(obj(rules[key].([]any)[0])["transform"])["headers"]) }
	h := ruleHeaders("@fc.sandbox.identity")
	if ruleHeaders("service.example:443")["Authorization"] != ref || h[jwtHeader] != "fixture-jwt" || h["fc.sandbox.identity.oauth.userFederation.state"] != "state" {
		t.Fatal(rules)
	}
	var providers map[string]any
	if e := json.Unmarshal([]byte(stringField(h, "fc.sandbox.identity.oauth.m2m.options")), &providers); e != nil || obj(obj(providers["agent"])["customParameters"])["audience"] != "business" {
		t.Fatal(providers, e)
	}
	if got := encodeValue(obj(providers["agent"])["scopes"]); got != `["read"]` {
		t.Fatal(got)
	}
	if _, err = sb.Connect(ctx, ConnectSandboxRequest{Memory: Ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if b := requests[len(requests)-1]; len(b) != 1 || b["memory"] != false {
		t.Fatal(b)
	}
	if _, err = sb.Update(ctx, UpdateSandboxRequest{Network: &SandboxNetworkUpdate{Rules: Null[map[string][]HTTPHeaderRule]()}}); err != nil {
		t.Fatal(err)
	}
	if b := requests[len(requests)-1]; len(b) != 1 || !keyPresent(b, "rules") || b["rules"] != nil {
		t.Fatal(b)
	}
	page, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: team, Metadata: map[string]string{"a + &=/": "测试 X=Y&Z"}})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if i > 0 {
			page, err = page.NextPage(ctx)
		}
		if err != nil {
			t.Fatal(err)
		}
		row := page.Sandboxes[0]
		if pointerValue(row.MemorySize) != 2048 || pointerValue(row.DiskSize) != 15360 {
			t.Fatal("expected the reported list capacities")
		}
		if row.ExtraFields["userID"] != "user" || fmt.Sprint(row.ExtraFields["sandboxIdleTimeoutInSeconds"]) != "0" || row.Metadata["abx:profile-physical"] != "actual" {
			t.Fatal(row)
		}
	}
	info, err := sb.GetInfo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if pointerValue(info.MemorySize) != 2048 || pointerValue(info.DiskSize) != 15625 || fmt.Sprint(info.ExtraFields["memoryMB"]) != "2048" {
		t.Fatal("expected the reported detail capacities")
	}
	if rules, ok := info.Network.Rules.Get(); !ok || info.ExtraFields["envdAccessToken"] != "instance-only" || len(rules["example.test"]) != 1 {
		t.Fatal(info)
	}
	_, err = sb.Pause(ctx, Ptr(false))
	var failure *APIError
	if !errors.As(err, &failure) || failure.Code != "Denied" || failure.RequestID != "from-gateway" || obj(failure.Details)["authorizations"] == nil || requests[len(requests)-1]["memory"] != false {
		t.Fatal(err)
	}
	before := len(requests)
	for _, ids := range [][2]string{{"different-team", ""}, {"", "different-instance"}} {
		_, err := sb.AppendMounts(ctx, AppendSandboxMountsRequest{
			TeamID: ids[0], SandboxID: ids[1], NamedVolumeMounts: []SandboxVolumeMount{{Name: "existing", Path: "/one"}},
		})
		if err == nil || len(requests) != before {
			t.Fatalf("conflicting bound mount was sent or accepted: %v", err)
		}
	}
	_, err = sb.AppendMounts(ctx, AppendSandboxMountsRequest{})
	if !errors.As(err, &failure) || failure.StatusCode != 400 || failure.Code != "InvalidMounts" ||
		failure.RequestID != "from-gateway" || len(requests) != before+1 || requests[before] == nil || len(requests[before]) != 0 {
		t.Fatal("empty mount request did not reach the gateway", err)
	}
	ack, err := sb.AppendMounts(ctx, AppendSandboxMountsRequest{NamedVolumeMounts: []SandboxVolumeMount{{Name: "existing", Path: "/one"}},
		InlineVolumeMounts: &InlineVolumeMounts{OSS: &InlineOSSMounts{MountPoints: []InlineOSSPoint{{BucketName: Ptr("bucket"), ReadOnly: Ptr(false)}}},
			AgenticFS:     &InlineAgenticFSMounts{UserID: Ptr(0), GroupID: Ptr(7), MountPoints: []InlineAgenticFSPoint{{ServerAddr: Ptr("access"), MountDir: Ptr("/fs")}}},
			AgenticBucket: &InlineAgenticBucketMounts{MountPoints: []InlineAgenticBucketPoint{{AgenticBucket: Ptr("space"), MountDir: Ptr("/bucket")}}},
			JuiceFS:       &InlineJuiceFSMounts{Envs: map[string]string{"BASE_URL": "origin"}, MountPoints: []InlineJuiceFSPoint{{VolumeName: Ptr("juice"), MountDir: Ptr("/juice"), Args: []string{"rw"}}}},
		}})
	if err != nil {
		t.Fatal(err)
	}
	b := requests[len(requests)-1]
	inline := obj(b["inlineVolumeMounts"])
	if ack.ResponseMetadata.StatusCode != 204 || ack.ResponseMetadata.RequestID != "from-gateway" || pointerValue(ack.RequestID) != "from-gateway" ||
		obj(b["namedVolumeMounts"].([]any)[0])["path"] != "/one" || len(inline) != 4 || obj(inline["agenticFS"])["userID"] != float64(0) || obj(obj(inline["juiceFS"])["envs"])["BASE_URL"] != "origin" {
		t.Fatal(b, ack)
	}
}

func TestServiceDecidesNetworkHeaderCount(t *testing.T) {
	headers := map[string]string{}
	for i := range 21 {
		headers[fmt.Sprintf("X-Test-%d", i)] = fmt.Sprint(i)
	}
	rules := map[string][]HTTPHeaderRule{"example.test": {{Transform: &HTTPHeaderTransform{Headers: headers}}}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if r.Method == http.MethodPost {
			body = obj(body["network"])
		}
		if encodeValue(body["rules"]) != encodeValue(rules) {
			t.Errorf("unexpected header rules: %v", body)
		}
		w.Header().Set("X-Request-ID", "header-count")
		w.WriteHeader(400)
		fmt.Fprint(w, `{"code":"InvalidInput"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	_, createErr := c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "t", TemplateID: Ptr("tmpl"), Network: &SandboxNetworkCreate{Rules: rules}})
	_, updateErr := c.Sandbox.Update(t.Context(), UpdateSandboxRequest{TeamID: "t", SandboxID: "s", Network: &SandboxNetworkUpdate{Rules: Some(rules)}})
	for _, err := range []error{createErr, updateErr} {
		var api *APIError
		if !errors.As(err, &api) || api.StatusCode != 400 || api.Code != "InvalidInput" || api.RequestID != "header-count" {
			t.Error(err)
		}
	}
}

func TestGatewayPreservesInstanceValues(t *testing.T) {
	const receipt = `{"sandboxID":"s","domain":"example.test","envdVersion":"0.6.1","envdAccessToken":"fixture","cpuCount":%s}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", "cpu")
		switch r.URL.Path {
		case "/sandboxes":
			w.WriteHeader(201)
			fmt.Fprintf(w, receipt, "1.5")
		case "/sandboxes/s/connect":
			fmt.Fprintf(w, receipt, "1.0")
		case "/v2/sandboxes":
			fmt.Fprint(w, `[{"sandboxID":"s","state":"","snapshotID":"","cpuCount":2.75,"memoryMB":-1,"diskSizeMB":-2147483648}]`)
		case "/sandboxes/s":
			fmt.Fprint(w, `{"sandboxID":"s","state":"running","cpuCount":0.5,"memoryMB":2147483648,"diskSizeMB":-2147483649}`)
		default:
			id := strings.TrimPrefix(r.URL.Path, "/sandboxes/")
			fmt.Fprintf(w, `{"sandboxID":%q,"state":"running","cpuCount":%s}`, id, map[string]string{"bool": "true", "string": `"1.5"`}[id])
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	sb, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "t", TemplateID: Ptr("tmpl")})
	if err != nil || pointerValue(sb.Result.Sandbox.CPU) != 1.5 {
		t.Fatal("create", err)
	}
	connected, err := sb.Connect(ctx, ConnectSandboxRequest{})
	if err != nil || pointerValue(connected.Result.Sandbox.CPU) != 1 {
		t.Fatal("connect", err)
	}
	info, err := sb.GetInfo(ctx)
	if err != nil || pointerValue(info.CPU) != 0.5 || info.MemorySize != nil || info.DiskSize != nil ||
		fmt.Sprint(info.ExtraFields["memoryMB"]) != "2147483648" || fmt.Sprint(info.ExtraFields["diskSizeMB"]) != "-2147483649" {
		t.Fatal("get", err)
	}
	page, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "t"})
	if err != nil || len(page.Sandboxes) != 1 || pointerValue(page.Sandboxes[0].CPU) != 2.75 ||
		page.Sandboxes[0].State == nil || *page.Sandboxes[0].State != "" || page.Sandboxes[0].SnapshotID == nil || *page.Sandboxes[0].SnapshotID != "" ||
		pointerValue(page.Sandboxes[0].MemorySize) != -1 || pointerValue(page.Sandboxes[0].DiskSize) != -2147483648 {
		t.Fatal("list", err)
	}
	for _, id := range []string{"bool", "string"} {
		var invalid *ContractError
		_, err := c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: "t", SandboxID: id})
		if !errors.As(err, &invalid) || invalid.RequestID != "cpu" {
			t.Error(id, err)
		}
	}
}

func TestDelegatedProviderInReplacementsAndMetadataPriority(t *testing.T) {
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		w.Header().Set("X-Request-ID", "gateway")
		w.WriteHeader(400)
		fmt.Fprint(w, `{"code":"Rejected"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	rows := []HeaderValueReplacement{{Placeholder: "REF", Value: "${fc.sandbox.identity.oauth.userFederation:委托&external}"}}
	create := func(oauth OAuthConfiguration) error {
		_, err := c.Sandbox.Create(t.Context(), CreateSandboxRequest{
			TeamID: "t", TemplateID: Ptr("base"), SandboxID: Ptr("owned"),
			Metadata: map[string]string{"fc.sandbox.id": "raw-id", "fc.sandbox.identity.name": "raw-name", "fc.sandbox.custom": "keep"},
			IAM:      &SandboxIdentity{ManagedIdentity: &ManagedIdentity{Name: "configured", OAuth: &oauth}},
			Network: &SandboxNetworkCreate{Rules: map[string][]HTTPHeaderRule{
				"service.example": {{Transform: &HTTPHeaderTransform{HeaderValueReplacements: rows}}},
			}},
		})
		return err
	}
	if err := create(OAuthConfiguration{M2m: []OAuthProvider{{Provider: "same"}, {Provider: "same"}}}); err == nil || !strings.Contains(err.Error(), "duplicate OAuth") || body != nil {
		t.Fatal(err, body)
	}
	err = create(OAuthConfiguration{Jwt: Ptr("fixture")})
	var api *APIError
	if !errors.As(err, &api) || api.RequestID != "gateway" || api.Code != "Rejected" {
		t.Fatal(err)
	}
	meta := obj(body["metadata"])
	if meta["fc.sandbox.id"] != "owned" || meta["fc.sandbox.identity.name"] != "configured" || meta["fc.sandbox.custom"] != "keep" {
		t.Fatal(meta)
	}
	rules := obj(obj(body["network"])["rules"])
	headers := func(host string) map[string]any { return obj(obj(obj(rules[host].([]any)[0])["transform"])["headers"]) }
	if headers("service.example")["fc.sandbox.network.header-value-replacements"] != encodeValue(rows) || headers("@fc.sandbox.identity")["fc.sandbox.identity.oauth.userFederation.jwt"] != "fixture" {
		t.Fatal(rules)
	}
}
