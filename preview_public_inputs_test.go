package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestPlainSandboxListReturnsFirstServiceError(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("X-Request-ID", "first")
		w.WriteHeader(503)
		fmt.Fprint(w, `{"code":"ServiceUnavailable"}`)
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "t"})
	var api *APIError
	if !errors.As(err, &api) || api.RequestID != "first" || requests != 1 {
		t.Fatal(err, requests)
	}
}

func TestSignedListsForwardPaginationLimitsToService(t *testing.T) {
	queries := make(chan url.Values, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries <- r.URL.Query()
		w.Header().Set("x-acs-request-id", "page-refused")
		w.WriteHeader(400)
		io.WriteString(w, `{"Code":"InvalidParameter"}`)
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	for _, pair := range [][2]int32{{0, 0}, {-2, -3}, {101, 10001}} {
		size, number := pair[0], pair[1]
		page := strconv.Itoa(int(number))
		check := func(err error, sizeKey string, numbered bool) {
			t.Helper()
			var api *APIError
			if !errors.As(err, &api) || api.StatusCode != 400 || api.RequestID != "page-refused" {
				t.Fatalf("missing service refusal for %v: %v", pair, err)
			}
			q := <-queries
			if q.Get(sizeKey) != strconv.Itoa(int(size)) || q.Has("nextToken") || numbered && q.Get("pageNumber") != page {
				t.Fatalf("unexpected page query for %v: %v", pair, q)
			}
		}
		_, err := client.Team.List(ctx, ListTeamsRequest{MaxResults: &size, PageNumber: &number})
		check(err, "pageSize", true)
		_, err = client.APIKey.List(ctx, ListAPIKeysRequest{MaxResults: &size, NextToken: Some(page)})
		check(err, "pageSize", true)
		_, err = client.Template.List(ctx, ListTemplatesRequest{TeamID: "t", MaxResults: &size})
		check(err, "maxResults", false)
		_, err = client.Volume.List(ctx, ListVolumesRequest{MaxResults: &size})
		check(err, "maxResults", false)
		_, err = client.Snapshot.List(ctx, ListSnapshotsRequest{MaxResults: &size})
		check(err, "maxResults", false)
		_, err = client.Quota.List(ctx, ListQuotaRequest{MaxResults: &size})
		check(err, "maxResults", false)
		_, err = client.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "t", ResourceTags: []ResourceTag{{TagKey: Ptr("a"), TagValue: Ptr("b")}}, MaxResults: Ptr(int(size))})
		check(err, "maxResults", false)
		_, err = client.CustomDomain.List(ctx, ListCustomDomainsRequest{MaxResults: &size, PageNumber: Ptr(int(number))})
		check(err, "maxResults", true)
	}
	for key, req := range map[string]ListSandboxesRequest{
		"templateID":   {TeamID: "t", TemplateID: Ptr(""), ResourceTags: []ResourceTag{{TagKey: Ptr("a"), TagValue: Ptr("b")}}},
		"templateName": {TeamID: "t", TemplateName: Ptr("")},
	} {
		req.State = []string{}
		_, err = client.Sandbox.List(ctx, req)
		var api *APIError
		if !errors.As(err, &api) || api.RequestID != "page-refused" {
			t.Fatal("expected service refusal for explicit empty values", err)
		}
		q := <-queries
		if !q.Has(key) || q.Get(key) != "" || !q.Has("state") || q.Get("state") != "" {
			t.Error("lost empty value", q)
		}
	}
}

