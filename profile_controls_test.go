package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type templateHTTPFixture struct {
	t                    *testing.T
	server               *httptest.Server
	mu                   sync.Mutex
	templateReads        []string
	beforeCreate         func(context.Context, string)
	malformedCreateName  string
	templates, sandboxes map[string]map[string]any
	regionalSandboxes    map[string]map[string]any
	writes               []string
	selected             []string
	fail                 map[string]int
	unknownCreateName    string
	omitDeleteCode       bool
	listCalls            int
	sandboxPages         int
	omitTagID            string
	omitListBuild        bool
	omitConnectMetadata  bool
	sandboxReply         func(map[string]any)
}

func newTemplateHTTPFixture(t *testing.T) *templateHTTPFixture {
	t.Helper()
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", "")
	f := &templateHTTPFixture{t: t, templates: map[string]map[string]any{}, sandboxes: map[string]map[string]any{}, regionalSandboxes: map[string]map[string]any{}, fail: map[string]int{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)
	return f
}
func (f *templateHTTPFixture) client() *Client {
	f.t.Helper()
	c, err := NewClient(Config{Endpoint: f.server.URL, SandboxEndpoint: f.server.URL, APIKey: "fixture", APIKeyTeamID: "scope", Credential: exampleRAM{}})
	if err != nil {
		f.t.Fatal(err)
	}
	return c
}
func (f *templateHTTPFixture) write(w http.ResponseWriter, status int, body any) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		f.t.Error(err)
	}
}
func (f *templateHTTPFixture) rejected(w http.ResponseWriter, status int) {
	if status == 429 {
		w.Header().Set("Retry-After", "30")
	}
	f.write(w, status, map[string]string{"code": map[int]string{400: "InvalidSize", 409: "TemplateInUse", 403: "Forbidden", 404: "TemplateNotFound", 429: "Throttled", 503: "ServiceUnavailable"}[status], "message": "fixture", "requestId": "rejection"})
}
func (f *templateHTTPFixture) page(r *http.Request, rows map[string]map[string]any, limitKey string) ([]any, string) {
	var ids []string
	for id := range rows {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get(limitKey))
	if !q.Has(limitKey) {
		limit = 20
	}
	start, _ := strconv.Atoi(q.Get("nextToken"))
	stop := min(start+limit, len(ids))
	items := make([]any, 0)
	for _, id := range ids[start:stop] {
		items = append(items, rows[id])
	}
	next := ""
	if stop < len(ids) {
		next = strconv.Itoa(stop)
	}
	return items, next
}
func (f *templateHTTPFixture) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")
	action := r.Header.Get("x-acs-action")
	if action != "" && (r.Header.Get("Authorization") == "" || r.Header.Get("X-API-Key") != "") {
		f.t.Error("POP needs RAM credential")
	}
	if action == "" && r.Header.Get("X-API-Key") != "fixture" {
		f.t.Error("Sandbox needs Team API Key")
	}
	id := path.Base(r.URL.Path)
	var body map[string]any
	if r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			if !errors.Is(err, net.ErrClosed) && r.Context().Err() == nil {
				f.t.Error(err)
			}
			return
		}
	}
	if action != "" && action != "CreateTemplate" && r.URL.Query().Get("teamID") != "scope" {
		f.t.Error("missing template scope")
	}
	if action == "CreateTemplate" && f.beforeCreate != nil {
		f.beforeCreate(r.Context(), stringField(body, "name"))
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	switch action {
	case "CreateTemplate":
		name := stringField(body, "name")
		if body["teamID"] != "scope" || body["clientToken"] != nil {
			f.t.Errorf("wrong create inputs %v", body)
		}
		f.writes = append(f.writes, "create "+name)
		if status := f.fail["create "+name]; status != 0 {
			f.rejected(w, status)
			return
		}
		id = fmt.Sprintf("template-%d", len(f.writes))
		body["templateID"] = id
		if sent, ok := body["resourceTags"].([]any); ok {
			var returned []map[string]any
			for _, v := range sent {
				tag := obj(v)
				returned = append(returned, map[string]any{"tagKey": tag["key"], "tagValue": tag["value"]})
			}
			body["resourceTags"] = returned
		}
		body["status"] = map[string]string{"state": "ready"}
		f.templates[id] = body
		if name == f.unknownCreateName {
			f.rejected(w, 503)
			return
		}
		if name == f.malformedCreateName {
			f.write(w, 200, map[string]string{"code": "200", "requestId": "accepted-no-id"})
			return
		}
		f.write(w, 200, map[string]string{"templateID": id, "code": "200", "message": "accepted", "requestId": "create-" + id})
	case "GetTemplate":
		f.templateReads = append(f.templateReads, id)
		if status := f.fail["read "+id]; status != 0 {
			f.rejected(w, status)
			return
		}
		if f.templates[id] == nil {
			f.rejected(w, 404)
			return
		}
		f.write(w, 200, f.templates[id])
	case "ListTemplates":
		f.listCalls++
		if status := f.fail["list templates"]; status != 0 {
			f.rejected(w, status)
			return
		}
		listed := maps.Clone(f.templates)
		if prefix := r.URL.Query().Get("prefix"); prefix != "" {
			maps.DeleteFunc(listed, func(_ string, row map[string]any) bool {
				return !strings.HasPrefix(stringField(row, "name"), prefix)
			})
		}
		if f.omitTagID != "" && r.URL.Query().Has("resourceTags") {
			delete(listed, f.omitTagID)
		}
		if f.omitListBuild {
			for id, row := range listed {
				listed[id] = maps.Clone(row)
				delete(listed[id], "buildConfig")
			}
		}
		items, next := f.page(r, listed, "maxResults")
		f.write(w, 200, map[string]any{"templates": items, "nextToken": next})
	case "ListSandboxes":
		f.sandboxPages++
		q := r.URL.Query()
		if r.URL.Path != "/pop/2026-08-20/sandboxes" || q.Has("metadata") || q.Has("templateId") {
			f.t.Error("wrong regional query", r.URL)
		}
		listed := maps.Clone(f.regionalSandboxes)
		if id := q.Get("templateID"); id != "" {
			maps.DeleteFunc(listed, func(_ string, row map[string]any) bool { return row["templateID"] != id })
		}
		items, next := f.page(r, listed, "maxResults")
		limit, _ := strconv.Atoi(q.Get("maxResults"))
		f.write(w, 200, map[string]any{"sandboxes": items, "nextToken": next, "maxResults": limit, "requestId": "regional-" + strconv.Itoa(f.sandboxPages)})
	case "UpdateTemplate", "DeleteTemplate":
		key := strings.TrimSuffix(strings.ToLower(action), "template") + " " + id
		f.writes = append(f.writes, key)
		if status := f.fail[key]; status != 0 {
			f.rejected(w, status)
			return
		}
		if status := f.fail["delete "+stringField(f.templates[id], "name")]; action == "DeleteTemplate" && status != 0 {
			f.rejected(w, status)
			return
		}
		if action == "DeleteTemplate" {
			delete(f.templates, id)
			if f.omitDeleteCode {
				f.write(w, 200, map[string]any{"requestId": key, "success": true, "httpStatusCode": 200})
				return
			}
		}
		if cfg := obj(body["runtimeConfig"]); cfg != nil {
			for k, v := range cfg {
				obj(f.templates[id]["runtimeConfig"])[k] = v
			}
		}
		f.write(w, 200, map[string]string{"templateID": id, "code": "200", "message": "ack", "requestId": key})
	case "":
		switch {
		case r.Method == "POST" && r.URL.Path == "/sandboxes":
			template := stringField(body, "templateID")
			if _, byName := body["templateName"]; byName {
				requestedName := stringField(body, "templateName")
				for id, row := range f.templates {
					if stringField(row, "name") == requestedName && row["templateType"] != "layer" {
						template = id
						break
					}
				}
				if template == "" {
					f.rejected(w, 404)
					return
				}
			}
			f.selected = append(f.selected, template)
			if status := f.fail["create sandbox"]; status != 0 {
				f.rejected(w, status)
				return
			}
			if body["cpu"] != nil || body["memorySize"] != nil {
				f.t.Error("SDK selector reached cloud")
			}
			name := template
			if t := f.templates[template]; t != nil {
				name = stringField(t, "name")
			}
			sid := fmt.Sprintf("instance-%d", len(f.selected))
			row := map[string]any{"sandboxID": sid, "templateID": name, "teamID": "scope", "envdVersion": "0.6.1", "envdAccessToken": "fixture", "domain": "cn-test.e2b.fc.aliyuncs.com", "state": "running"}
			if metadata := body["metadata"]; metadata != nil {
				row["metadata"] = metadata
			}
			if f.sandboxReply != nil {
				f.sandboxReply(row)
			}
			f.sandboxes[sid] = row
			// The gateway reports a name. POP keeps the original physical ID even if a name is reused.
			f.regionalSandboxes[sid] = map[string]any{"sandboxID": sid, "teamID": "scope", "templateID": template, "templateName": name, "state": "running"}
			f.write(w, 201, row)
		case r.URL.Path == "/v2/sandboxes":
			f.sandboxPages++
			items, next := f.page(r, f.sandboxes, "limit")
			if next != "" {
				w.Header().Set("X-Next-Token", next)
			}
			f.write(w, 200, items)
		case strings.HasPrefix(r.URL.Path, "/sandboxes/"):
			if id == "connect" {
				id = path.Base(path.Dir(r.URL.Path))
				if f.omitConnectMetadata {
					row := maps.Clone(f.sandboxes[id])
					delete(row, "metadata")
					f.write(w, 200, row)
					return
				}
			}
			f.write(w, 200, f.sandboxes[id])
		default:
			f.t.Errorf("unexpected Sandbox request %s", r.URL)
			f.rejected(w, 404)
		}
	default:
		f.t.Errorf("unexpected POP action %q", action)
		f.rejected(w, 404)
	}
}
func nativeCreateRequest() CreateTemplateRequest {
	return CreateTemplateRequest{TeamID: Ptr("scope"), Name: "reports", BuildConfig: TemplateBuildConfig{Image: "registry.example.test/sample:v1"},
		RuntimeConfig: Some(TemplateRuntimeConfig{CPU: Ptr(float64(1)), MemorySize: Ptr(int32(2048))}),
		ResourceTags:  []CreateTemplateResourceTagsItem{{TagKey: Ptr("business"), TagValue: Ptr("reports")}}}
}

func (f *templateHTTPFixture) member(t *testing.T, name string) string {
	t.Helper()
	for id, row := range f.templates {
		if row["name"] == name {
			return id
		}
	}
	t.Fatalf("missing cloud template %s", name)
	return ""
}
