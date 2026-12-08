package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Two separate SDKs share this CAS transport in protocol tests. The production
// TableStore implementation has separate integration coverage.
type profileHTTPTestStore struct {
	mu        sync.Mutex
	revisions map[string]int64
	rows      map[string][]byte
	failWrite func([]byte) bool
}

func (s *profileHTTPTestStore) Read(_ context.Context, key string) (int64, []byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.revisions[key], bytes.Clone(s.rows[key]), nil
}
func (s *profileHTTPTestStore) CompareAndSwap(_ context.Context, key string, revision int64, row []byte) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failWrite != nil && s.failWrite(row) {
		return false, errors.New("injected store write failure")
	}
	if s.revisions[key] != revision {
		return false, nil
	}
	s.revisions[key]++
	s.rows[key] = bytes.Clone(row)
	return true, nil
}

type templateHTTPFixture struct {
	t                    *testing.T
	server               *httptest.Server
	store                *profileHTTPTestStore
	templates, sandboxes map[string]map[string]any
	writes               []string
	selected             []string
	fail                 map[string]int
	unknownCreateName    string
	loseDelete           string
	listCalls            int
	sandboxPages         int
	omitTagID            string
	omitListBuild        bool
	omitConnectMetadata  bool
	sandboxReply         func(map[string]any)
}