func TestEmptyServiceCursorEndsOriginalPage(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if q := r.URL.Query(); !q.Has("nextToken") || q.Get("nextToken") != "" {
			t.Error("lost explicitly empty nextToken", q)
		}
		switch r.URL.Path {
		case "/pop/2026-08-20/templates":
			io.WriteString(w, `{"templates":[],"nextToken":""}`)
		case "/v2/sandboxes":
			w.Header().Set("X-Next-Token", "")
			io.WriteString(w, "[]")
		default:
			t.Error(r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, Credential: exampleRAM{}, APIKey: "fixture", APIKeyTeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	templates, err := client.Template.List(ctx, ListTemplatesRequest{TeamID: "t", NextToken: Some("")})
	if err != nil || templates.NextToken == nil || *templates.NextToken != "" {
		t.Error("lost template cursor", templates, err)
	} else if _, err = templates.NextPage(ctx); err != io.EOF {
		t.Error(err)
	}
	sandboxes, err := client.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "t", NextToken: Some("")})
	if err != nil || sandboxes.NextToken == nil || *sandboxes.NextToken != "" {
		t.Error("lost sandbox cursor", sandboxes, err)
	} else if _, err = sandboxes.NextPage(ctx); err != io.EOF {
		t.Error(err)
	}
	if requests != 2 {
		t.Fatal("unexpected request after final page", requests)
	}
}

func TestNumberedPagesUseServicePageSize(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("pageSize") != "0" || q.Get("pageNumber") != "0" && q.Get("pageNumber") != "2" {
			t.Error(q)
		}
		page, _ := strconv.Atoi(q.Get("pageNumber"))
		fmt.Fprintf(w, `{"teams":[],"pageNumber":%d,"pageSize":1,"total":2}`, max(1, page))
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := client.Team.List(t.Context(), ListTeamsRequest{MaxResults: Ptr(int32(0)), PageNumber: Ptr(int32(0))})
	if err != nil || val(page.NextToken) != "2" || pointerValue(page.MaxResults) != 1 {
		t.Fatalf("first page: %v, %v", page, err)
	}
	next, err := page.NextPage(t.Context())
	if err != nil || next.NextToken != nil {
		t.Fatalf("next page: %v, %v", next, err)
	}
}

func TestRegionalNumberedListTokens(t *testing.T) {
	var queries []url.Values
	refused := []string{"2147483648", "-2147483649", "01", "+1", " 1 ", "２", "一页", "1.5", "word", ""}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		queries = append(queries, q)
		if slices.Contains(refused, q.Get("pageNumber")) {
			w.Header().Set("x-acs-request-id", "page-error")
			w.WriteHeader(400)
			fmt.Fprint(w, `{"Code":"InvalidPage"}`)
			return
		}
		page, _ := strconv.Atoi(q.Get("pageNumber"))
		field := "teams"
		if r.Header.Get("x-acs-action") == "ListApiKeys" {
			field = "apiKeys"
		} else if q.Get("plan") != "pro" || q.Has("qos") {
			t.Error("incorrect service QoS filter")
		}
		if page < 1 || q.Get("pageSize") != "1" || q.Has("nextToken") {
			t.Error("incorrect native page fields")
		}
		json.NewEncoder(w).Encode(map[string]any{"requestId": fmt.Sprintf("page-%d", page), "pageNumber": page, "pageSize": 1, "total": 4, field: []any{}})
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, resource := range []string{"team", "key"} {
		t.Run(resource, func(t *testing.T) {
			list := func(number *int32, token Optional[string]) (*string, string, error) {
				if resource == "team" {
					p, err := client.Team.List(t.Context(), ListTeamsRequest{QoS: Ptr("pro"), PageNumber: number, NextToken: token, MaxResults: Ptr(int32(1))})
					if err != nil {
						return nil, "", err
					}
					return p.NextToken, p.ResponseMetadata.RequestID, nil
				}
				p, err := client.APIKey.List(t.Context(), ListAPIKeysRequest{PageNumber: number, NextToken: token, MaxResults: Ptr(int32(1))})
				if err != nil {
					return nil, "", err
				}
				return p.NextToken, p.ResponseMetadata.RequestID, nil
			}
			for _, page := range []int{1, 2, 10000, 10001} {
				_, id, err := list(nil, Some(strconv.Itoa(page)))
				if err != nil || id != fmt.Sprintf("page-%d", page) {
					t.Fatalf("decimal page %d returned %q, %v", page, id, err)
				}
			}
			next, id, err := list(Ptr(int32(2)), Optional[string]{})
			if err != nil || next == nil || id != "page-2" {
				t.Fatal("initial page", err)
			}
			if *next != "3" {
				t.Fatal("the next token must be the next native page number")
			}
			if _, id, err = list(nil, Some(*next)); err != nil || id != "page-3" {
				t.Fatal("scoped resume", err)
			}
			for _, token := range refused {
				_, _, err := list(nil, Some(token))
				var api *APIError
				if !errors.As(err, &api) || api.RequestID != "page-error" || api.Code != "InvalidPage" || api.StatusCode != 400 {
					t.Fatalf("expected service error for %q, got %v", token, err)
				}
				q := queries[len(queries)-1]
				if !q.Has("pageNumber") || q.Get("pageNumber") != token || q.Has("nextToken") {
					t.Fatalf("changed token %q: %v", token, q)
				}
			}
			before := len(queries)
			for _, token := range []string{"2", *next} {
				if _, _, err := list(Ptr(int32(2)), Some(token)); err == nil {
					t.Fatal("combined explicit page and token accepted")
				}
			}
			if before != len(queries) {
				t.Fatal("combined page number and token reached HTTP")
			}
		})
	}
	p, err := client.Team.List(t.Context(), ListTeamsRequest{PageNumber: Ptr(int32(2)), QoS: Ptr("pro"), MaxResults: Ptr(int32(1))})
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.NextPage(t.Context())
	if err != nil || p.ResponseMetadata.RequestID != "page-3" {
		t.Fatal("automatic resume from page number", err)
	}
}

