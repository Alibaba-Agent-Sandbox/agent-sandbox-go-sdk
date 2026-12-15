package sandbox

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestSandboxTagFilterPreservesOmissions(t *testing.T) {
	for _, tc := range []struct {
		tag    ResourceTag
		query  string
		status int
	}{
		{ResourceTag{TagKey: Ptr("owner")}, `[{"key":"owner"}]`, 200},
		{ResourceTag{TagKey: Ptr("owner"), TagValue: Ptr("")}, `[{"key":"owner","value":""}]`, 200},
		{ResourceTag{TagValue: Ptr("team")}, `[{"value":"team"}]`, 400},
		{ResourceTag{}, `[{}]`, 400},
	} {
		t.Run(tc.query, func(t *testing.T) {
			svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("x-acs-action") != "ListSandboxes" || r.URL.Query().Get("resourceTags") != tc.query {
					t.Error("unexpected tag filter", r.URL)
				}
				w.Header().Set("x-acs-request-id", "tag-filter")
				w.WriteHeader(tc.status)
				if tc.status == 200 {
					fmt.Fprint(w, `{"sandboxes":[]}`)
				} else {
					fmt.Fprint(w, `{"code":"InvalidParameter","message":"missing key"}`)
				}
			}))
			defer svc.Close()
			client, err := NewClient(Config{Endpoint: svc.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			p, err := client.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "scope", ResourceTags: []ResourceTag{tc.tag}})
			if tc.status == 200 {
				if err != nil || p.ResponseMetadata.RequestID != "tag-filter" || !reflect.DeepEqual(p.Query.ResourceTags, []ResourceTag{tc.tag}) {
					t.Fatal("missing tag query or receipt", err)
				}
			} else {
				var api *APIError
				if !errors.As(err, &api) || api.StatusCode != 400 || api.Code != "InvalidParameter" || api.RequestID != "tag-filter" {
					t.Fatal("expected service error", err)
				}
			}
		})
	}
}