func newTemplateHTTPFixture(t *testing.T) *templateHTTPFixture {
	t.Helper()
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES_FILE", "")
	f := &templateHTTPFixture{t: t, store: &profileHTTPTestStore{revisions: map[string]int64{}, rows: map[string][]byte{}}, templates: map[string]map[string]any{}, sandboxes: map[string]map[string]any{}, fail: map[string]int{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)
	return f
}
func (f *templateHTTPFixture) client(store TemplateProfileStore) *Client {
	f.t.Helper()
	c, err := NewClient(Config{Endpoint: f.server.URL, SandboxEndpoint: f.server.URL, APIKey: "fixture", APIKeyTeamID: "scope", Credential: exampleRAM{}, TemplateProfileStore: store})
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
			f.t.Error(err)
		}
	}
	if action != "" && action != "CreateTemplate" && r.URL.Query().Get("teamID") != "scope" {
		f.t.Error("missing template scope")
	}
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
		f.write(w, 200, map[string]string{"templateID": id, "code": "200", "message": "accepted", "requestId": "create-" + id})
	case "GetTemplate":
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
		listed := maps.Clone(f.templates)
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
	case "UpdateTemplate", "DeleteTemplate":
		key := strings.TrimSuffix(strings.ToLower(action), "template") + " " + id
		f.writes = append(f.writes, key)
		if status := f.fail[key]; status != 0 {
			f.rejected(w, status)
			return
		}
		if action == "DeleteTemplate" {
			delete(f.templates, id)
			if f.loseDelete == id {
				f.write(w, 200, map[string]any{})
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
func profileCreateRequest() CreateTemplateRequest {
	return CreateTemplateRequest{TeamID: "scope", Name: "reports", ClientToken: Ptr("one-call"), BuildConfig: TemplateBuildConfig{Image: "registry.example.test/sample:v1"}, RuntimeConfig: Some(TemplateRuntimeConfig{CPU: Ptr(float32(1)), MemorySize: Ptr(int32(2048))})}
}
func (f *templateHTTPFixture) create(c *Client) *TemplateCreateResult {
	f.t.Helper()
	r, e := c.Template.Create(context.Background(), profileCreateRequest())
	if e != nil {
		f.t.Fatal(e)
	}
	return r
}
func TestProfileHTTPLifecycle(t *testing.T) {
	ctx := context.Background()
	f := newTemplateHTTPFixture(t)
	c := f.client(f.store)
	if _, err := f.client(nil).Template.Create(ctx, profileCreateRequest()); err == nil || len(f.writes) != 0 {
		t.Fatal("the native API cannot accept ClientToken", err)
	}
	created := f.create(c)
	want := []string{"create abx_reports_1_2048_d", "create abx_reports_2_4096", "create abx_reports_4_8192", "create abx_reports_8_16384"}
	if !slices.Equal(f.writes, want) || *created.Template.Name != "reports" || *created.RequestID != "create-template-1" {
		t.Fatalf("result %+v; writes %q", created, f.writes)
	}
	fresh := f.client(f.store)
	duplicate := f.create(fresh)
	if duplicate.Template.TemplateID != "template-1" || !slices.Equal(f.writes, want) || duplicate.ResponseMetadata.StatusCode != 200 || *duplicate.RequestID != *created.RequestID {
		t.Fatal("idempotency lost original receipt or wrote again", duplicate)
	}
	req := profileCreateRequest()
	req.BuildConfig.Image = "other"
	if _, err := fresh.Template.Create(ctx, req); err == nil || len(f.writes) != 4 {
		t.Fatal("conflicting token", err)
	}
	if _, err := f.client(nil).Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: "template-2"}); err == nil || len(f.writes) != 4 {
		t.Fatal("unconfigured SDK changed a managed physical template", err)
	}
	list, err := fresh.Template.List(ctx, ListTemplatesRequest{TeamID: "scope", MaxResults: Ptr(int32(4))})
	if err != nil || len(list.Templates) != 1 || *list.Templates[0].Name != "reports" || list.Templates[0].Management.State != "active" {
		t.Fatal(list, err)
	}
	info, err := fresh.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: "template-3"})
	if err != nil || info.Template.TemplateID != "template-1" || info.Template.Profiles[2].Status.State != "ready" {
		t.Fatal(info, err)
	}
	id, err := c.Template.ResolveID(ctx, ResolveTemplateIDRequest{TeamID: "scope", TemplateID: "template-3", MemorySize: Ptr(int32(8192))})
	if err != nil || id != "template-3" {
		t.Fatal(id, err)
	}
	f.templates["template-4"]["status"] = map[string]any{"state": "error", "reason": map[string]string{"step": "build", "message": "invalid image"}}
	if _, err := fresh.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("template-2")}); err == nil || !strings.Contains(err.Error(), "error") || len(f.selected) != 0 {
		t.Fatal("build failure did not block launch", err)
	}
	info, err = fresh.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: "template-4"})
	if err != nil || *info.Template.Profiles[3].Status.Reason.Message != "invalid image" {
		t.Fatal(info, err)
	}
	f.templates["template-4"]["status"] = map[string]string{"state": "ready"}
	sb, err := fresh.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateName: Ptr("reports"), CPU: Ptr(float32(4))})
	if err != nil || *sb.Result.Sandbox.TemplateID != "template-1" || !slices.Equal(f.selected, []string{"template-3"}) {
		t.Fatal(sb, err, f.selected)
	}
	defaultInstance, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("template-3")})
	if err != nil || defaultInstance.SandboxID == sb.SandboxID || f.selected[1] != "template-1" {
		t.Fatal(defaultInstance, err, f.selected)
	}
	got, err := c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: "scope", SandboxID: sb.SandboxID})
	if err != nil || *got.TemplateID != "template-1" {
		t.Fatal(got, err)
	}
	connected, err := c.Sandbox.Connect(ctx, ConnectSandboxRequest{TeamID: "scope", SandboxID: sb.SandboxID})
	if err != nil || *connected.Result.Sandbox.TemplateID != "template-1" {
		t.Fatal(connected, err)
	}
	f.sandboxes["instance-0"] = map[string]any{"sandboxID": "instance-0", "state": "running", "templateID": "plain", "teamID": "scope"}
	selected, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: Ptr("template-3"), MaxResults: Ptr(1)})
	if err != nil || len(selected.Sandboxes) != 1 || *selected.Sandboxes[0].TemplateID != "template-1" || selected.NextToken == nil {
		t.Fatal(selected, err)
	}
	second, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: Ptr("template-1"), MaxResults: Ptr(1), NextToken: Some(*selected.NextToken)})
	if err != nil || len(second.Sandboxes) != 1 || selected.Sandboxes[0].SandboxID == second.Sandboxes[0].SandboxID || second.NextToken != nil {
		t.Fatal(second, err)
	}
	f.sandboxes["instance-0"]["templateID"] = "abx_reports_1_2048_d"
	if _, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: Ptr("template-1")}); err == nil {
		t.Fatal("unverified matching sandbox silently filtered")
	}
	f.sandboxes["instance-0"]["templateID"] = "plain"
	f.sandboxes[sb.SandboxID]["templateID"] = "unrelated"
	got, err = c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: "scope", SandboxID: sb.SandboxID})
	if err != nil || *got.TemplateID != "unrelated" {
		t.Fatal("wrong origin overlaid", got, err)
	}
	if _, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: Ptr("template-1")}); err == nil {
		t.Fatal("contradictory source silently passed")
	}
	f.sandboxes[sb.SandboxID]["templateID"] = "abx_reports_4_8192"
	_, err = c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "scope", TemplateID: "template-3", RuntimeConfig: Some(TemplateRuntimeUpdateConfig{CPU: Some(float32(2))})})
	if err == nil || len(f.writes) != 4 {
		t.Fatal("managed size mutation accepted", err)
	}
	updated, err := c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "scope", TemplateID: "template-3", RuntimeConfig: Some(TemplateRuntimeUpdateConfig{DiskSize: Some(int32(4096))})})
	if err != nil || len(f.writes) != 8 || updated.Template.TemplateID != "template-1" {
		t.Fatal(updated, err, f.writes)
	}
	for _, tplt := range f.templates {
		if obj(tplt["runtimeConfig"])["diskSize"] != float64(4096) {
			t.Fatal("incomplete update", tplt)
		}
	}
	f.fail["delete template-3"] = 400
	_, err = c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: "template-4"})
	var partial *TemplateOperationIncomplete
	if !errors.As(err, &partial) || len(partial.Members) != 4 || partial.Members[0].OperationState != "pending" || partial.Members[1].OperationState != "done" || partial.Members[3].OperationState != "done" || len(f.templates) != 2 {
		t.Fatal(err, partial, f.templates)
	}
	memberErr := partial.Members[2].Error
	if memberErr == nil || pointerValue(memberErr.Code) != "InvalidSize" || pointerValue(memberErr.RequestID) != "rejection" || partial.TemplateID != "" {
		t.Fatal("consolidated failure must keep individual diagnostics", partial, memberErr)
	}
	info, err = fresh.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: "template-2"})
	if err != nil || info.Template.Management.State != "deleting" || info.Template.Profiles[1].OperationState != "done" {
		t.Fatal(info, err)
	}
	if _, err = fresh.Template.ResolveID(ctx, ResolveTemplateIDRequest{TeamID: "scope", TemplateID: "template-2"}); err == nil {
		t.Fatal("selected deleted member")
	}
	op, err := fresh.Template.GetOperation(ctx, GetTemplateOperationRequest{TeamID: "scope", OperationID: partial.OperationID})
	if err != nil || op.State != "deleting" {
		t.Fatal(op, err)
	}
	delete(f.fail, "delete template-3")
	before := len(f.writes)
	if _, err := op.Resume(ctx); err != nil || !slices.Equal(f.writes[before:], []string{"delete template-3", "delete template-1"}) {
		t.Fatal(err, f.writes[before:])
	}
	receipt, err := fresh.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: "template-2"})
	if err != nil || *receipt.RequestID != "delete template-1" || receipt.ResponseMetadata.StatusCode != 200 || len(f.writes) != before+2 {
		t.Fatal(receipt, err)
	}
	got, err = c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: "scope", SandboxID: sb.SandboxID})
	if err != nil || *got.TemplateID != "template-1" {
		t.Fatal("lost historical source", got, err)
	}
}

