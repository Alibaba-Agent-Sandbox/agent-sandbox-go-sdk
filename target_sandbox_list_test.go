package sandbox

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTargetSandboxListKeepsIDFiltersAndServiceCursor(t *testing.T) {
	const token = "asbx-name-v1.server+/="
	calls := 0
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		query := r.URL.Query()
		if r.Header.Get("x-acs-action") != "ListSandboxes" || query.Has("templateName") ||
			query.Get("templateId") != "tpl" || query.Get("maxResults") != "7" || query.Get("state") != "running" {
			t.Error("incorrect instance query", r.Header.Get("x-acs-action"), query)
		}
		w.Header().Set("Content-Type", "application/json")
		body := map[string]any{"code": "OK", "message": "ok", "requestId": fmt.Sprintf("instances-%d", calls), "maxResults": 7}
		if calls == 1 {
			if query.Has("nextToken") {
				t.Error("unexpected initial token", query)
			}
			body["sandboxes"] = []any{}
			body["nextToken"] = token
		} else {
			if query.Get("nextToken") != token {
				t.Error("changed service cursor", query)
			}
			body["sandboxes"] = []any{map[string]any{
				"sandboxId": "s", "teamId": "team", "state": "running", "onTimeout": "kill", "autoResume": false,
				"templateId": "tpl", "templateName": "demo",
			}}
		}
		json.NewEncoder(w).Encode(body)
	}))
	defer svc.Close()
	c, err := NewClient(Config{Endpoint: svc.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	req := ListSandboxesRequest{TeamID: "team", TemplateID: Ptr("tpl"), MaxResults: Ptr(7), State: []string{"running"}}
	first, err := c.Sandbox.List(t.Context(), req)
	if err != nil || pointerValue(first.NextToken) != token || first.ResponseMetadata.RequestID != "instances-1" || len(first.Sandboxes) != 0 {
		t.Fatal("wrong first page", err)
	}
	first.Query.State[0] = "changed"
	*first.Query.TemplateID = "changed"
	next, err := first.NextPage(t.Context())
	if err != nil || next.ResponseMetadata.RequestID != "instances-2" {
		t.Fatal("continuation", err)
	}
	req.NextToken = Some(*first.NextToken)
	resumed, err := c.Sandbox.List(t.Context(), req)
	if err != nil || resumed.ResponseMetadata.RequestID != "instances-3" {
		t.Fatal("separate continuation", err)
	}
	for _, page := range []*SandboxPage{next, resumed} {
		if page.Query.State[0] != "running" || pointerValue(page.Query.TemplateID) != "tpl" ||
			len(page.Sandboxes) != 1 || pointerValue(page.Sandboxes[0].TemplateName) != "demo" || page.NextToken != nil {
			t.Fatal("lost filters, result, or terminal cursor")
		}
		if _, err := page.NextPage(t.Context()); err != io.EOF {
			t.Fatal("expected last page", err)
		}
	}
	if calls != 3 {
		t.Fatalf("unexpected request count: %d", calls)
	}
}
