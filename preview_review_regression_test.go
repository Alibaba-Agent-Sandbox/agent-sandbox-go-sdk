package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestSandboxFilterRetainsPhysicalIDAndCursor(t *testing.T) {
	status := 404
	var actions []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := r.Header.Get("x-acs-action")
		actions = append(actions, action)
		switch action {
		case "GetTemplate":
			if status == 200 {
				fmt.Fprint(w, `{"teamID":"t","templateID":"old","name":"fixed"}`)
				return
			}
			w.WriteHeader(status)
			fmt.Fprint(w, `{"code":"TemplateNotFound","requestId":"detail"}`)
		case "ListSandboxes":
			q := r.URL.Query()
			if q.Get("templateID") != "old" || q.Get("teamID") != "t" || q.Get("state") != "terminated" || q.Get("maxResults") != "1" || q.Has("templateId") {
				t.Error(q)
			}
			if q.Get("nextToken") == "" {
				fmt.Fprint(w, `{"requestId":"first","sandboxes":[{"sandboxID":"s","templateID":"old","teamID":"t","state":"terminated"}],"nextToken":"again"}`)
			} else if q.Get("nextToken") == "again" {
				fmt.Fprint(w, `{"requestId":"last","sandboxes":[]}`)
			} else {
				t.Error(q)
			}
		default:
			t.Error(action)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	req := ListSandboxesRequest{TeamID: "t", TemplateID: Ptr("old"), State: []string{"terminated"}, MaxResults: Ptr(1)}
	page, err := c.Sandbox.List(t.Context(), req)
	if err != nil || page.ResponseMetadata.RequestID != "first" || len(page.Sandboxes) != 1 || pointerValue(page.Sandboxes[0].TemplateID) != "old" {
		t.Fatalf("first %v %v", page, err)
	}
	page, err = page.NextPage(t.Context())
	if err != nil || page.ResponseMetadata.RequestID != "last" || len(page.Sandboxes) != 0 || !reflect.DeepEqual(actions, []string{"GetTemplate", "ListSandboxes", "ListSandboxes"}) {
		t.Fatal("continuation", err, actions)
	}
	status, actions = 200, nil
	page, err = c.Sandbox.List(t.Context(), req)
	if err != nil || len(page.Sandboxes) != 1 || page.ResponseMetadata.RequestID != "first" || !reflect.DeepEqual(actions, []string{"GetTemplate", "ListSandboxes"}) {
		t.Fatal("live template without a Team Key", err, actions)
	}
	status, actions = 403, nil
	_, err = c.Sandbox.List(t.Context(), req)
	var api *APIError
	if !errors.As(err, &api) || api.StatusCode != 403 || api.RequestID != "detail" || len(actions) != 1 {
		t.Fatal("lookup denial", err, actions)
	}
	status, actions = 404, nil
	req.Metadata = map[string]string{"owner": "test"}
	_, err = c.Sandbox.List(t.Context(), req)
	if !errors.As(err, &api) || api.StatusCode != 404 || api.RequestID != "detail" || !reflect.DeepEqual(actions, []string{"GetTemplate"}) {
		t.Fatal("lookup required for metadata filter", err, actions)
	}
}

func TestRootEnvdAddressAndInstanceOverrides(t *testing.T) {
	requests := map[string][]string{}
	dataServer := func(label string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("E2b-Sandbox-Id")
			if r.URL.Path != "/health" || r.Header.Get("X-Access-Token") != "token-"+id || r.Header.Get("X-API-Key") != "" || r.Header.Get("Authorization") != "" {
				t.Error("unexpected envd identity")
			}
			requests[label] = append(requests[label], id)
			w.WriteHeader(204)
		}))
	}
	base, other := dataServer("base"), dataServer("other")
	defer base.Close()
	defer other.Close()
	control := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/sandboxes/"), "/connect")
		if r.Header.Get("X-API-Key") != "team-key" || r.Header.Get("X-Access-Token") != "" {
			t.Error("unexpected gateway identity")
		}
		json.NewEncoder(w).Encode(map[string]any{"sandboxID": id, "teamID": "t", "templateID": "tpl", "clientID": "client", "domain": "custom.test", "envdVersion": "0.6.1", "envdAccessToken": "token-" + id, "state": "running"})
	}))
	defer control.Close()
	cfg := Config{Endpoint: control.URL, SandboxEndpoint: control.URL, APIKey: "team-key", APIKeyTeamID: "t", SandboxURL: base.URL}
	c, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	probe := func(client *Client, id, wantAPI, wantDirect string, opts *DataConnection) {
		t.Helper()
		handle, e := client.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "t", SandboxID: id, Connection: opts})
		if e != nil {
			t.Fatal(e)
		}
		cfg, e := handle.ConnectionConfig()
		if e != nil || cfg.GetSandboxURL(id, "custom.test") != wantAPI || cfg.GetSandboxDirectURL(id, "custom.test") != wantDirect {
			t.Fatal("incorrect envd URLs", e)
		}
		healthy, e := handle.IsRunning(t.Context())
		if !healthy || e != nil {
			t.Fatal(healthy, e)
		}
	}
	probe(c, "one", base.URL, base.URL, nil)
	probe(c, "two", other.URL, base.URL, &DataConnection{URL: other.URL})
	probe(c, "links", base.URL, other.URL, &DataConnection{DirectURL: other.URL})
	original, err := c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "t", SandboxID: "bound"})
	if err != nil {
		t.Fatal(err)
	}
	changed, err := original.WithOptions(CallOptions{SandboxURL: &other.URL})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := changed.IsRunning(t.Context()); !ok || err != nil {
		t.Fatal(ok, err)
	}
	reset, err := changed.WithOptions(CallOptions{SandboxURL: Ptr("")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reset.EnvdAPIURL(); !errors.Is(err, ErrDataUnavailable) {
		t.Error("reset retained the overridden data URL", err)
	}
	if _, err := reset.EnvdDirectURL(); !errors.Is(err, ErrDataUnavailable) {
		t.Error("reset retained the overridden file link URL", err)
	}
	if _, err := reset.IsRunning(t.Context()); !errors.Is(err, ErrDataUnavailable) {
		t.Error("reset reused the old connection", err)
	}
	if ok, err := original.IsRunning(t.Context()); !ok || err != nil {
		t.Fatal(ok, err)
	}
	view, err := c.WithOptions(CallOptions{SandboxURL: &other.URL})
	if err != nil {
		t.Fatal(err)
	}
	probe(view, "three", other.URL, other.URL, nil)
	probe(c, "four", base.URL, base.URL, nil)
	conn, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &control.URL, SandboxURL: &base.URL}})
	if err != nil {
		t.Fatal(err)
	}
	cfg.SandboxURL = ""
	cfg.APIClient, err = NewAPIClient(conn)
	if err != nil {
		t.Fatal(err)
	}
	injected, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	probe(injected, "five", base.URL, base.URL, nil)
	if !reflect.DeepEqual(requests["base"], []string{"one", "links", "bound", "four", "five"}) || !reflect.DeepEqual(requests["other"], []string{"two", "bound", "three"}) {
		t.Fatal(requests)
	}
}