func TestProfileHTTPRejectedCreateAndCancel(t *testing.T) {
	for _, cancel := range []bool{true, false} {
		t.Run(fmt.Sprintf("cancel=%v", cancel), func(t *testing.T) {
			f := newTemplateHTTPFixture(t)
			c := f.client(f.store)
			ctx := context.Background()
			f.fail["create abx_reports_4_8192"] = 400
			_, err := c.Template.Create(ctx, profileCreateRequest())
			var partial *TemplateOperationIncomplete
			if !errors.As(err, &partial) || partial.Members[2].OperationState != "failed" || len(f.templates) != 3 {
				t.Fatal(err, partial)
			}
			fresh := f.client(f.store)
			page, err := fresh.Template.List(ctx, ListTemplatesRequest{TeamID: "scope"})
			if err != nil || len(page.Templates) != 0 {
				t.Fatal("partial creation published", page, err)
			}
			op, err := fresh.Template.GetOperation(ctx, GetTemplateOperationRequest{TeamID: "scope", ClientToken: "one-call"})
			if err != nil || op.OperationID != partial.OperationID || op.Members[0].TemplateID != "template-1" {
				t.Fatal(op, err)
			}
			delete(f.fail, "create abx_reports_4_8192")
			if cancel {
				_, err = op.Cancel(ctx)
				if err != nil || len(f.templates) != 0 || !slices.Equal(f.writes[4:], []string{"delete template-2", "delete template-4", "delete template-1"}) {
					t.Fatal("cancel", err, f.writes)
				}
			} else {
				_, err = op.Resume(ctx)
				if err != nil || len(f.templates) != 4 || !slices.Equal(f.writes[4:], []string{"create abx_reports_4_8192"}) {
					t.Fatal("resume", err, f.writes)
				}
			}
		})
	}
}