func TestServiceEvaluatesNewPlanValues(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-acs-action") == "GetTemplate" {
			fmt.Fprint(w, `{"teamID":"team","templateID":"template"}`)
			return
		}
		if r.Header.Get("x-acs-action") == "ListTeams" {
			if r.URL.Query().Get("plan") != "future" {
				t.Error("missing plan query")
			}
		} else {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["plan"] != "future" {
				t.Error("missing plan body", err)
			}
		}
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"code":"Rejected","requestId":"plan-request"}`)
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	_, listErr := client.Team.List(t.Context(), ListTeamsRequest{QoS: Ptr("future")})
	_, updateErr := client.Template.Update(t.Context(), UpdateTemplateRequest{TeamID: "team", TemplateID: "template", QoS: Ptr("future")})
	for _, e := range []error{listErr, updateErr} {
		var api *APIError
		if !errors.As(e, &api) || api.RequestID != "plan-request" {
			t.Fatal(e)
		}
	}
}

func TestRegionalJuiceFSVolumeConfig(t *testing.T) {
	ctx := t.Context()
	var written []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := r.Header.Get("x-acs-action")
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			var input map[string]any
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Error(err)
			}
			written = append(written, input)
		}
		volume := map[string]any{"volumeID": "vol", "teamID": "team", "token": "volume-fixture", "juiceFSVolumeConfig": map[string]any{"volumeName": "juice", "baseURL": "https://juice.example.test", "remoteDir": "/work", "token": "mount-fixture", "args": []string{"arg"}}}
		if action == "ListVolumes" {
			delete(obj(volume["juiceFSVolumeConfig"]), "token")
			json.NewEncoder(w).Encode(map[string]any{"volumes": []any{volume}, "requestId": "read"})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"volume": volume, "requestId": "read"})
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	full := JuiceFSVolumeConfig{Name: Ptr("juice"), BaseURL: Ptr("https://juice.example.test"), RemoteDir: Ptr("/work"), Token: Ptr("input-fixture"), Args: []string{"arg"}}
	for _, tc := range []struct {
		label    string
		config   *JuiceFSVolumeConfig
		expected map[string]any
	}{
		{"all", &full, map[string]any{"volumeName": "juice", "baseURL": "https://juice.example.test", "remoteDir": "/work", "token": "input-fixture", "args": []any{"arg"}}},
		{"empty", &JuiceFSVolumeConfig{}, map[string]any{}}, {"sparse", &JuiceFSVolumeConfig{Token: Ptr(""), Args: []string{}}, map[string]any{"token": "", "args": []any{}}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			created, err := c.Volume.Create(ctx, CreateVolumeRequest{TeamID: "team", Name: "vol", JuiceFSVolumeConfig: tc.config})
			if err != nil {
				t.Fatal(err)
			}
			updated, err := c.Volume.Update(ctx, UpdateVolumeRequest{TeamID: "team", VolumeID: "vol", JuiceFSVolumeConfig: tc.config})
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range written[len(written)-2:] {
				if !reflect.DeepEqual(record["juiceFSVolumeConfig"], tc.expected) {
					t.Error("JuiceFS input fields changed")
				}
			}
			for _, v := range []VolumeInfo{created.Volume, updated.Volume} {
				mount := v.JuiceFSVolumeConfig
				token, ok := v.Token.Get()
				if !ok || token != "volume-fixture" || mount == nil || mount.Token == nil || *mount.Token != "mount-fixture" || *mount.Name != "juice" || *mount.BaseURL != "https://juice.example.test" || *mount.RemoteDir != "/work" || len(mount.Args) != 1 {
					t.Fatal("volume and mount results did not retain their distinct values")
				}
			}
		})
	}
	info, err := c.Volume.GetInfo(ctx, GetVolumeRequest{TeamID: "team", VolumeID: "vol"})
	if err != nil || info.Volume.JuiceFSVolumeConfig.Token == nil {
		t.Fatal("detail mount token", err)
	}
	page, err := c.Volume.List(ctx, ListVolumesRequest{TeamID: Ptr("team")})
	if err != nil || len(page.Volumes) != 1 || page.Volumes[0].JuiceFSVolumeConfig.Token != nil {
		t.Fatal("list missing mount token", err)
	}
}

func TestPreviewGatewayCreateAndUpdateInputs(t *testing.T) {
	const id = "wire-sandbox"
	var bodies []map[string]any
	var routes []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		routes = append(routes, r.Method+" "+r.URL.Path)
		var body map[string]any
		dec := json.NewDecoder(r.Body)
		dec.UseNumber()
		if err := dec.Decode(&body); err != nil {
			t.Error(err)
		}
		bodies = append(bodies, body)
		w.Header().Set("X-Request-Id", "gateway-fixture")
		switch r.Method + " " + r.URL.Path {
		case "POST /sandboxes":
			if obj(body["mcp"])["reject"] == true {
				w.WriteHeader(400)
				io.WriteString(w, `{"code":"NotAccepted","message":"declined"}`)
				return
			}
			w.WriteHeader(201)
			fmt.Fprintf(w, `{"sandboxID":%q,"templateID":"tmpl","domain":"test.e2b.fc.aliyuncs.com","envdVersion":"0.6.1","envdAccessToken":"fixture-envd"}`, id)
		case "PUT /sandboxes/" + id + "/network", "POST /sandboxes/" + id + "/pause":
			w.WriteHeader(204)
		default:
			t.Errorf("unexpected operation %s", routes[len(routes)-1])
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture-key", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	base := CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("tmpl")}
	if _, err := c.Sandbox.Create(t.Context(), base); err != nil {
		t.Fatal(err)
	}
	if _, ok := bodies[0]["mcp"]; ok {
		t.Fatal("omitted MCP was sent")
	}
	base.MCP = map[string]any{}
	base.Network = &SandboxNetworkCreate{HTTPSPorts: []int{}}
	base.IAM = &SandboxIdentity{Tokens: map[string]SandboxIAMToken{}}
	if _, err := c.Sandbox.Create(t.Context(), base); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(bodies[1]["mcp"], map[string]any{}) || !reflect.DeepEqual(obj(bodies[1]["network"])["httpsPorts"], []any{}) || !reflect.DeepEqual(obj(bodies[1]["iam"])["tokens"], map[string]any{}) {
		t.Fatal("explicit empty gateway fields changed")
	}
	mcp := map[string]any{"mixed_Name": map[string]any{"Camel-Key": []any{nil, false, "", json.Number("9007199254740993")}}}
	base.MCP = mcp
	base.OnTimeout = Ptr("pause_filesystem")
	base.AutoResume = Ptr(true)
	base.Network = &SandboxNetworkCreate{HTTPSPorts: []int{32131}}
	base.IAM = &SandboxIdentity{Tokens: map[string]SandboxIAMToken{"My_Token": Secret.IAMToken("fixture", "JWT-SVID")}, ManagedIdentity: &ManagedIdentity{Name: "fixture"}}
	sb, err := c.Sandbox.Create(t.Context(), base)
	if err != nil {
		t.Fatal(err)
	}
	body := bodies[2]
	if body["autoPause"] != true || body["autoPauseMemory"] != false || obj(body["autoResume"])["enabled"] != true {
		t.Fatal("explicit pause settings changed")
	}
	if !reflect.DeepEqual(body["mcp"], mcp) || body["templateID"] != "tmpl" || !reflect.DeepEqual(body["iam"], map[string]any{"tokens": map[string]any{"My_Token": map[string]any{"audience": "fixture", "tokenType": "JWT-SVID"}}}) || obj(body["metadata"])["fc.sandbox.identity.name"] != "fixture" || !reflect.DeepEqual(obj(body["network"])["httpsPorts"], []any{json.Number("32131")}) {
		t.Fatal("nested gateway fields were changed")
	}
	if _, err := sb.Update(t.Context(), UpdateSandboxRequest{Network: &SandboxNetworkUpdate{HTTPSPorts: []int{32131}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Sandbox.Update(t.Context(), UpdateSandboxRequest{TeamID: "team", SandboxID: id, Network: &SandboxNetworkUpdate{HTTPSPorts: []int{}}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(bodies[3], map[string]any{"httpsPorts": []any{json.Number("32131")}}) || !reflect.DeepEqual(bodies[4], map[string]any{"httpsPorts": []any{}}) {
		t.Fatal("network PUT changed configured ports")
	}
	ack, err := sb.Pause(t.Context(), Ptr(false))
	if err != nil || ack.ResponseMetadata.StatusCode != 204 || !reflect.DeepEqual(bodies[5], map[string]any{"memory": false}) {
		t.Fatal("explicit pause request", err)
	}
	base.MCP = map[string]any{"reject": true}
	_, err = c.Sandbox.Create(t.Context(), base)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.RequestID != "gateway-fixture" || apiErr.Code != "NotAccepted" {
		t.Fatal("lost service rejection", err)
	}
	base.MCP = map[string]any{"invalid": make(chan int)}
	if _, err = c.Sandbox.Create(t.Context(), base); err == nil || len(routes) != 7 {
		t.Fatal("non-JSON input reached HTTP")
	}
	if strings.Join(routes, ",") != "POST /sandboxes,POST /sandboxes,POST /sandboxes,PUT /sandboxes/"+id+"/network,PUT /sandboxes/"+id+"/network,POST /sandboxes/"+id+"/pause,POST /sandboxes" {
		t.Error("extra gateway request")
	}
}

func TestSandboxListForwardsOrderAndStartTimeAcrossPages(t *testing.T) {
	const after = "2099-06-01T13:23:17.000500+08:00"
	for _, regional := range []bool{false, true} {
		t.Run(fmt.Sprintf("regional=%t", regional), func(t *testing.T) {
			pages := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				pages++
				q := r.URL.Query()
				if q.Get("order") != "asc" || q.Get("startedAfter") != after || (pages == 2 && q.Get("nextToken") != "more") {
					t.Error("changed order/time or page")
				}
				w.Header().Set("X-Request-Id", fmt.Sprintf("response-%d", pages))
				next := ""
				if pages == 1 {
					next = "more"
				}
				if regional {
					if r.URL.Path != "/pop/2026-08-20/sandboxes" {
						t.Error("unexpected native route")
					}
					json.NewEncoder(w).Encode(map[string]any{"sandboxes": []any{map[string]any{"teamID": "team", "sandboxID": "s", "templateName": "chosen", "state": "terminated", "startedAt": "2020-01-01T00:00:00Z"}}, "nextToken": next})
					return
				}
				if r.URL.Path != "/v2/sandboxes" {
					t.Error("unexpected Team-key route")
				}
				if next != "" {
					w.Header().Set("X-Next-Token", next)
				}
				io.WriteString(w, `[{"sandboxID":"s","state":"terminated","startedAt":"2020-01-01T00:00:00Z"}]`)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, Credential: exampleRAM{}, APIKey: "fixture", APIKeyTeamID: "team"})
			if err != nil {
				t.Fatal(err)
			}
			req := ListSandboxesRequest{TeamID: "team", State: []string{"terminated"}, Order: Ptr("asc"), StartedAfter: Ptr(after)}
			if regional {
				req.TemplateName = Ptr("chosen")
			}
			p, err := c.Sandbox.List(t.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			if len(p.Sandboxes) != 1 || p.Query.StartedAfter == nil || *p.Query.StartedAfter != after || *p.Query.Order != "asc" {
				t.Fatal("caller query or service results were changed")
			}
			*p.Query.StartedAfter = "different"
			*p.Query.Order = "desc"
			p, err = p.NextPage(t.Context())
			if err != nil || pages != 2 || p.ResponseMetadata.RequestID != "response-2" || len(p.Sandboxes) != 1 || *p.Query.StartedAfter != after || *p.Query.Order != "asc" {
				t.Fatal("continuation lost query or service result", err)
			}
		})
	}
}

func TestPreviewAutoPauseMemoryPresence(t *testing.T) {
	for _, tc := range []struct {
		name, action string
		memory       *bool
		want         *bool
		conflict     bool
	}{
		{"pause-default", "pause", nil, nil, false}, {"explicit-true", "pause", Ptr(true), Ptr(true), false}, {"explicit-false", "pause", Ptr(false), Ptr(false), false},
		{"unset-action", "", Ptr(false), Ptr(false), false}, {"filesystem-default", "pause_filesystem", nil, Ptr(false), false}, {"agree", "pause_filesystem", Ptr(false), Ptr(false), false}, {"conflict", "pause_filesystem", Ptr(true), nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				var b map[string]any
				if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
					t.Error(err)
				}
				v, present := b["autoPauseMemory"]
				if (tc.want == nil && present) || (tc.want != nil && v != *tc.want) {
					t.Error("incorrect memory presence or value")
				}
				if tc.action != "" && b["autoPause"] != true {
					t.Error("explicit timeout action lost")
				}
				w.WriteHeader(201)
				io.WriteString(w, `{"sandboxID":"sandbox","templateID":"tmpl","envdVersion":"0.6.1","domain":"test.e2b.fc.aliyuncs.com","envdAccessToken":"test"}`)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "team"})
			if err != nil {
				t.Fatal(err)
			}
			req := CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("tmpl"), AutoPauseMemory: tc.memory}
			if tc.action != "" {
				req.OnTimeout = Ptr(tc.action)
			}
			_, err = c.Sandbox.Create(t.Context(), req)
			if tc.conflict {
				var problem *ControlValidationError
				if !errors.As(err, &problem) || calls != 0 || problem.Field != "$.body.autoPauseMemory" {
					t.Fatal("conflicting values produced an incorrect error", err)
				}
				return
			}
			if err != nil || calls != 1 {
				t.Fatal(err)
			}
		})
	}
}

func TestAutoResumeForwardsIndependentTimeoutSettings(t *testing.T) {
	for _, timeout := range []string{"", "kill"} {
		t.Run("onTimeout="+timeout, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				pause, supplied := body["autoPause"]
				if r.Method != http.MethodPost || r.URL.Path != "/sandboxes" || !reflect.DeepEqual(body["autoResume"], map[string]any{"enabled": true}) ||
					(timeout == "" && supplied) || (timeout == "kill" && (!supplied || pause != false)) {
					t.Errorf("unexpected autoResume request %s %s %#v", r.Method, r.URL.Path, body)
				}
				w.Header().Set("x-request-id", "auto-resume-error")
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"code":"InvalidArgument","message":"autoResume requires pause"}`)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "t"})
			if err != nil {
				t.Fatal(err)
			}
			input := CreateSandboxRequest{TeamID: "t", TemplateID: Ptr("tpl"), AutoResume: Ptr(true)}
			if timeout != "" {
				input.OnTimeout = &timeout
			}
			_, err = c.Sandbox.Create(t.Context(), input)
			var service *APIError
			if calls != 1 || !errors.As(err, &service) || service.StatusCode != http.StatusBadRequest || service.RequestID != "auto-resume-error" {
				t.Fatal(err, calls)
			}
		})
	}
}