func TestEnvdOriginBelongsToTheSelectedIdentity(t *testing.T) {
	var requests []string
	dataServer := func(label string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("E2b-Sandbox-Id")
			if r.Header.Get("X-Access-Token") != "local-"+id || r.Header.Get("X-API-Key") != "" ||
				r.Header.Get("Authorization") != "" || r.Header.Get("X-Team-Setting") != "" {
				t.Error("unexpected envd headers")
			}
			requests = append(requests, label+"/"+id)
			w.WriteHeader(http.StatusNoContent)
		}))
	}
	first, second := dataServer("first"), dataServer("second")
	defer first.Close()
	defer second.Close()
	control := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/sandboxes/"), "/connect")
		team := r.Header.Get("X-API-Key")
		if r.Header.Get("X-Access-Token") != "" || r.Header.Get("X-Team-Setting") != team {
			t.Error("control header came from a different view")
		}
		json.NewEncoder(w).Encode(map[string]any{"sandboxID": id, "teamID": team, "templateID": "tpl", "clientID": "c",
			"domain": "custom.test", "envdVersion": "0.6.1", "envdAccessToken": "local-" + id, "state": "running"})
	}))
	defer control.Close()
	base, err := NewClient(Config{Endpoint: control.URL, SandboxEndpoint: control.URL, APIKey: "a", APIKeyTeamID: "a",
		APIHeaders: http.Header{"X-Team-Setting": {"a"}}, SandboxURL: first.URL})
	if err != nil {
		t.Fatal(err)
	}
	bOpts := CallOptions{APIKey: "b", APIKeyTeamID: "b", APIHeaders: http.Header{"X-Team-Setting": {"b"}}}
	changed, err := base.WithOptions(bOpts)
	if err != nil {
		t.Fatal(err)
	}
	if changed.connection.URL != "" || changed.connection.DirectURL != "" || changed.envdAuthDisabled {
		t.Fatal("inherited envd configuration from another identity")
	}
	connect := func(c *Client, id, team string) *Sandbox {
		t.Helper()
		sb, err := c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{SandboxID: id, TeamID: team})
		if err != nil {
			t.Fatal(err)
		}
		return sb
	}
	// This custom control receipt has no trusted automatic data route.
	unbound := connect(changed, "unbound", "b")
	if _, err = unbound.IsRunning(t.Context()); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
	bOpts.SandboxURL = &second.URL
	explicit, err := base.WithOptions(bOpts)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		client   *Client
		id, team string
	}{{explicit, "new", "b"}, {base, "original", "a"}} {
		if ok, err := connect(row.client, row.id, row.team).IsRunning(t.Context()); !ok || err != nil {
			t.Fatal(ok, err)
		}
	}
	if !reflect.DeepEqual(requests, []string{"second/new", "first/original"}) {
		t.Fatal(requests)
	}
}