func TestProfileHTTPUnknownCreateIsNeverRetriedOrAdopted(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client(f.store)
	ctx := context.Background()
	f.unknownCreateName = "abx_reports_2_4096"
	_, err := c.Template.Create(ctx, profileCreateRequest())
	var partial *TemplateOperationIncomplete
	if !errors.As(err, &partial) || partial.Members[1].OperationState != "unknown" || len(f.templates) != 2 || len(f.writes) != 2 {
		t.Fatal(err, partial)
	}
	op, err := f.client(f.store).Template.GetOperation(ctx, GetTemplateOperationRequest{TeamID: "scope", ClientToken: "one-call"})
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []func(context.Context) error{func(ctx context.Context) error { _, e := op.Resume(ctx); return e }, func(ctx context.Context) error { _, e := op.Cancel(ctx); return e }} {
		if err := action(ctx); err == nil || len(f.writes) != 2 {
			t.Fatal("unknown write resent", err)
		}
	}
	if _, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("template-2")}); err == nil || len(f.selected) != 0 {
		t.Fatal("started an unconfirmed member by raw ID", err)
	}
	if _, err := c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: "template-2"}); err == nil || len(f.writes) != 2 {
		t.Fatal("raw ID removed unconfirmed physical template", err)
	}
	if _, err := c.Template.List(ctx, ListTemplatesRequest{TeamID: "scope"}); err == nil {
		t.Fatal("published a template with no matching receipt ID")
	}
	if _, err := c.Template.Create(ctx, profileCreateRequest()); err == nil || len(f.writes) != 2 {
		t.Fatal("replaying original call repeated unknown write", err)
	}
}

