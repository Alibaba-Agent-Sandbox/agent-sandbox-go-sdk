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
				result["nextToken"] = "native-cursor"
				result["sandboxes"] = []any{map[string]any{"sandboxID": "real-id", "teamID": "scope", "templateID": "deleted-template", "templateName": "exact", "state": "terminated", "cpu": 2, "memorySize": 2048, "autoPause": true, "resourceTags": []any{map[string]any{"tagKey": "mode", "tagValue": "yes"}}}}
			} else {
				result["requestId"] = "two"
				result["nextToken"] = ""
			}
		} else if q.Get("state") != "running,paused" {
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
	req := ListSandboxesRequest{TeamID: "scope", TemplateName: &name, MaxResults: Ptr(7), State: []string{"paused", "terminated"}, ResourceTags: []ResourceTag{{TagKey: "mode", TagValue: "yes"}}}
	page, err := client.Sandbox.List(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Sandboxes) != 1 || pointerValue(page.NextToken) != "native-cursor" || page.ResponseMetadata.RequestID != "one" || page.Query.TemplateID != nil || pointerValue(page.Query.TemplateName) != "exact" || reads != 0 {
		t.Fatal("wrong name lookup result")
	}
	item := page.Sandboxes[0]
	if pointerValue(item.TemplateID) != "deleted-template" || pointerValue(item.CPU) != 2 || pointerValue(item.MemorySize) != 2048 || item.Metadata != nil || len(item.ResourceTags) != 1 || item.ExtraFields["autoPause"] != true {
		t.Fatal("incorrect production item fields")
	}
	name = "changed"
	req.State[0] = "stopped"
	page.Query.State[1] = "stopped"
	page.Query.ResourceTags[0].TagValue = "changed"
	next, err := page.NextPage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if next.NextToken == nil || *next.NextToken != "" || next.ResponseMetadata.RequestID != "two" || pointerValue(next.Query.TemplateName) != "exact" || next.Query.State[0] != "paused" || next.Query.ResourceTags[0].TagValue != "yes" || reads != 0 {
		t.Fatal("changed subsequent request or receipt")
	}
	miss, err := client.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "scope", TemplateName: Ptr("missing")})
	if err != nil || len(miss.Sandboxes) != 0 || miss.ResponseMetadata.RequestID != "empty" || miss.Query.MaxResults != nil || miss.NextToken != nil || reads != 1 {
		t.Fatal("missing ordinary name", err)
	}
	_, err = client.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "scope", MaxResults: Ptr(7), State: []string{"paused", "terminated"}, ResourceTags: []ResourceTag{{TagKey: "mode", TagValue: "yes"}}})
	if err != nil {
		t.Fatal(err)
	}
	before := len(names)
	for _, invalid := range []ListSandboxesRequest{
		{TeamID: "scope", TemplateName: Ptr("")},
		{TeamID: "scope", TemplateName: Ptr("exact"), TemplateID: Ptr("id")},
		{TeamID: "scope", Metadata: map[string]string{"m": "val"}, ResourceTags: []ResourceTag{{TagKey: "mode", TagValue: "yes"}}},
	} {
		if _, err := client.Sandbox.List(t.Context(), invalid); err == nil {
			t.Error("invalid combination accepted")
		}
	}
	if before != len(names) || !reflect.DeepEqual(names, []string{"exact", "exact", "missing", ""}) {
		t.Error(names)
	}
}

func TestMetadataNameResolutionPinsTemplateAcrossPages(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	row := func(id, name string) map[string]any {
		return map[string]any{"templateID": id, "teamID": "scope", "name": name}
	}
	f.templates["old-id"] = row("old-id", "app")
	// A name lookup should not download thousands of unrelated templates.
	for i := range 250 {
		id := fmt.Sprintf("other-%d", i)
		f.templates[id] = row(id, id)
	}
	f.sandboxes["instance-1"] = map[string]any{"sandboxID": "instance-1", "teamID": "scope", "templateID": "unrelated", "state": "running"}
	f.sandboxes["instance-2"] = map[string]any{"sandboxID": "instance-2", "teamID": "scope", "templateID": "old-id", "state": "running"}
	req := ListSandboxesRequest{TeamID: "scope", TemplateName: Ptr("app"), Metadata: map[string]string{"slug": "app"}, MaxResults: Ptr(1)}
	first, err := c.Sandbox.List(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if f.listCalls != 2 {
		t.Fatalf("expected ordinary and managed name searches, got %d pages", f.listCalls)
	}
	if len(first.Sandboxes) != 0 || first.NextToken == nil || !strings.HasPrefix(*first.NextToken, templateNameCursor) {
		t.Fatal("missing fixed-source continuation")
	}
	f.templates["new-id"] = row("new-id", "app")
	req.NextToken = Some(*first.NextToken)
	page, err := c.Sandbox.List(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Sandboxes) != 1 || pointerValue(page.Sandboxes[0].SandboxID) != "instance-2" {
		t.Error("resumed another physical template")
	}
	req.TemplateName = Ptr("different")
	if _, err = c.Sandbox.List(t.Context(), req); err == nil {
		t.Error("accepted a different name with the old cursor")
	}
	req.NextToken = Optional[string]{}
	req.TemplateName = Ptr("app")
	if _, err = c.Sandbox.List(t.Context(), req); err == nil || !strings.Contains(err.Error(), "multiple") {
		t.Error("ambiguous metadata filter", err)
	}
	f.fail["list templates"] = 403
	_, err = c.Sandbox.List(t.Context(), req)
	var api *APIError
	if !errors.As(err, &api) || api.RequestID != "rejection" {
		t.Error("template query permission loss hidden", err)
	}
}

func TestNativeSandboxPageCodesAndOpaqueIDs(t *testing.T) {
	var code any
	upper := false
	row := map[string]any{"teamID": "t", "templateName": "n", "sandboxID": "opaque:id/with space"}
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-acs-action") != "ListSandboxes" || r.URL.Query().Has("resourceTags") {
			t.Error("expected only a regional instance name lookup")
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
	for _, key := range []string{"sandboxID", "teamID", "templateName"} {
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
		if q.Get("state") != "running,paused" {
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
	for _, tags := range [][]ResourceTag{nil, {{TagKey: "env", TagValue: "test"}}} {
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
		f.fail["get template"] = 403
		same, err := page.NextPage(t.Context())
		if err != nil || len(same.Sandboxes) != 1 || pointerValue(same.Sandboxes[0].TemplateID) != def {
			t.Fatal("same iterator lost its verified member list", err)
		}
		delete(f.fail, "get template")
		req.NextToken = Some(public)
		next, err := c.Sandbox.List(t.Context(), req)
		if err != nil {
			t.Fatal(err)
		}
		if len(next.Sandboxes) != 1 || pointerValue(next.Sandboxes[0].TemplateID) != def || pointerValue(next.Sandboxes[0].TemplateName) != "reports" {
			t.Error("wrong managed size")
		}
	}
	if namedReads != 2 {
		t.Fatal("resumed by name rather than physical ID")
	}
}