func TestRegionalProjectionAndNetworkParameters(t *testing.T) {
	desire := map[string]any{}
	f := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", "service")
		if r.URL.EscapedPath() == "/sandboxes/probe.name" && r.Method == "GET" {
			json.NewEncoder(w).Encode(desire)
			return
		}
		var got map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if r.URL.Path == "/sandboxes" {
			got = obj(got["network"])
		}
		if !reflect.DeepEqual(got, desire) {
			t.Errorf("network got %v expected %v", got, desire)
		}
		w.WriteHeader(400)
		fmt.Fprint(w, `{"code":"NetworkRejected"}`)
	}))
	defer f.Close()
	c, e := NewClient(Config{Endpoint: f.URL, SandboxEndpoint: f.URL, APIKey: "key", APIKeyTeamID: "team"})
	if e != nil {
		t.Fatal(e)
	}
	for _, sample := range []string{"missing", "null", "false", "true"} {
		desire = map[string]any{"sandboxID": "probe.name", "state": "running"}
		if sample != "missing" {
			var flag any
			_ = json.Unmarshal([]byte(sample), &flag)
			desire["allowInternetAccess"] = flag
		}
		got, e := c.Sandbox.GetInfo(t.Context(), GetSandboxRequest{TeamID: "team", SandboxID: "probe.name"})
		if e != nil || got.ResponseMetadata.RequestID != "service" {
			t.Fatal(sample, e)
		}
		var value Optional[bool]
		if got.Network != nil {
			value = got.Network.AllowInternetAccess
		}
		if value.IsSet() != (sample != "missing") || value.IsNull() != (sample == "null") {
			t.Error(sample, value)
		}
		if v, ok := value.Get(); (ok != (sample == "false" || sample == "true")) || (ok && v != (sample == "true")) {
			t.Error(sample)
		}
	}
	proxy := SandboxEgressProxyConfig{Address: Ptr("proxy.example:1080"), Username: Ptr(""), Password: Ptr("")}
	rules := map[string][]HTTPHeaderRule{"example.test": {{}, {Transform: &HTTPHeaderTransform{}}}}
	desire = map[string]any{"egressProxy": map[string]any{"address": "proxy.example:1080", "username": "", "password": ""}, "rules": map[string]any{"example.test": []any{map[string]any{}, map[string]any{"transform": map[string]any{}}}}}
	for _, e := range []error{
		func() error {
			_, e := c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("tpl"), Network: &SandboxNetworkCreate{Rules: rules, EgressProxy: Some(proxy)}})
			return e
		}(),
		func() error {
			_, e := c.Sandbox.Update(t.Context(), UpdateSandboxRequest{TeamID: "team", SandboxID: "probe.name", Network: &SandboxNetworkUpdate{Rules: Some(rules), EgressProxy: Some(proxy)}})
			return e
		}(),
	} {
		var api *APIError
		if !errors.As(e, &api) || api.RequestID != "service" || api.StatusCode != 400 {
			t.Error(e)
		}
	}
	for _, sample := range []struct {
		proxy Optional[SandboxEgressProxyConfig]
		wire  any
	}{
		{Null[SandboxEgressProxyConfig](), nil}, {Some(SandboxEgressProxyConfig{}), map[string]any{}},
	} {
		desire = map[string]any{"egressProxy": sample.wire}
		_, err := c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("tpl"), Network: &SandboxNetworkCreate{EgressProxy: sample.proxy}})
		var api *APIError
		if !errors.As(err, &api) || api.StatusCode != 400 || api.RequestID != "service" {
			t.Fatal("create sparse proxy", err)
		}
		_, err = c.Sandbox.Update(t.Context(), UpdateSandboxRequest{TeamID: "team", SandboxID: "probe.name", Network: &SandboxNetworkUpdate{EgressProxy: sample.proxy}})
		if !errors.As(err, &api) || api.StatusCode != 400 || api.RequestID != "service" {
			t.Fatal("update sparse proxy", err)
		}
	}

}