func TestProfileHTTPUnownedLookalikeAndReadDeadline(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	ctx := context.Background()
	c := f.client(f.store)
	f.create(c)
	f.templates["extra"] = map[string]any{"name": "abx_reports_4_8192", "templateID": "extra", "teamID": "scope", "runtimeConfig": map[string]any{"cpu": 4, "memorySize": 8192, "sandboxConfig": map[string]int{"generation": 2}}}
	page, err := c.Template.List(ctx, ListTemplatesRequest{TeamID: "scope"})
	if err != nil || len(page.Templates) != 2 {
		t.Fatal(err, page)
	}
	pager, err := c.Template.Pages(ListTemplatesRequest{TeamID: "scope", MaxResults: Ptr(int32(1))})
	if err != nil {
		t.Fatal(err)
	}
	first, err := pager.NextPage(ctx)
	if err != nil || len(first.Templates) != 1 || first.Templates[0].TemplateID != "extra" {
		t.Fatal(first, err)
	}
	second, err := pager.NextPage(ctx)
	if err != nil || len(second.Templates) != 1 || second.Templates[0].TemplateID != "template-1" {
		t.Fatal(second, err)
	}
	_, err = c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: "extra"})
	if err != nil || len(f.templates) != 4 || f.writes[len(f.writes)-1] != "delete extra" {
		t.Fatal(err, f.templates)
	}
	f.fail["read template-1"] = 429
	deadline, cancel := context.WithTimeout(ctx, 80*time.Millisecond)
	defer cancel()
	_, err = c.Template.GetInfo(deadline, GetTemplateRequest{TeamID: "scope", TemplateID: "template-1"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestProfileMissingDeleteReceiptNeverBecomesSuccess(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	ctx := context.Background()
	c := f.client(f.store)
	f.create(c)
	f.loseDelete = "template-2"
	_, err := c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: "template-1"})
	var pending *TemplateOperationIncomplete
	if !errors.As(err, &pending) || pending.TemplateID != "template-2" || pending.Members[1].OperationState != "unknown" || f.templates["template-2"] != nil {
		t.Fatal(err, pending)
	}
	info, err := c.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: "template-2"})
	if err != nil || info.Template.Management.State != "deleting" || info.Template.Profiles[1].Status != nil || info.Template.Profiles[1].OperationState != "unknown" || *info.Template.RuntimeConfig.MemorySize != 2048 {
		t.Fatal(info, err)
	}
	before := len(f.writes)
	op, err := c.Template.GetOperation(ctx, GetTemplateOperationRequest{TeamID: "scope", OperationID: pending.OperationID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = op.Resume(ctx); err == nil || len(f.writes) != before {
		t.Fatal("retried unknown delete", err)
	}
	if _, err = c.Template.GetOperation(ctx, GetTemplateOperationRequest{TeamID: "scope", OperationID: pending.OperationID[:6]}); err == nil {
		t.Fatal("operation matched an ID prefix")
	}
}

func TestProfileCreateCollisionAndCancelBeforeFirstReceipt(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	ctx := context.Background()
	c := f.client(f.store)
	f.templates["manual"] = map[string]any{"name": "abx_reports_4_8192", "templateID": "manual", "teamID": "scope", "runtimeConfig": map[string]any{"cpu": 4, "memorySize": 8192, "sandboxConfig": map[string]int{"generation": 2}}}
	if _, err := c.Template.Create(ctx, profileCreateRequest()); err == nil || len(f.writes) != 0 {
		t.Fatal("colliding cloud name caused side effects", err)
	}
	delete(f.templates, "manual")
	f.fail["create abx_reports_1_2048_d"] = 403
	_, err := c.Template.Create(ctx, profileCreateRequest())
	var pending *TemplateOperationIncomplete
	if !errors.As(err, &pending) || len(f.writes) != 1 || len(f.templates) != 0 {
		t.Fatal(err, pending)
	}
	op, err := c.Template.GetOperation(ctx, GetTemplateOperationRequest{TeamID: "scope", OperationID: pending.OperationID})
	if err != nil {
		t.Fatal(err)
	}
	cleanup, err := op.Cancel(ctx)
	if err != nil || cleanup != nil || len(f.writes) != 1 {
		t.Fatal("invented delete result", cleanup, err)
	}
}

func TestLastDeleteUnknownPreservesAuthorizedProgress(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	ctx := context.Background()
	c := f.client(f.store)
	f.create(c)
	f.loseDelete = "template-1"
	_, err := c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: "template-1"})
	var partial *TemplateOperationIncomplete
	if !errors.As(err, &partial) || len(f.templates) != 0 || partial.Members[0].OperationState != "unknown" {
		t.Fatal(err, partial)
	}
	reads := f.listCalls
	detail, err := c.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: "template-3"})
	if err != nil || detail.Template.TemplateID != "template-1" || detail.Template.Management.State != "deleting" || detail.Template.RuntimeConfig != nil || detail.Template.Profiles[0].Status != nil || f.listCalls != reads+1 {
		t.Fatal(detail, err)
	}
}

func TestProfileDefaultCPUUsesExactSharedInteger(t *testing.T) {
	ctx := context.Background()
	f := newTemplateHTTPFixture(t)
	c := f.client(f.store)
	req := profileCreateRequest()
	req.RuntimeConfig = Some(TemplateRuntimeConfig{CPU: Ptr(float32(134217728)), MemorySize: Ptr(int32(2048))})
	if _, err := c.Template.Create(ctx, req); err != nil {
		t.Fatal(err)
	}
	family, err := c.registry("scope").Lookup(ctx, "", "", "", "one-call")
	if err != nil || family == nil || stringField(family.CreateRequest, "name") != "reports" {
		t.Fatal(family, err)
	}
	if got := fmt.Sprint(obj(family.CreateRequest["runtimeConfig"])["cpu"]); got != "134217728" || family.Members[0].CloudName != "abx_reports_134217728_2048_d" {
		t.Fatalf("CPU=%s default=%s", got, family.Members[0].CloudName)
	}
}