func TestNamedSandboxUsesRegionalFiltersAndReceipts(t *testing.T) {
	var names []string
	reads := 0
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		q := r.URL.Query()
		if r.Header.Get("x-acs-action") == "ListTemplates" {
			reads++
			w.WriteHeader(403)
			json.NewEncoder(w).Encode(map[string]any{"code": "AccessDenied", "requestId": "optional-lookup"})
			return
		}
		if r.Header.Get("x-acs-action") != "ListSandboxes" || r.Header.Get("x-acs-version") != "2026-08-20" || r.Header.Get("Authorization") == "" || r.Header.Get("X-API-Key") != "" || r.URL.Path != "/pop/2026-08-20/sandboxes" || q.Get("teamID") != "scope" || q.Has("templateId") || q.Has("metadata") {
			t.Error("wrong POP route", r.URL)
		}
		plain := q.Get("templateName")
		names = append(names, plain)
		result := map[string]any{"sandboxes": []any{}, "requestId": "empty", "nextToken": nil, "success": true, "httpStatusCode": 200, "code": "200", "maxResults": 7}
		if plain == "exact" || plain == "" {
			if q.Get("state") != "paused,terminated" || q.Get("maxResults") != "7" || q.Get("resourceTags") != `[{"key":"mode","value":"yes"}]` {
				t.Error(q)
			}
			if q.Get("nextToken") == "" {
				result["requestId"] = "one"
				result["nextToken"] = "asbx-name-v1.next/="
				result["sandboxes"] = []any{map[string]any{"sandboxID": "real-id", "teamID": "scope", "templateID": "deleted-template", "templateName": "exact", "state": "terminated", "cpu": 2, "memorySize": 2048, "autoPause": true, "resourceTags": []any{map[string]any{"tagKey": "mode", "tagValue": "yes"}}}}
			} else {
				if q.Get("nextToken") != "asbx-name-v1.next/=" {
					t.Error(q)
				}
				result["requestId"] = "two"
				result["nextToken"] = ""
			}
		} else if q.Has("state") {
			t.Error("wrong default state", q)
		}
		json.NewEncoder(w).Encode(result)
	}))
	defer svc.Close()
	client, err := NewClient(Config{Endpoint: svc.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	name := "exact"
	req := ListSandboxesRequest{TeamID: "scope", TemplateName: &name, MaxResults: Ptr(7), State: []string{"paused", "terminated"}, ResourceTags: []ResourceTag{{TagKey: Ptr("mode"), TagValue: Ptr("yes")}}}
	page, err := client.Sandbox.List(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Sandboxes) != 1 || pointerValue(page.NextToken) != "asbx-name-v1.next/=" || page.ResponseMetadata.RequestID != "one" || page.Query.TemplateID != nil || pointerValue(page.Query.TemplateName) != "exact" || reads != 0 {
		t.Fatal("wrong name lookup result")
	}
	item := page.Sandboxes[0]
	tags, _ := item.ResourceTags.Get()
	if pointerValue(item.TemplateID) != "deleted-template" || pointerValue(item.CPU) != 2 || pointerValue(item.MemorySize) != 2048 || item.Metadata != nil || len(tags) != 1 || item.ExtraFields["autoPause"] != true {
		t.Fatal("incorrect production item fields")
	}
	resumed := req
	resumed.NextToken = Some(*page.NextToken)
	if tail, err := client.Sandbox.List(t.Context(), resumed); err != nil || tail.ResponseMetadata.RequestID != "two" {
		t.Fatal("failed to resume native token", err)
	}
	name = "changed"
	req.State[0] = "stopped"
	page.Query.State[1] = "stopped"
	*page.Query.ResourceTags[0].TagValue = "changed"
	next, err := page.NextPage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if next.NextToken == nil || *next.NextToken != "" || next.ResponseMetadata.RequestID != "two" || pointerValue(next.Query.TemplateName) != "exact" || next.Query.State[0] != "paused" || pointerValue(next.Query.ResourceTags[0].TagValue) != "yes" || reads != 0 {
		t.Fatal("changed subsequent request or receipt")
	}
	miss, err := client.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "scope", TemplateName: Ptr("missing")})
	if err != nil || len(miss.Sandboxes) != 0 || miss.ResponseMetadata.RequestID != "empty" || miss.Query.MaxResults != nil || miss.NextToken != nil || reads != 1 {
		t.Fatal("missing ordinary name", err)
	}
	_, err = client.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "scope", MaxResults: Ptr(7), State: []string{"paused", "terminated"}, ResourceTags: []ResourceTag{{TagKey: Ptr("mode"), TagValue: Ptr("yes")}}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(names, []string{"exact", "exact", "exact", "missing", ""}) {
		t.Error(names)
	}
}