func TestNewClientZeroRetriesAndQoSFilter(t *testing.T) {
	var hits int
	f := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("x-acs-request-id", "call")
		if r.Header.Get("x-acs-action") != "ListTemplates" {
			if got := r.URL.Query(); got.Get("sandboxPlan") != "pro" || got.Has("qos") {
				t.Error(got)
			}
			w.WriteHeader(400)
			fmt.Fprint(w, `{"code":"fixture"}`)
			return
		}
		w.WriteHeader(503)
		fmt.Fprint(w, `{"code":"Unavailable"}`)
	}))
	defer f.Close()
	c, e := NewClient(Config{Endpoint: f.URL, Credential: exampleRAM{}, Retries: Ptr(0)})
	if e != nil {
		t.Fatal(e)
	}
	_, e = c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "t"})
	var api *APIError
	if !errors.As(e, &api) || hits != 1 {
		t.Fatal(hits, e)
	}
	p := GetMetricDataRequest{MetricNames: []string{"sandboxCount"}, StartTime: Ptr("2026-12-10T00:00:00Z"), EndTime: Ptr("2026-12-10T00:01:00Z"), Period: 60, QoS: Ptr("pro")}
	_, e = c.Metrics.GetInfo(t.Context(), p)
	if !errors.As(e, &api) || api.RequestID != "call" || hits != 2 {
		t.Fatal("qos", e, hits)
	}
	p.SandboxPlan = Ptr("std")
	if _, e = c.Metrics.GetInfo(t.Context(), p); e == nil || hits != 2 {
		t.Fatal("conflicting qos")
	}
}