func TestProfileErrorFieldsPreserveMissingEmptyAndTypes(t *testing.T) {
	for _, test := range []struct {
		body   map[string]any
		header http.Header
		want   string
	}{
		{nil, nil, "null"},
		{map[string]any{"code": 403, "requestId": nil}, http.Header{"X-Acs-Request-Id": {"ignored"}}, "null"},
		{map[string]any{"code": ""}, nil, `{"code":""}`},
		{map[string]any{"requestId": ""}, nil, `{"request_id":""}`},
		{map[string]any{"Code": "Denied"}, http.Header{"X-Request-Id": {"trace"}}, `{"code":"Denied","request_id":"trace"}`},
	} {
		detail := controlErrorFields(test.body, test.header)
		b, err := json.Marshal(memberView(profileMember{Error: detail}).Error)
		if err != nil || string(b) != test.want {
			t.Fatalf("error fields = %s, want %s: %v", b, test.want, err)
		}
	}
}

func TestProfileOperationRejectsBlankSelectorsBeforeRead(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client(f.store)
	for _, request := range []GetTemplateOperationRequest{
		{TeamID: "scope", OperationID: "  "},
		{TeamID: "scope", ClientToken: "\t"},
		{TeamID: "scope", OperationID: " ", ClientToken: "real"},
		{TeamID: " ", OperationID: "op"},
	} {
		if _, err := c.Template.GetOperation(context.Background(), request); err == nil || f.listCalls != 0 {
			t.Fatalf("request %+v reached the service: %v", request, err)
		}
	}
}

func TestProfileCreateLostStoreWriteReportsAcceptedPhysicalID(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client(f.store)
	f.store.failWrite = func(row []byte) bool { return bytes.Contains(row, []byte(`"template_id":"template-2"`)) }
	_, err := c.Template.Create(context.Background(), profileCreateRequest())
	var pending *TemplateOperationIncomplete
	if !errors.As(err, &pending) || pending.TemplateID != "template-2" || pending.Members[1].TemplateID != pending.TemplateID || pending.Members[1].OperationState != "unknown" || len(f.writes) != 2 {
		t.Fatal("accepted ID was lost on a failed progress write", pending, err)
	}
}

func TestProfileLaunchErrorsKeepSelectedPhysicalID(t *testing.T) {
	for _, test := range []struct {
		name          string
		alter         func(map[string]any)
		status        int
		failStore     bool
		wantSandboxID string
		wantPartial   bool
		wantOrigin    bool
	}{
		{"source write failure", nil, 0, true, "instance-1", true, false},
		{"contradictory source", func(row map[string]any) { row["templateID"] = "other" }, 0, false, "instance-1", true, false},
		{"missing create response", nil, 503, false, "", true, false},
		{"known rejection", nil, 400, false, "", false, false},
		{"data connection failed", func(row map[string]any) { delete(row, "envdVersion") }, 0, false, "instance-1", false, true},
		{"data connection and source write failed", func(row map[string]any) { delete(row, "envdVersion") }, 0, true, "instance-1", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newTemplateHTTPFixture(t)
			c := f.client(f.store)
			f.create(c)
			f.sandboxReply, f.fail["create sandbox"] = test.alter, test.status
			if test.failStore {
				f.store.failWrite = func([]byte) bool { return true }
			}
			ctx := context.Background()
			_, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("template-1"), CPU: Ptr(float32(4))})
			var p *TemplateOperationIncomplete
			if err == nil || errors.As(err, &p) != test.wantPartial || len(f.selected) != 1 {
				t.Fatalf("got %v, partial=%+v, submissions=%d", err, p, len(f.selected))
			}
			if p != nil {
				if p.SandboxID != test.wantSandboxID || p.TemplateID != "template-3" {
					t.Fatalf("got instance %q physical template %q", p.SandboxID, p.TemplateID)
				}
			} else if test.wantSandboxID != "" {
				var malformed *ContractError
				if !errors.As(err, &malformed) || malformed.SandboxID != test.wantSandboxID {
					t.Fatal("missing original connection error with instance ID", err)
				}
			}
			source, err := c.registry("scope").Instance(ctx, "instance-1")
			if err != nil || (source != nil) != test.wantOrigin || source != nil && source.PhysicalID != "template-3" {
				t.Fatal(source, err)
			}
		})
	}
}