func TestCombinedTemplateFiltersUseOnlyNativeSandboxPages(t *testing.T) {
	const first, next = "asbx-name-v1.initial/+", "asbx-name-v1.next/="
	calls := 0
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		q := r.URL.Query()
		if r.Header.Get("x-acs-action") != "ListSandboxes" || r.URL.Path != "/pop/2026-08-20/sandboxes" ||
			q.Get("templateID") != "Id-1" || q.Has("templateId") || q.Get("templateName") != "App Test" || q.Has("state") {
			t.Error("unexpected regional request", r.URL)
		}
		token := ""
		if calls == 1 {
			if q.Get("nextToken") != first {
				t.Error("changed initial cursor", q)
			}
			token = next
		} else if q.Get("nextToken") != next {
			t.Error("changed service cursor", q)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"requestId":"page-%d","sandboxes":[{"teamID":"scope","sandboxID":"s","templateID":"returned","templateName":"APP TEST","snapshotID":"snap","state":"terminated"}],"nextToken":%q}`, calls, token)
	}))
	defer svc.Close()
	c, err := NewClient(Config{Endpoint: svc.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	req := ListSandboxesRequest{TeamID: "scope", TemplateID: Ptr("Id-1"), TemplateName: Ptr("App Test"), NextToken: Some(first)}
	page, err := c.Sandbox.List(t.Context(), req)
	if err != nil || calls != 1 || pointerValue(page.NextToken) != next || page.ResponseMetadata.RequestID != "page-1" || len(page.Sandboxes) != 1 {
		t.Fatal("incorrect first page", err, calls)
	}
	row := page.Sandboxes[0]
	returnedName, _ := row.TemplateName.Get()
	if pointerValue(row.TemplateID) != "returned" || returnedName != "APP TEST" || pointerValue(row.SnapshotID) != "snap" {
		t.Fatal("changed native response", row)
	}
	*page.Query.TemplateName = "changed"
	*req.TemplateID = "modified"
	last, err := page.NextPage(t.Context())
	if err != nil || calls != 2 || pointerValue(last.NextToken) != "" || last.ResponseMetadata.RequestID != "page-2" ||
		pointerValue(last.Query.TemplateID) != "Id-1" || pointerValue(last.Query.TemplateName) != "App Test" {
		t.Fatal("incorrect continuation", err, calls)
	}
}

func TestMetadataCannotBeCombinedWithRegionalSandboxFilters(t *testing.T) {
	calls := 0
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		q := r.URL.Query()
		if r.URL.Path == "/pop/2026-08-20/sandboxes" {
			if q.Get("teamID") != "scope" || q.Get("resourceTags") != "[]" || q.Has("metadata") ||
				r.Header.Get("x-acs-action") != "ListSandboxes" || r.Header.Get("X-API-Key") != "" {
				t.Error("unexpected regional tag filter", r.URL)
			}
			w.Header().Set("x-acs-request-id", "empty-tags")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"code":"InvalidParameter"}`)
			return
		}
		if r.URL.Path != "/v2/sandboxes" || q.Has("limit") || q.Has("resourceTags") ||
			(calls == 1 && q.Get("metadata") != "slug=app") || (calls == 2 && q.Has("metadata")) ||
			(calls > 2 && (!q.Has("metadata") || q.Get("metadata") != "")) || r.Header.Get("X-API-Key") != "fixture" {
			t.Errorf("unexpected request: %s", r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, "[]")
	}))
	defer svc.Close()
	c, err := NewClient(Config{Endpoint: svc.URL, SandboxEndpoint: svc.URL, APIKey: "fixture", APIKeyTeamID: "scope", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	metadata := map[string]string{"slug": "app"}
	for _, req := range []ListSandboxesRequest{
		{TeamID: "scope", TemplateID: Ptr("old-id"), Metadata: metadata},
		{TeamID: "scope", TemplateName: Ptr("app"), Metadata: metadata},
		{TeamID: "scope", ResourceTags: []ResourceTag{{TagKey: Ptr("mode"), TagValue: Ptr("yes")}}, Metadata: metadata},
	} {
		_, err = c.Sandbox.List(t.Context(), req)
		var unsupported *UnsupportedError
		if !errors.As(err, &unsupported) || unsupported.Action != "ListSandboxes" || !strings.Contains(unsupported.Reason, "Metadata") || calls != 0 {
			t.Fatalf("expected a local metadata combination error, got %v after %d calls", err, calls)
		}
	}
	_, err = c.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "scope", Metadata: metadata, ResourceTags: []ResourceTag{}})
	if err != nil || calls != 1 {
		t.Fatal("metadata alone should only query the gateway", err, calls)
	}
	for _, req := range []ListSandboxesRequest{
		{TeamID: "scope"},
		{TeamID: "scope", Metadata: map[string]string{}},
		{TeamID: "scope", Metadata: map[string]string{}, ResourceTags: []ResourceTag{}},
	} {
		if _, err = c.Sandbox.List(t.Context(), req); err != nil {
			t.Fatal(err)
		}
	}
	_, err = c.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "scope", ResourceTags: []ResourceTag{}})
	var api *APIError
	if !errors.As(err, &api) || api.Code != "InvalidParameter" || api.RequestID != "empty-tags" || calls != 5 {
		t.Fatal("expected service error for the empty regional tag filter", err, calls)
	}
}