func TestTemplateRegionalReadRoutes(t *testing.T) {
	testStatus := 200
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "fixture" || r.Header.Get("Authorization") != "" {
			t.Error("wrong auth")
		}
		w.Header().Set("x-request-id", "receipt")
		switch r.URL.EscapedPath() {
		case "/templates/aliases/org%2Fthing":
			w.WriteHeader(testStatus)
			fmt.Fprint(w, `{"templateID":"t"}`)
		case "/templates/org%2Fthing/tags":
			fmt.Fprint(w, `[{"tag":"v1","buildID":"b","createdAt":"2026-01-01T00:00:00Z","extra":false}]`)
		case "/templates/org%2Fthing/builds/b/status":
			if r.URL.Query().Get("logsOffset") != "0" {
				t.Error("missing offset")
			}
			fmt.Fprint(w, `{"templateID":"t","buildID":"b","status":"ready","logs":[],"logEntries":[{"message":"ok"}],"reason":null,"serverField":17}`)
		default:
			t.Error(r.URL.EscapedPath())
		}
	}))
	defer svc.Close()
	c, e := NewClient(Config{Endpoint: svc.URL, SandboxEndpoint: svc.URL, APIKey: "fixture", APIKeyTeamID: "scope"})
	if e != nil {
		t.Fatal(e)
	}
	for _, code := range []int{200, 403, 404, 429} {
		testStatus = code
		value, err := c.Template.Exists(t.Context(), TemplateExistsRequest{TeamID: "scope", Name: "org/thing"})
		if (err != nil) != (code == 429) || value != (code == 200 || code == 403) {
			t.Fatalf("status %d exists %t err %v", code, value, err)
		}
		alias, aliasErr := c.Template.AliasExists(t.Context(), TemplateAliasExistsRequest{TeamID: "scope", Alias: "org/thing"})
		if (aliasErr != nil) != (err != nil) || alias != value {
			t.Error("alias differs")
		}
	}
	tags, e := c.Template.GetTags(t.Context(), GetTemplateTagsRequest{TeamID: "scope", TemplateID: "org/thing"})
	if e != nil || len(tags.Items) != 1 || tags.Items[0]["extra"] != false || tags.ResponseMetadata.RequestID != "receipt" {
		t.Fatal(e)
	}
	build, e := c.Template.GetBuildStatus(t.Context(), GetTemplateBuildStatusRequest{TeamID: "scope", TemplateID: "org/thing", BuildID: "b", LogsOffset: Ptr(0)})
	if e != nil || build.Status != "ready" || !build.Reason.IsNull() || build.LogEntries[0]["message"] != "ok" || build.ExtraFields["serverField"] != json.Number("17") || build.ResponseMetadata.RequestID != "receipt" {
		t.Fatal("missing build fields", e)
	}
}

