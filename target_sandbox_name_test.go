package sandbox

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTargetSandboxNameUsesOneExactIDAcrossPages(t *testing.T) {
	templateReads := 0
	sandboxReads := 0
	byID := 0
	var ambiguous bool
	tpl := func(name, id string) map[string]any {
		return map[string]any{"name": name, "templateId": id, "teamId": "team", "qos": "economy", "status": map[string]string{"state": "ready"}, "resourceTags": []any{}}
	}
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		query := r.URL.Query()
		body := map[string]any{"code": "200", "message": "ok", "requestId": "lookup"}
		switch r.Header.Get("x-acs-action") {
		case "ListTemplates":
			if query.Has("prefix") || query.Has("maxResults") {
				t.Error("altered POP template query")
			}
			templateReads++
			if query.Get("nextToken") == "" {
				body["templates"] = []any{tpl("App", "wrong-case"), tpl("app", "correct")}
				body["nextToken"] = "templates-next"
			} else {
				id := "correct"
				if ambiguous {
					id = "duplicate"
				}
				layer := tpl("app", "layer")
				layer["templateType"] = "layer"
				delete(layer, "qos")
				body["templates"] = []any{layer, tpl("app", id)}
			}
		case "GetTemplate":
			byID++
			if !strings.HasSuffix(r.URL.Path, "/correct") {
				t.Error("verified wrong source")
			}
			body["template"] = tpl("app", "correct")
		case "ListSandboxes":
			sandboxReads++
			if query.Has("templateName") || query.Get("templateId") != "correct" || query.Get("maxResults") != "7" || query.Get("state") != "running" {
				t.Error("incorrect filtered instance query", query)
			}
			body["sandboxes"] = []any{}
			body["maxResults"] = 7
			body["requestId"] = fmt.Sprintf("instances-%d", sandboxReads)
			if query.Get("nextToken") == "" {
				body["nextToken"] = "instances-next"
			}
		default:
			t.Error("unexpected action", r.Header.Get("x-acs-action"))
		}
		json.NewEncoder(w).Encode(body)
	}))
	defer svc.Close()
	c, err := NewClient(Config{Endpoint: svc.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	req := ListSandboxesRequest{TeamID: "team", TemplateName: Ptr("app"), MaxResults: Ptr(7), State: []string{"running"}}
	first, err := c.Sandbox.List(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if first.NextToken == nil || first.ResponseMetadata.RequestID != "instances-1" || first.Query.TemplateID != nil || pointerValue(first.Query.TemplateName) != "app" || templateReads != 2 {
		t.Fatal("wrong first results")
	}
	ambiguous = true
	first.Query.State[0] = "changed"
	next, err := first.NextPage(t.Context())
	if err != nil || next.Query.State[0] != "running" || next.ResponseMetadata.RequestID != "instances-2" || templateReads != 2 || byID != 0 {
		t.Fatal("did not retain source and filters", err)
	}
	req.NextToken = Some(*first.NextToken)
	resumed, err := c.Sandbox.List(t.Context(), req)
	if err != nil || byID != 1 || resumed.ResponseMetadata.RequestID != "instances-3" || templateReads != 2 {
		t.Fatal("separate continuation", err)
	}
	req.NextToken = Optional[string]{}
	if _, err := c.Sandbox.List(t.Context(), req); err == nil || !strings.Contains(err.Error(), "multiple") {
		t.Fatal("ambiguous lookup", err)
	}
	req.TemplateName = Ptr("missing")
	if _, err := c.Sandbox.List(t.Context(), req); err == nil || !strings.Contains(err.Error(), "no ordinary") {
		t.Fatal("missing name", err)
	}
	req.TemplateName = Ptr("app")
	req.TemplateID = Ptr("id")
	n := templateReads
	if _, err := c.Sandbox.List(t.Context(), req); err == nil || templateReads != n || sandboxReads != 3 {
		t.Fatal("mutually exclusive selectors", err)
	}
}

func TestTargetSandboxIDPassesOpaqueCursor(t *testing.T) {
	const token = "asbx-name-v1.server"
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.Header.Get("x-acs-action") != "ListSandboxes" || query.Get("templateId") != "id" || query.Get("nextToken") != token {
			t.Error("misrouted opaque cursor", query)
		}
		_, _ = fmt.Fprint(w, `{"code":"OK","message":"","requestId":"rid","sandboxes":[],"maxResults":7}`)
	}))
	defer svc.Close()
	c, err := NewClient(Config{Endpoint: svc.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := c.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "team", TemplateID: Ptr("id"), NextToken: Some(token)})
	if err != nil || page.ResponseMetadata.RequestID != "rid" {
		t.Fatalf("service cursor interrupted: %v", err)
	}
}