func TestNativeSandboxPageCodesAndOpaqueIDs(t *testing.T) {
	var code any
	upper := false
	row := map[string]any{"teamID": "t", "templateName": "n", "sandboxID": "opaque:id/with space"}
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-acs-action") != "ListSandboxes" || r.URL.Query().Get("resourceTags") != "[]" || r.URL.Query().Has("maxResults") {
			t.Error("changed regional instance filters", r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		key := "code"
		if upper {
			key = "Code"
		}
		reply := map[string]any{"sandboxes": []any{row}, "requestId": "regional"}
		if code != nil {
			reply[key] = code
		}
		json.NewEncoder(w).Encode(reply)
	}))
	defer svc.Close()
	c, err := NewClient(Config{Endpoint: svc.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	req := ListSandboxesRequest{TeamID: "t", TemplateName: Ptr("n"), Metadata: map[string]string{}, ResourceTags: []ResourceTag{}}
	for _, candidate := range []any{nil, "", "200", 200, "OK", "Success"} {
		code = candidate
		page, err := c.Sandbox.List(t.Context(), req)
		if err != nil {
			t.Fatal(err)
		}
		item := page.Sandboxes[0]
		if pointerValue(item.SandboxID) != "opaque:id/with space" || item.State != nil || page.Query.Metadata == nil || page.Query.ResourceTags == nil {
			t.Fatal("incorrect opaque ID, missing state, or explicitly empty filter")
		}
		if code == 200 && (pointerValue(page.Code) != "200" || page.ResponseMetadata.EnvelopeFields["code"] != json.Number("200")) {
			t.Fatal("missing numeric result code")
		}
	}
	code, upper = "Denied", true
	_, err = c.Sandbox.List(t.Context(), req)
	var api *APIError
	if !errors.As(err, &api) || api.Code != "Denied" || api.RequestID != "regional" {
		t.Fatal("lost regional failure", err)
	}
	code, upper = nil, false
	for _, key := range []string{"sandboxID", "teamID"} {
		old := row[key]
		row[key] = ""
		_, err = c.Sandbox.List(t.Context(), req)
		var violation *ContractError
		if !errors.As(err, &violation) || violation.Field != "$.sandboxes[0]."+key || violation.RequestID != "regional" {
			t.Fatal("missing identity check", err)
		}
		row[key] = old
	}
}

func TestManagedNameUsesOnePOPStreamAndResumesByPhysicalID(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	defaultTemplate, err := f.client().Template.Create(t.Context(), nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	def := defaultTemplate.Template.TemplateID
	member := f.member(t, "abx_reports_4_8192")
	namedReads := 0
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-acs-action") != "ListSandboxes" {
			f.serve(w, r)
			return
		}
		if r.Header.Get("x-api-key") != "" {
			t.Error("named POP used a Team Key")
		}
		w.Header().Set("Content-Type", "application/json")
		q := r.URL.Query()
		if q.Has("state") {
			t.Error("state", q)
		}
		rows := []any{}
		body := map[string]any{"requestId": "named", "maxResults": 1}
		if q.Get("templateName") == "reports" {
			namedReads++
		} else {
			if q.Has("templateName") || q.Has("templateID") || q.Has("templateId") {
				t.Error("incorrect multi-size source query", q)
			}
			body["requestId"] = "physical"
			// A different physical template can reuse the same stored name.
			instanceID, id, cloudName := "instance-1", "other", "abx_reports_4_8192"
			if q.Get("nextToken") == "" {
				body["nextToken"] = "second"
			} else {
				instanceID, id, cloudName = "instance-2", member, "abx_reports_4_8192"
			}
			rows = append(rows, map[string]any{"sandboxID": instanceID, "teamID": "scope", "templateID": id, "templateName": cloudName, "state": "running"})
		}
		body["sandboxes"] = rows
		json.NewEncoder(w).Encode(body)
	}))
	defer svc.Close()
	// A bound Team Key for a different Team must not be sent or consulted for
	// the regional name and template membership reads.
	c, err := NewClient(Config{Endpoint: svc.URL, SandboxEndpoint: svc.URL, APIKey: "fixture", APIKeyTeamID: "unrelated", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tags := range [][]ResourceTag{nil, {{TagKey: Ptr("env"), TagValue: Ptr("test")}}} {
		req := ListSandboxesRequest{TeamID: "scope", TemplateName: Ptr("reports"), MaxResults: Ptr(1), ResourceTags: tags}
		page, err := c.Sandbox.List(t.Context(), req)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Sandboxes) != 0 || page.NextToken == nil || page.ResponseMetadata.RequestID != "physical" || page.Query.TemplateID != nil {
			t.Fatal("incorrect managed page")
		}
		public := *page.NextToken
		decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(public, templateNameCursor))
		var fields []string
		if err != nil || json.Unmarshal(decoded, &fields) != nil || !reflect.DeepEqual(fields, []string{"scope", "reports", def, "pop", "second"}) {
			t.Fatal("unportable named POP cursor")
		}
		f.fail["read "+def] = 403
		same, err := page.NextPage(t.Context())
		if err != nil || len(same.Sandboxes) != 1 || pointerValue(same.Sandboxes[0].TemplateID) != def {
			t.Fatal("same iterator lost its verified member list", err)
		}
		delete(f.fail, "read "+def)
		req.NextToken = Some(public)
		other := req
		other.TemplateName = Ptr("different")
		if _, err = c.Sandbox.List(t.Context(), other); err == nil {
			t.Fatal("accepted a new name with an old cursor")
		}
		next, err := c.Sandbox.List(t.Context(), req)
		if err != nil {
			t.Fatal(err)
		}
		name, _ := next.Sandboxes[0].TemplateName.Get()
		if len(next.Sandboxes) != 1 || pointerValue(next.Sandboxes[0].TemplateID) != def || name != "reports" {
			t.Error("wrong managed size")
		}
	}
	if namedReads != 2 {
		t.Fatal("resumed by name rather than physical ID")
	}
}