func TestTemplateTagsMatchGatewayContract(t *testing.T) {
	var requests int
	response := `{"buildID":"the-build","tags":["v1","v2"],"extra":42}`
	wantMethod := http.MethodPost
	status := 201
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != wantMethod {
			t.Errorf("got method %s want %s", r.Method, wantMethod)
		}
		if r.URL.Path == "/templates/tags" {
			expectedField := "target"
			if r.Method == http.MethodDelete {
				expectedField = "name"
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if len(body) != 2 || body[expectedField] != "named" || !reflect.DeepEqual(body["tags"], []any{"v1", "v2"}) {
				t.Error(body)
			}
		}
		w.Header().Set("x-acs-request-id", "tag-operation")
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(status)
		if response != "" {
			fmt.Fprint(w, response)
		}
	}))
	defer service.Close()
	c, e := NewClient(Config{Endpoint: service.URL, SandboxEndpoint: service.URL, APIKey: "key", APIKeyTeamID: "t", Retries: Ptr(2)})
	if e != nil {
		t.Fatal(e)
	}
	req := AssignTemplateTagsRequest{TeamID: "t", TargetName: "named", Tags: []string{"v1", "v2"}}
	set, e := c.Template.AssignTags(t.Context(), req)
	if e != nil || set.BuildID != "the-build" || !reflect.DeepEqual(set.Tags, req.Tags) || set.ResponseMetadata.RequestID != "tag-operation" || set.ExtraFields["extra"] != json.Number("42") {
		t.Fatal(set, e)
	}
	wantMethod, status, response = http.MethodDelete, 204, ""
	ack, e := c.Template.RemoveTags(t.Context(), RemoveTemplateTagsRequest{TeamID: "t", Name: "named", Tags: req.Tags})
	if e != nil || ack.ResponseMetadata.StatusCode != 204 || ack.ResponseMetadata.RequestID != "tag-operation" {
		t.Fatal(ack, e)
	}
	wantMethod, status, response = http.MethodPost, 429, `{"code":"TooManyRequests"}`
	_, e = c.Template.AssignTags(t.Context(), req)
	var api *APIError
	if !errors.As(e, &api) || api.StatusCode != 429 || requests != 3 {
		t.Fatalf("write replayed or error hidden: %d, %v", requests, e)
	}
	wantMethod, status = http.MethodGet, 200
	cases := []struct {
		body string
		call func() error
	}{
		{`{}`, func() error {
			_, e := c.Template.Exists(t.Context(), TemplateExistsRequest{TeamID: "t", Name: "n"})
			return e
		}},
		{`[{"tag":"x","buildID":"b"}]`, func() error {
			_, e := c.Template.GetTags(t.Context(), GetTemplateTagsRequest{TeamID: "t", TemplateID: "tid"})
			return e
		}},
		{`{"templateID":"t","buildID":"b","status":"ready","logEntries":[]}`, func() error {
			_, e := c.Template.GetBuildStatus(t.Context(), GetTemplateBuildStatusRequest{TeamID: "t", TemplateID: "tid", BuildID: "b"})
			return e
		}},
		{`{"templateID":"t","buildID":"b","status":"ready","logEntries":null,"logs":[]}`, func() error {
			_, e := c.Template.GetBuildStatus(t.Context(), GetTemplateBuildStatusRequest{TeamID: "t", TemplateID: "tid", BuildID: "b"})
			return e
		}},
	}
	for _, tc := range cases {
		response = tc.body
		var invalid *ContractError
		if e := tc.call(); !errors.As(e, &invalid) || invalid.RequestID != "tag-operation" {
			t.Fatal(tc.body, e)
		}
	}
}

func TestBuildResultsPreserveMalformedResponseMetadata(t *testing.T) {
	var body string
	status := 200
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "actual-reply")
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "key", APIKeyTeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		`{"templateID":"t","buildID":"b","status":"ready","logs":[null],"logEntries":[]}`,
		`{"templateID":"t","buildID":"b","status":"ready","logs":[],"logEntries":[null]}`,
		`{"templateID":"t","buildID":"b","status":"","logs":[],"logEntries":[]}`,
		`{"templateID":"","buildID":"b","status":"ready","logs":[],"logEntries":[]}`,
		`not json`,
	} {
		body = bad
		_, err := c.Template.GetBuildStatus(t.Context(), GetTemplateBuildStatusRequest{TeamID: "t", TemplateID: "t", BuildID: "b"})
		var contract *ContractError
		if !errors.As(err, &contract) || contract.StatusCode != 200 || contract.RequestID != "actual-reply" {
			t.Fatal("malformed status lost error response", err)
		}
	}
	body = `{"templateID":"t","buildID":"b","status":"new-state","logs":[],"logEntries":[]}`
	result, err := c.Template.GetBuildStatus(t.Context(), GetTemplateBuildStatusRequest{TeamID: "t", TemplateID: "t", BuildID: "b"})
	if err != nil || result.Status != "new-state" {
		t.Fatal(result, err)
	}
	status, body = 201, `{"buildID":"b","tags":[null]}`
	_, err = c.Template.AssignTags(t.Context(), AssignTemplateTagsRequest{TeamID: "t", TargetName: "n", Tags: []string{"x"}})
	var contract *ContractError
	if !errors.As(err, &contract) || contract.StatusCode != 201 || contract.RequestID != "actual-reply" {
		t.Fatal("malformed tags lost error response", err)
	}
}