func TestRegionalResponsesAcceptNewNestedFieldsAndSparseTags(t *testing.T) {
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := r.Header.Get("x-acs-action")
		w.Header().Set("x-acs-request-id", action)
		switch action {
		case "ListSandboxes":
			fmt.Fprint(w, `{"sandboxes":[{"teamID":"t","sandboxID":"one","futureItem":"item",
				"network":{"allowPublicTraffic":false,"futureNetwork":"network","egressProxy":{"address":"proxy","password":"private"}},
				"resourceTags":[{"tagKey":"owner","futureTag":"tag"},{"tagValue":""}]}]}`)
		case "GetTemplate":
			fmt.Fprint(w, `{"teamID":"t","templateID":"tpl","name":"demo","buildConfig":{"envdInject":{"enabled":true,"futureMode":"auto"}}}`)
		default:
			t.Error("unexpected operation", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer svc.Close()
	client, err := NewClient(Config{Endpoint: svc.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	t.Run("sandbox", func(t *testing.T) {
		page, err := client.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "t", TemplateName: Ptr("demo")})
		if err != nil || page.ResponseMetadata.RequestID != "ListSandboxes" || len(page.Sandboxes) != 1 {
			t.Fatal(page, err)
		}
		item := page.Sandboxes[0]
		if item.ExtraFields["futureItem"] != "item" || item.Network == nil || item.Network.AllowPublicTraffic == nil || *item.Network.AllowPublicTraffic || item.Network.ExtraFields["futureNetwork"] != "network" {
			t.Fatal(item)
		}
		proxy, ok := item.Network.EgressProxy.Get()
		address, present := proxy.Address.Get()
		if !ok || !present || address != "proxy" || proxy.ExtraFields["password"] != nil {
			t.Fatal("unexpected proxy response")
		}
		tags, _ := item.ResourceTags.Get()
		if len(tags) != 2 {
			t.Fatal(tags)
		}
		key, _ := tags[0].TagKey.Get()
		value, present := tags[1].TagValue.Get()
		if key != "owner" || tags[0].TagValue.IsSet() || tags[0].ExtraFields["futureTag"] != "tag" ||
			tags[1].TagKey.IsSet() || !present || value != "" {
			t.Fatal(tags)
		}
	})
	t.Run("template", func(t *testing.T) {
		result, err := client.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "t", TemplateID: "tpl"})
		if err != nil || result.ResponseMetadata.RequestID != "GetTemplate" || result.Template.BuildConfig == nil {
			t.Fatal(result, err)
		}
		inject := result.Template.BuildConfig.EnvdInject
		if inject == nil || inject.Enabled == nil || !*inject.Enabled || inject.ExtraFields["futureMode"] != "auto" {
			t.Fatal(inject)
		}
	})
}
