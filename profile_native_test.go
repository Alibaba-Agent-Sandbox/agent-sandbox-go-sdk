package sandbox

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestNamedSandboxListKeepsEmptyPOPPageForIncompleteSizeTags(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	f.templates["t-1"] = map[string]any{
		"teamID": "scope", "templateID": "t-1", "name": "abx_reports_1_2048_d",
		"resourceTags":  []map[string]any{{"tagKey": "abx-profile-set", "tagValue": strings.Repeat("a", 32)}},
		"runtimeConfig": map[string]any{"cpu": 1, "memorySize": 2048},
	}
	req := ListSandboxesRequest{TeamID: "scope", TemplateName: Ptr("reports")}
	page, err := c.Sandbox.List(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Sandboxes) != 0 || pointerValue(page.NextToken) != "" || page.ResponseMetadata.RequestID != "regional-1" || f.listCalls != 1 {
		t.Fatal("lost the original empty regional page")
	}
	_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "scope", TemplateName: req.TemplateName, CPU: Ptr(float64(1)), MemorySize: Ptr(int32(2048))})
	var invalid *ContractError
	if !errors.As(err, &invalid) || len(f.selected) != 0 {
		t.Fatal("size selection must still require valid tags", err)
	}
}

func TestNamedSelectionIgnoresUnmarkedLookalikesUnlessNamedExactly(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	const other = "abx_reports_1_2048_d"
	f.templates["fixed"] = map[string]any{"templateID": "fixed", "teamID": "scope", "name": "reports",
		"runtimeConfig": map[string]any{"cpu": 1, "memorySize": 2048}}
	f.templates["other"] = map[string]any{"templateID": "other", "teamID": "scope", "name": other}
	f.fail["read other"] = 403
	c := f.client()
	req := CreateSandboxRequest{TeamID: "scope", TemplateName: Ptr("reports"), CPU: Ptr(1.0), MemorySize: Ptr(int32(2048))}
	if _, err := c.Sandbox.Create(t.Context(), req); err != nil || len(f.templateReads) != 0 {
		t.Fatal(err, f.templateReads)
	}
	req.TemplateName = Ptr(other)
	_, err := c.Sandbox.Create(t.Context(), req)
	var refusal *APIError
	if !errors.As(err, &refusal) || refusal.StatusCode != 403 || refusal.RequestID != "rejection" || !slices.Equal(f.selected, []string{"fixed"}) {
		t.Fatal(err, f.selected)
	}
}

func TestNamedSelectionReadsMissingSizeOnlyForMatchingTemplate(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	created, err := f.client().Template.Create(t.Context(), nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	id, selected := created.Template.TemplateID, created.Template.Profiles[1].TemplateID
	var listed []map[string]any
	for _, template := range f.templates {
		row := maps.Clone(template)
		delete(row, "runtimeConfig")
		listed = append(listed, row)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-acs-action") == "ListTemplates" {
			rows := slices.DeleteFunc(slices.Clone(listed), func(row map[string]any) bool {
				return !strings.HasPrefix(stringField(row, "name"), r.URL.Query().Get("prefix"))
			})
			f.write(w, 200, map[string]any{"templates": rows})
			return
		}
		f.serve(w, r)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, Credential: exampleRAM{}, APIKey: "fixture", APIKeyTeamID: "scope"})
	if err != nil {
		t.Fatal(err)
	}
	req := CreateSandboxRequest{TeamID: "scope", TemplateName: Ptr("reports"), CPU: Ptr(2.0), MemorySize: Ptr(int32(4096))}
	sb, err := c.Sandbox.Create(t.Context(), req)
	if err != nil || pointerValue(sb.Result.Sandbox.TemplateID) != id || !slices.Equal(f.templateReads, []string{id, selected}) {
		t.Fatal(err, f.templateReads)
	}
	f.fail["read "+selected] = 403
	_, err = c.Sandbox.Create(t.Context(), req)
	var refusal *APIError
	if !errors.As(err, &refusal) || refusal.StatusCode != 403 || refusal.RequestID != "rejection" {
		t.Fatal(err)
	}
	f.templates[id]["name"] = "another"
	_, err = c.Sandbox.Create(t.Context(), req)
	var invalid *ContractError
	if !errors.As(err, &invalid) || invalid.Action != "GetTemplate" || invalid.Field != "$.template.name" || !slices.Equal(f.selected, []string{selected}) {
		t.Fatal(err, f.selected)
	}
}

func TestTemplateLookupErrorUsesFailingResponse(t *testing.T) {
	const damaged = `{"templateID":"bad","teamID":"scope","name":"abx_reports_1_2048_d","resourceTags":[{"tagKey":"abx-profile-set","tagValue":"12345678901234567890123456789012"}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch r.Header.Get("x-acs-action") {
		case "GetTemplate":
			w.Header().Set("x-acs-request-id", "detail")
			switch {
			case strings.HasSuffix(r.URL.Path, "/bad"):
				io.WriteString(w, damaged)
			case strings.HasSuffix(r.URL.Path, "/good"):
				io.WriteString(w, `{"templateID":"good","teamID":"scope","name":"abx_good_1_2048_d","runtimeConfig":{"cpu":1,"memorySize":2048},"resourceTags":[{"tagKey":"abx-profile-set","tagValue":"12345678901234567890123456789012"},{"tagKey":"abx-profile-sizes","tagValue":"1x2048.2x4096"}]}`)
			default:
				io.WriteString(w, `{"templateID":"another","teamID":"scope"}`)
			}
		case "ListTemplates":
			if !q.Has("nextToken") {
				io.WriteString(w, `{"templates":[],"nextToken":"more","requestId":"first"}`)
			} else if q.Get("prefix") == "reports" {
				io.WriteString(w, `{"templates":[`+damaged+`],"requestId":"second"}`)
			} else {
				if !q.Has("resourceTags") {
					w.Header().Set("x-acs-request-id", "repeat")
				}
				io.WriteString(w, `{"templates":[],"nextToken":"more"}`)
			}
		default:
			t.Error("unexpected request", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, Credential: exampleRAM{}, APIKey: "fixture", APIKeyTeamID: "scope"})
	if err != nil {
		t.Fatal(err)
	}
	check := func(err error, action, field, id string) {
		t.Helper()
		var ce *ContractError
		if !errors.As(err, &ce) || ce.Action != action || ce.Field != field || ce.StatusCode != 200 || ce.RequestID != id {
			t.Errorf("expected %s %s HTTP 200 request %q, got %#v", action, field, id, err)
		}
	}
	ctx := t.Context()
	_, err = c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: Ptr("wrong")})
	check(err, "GetTemplate", "$.templateID", "detail")
	_, err = c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: Ptr("bad")})
	check(err, "GetTemplate", "$.template.resourceTags", "detail")
	_, err = c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("bad"), CPU: Ptr(float64(1)), MemorySize: Ptr(int32(2048))})
	check(err, "GetTemplate", "$.template.resourceTags", "detail")
	_, err = c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateName: Ptr("reports"), CPU: Ptr(1.0), MemorySize: Ptr(int32(2048))})
	check(err, "ListTemplates", "$.templates[0].resourceTags", "second")
	_, err = c.Template.Create(ctx, nativeCreateRequest())
	check(err, "ListTemplates", "nextToken", "repeat")
	// The repeated cursor has no request ID. Neither the detail nor the preceding page owns that error.
	_, err = c.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: "good"})
	check(err, "ListTemplates", "nextToken", "")
}

func TestNativeTemplateReadRetries(t *testing.T) {
	for _, tc := range []struct {
		status []int
		ok     bool
	}{{[]int{429, 502, 200}, true}, {[]int{503, 503, 503}, false}, {[]int{500}, false}, {[]int{403}, false}, {[]int{404}, false}} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			attempts := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if attempts >= len(tc.status) {
					t.Error("extra attempt")
					w.WriteHeader(500)
					return
				}
				code := tc.status[attempts]
				attempts++
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(code)
				if code == 200 {
					io.WriteString(w, `{"templates":[]}`)
				} else {
					io.WriteString(w, `{"message":"fixture"}`)
				}
			}))
			t.Cleanup(srv.Close)
			c, err := NewClient(Config{Endpoint: srv.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			started := time.Now()
			_, err = c.Template.List(context.Background(), ListTemplatesRequest{TeamID: "scope"})
			if (err == nil) != tc.ok || attempts != len(tc.status) || len(tc.status) == 3 && time.Since(started) < 3*time.Second {
				t.Fatalf("calls %d error %v", attempts, err)
			}
		})
	}
	for _, err := range []error{context.Canceled, x509.UnknownAuthorityError{}, &net.DNSError{IsNotFound: true}} {
		if transientProfileRead(&url.Error{Op: "GET", Err: err}) {
			t.Fatal(err)
		}
	}
	for _, err := range []error{syscall.ECONNRESET, syscall.ECONNABORTED, syscall.ENETUNREACH, syscall.EHOSTUNREACH, io.ErrUnexpectedEOF, &net.DNSError{IsTimeout: true}} {
		if !transientProfileRead(&url.Error{Op: "GET", Err: err}) {
			t.Fatal(err)
		}
	}
}

func TestTemplateListRetriesOnlyTheFailedPage(t *testing.T) {
	var cursors []string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("nextToken")
		cursors = append(cursors, token)
		limit := r.URL.Query().Get("maxResults")
		if limit != "2" {
			t.Errorf("cursor %q requested %s templates", token, limit)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case token == "":
			io.WriteString(w, `{"templates":[{"templateID":"skip","teamID":"scope","runtimeConfig":{"sandboxConfig":{"generation":1}}},{"templateID":"first","teamID":"scope","runtimeConfig":{"sandboxConfig":{"generation":2}}}],"nextToken":"more"}`)
		case token == "more" && len(cursors) <= 3:
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, `{"code":"ServiceUnavailable"}`)
		case token == "more":
			io.WriteString(w, `{"templates":[{"templateID":"wanted","teamID":"scope","runtimeConfig":{"sandboxConfig":{"generation":2}}}],"nextToken":"next"}`)
		default:
			t.Errorf("unexpected cursor %q", token)
		}
	}))
	defer backend.Close()
	c, err := NewClient(Config{Endpoint: backend.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "scope", MaxResults: Ptr(int32(2))})
	if err != nil || len(page.Templates) != 2 || page.Templates[0].TemplateID != "skip" || page.Templates[1].TemplateID != "first" || pointerValue(page.NextToken) != "more" || !slices.Equal(cursors, []string{""}) {
		t.Fatal(page, err, cursors)
	}
	page, err = page.NextPage(t.Context())
	if err != nil || len(page.Templates) != 1 || page.Templates[0].TemplateID != "wanted" || pointerValue(page.NextToken) != "next" || !slices.Equal(cursors, []string{"", "more", "more", "more"}) {
		t.Fatal(page, err, cursors)
	}
}

func TestNativeTemplatesFromCloud(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	ctx := context.Background()
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", `[{"cpu":4,"memory_size":12288},{"cpu":2,"memory_size":4096}]`)
	created, err := c.Template.Create(ctx, nativeCreateRequest())
	if err != nil || len(f.templates) != 3 || len(f.templateReads) != 0 || len(created.Template.Profiles) != 3 || pointerValue(created.Template.Name) != "reports" {
		t.Fatal(created, err, f.templateReads)
	}
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", "invalid after creation")
	def := created.Template.TemplateID
	const selectedName = "abx_reports_4_12288"
	selected := f.member(t, selectedName)
	if created.Template.Profiles[2].TemplateID != selected || created.Template.Profiles[2].Status != nil {
		t.Fatal(created.Template.Profiles)
	}
	tag := func(row map[string]any, key string) string {
		for _, m := range row["resourceTags"].([]map[string]any) {
			if m["tagKey"] == key {
				return stringField(m, "tagValue")
			}
		}
		return ""
	}
	for _, row := range f.templates {
		if !nativeSetID.MatchString(tag(row, profileSetTag)) || tag(row, profileSetTag) != tag(f.templates[def], profileSetTag) || tag(row, profileSizesTag) != "1x2048.2x4096.4x12288" {
			t.Fatal(row)
		}
	}
	fresh := f.client()
	f.omitListBuild = true
	info, err := fresh.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: selected})
	if err != nil || info.Template.TemplateID != def || info.Template.BuildConfig == nil || len(info.Template.Profiles) != 3 || len(info.Template.ResourceTags) != 1 {
		t.Fatal(info, err)
	}
	list, err := fresh.Template.List(ctx, ListTemplatesRequest{TeamID: "scope", ResourceTags: []ListTemplatesResourceTagsItem{{TagKey: Ptr("business"), TagValue: Ptr("reports")}}})
	if err != nil || len(list.Templates) != 1 || list.Templates[0].TemplateID != def || pointerValue(list.Templates[0].Name) != "reports" {
		t.Fatal(list, err)
	}
	noMatch, err := fresh.Template.List(ctx, ListTemplatesRequest{TeamID: "scope", ResourceTags: []ListTemplatesResourceTagsItem{{TagKey: Ptr("business"), TagValue: Ptr("else")}}})
	if err != nil || len(noMatch.Templates) != 0 {
		t.Fatal(noMatch, err)
	}
	f.templates[f.member(t, "abx_reports_2_4096")]["status"] = map[string]string{"state": "building"}
	before := len(f.templateReads)
	metadata := map[string]string{"work": "sample", "abx:profile-name": "user label", "abx:profile-physical": "user value"}
	sb, err := fresh.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: &def, CPU: Ptr(float64(4)), MemorySize: Ptr(int32(12288)), Metadata: maps.Clone(metadata)})
	if err != nil || !slices.Equal(f.templateReads[before:], []string{def}) || !slices.Equal(f.selected, []string{selected}) || pointerValue(sb.Result.Sandbox.TemplateID) != def || !maps.Equal(sb.Result.Sandbox.Metadata, metadata) {
		t.Fatal(sb, err, f.selected)
	}
	sb2, err := fresh.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: &selected, CPU: Ptr(float64(1)), MemorySize: Ptr(int32(2048))})
	if err != nil || pointerValue(sb2.Result.Sandbox.TemplateID) != def || !slices.Equal(f.selected, []string{selected, def}) {
		t.Fatal(sb2, err, f.selected)
	}
	if _, present := f.sandboxes[sb2.SandboxID]["metadata"]; present {
		t.Fatal("size selection added metadata")
	}
	hits := len(f.templateReads) + f.listCalls
	direct, err := fresh.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: &selected})
	if err != nil || !slices.Equal(f.selected, []string{selected, def, selected}) {
		t.Fatal("launch by physical ID without a size", err)
	}
	connected, err := fresh.Sandbox.Connect(ctx, ConnectSandboxRequest{TeamID: "scope", SandboxID: sb.SandboxID})
	if err != nil || pointerValue(connected.Result.Sandbox.TemplateID) != selectedName {
		t.Fatal(connected, err)
	}
	got, err := connected.GetInfo(ctx)
	if err != nil || pointerValue(got.TemplateID) != selectedName || !maps.Equal(got.Metadata, metadata) {
		t.Fatal(got, err)
	}
	_, err = fresh.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope"})
	if err != nil || hits != len(f.templateReads)+f.listCalls {
		t.Fatalf("direct sandbox operations made template queries, %v", err)
	}
	f.regionalSandboxes[sb.SandboxID]["templateid"] = nil // Unknown field, distinct from templateID.
	f.regionalSandboxes["0-old"] = map[string]any{"sandboxID": "0-old", "teamID": "scope", "templateID": "old-id", "templateName": selectedName}
	f.regionalSandboxes["0-snapshot"] = map[string]any{"sandboxID": "0-snapshot", "teamID": "scope", "templateID": selected, "templateName": selectedName, "snapshotID": "snapshot-123"}
	first, err := fresh.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: &selected, Metadata: map[string]string{}, MaxResults: Ptr(2)})
	if err != nil || len(first.Sandboxes) != 0 || pointerValue(first.NextToken) != "2" || first.ResponseMetadata.RequestID != "regional-2" || f.sandboxPages != 2 {
		t.Fatal("expected an empty filtered POP page with continuation", first, err)
	}
	second, err := first.NextPage(ctx)
	if err != nil || len(second.Sandboxes) != 2 || pointerValue(second.NextToken) != "4" || second.ResponseMetadata.RequestID != "regional-3" {
		t.Fatal(second, err)
	}
	for i, id := range []string{sb.SandboxID, sb2.SandboxID} {
		item := second.Sandboxes[i]
		for _, key := range []string{"templateID", "templateName"} {
			if item.ExtraFields[key] != f.regionalSandboxes[id][key] {
				t.Fatal("lost physical template field", key, item)
			}
		}
		name, _ := item.TemplateName.Get()
		if pointerValue(item.SandboxID) != id || pointerValue(item.TemplateID) != def || name != "reports" || item.Metadata != nil {
			t.Fatal("unexpected member", item)
		}
	}
	last, err := second.NextPage(ctx)
	if err != nil || len(last.Sandboxes) != 1 || pointerValue(last.Sandboxes[0].SandboxID) != direct.SandboxID || pointerValue(last.Sandboxes[0].TemplateID) != def || pointerValue(last.NextToken) != "" {
		t.Fatal("missing direct launch on final page", last, err)
	}
	if _, err := last.NextPage(ctx); !errors.Is(err, io.EOF) || f.sandboxPages != 4 {
		t.Fatal("unexpected page after final POP response", err)
	}
	delete(f.regionalSandboxes["0-old"], "templateID")
	_, err = fresh.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: &def})
	var missing *ContractError
	if !errors.As(err, &missing) || missing.Field != "$.sandboxes[0].templateID" || missing.RequestID != "regional-5" {
		t.Fatal("missing physical identity or page request ID", err)
	}
	updated, err := c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "scope", TemplateID: selected, RuntimeConfig: Some(TemplateRuntimeUpdateConfig{DiskSize: Some(int32(3072))})})
	if err != nil || updated.Template.TemplateID != def || pointerValue(updated.RequestID) != "update "+def {
		t.Fatal(updated, err)
	}
	for _, row := range f.templates {
		if obj(row["runtimeConfig"])["diskSize"] != float64(3072) {
			t.Fatal(row)
		}
	}
	f.omitDeleteCode = true
	_, err = c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: selected})
	if err != nil || len(f.templates) != 0 || f.writes[len(f.writes)-1] != "delete "+def {
		t.Fatal(err, f.writes)
	}
}

func TestConcurrentCreatesSubmitEveryAdditionalSize(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	defaultName := "abx_reports_1_2048_d"
	barrier := make(chan struct{})
	var mu sync.Mutex
	var active, peak int
	f.beforeCreate = func(ctx context.Context, name string) {
		if name == defaultName {
			return
		}
		mu.Lock()
		active++
		peak = max(peak, active)
		if active == 9 {
			select {
			case <-barrier:
			default:
				close(barrier)
			}
		}
		mu.Unlock()
		select {
		case <-barrier:
		case <-ctx.Done():
		}
		mu.Lock()
		active--
		mu.Unlock()
	}
	var sizes []string
	for cpu := 2; cpu <= 10; cpu++ {
		sizes = append(sizes, fmt.Sprintf(`{"cpu":%d,"memory_size":%d}`, cpu, cpu*2048))
	}
	t.Setenv(templateProfilesEnv, "["+strings.Join(sizes, ",")+"]")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	got, err := f.client().Template.Create(ctx, nativeCreateRequest())
	if err != nil || got == nil || peak != 9 || len(f.templates) != 10 || f.writes[0] != "create "+defaultName || len(f.templateReads) != 0 {
		t.Fatal(got, err, peak, f.writes)
	}
}

func TestEmptyConfiguredProfilesCreateOnlyTheDefault(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", "[]")
	c := f.client()
	created, err := c.Template.Create(t.Context(), nativeCreateRequest())
	if err != nil || !slices.Equal(f.writes, []string{"create abx_reports_1_2048_d"}) || len(f.templateReads) != 0 {
		t.Fatal(created, err, f.writes, f.templateReads)
	}
	id := created.Template.TemplateID
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", `[{"cpu":4,"memory_size":8192}]`)
	f.fail["list templates"] = 403
	lists := f.listCalls
	info, err := c.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "scope", TemplateID: id})
	if err != nil || len(info.Template.Profiles) != 1 || info.Template.Profiles[0].TemplateID != id {
		t.Fatal(info, err)
	}
	_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "scope", TemplateID: &id, CPU: Ptr(float64(2)), MemorySize: Ptr(int32(4096))})
	if err == nil || !strings.Contains(err.Error(), "1/2048") || len(f.selected) != 0 {
		t.Fatal(err, f.selected)
	}
	sb, err := c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "scope", TemplateID: &id, CPU: Ptr(float64(1)), MemorySize: Ptr(int32(2048))})
	if err != nil {
		t.Fatal(err)
	}
	list, err := c.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "scope", TemplateID: &id})
	if err != nil || len(list.Sandboxes) != 1 || pointerValue(list.Sandboxes[0].SandboxID) != sb.SandboxID {
		t.Fatal(list, err)
	}
	if _, err = c.Template.Update(t.Context(), UpdateTemplateRequest{TeamID: "scope", TemplateID: id, RuntimeConfig: Some(TemplateRuntimeUpdateConfig{DiskSize: Some(int32(3072))})}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Template.Delete(t.Context(), DeleteTemplateRequest{TeamID: "scope", TemplateID: id}); err != nil || f.listCalls != lists || len(f.templates) != 0 {
		t.Fatal(err, f.listCalls, lists, f.writes)
	}
}

func TestDefaultIDIsTheRequestedSizeNotTheSmallest(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", `[{"cpu":2,"memory_size":4096},{"cpu":4,"memory_size":8192}]`)
	req := nativeCreateRequest()
	req.RuntimeConfig = Some(TemplateRuntimeConfig{CPU: Ptr(float64(8)), MemorySize: Ptr(int32(16384))})
	created, err := f.client().Template.Create(t.Context(), req)
	if err != nil || created.Template.Profiles[0].TemplateSize != (TemplateSize{8, 16384}) ||
		created.Template.TemplateID != created.Template.Profiles[0].TemplateID {
		t.Fatal(created, err)
	}
	smaller := created.Template.Profiles[1].TemplateID
	f.templates[smaller]["status"] = map[string]any{"state": "error", "reason": map[string]any{"message": "bad build"}}
	info, err := f.client().Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "scope", TemplateID: smaller})
	if err != nil || info.Template.TemplateID != created.Template.TemplateID || info.Template.Profiles[0].CPU != 8 ||
		info.Template.Profiles[1].Status == nil || pointerValue(info.Template.Profiles[1].Status.State) != "error" {
		t.Fatal(info, err)
	}
}

func TestTemplateListReturnsOneGroupedServicePage(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	if _, err := c.Template.Create(t.Context(), nativeCreateRequest()); err != nil {
		t.Fatal(err)
	}
	fixed := nativeCreateRequest()
	fixed.Name = "fixed"
	fixed.RuntimeConfig = Some(TemplateRuntimeConfig{CPU: Ptr(float64(2))})
	if _, err := c.Template.Create(t.Context(), fixed); err != nil {
		t.Fatal(err)
	}
	page, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "scope", MaxResults: Ptr(int32(3))})
	if err != nil || len(page.Templates) != 1 || pointerValue(page.Templates[0].Name) != "reports" || pointerValue(page.NextToken) != "3" {
		t.Fatal(page, err)
	}
	page, err = page.NextPage(t.Context())
	if err != nil || len(page.Templates) != 1 || pointerValue(page.Templates[0].Name) != "fixed" || pointerValue(page.NextToken) != "" {
		t.Fatal(page, err)
	}
}

func TestTemplateListPrefixUsesPublicNamesAcrossPages(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", `[{"cpu":2,"memory_size":4096}]`)
	req := nativeCreateRequest()
	req.Name = "apple"
	if _, err := c.Template.Create(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	// An ordinary template can also have a name resembling a physical member.
	req.RuntimeConfig = Some(TemplateRuntimeConfig{CPU: Ptr(float64(2))})
	for _, name := range []string{"apple-pie", "abx_apple_other", "Apple", "app-store"} {
		req.Name = name
		if _, err := c.Template.Create(t.Context(), req); err != nil {
			t.Fatal(err)
		}
	}
	var queries []url.Values
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if q := r.URL.Query(); r.Header.Get("x-acs-action") == "ListTemplates" && q.Has("prefix") {
			queries = append(queries, q)
		}
		return http.DefaultTransport.RoundTrip(r)
	})
	c, err := NewClient(Config{Endpoint: f.server.URL, Credential: exampleRAM{}, HTTPClient: &http.Client{Transport: tr}})
	if err != nil {
		t.Fatal(err)
	}
	filter := ListTemplatesRequest{TeamID: "scope", Prefix: Ptr("app"), MaxResults: Ptr(int32(1)),
		ResourceTags: []ListTemplatesResourceTagsItem{{TagKey: Ptr("business"), TagValue: Ptr("reports")}}}
	page, err := c.Template.List(t.Context(), filter)
	if err != nil || len(page.Templates) != 1 || pointerValue(page.Templates[0].Name) != "apple-pie" ||
		pointerValue(page.NextToken) != "tpl:ordinary:1" {
		t.Fatal(page, err)
	}
	filter.NextToken = Some(*page.NextToken)
	var names []string
	for page, err = c.Template.List(t.Context(), filter); err != io.EOF; page, err = page.NextPage(t.Context()) {
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range page.Templates {
			names = append(names, pointerValue(item.Name))
		}
	}
	if !slices.Equal(names, []string{"app-store", "apple"}) {
		t.Fatalf("remaining public names = %v", names)
	}
	wantPrefix := []string{"app", "app", "abx_app", "abx_app", "abx_app"}
	wantToken := []string{"", "1", "", "1", "2"}
	if len(queries) != len(wantPrefix) {
		t.Fatalf("unexpected native queries: %v", queries)
	}
	for i, q := range queries {
		if q.Get("prefix") != wantPrefix[i] || q.Get("nextToken") != wantToken[i] || q.Has("nextToken") != (wantToken[i] != "") ||
			q.Get("teamID") != "scope" || q.Get("maxResults") != "1" || q.Get("resourceTags") != `[{"key":"business","value":"reports"}]` {
			t.Fatalf("page %d native query = %v", i+1, q)
		}
	}
	// The prefix "a" covers ordinary abx_* names and every physical member on
	// the first scan. The same public template must appear only once.
	filter.Prefix, filter.NextToken, filter.MaxResults = Ptr("a"), Optional[string]{}, Ptr(int32(100))
	page, err = c.Template.List(t.Context(), filter)
	names = nil
	for i, token := range []string{"tpl:managed:", ""} {
		if i > 0 {
			page, err = page.NextPage(t.Context())
		}
		if err != nil || pointerValue(page.NextToken) != token {
			t.Fatal(page, err)
		}
		for _, item := range page.Templates {
			names = append(names, pointerValue(item.Name))
		}
	}
	if !slices.Equal(names, []string{"apple-pie", "abx_apple_other", "app-store", "apple"}) {
		t.Fatalf("overlapping prefix returned %v", names)
	}
}

func TestTemplateListPrefixCursorBoundaries(t *testing.T) {
	var queries []url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"templates":[],"nextToken":"opaque:1"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []*string{nil, Ptr("")} {
		page, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "scope", Prefix: prefix, NextToken: Some("raw:token")})
		if err != nil || pointerValue(page.NextToken) != "opaque:1" {
			t.Fatal(page, err)
		}
		q := queries[len(queries)-1]
		if q.Has("prefix") != (prefix != nil) || q.Get("prefix") != "" || q.Get("nextToken") != "raw:token" {
			t.Fatal(q)
		}
	}
	for _, token := range []string{"", "raw:+/=", "tpl:ordinary:"} {
		first, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "scope", Prefix: Ptr("Example"), NextToken: Some(token)})
		if err != nil || pointerValue(first.NextToken) != "tpl:ordinary:opaque:1" {
			t.Fatal(first, err, queries)
		}
		q := queries[len(queries)-1]
		if !q.Has("nextToken") || q.Get("nextToken") != token || q.Get("prefix") != "Example" {
			t.Fatalf("changed native cursor %q: %v", token, q)
		}
	}
	for _, token := range []string{"opaque:1", "tpl:ordinary:opaque:1", "tpl:managed:opaque:1"} {
		_, err = c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "scope", Prefix: Ptr("Example"), NextToken: Some(token)})
		var malformed *PaginationError
		if !errors.As(err, &malformed) || malformed.LastResult == nil {
			t.Fatalf("repeated native cursor %q: %v", token, err)
		}
	}
}

func TestTransportCredentialErrorDoesNotProveTemplateWriteWasRejected(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", "[]")
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		resp, err := http.DefaultTransport.RoundTrip(req)
		action := req.Header.Get("x-acs-action")
		if err == nil && (action == "GetTemplate" || action == "CreateTemplate") {
			resp.Body.Close()
			return nil, &unsentControlError{errRAMCredential}
		}
		return resp, err
	})
	c, err := NewClient(Config{Endpoint: f.server.URL, SandboxEndpoint: f.server.URL, APIKey: "fixture",
		APIKeyTeamID: "scope", Credential: exampleRAM{}, HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Template.Create(t.Context(), nativeCreateRequest())
	var partial *TemplateOperationError
	if !errors.As(err, &partial) || !errors.Is(err, errRAMCredential) || len(f.templates) != 1 {
		t.Fatal(err, f.writes)
	}
	id := f.member(t, "abx_reports_1_2048_d")
	_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "scope", TemplateID: &id, CPU: Ptr(float64(1)), MemorySize: Ptr(int32(2048))})
	if !errors.Is(err, errRAMCredential) || !slices.Equal(f.templateReads, []string{id}) || len(f.selected) != 0 {
		t.Fatal(err, f.templateReads, f.selected)
	}
}

func TestLaunchNeedsOnlyTheDefaultAndSelectedIDs(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	got, err := c.Template.Create(t.Context(), nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	def, target, other := got.Template.TemplateID, got.Template.Profiles[2].TemplateID, got.Template.Profiles[3].TemplateID
	delete(f.templates, other)
	req := CreateSandboxRequest{TeamID: "scope", TemplateID: &def, CPU: Ptr(float64(4)), MemorySize: Ptr(int32(8192))}
	sb, err := c.Sandbox.Create(t.Context(), req)
	if err != nil || pointerValue(sb.Result.Sandbox.TemplateID) != def || !slices.Equal(f.selected, []string{target}) {
		t.Fatal(err, f.selected)
	}
	f.templates["duplicate"] = maps.Clone(f.templates[target])
	f.templates["duplicate"]["templateID"] = "duplicate"
	if _, err := c.Sandbox.Create(t.Context(), req); err == nil || !strings.Contains(err.Error(), "conflicting members") {
		t.Fatal(err)
	}
	delete(f.templates, "duplicate")
	sibling := got.Template.Profiles[1].TemplateID
	f.templates[sibling]["templateID"] = target
	if _, err := c.Sandbox.Create(t.Context(), req); err == nil || !strings.Contains(err.Error(), "one physical template ID") {
		t.Fatal(err, f.selected)
	}
	f.templates[sibling]["templateID"] = sibling
	var incomplete *TemplateOperationError
	if _, err = c.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "scope", TemplateID: &def}); !errors.As(err, &incomplete) {
		t.Fatal(err)
	}
	req.CPU, req.MemorySize = Ptr(float64(8)), Ptr(int32(16384))
	if _, err = c.Sandbox.Create(t.Context(), req); !errors.As(err, &incomplete) {
		t.Fatal(err)
	}
	delete(f.templates, def)
	req.TemplateID, req.CPU, req.MemorySize = &target, Ptr(float64(4)), Ptr(int32(8192))
	if _, err = c.Sandbox.Create(t.Context(), req); !errors.As(err, &incomplete) || !slices.Equal(f.selected, []string{target}) {
		t.Fatal(err, f.selected)
	}
}

func TestTemplateListPreservesDriftedPhysicalRows(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	created, err := c.Template.Create(t.Context(), nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	drifted := created.Template.Profiles[3].TemplateID
	row := f.templates[drifted]
	obj(row["runtimeConfig"])["cpu"] = 16
	page, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "scope"})
	if err != nil || len(page.Templates) != 2 || pointerValue(page.Templates[0].Name) != "reports" || page.Templates[1].TemplateID != drifted {
		t.Fatal(page, err)
	}
	delete(obj(row["runtimeConfig"]), "cpu")
	for _, query := range []ListTemplatesRequest{
		{TeamID: "scope", Prefix: Ptr("abx_reports_")},
		{TeamID: "scope", ResourceTags: []ListTemplatesResourceTagsItem{{TagKey: Ptr("business"), TagValue: Ptr("reports")}}},
	} {
		page, err = c.Template.List(t.Context(), query)
		if err != nil || len(page.Templates) != 1 || page.Templates[0].TemplateID != drifted || pointerValue(page.Templates[0].Name) != row["name"] || len(page.Templates[0].ResourceTags) != 3 {
			t.Fatal(page, err)
		}
	}
	row["templateType"] = "system"
	page, err = c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "scope", ResourceTags: []ListTemplatesResourceTagsItem{{TagKey: Ptr("business")}}})
	if err != nil || len(page.Templates) != 1 || page.Templates[0].TemplateID != drifted || pointerValue(page.Templates[0].TemplateType) != "system" {
		t.Fatal(page, err)
	}
	row["teamID"] = "wrong"
	if _, err = c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "scope"}); err == nil {
		t.Fatal("accepted template from another Team")
	}
}

func TestUnselectedSizeDriftDoesNotBlockAnInstance(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	created, err := c.Template.Create(t.Context(), nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	specs := created.Template.Profiles
	def, selected, drifted := specs[0].TemplateID, specs[2].TemplateID, specs[3].TemplateID
	obj(f.templates[drifted]["runtimeConfig"])["cpu"] = 16
	req := CreateSandboxRequest{TeamID: "scope", TemplateID: &def, CPU: Ptr(float64(4)), MemorySize: Ptr(int32(8192))}
	if _, err = c.Sandbox.Create(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	req.TemplateID, req.TemplateName = nil, Ptr("reports")
	if _, err = c.Sandbox.Create(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	req.TemplateID, req.TemplateName = &drifted, nil
	if _, err = c.Sandbox.Create(t.Context(), req); err == nil {
		t.Fatal("drifted anchor was accepted")
	}
	req.TemplateID, req.CPU, req.MemorySize = &def, Ptr(float64(8)), Ptr(int32(16384))
	if _, err = c.Sandbox.Create(t.Context(), req); err == nil || !slices.Equal(f.selected, []string{selected, selected}) {
		t.Fatal(err, f.selected)
	}
	count := len(f.writes)
	if _, err = c.Template.Delete(t.Context(), DeleteTemplateRequest{TeamID: "scope", TemplateID: def}); err == nil || count != len(f.writes) {
		t.Fatal(err, f.writes)
	}
}

func TestDeleteFindsDefaultOutsideTagIndex(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	got, err := c.Template.Create(t.Context(), nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	def := got.Template.TemplateID
	f.omitTagID = def
	_, err = c.Template.Delete(t.Context(), DeleteTemplateRequest{TeamID: "scope", TemplateID: got.Template.Profiles[1].TemplateID})
	if err != nil || len(f.templates) != 0 || f.writes[len(f.writes)-1] != "delete "+def {
		t.Fatal(err, f.writes)
	}
}

func TestDeleteDoesNotWriteWhenDefaultIsMissing(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	got, err := c.Template.Create(t.Context(), nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	delete(f.templates, got.Template.TemplateID)
	before := len(f.writes)
	_, err = c.Template.Delete(t.Context(), DeleteTemplateRequest{TeamID: "scope", TemplateID: got.Template.Profiles[1].TemplateID})
	var incomplete *TemplateOperationError
	if !errors.As(err, &incomplete) || len(f.writes) != before {
		t.Fatal(err, f.writes)
	}
}

func TestReconfiguringSizesRequiresExplicitSameNameReplacement(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	req := nativeCreateRequest()
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", `[{"cpu":2,"memory_size":4096}]`)
	before, err := c.Template.Create(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", `[{"cpu":3,"memory_size":6144}]`)
	req.RuntimeConfig = Some(TemplateRuntimeConfig{CPU: Ptr(float64(2)), MemorySize: Ptr(int32(4096))})
	count := len(f.writes)
	if _, err := c.Template.Create(t.Context(), req); err == nil || !strings.Contains(err.Error(), "already uses") || len(f.writes) != count {
		t.Fatal(err, f.writes)
	}
	if _, err := c.Template.Delete(t.Context(), DeleteTemplateRequest{TeamID: "scope", TemplateID: before.Template.TemplateID}); err != nil {
		t.Fatal(err)
	}
	after, err := c.Template.Create(t.Context(), req)
	if err != nil || after.Template.TemplateID == before.Template.TemplateID || len(after.Template.Profiles) != 2 ||
		after.Template.Profiles[0].TemplateSize != (TemplateSize{2, 4096}) || after.Template.Profiles[1].TemplateSize != (TemplateSize{3, 6144}) {
		t.Fatal(after, err)
	}
}

func TestPartialTemplateWrites(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name                   string
		status                 int
		malformed, failCleanup bool
		expectedRemaining      int
	}{
		{"rejected", 400, false, false, 0}, {"business-error-on-200", 200, false, false, 1}, {"unacknowledged", 503, false, false, 1},
		{"malformed-receipt", 0, true, false, 2}, {"cleanup-rejected", 400, false, true, 2},
		{"unconfirmed-and-cleanup-denied", 0, true, true, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newTemplateHTTPFixture(t)
			const cloud = "abx_reports_2_4096"
			f.omitDeleteCode = tc.name == "rejected"
			f.fail["create "+cloud] = tc.status
			if tc.malformed {
				f.malformedCreateName = cloud
			}
			if tc.failCleanup {
				f.fail["delete abx_reports_4_8192"] = 403
			}
			_, err := f.client().Template.Create(ctx, nativeCreateRequest())
			var partial *TemplateOperationError
			if !errors.As(err, &partial) || partial.TemplateID == "" || partial.Cause == nil || len(f.templates) != tc.expectedRemaining {
				t.Fatal(err, partial)
			}
			if slices.Contains(f.writes, "read "+cloud) {
				t.Fatal(f.writes)
			}
			if tc.malformed && tc.failCleanup {
				known := f.member(t, "abx_reports_4_8192")
				if partial.CreationMarker == "" || partial.FailedTemplateID != known ||
					!slices.Equal(partial.RemainingTemplateIDs, []string{partial.TemplateID, known}) ||
					!slices.Equal(partial.MissingSizes, []TemplateSize{{2, 4096}}) ||
					len(partial.RequestIDs) != len(partial.TemplateWrites) || !slices.Contains(partial.RequestIDs, "accepted-no-id") || !slices.Contains(partial.RequestIDs, "rejection") {
					t.Fatalf("incomplete recovery details: %+v", *partial)
				}
				var denied *APIError
				if !errors.As(err, &denied) || denied.StatusCode != 403 || (!strings.Contains(err.Error(), "MissingSizes") || !strings.Contains(err.Error(), "TemplateWrites")) {
					t.Fatal(err)
				}
			}
		})
	}
	f := newTemplateHTTPFixture(t)
	f.fail["create abx_reports_1_2048_d"] = 403
	_, err := f.client().Template.Create(ctx, nativeCreateRequest())
	var api *APIError
	var partial *TemplateOperationError
	if errors.As(err, &partial) || !errors.As(err, &api) || api.Code != "Forbidden" || len(f.writes) != 1 {
		t.Fatal(err, f.writes)
	}
	clear(f.fail)
	f.malformedCreateName = "abx_reports_1_2048_d"
	_, err = f.client().Template.Create(ctx, nativeCreateRequest())
	if !errors.As(err, &partial) || partial.TemplateID != "" || len(f.writes) != 2 ||
		!nativeSetID.MatchString(partial.CreationMarker) || !slices.Equal(partial.RequestIDs, []string{"accepted-no-id"}) {
		t.Fatal(err, f.writes)
	}
}

func TestPartialUpdateAndDeleteStopAtFirstFailure(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	ctx := context.Background()
	created, err := c.Template.Create(ctx, nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	def := created.Template.TemplateID
	first, second, third := f.member(t, "abx_reports_2_4096"), f.member(t, "abx_reports_4_8192"), f.member(t, "abx_reports_8_16384")
	fail := func(err error) *TemplateOperationError {
		t.Helper()
		var e *TemplateOperationError
		if !errors.As(err, &e) {
			t.Fatal(err)
		}
		return e
	}
	count := len(f.writes)
	f.fail["update "+first] = 409
	_, err = c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "scope", TemplateID: second, RuntimeConfig: Some(TemplateRuntimeUpdateConfig{DiskSize: Some(int32(2048))})})
	r := fail(err)
	if !slices.Equal(f.writes[count:], []string{"update " + def, "update " + first}) || r.TemplateID != def ||
		r.FailedTemplateID != first || !slices.Equal(r.RequestIDs, []string{"update " + def, "rejection"}) || slices.Contains(r.RemainingTemplateIDs, def) {
		t.Fatal(f.writes, r)
	}
	f.omitTagID = first
	f.fail["delete "+second] = 409
	count = len(f.writes)
	_, err = c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: def})
	r = fail(err)
	if !slices.Equal(f.writes[count:], []string{"delete " + first, "delete " + second}) || r.TemplateID != def ||
		r.FailedTemplateID != second || !slices.Equal(r.RemainingTemplateIDs, []string{def, second, third}) {
		t.Fatal(f.writes, r)
	}
	_, err = c.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: def})
	if !errors.As(err, &r) || !slices.Equal(r.RemainingTemplateIDs, []string{def, second, third}) ||
		!slices.Equal(r.MissingSizes, []TemplateSize{{2, 4096}}) {
		t.Fatal(err)
	}
	count = len(f.writes)
	clear(f.fail)
	_, err = c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: def})
	r = fail(err)
	if !slices.Equal(f.writes[count:], []string{"delete " + second, "delete " + third}) || f.templates[def] == nil || f.templates[second] != nil || f.templates[third] != nil {
		t.Fatal(f.writes, r)
	}
}

func TestFixedTemplatePermissionsAndSinglePageFiltering(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	ctx := context.Background()
	id := "fixed-id"
	f.templates[id] = map[string]any{"templateID": id, "teamID": "scope", "name": "base", "runtimeConfig": map[string]any{"cpu": 2, "memorySize": 2048, "sandboxConfig": map[string]any{"generation": 2}}}
	f.fail["read "+id] = 403
	_, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: &id})
	if err != nil || len(f.selected) != 1 {
		t.Fatal(err)
	}
	_, err = c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: &id, CPU: Ptr(float64(2)), MemorySize: Ptr(int32(2048))})
	var api *APIError
	if !errors.As(err, &api) || api.Code != "Forbidden" || len(f.selected) != 1 {
		t.Fatal(err)
	}
	for _, status := range []int{401, 403} {
		f.fail["read "+id] = status
		_, err = c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: &id})
		if !errors.As(err, &api) || api.StatusCode != status || api.RequestID != "rejection" || f.sandboxPages != 0 {
			t.Fatal("GetTemplate permission failure should stop the list", err)
		}
		_, updateErr := c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "scope", TemplateID: id, RuntimeConfig: Some(TemplateRuntimeUpdateConfig{DiskSize: Some(int32(3072))})})
		_, deleteErr := c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: id})
		for _, err := range []error{updateErr, deleteErr} {
			if !errors.As(err, &api) || api.StatusCode != status || api.RequestID != "rejection" || len(f.writes) != 0 {
				t.Fatal("GetTemplate permission failure should stop the write", err, f.writes)
			}
		}
	}
	sb, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateName: Ptr("base"), CPU: Ptr(float64(2)), MemorySize: Ptr(int32(2048))})
	if err != nil {
		t.Fatal("available list row should suffice", err)
	}
	clear(f.fail)
	f.regionalSandboxes["0-old"] = map[string]any{"sandboxID": "0-old", "teamID": "scope", "templateID": "old-id", "templateName": "base"}
	f.regionalSandboxes["instance-1"]["snapshotID"] = "snapshot-123"
	first, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: &id, Metadata: map[string]string{}, MaxResults: Ptr(1)})
	if err != nil || len(first.Sandboxes) != 1 || pointerValue(first.Sandboxes[0].SnapshotID) != "snapshot-123" || pointerValue(first.NextToken) != "1" || pointerValue(first.MaxResults) != 1 || f.sandboxPages != 1 {
		t.Fatal(first, err)
	}
	next, err := first.NextPage(ctx)
	if err != nil || len(next.Sandboxes) != 1 {
		t.Fatal(next, err)
	}
	name, _ := next.Sandboxes[0].TemplateName.Get()
	if pointerValue(next.Sandboxes[0].SandboxID) != sb.SandboxID || pointerValue(next.Sandboxes[0].TemplateID) != id || name != "base" || pointerValue(next.NextToken) != "" {
		t.Fatal(next, err)
	}
}

func TestIncompleteTemplateFilterDoesNotAdoptReplacement(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	ctx := context.Background()
	result, err := c.Template.Create(ctx, nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	def := result.Template.TemplateID
	old := f.member(t, "abx_reports_4_8192")
	row := f.templates[old]
	delete(f.templates, old)
	row["templateID"] = "another-id"
	row["resourceTags"] = []map[string]any{}
	f.templates["another-id"] = row
	before := len(f.writes)
	var partial *TemplateOperationError
	_, err = c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: &def})
	if !errors.As(err, &partial) || f.sandboxPages != 0 {
		t.Fatal(err, partial)
	}
	_, err = c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: def})
	if !errors.As(err, &partial) || len(f.writes) != before || f.templates["another-id"] == nil || f.templates[def] == nil {
		t.Fatal(err, f.writes)
	}
}

func TestCreateCancellationKeepsKnownIDsAndStopsSubmission(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", `[{"cpu":2,"memory_size":4096},{"cpu":4,"memory_size":8192},{"cpu":8,"memory_size":16384},{"cpu":16,"memory_size":32768}]`)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	received := make(chan struct{})
	wait := make(chan struct{})
	var count int
	f.beforeCreate = func(ctx context.Context, name string) {
		if strings.HasSuffix(name, "_d") {
			return
		}
		mu.Lock()
		count++
		if count == 3 {
			close(received)
		}
		mu.Unlock()
		<-wait
	}
	done := make(chan error, 1)
	go func() { _, err := c.Template.Create(ctx, nativeCreateRequest()); done <- err }()
	select {
	case <-received:
	case <-time.After(5 * time.Second):
		close(wait)
		cancel()
		<-done
		t.Fatal("parallel requests did not start")
	}
	cancel()
	var err error
	select {
	case err = <-done:
	case <-time.After(5 * time.Second):
		close(wait)
		t.Fatal("SDK did not honor cancellation")
	}
	close(wait)
	var partial *TemplateOperationError
	if !errors.As(err, &partial) || !errors.Is(err, context.Canceled) || partial.TemplateID == "" {
		t.Fatal(err, partial)
	}
}

func TestTemplateCreationKeepsAllRejectionsAndValidatesInputs(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	ctx := context.Background()
	req := nativeCreateRequest()
	req.ResourceTags = []CreateTemplateResourceTagsItem{{TagKey: Ptr(profileSetTag), TagValue: Ptr("user")}}
	if _, err := c.Template.Create(ctx, req); err == nil || len(f.writes) != 0 {
		t.Fatal(err)
	}
	req = nativeCreateRequest()
	f.fail["create abx_reports_2_4096"] = 400
	f.fail["create abx_reports_8_16384"] = 409
	_, err := c.Template.Create(ctx, req)
	var e *TemplateOperationError
	if !errors.As(err, &e) || len(f.templates) != 0 {
		t.Fatal(err, e)
	}
}

func TestInvalidExtraSizesAffectOnlyMultiSizeCreation(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", "invalid")
	req := nativeCreateRequest()
	if _, err := c.Template.Create(t.Context(), req); err == nil || !strings.Contains(err.Error(), "AGENT_SANDBOX_TEMPLATE_PROFILES") ||
		f.listCalls != 0 || len(f.templateReads) != 0 || len(f.writes) != 0 {
		t.Fatalf("invalid configuration made cloud calls or did not report the setting: %v", err)
	}
	req.RuntimeConfig = Some(TemplateRuntimeConfig{CPU: Ptr(float64(1))})
	single, err := c.Template.Create(t.Context(), req)
	if err != nil || single.Template.TemplateID == "" || len(f.writes) != 1 || len(single.Template.Profiles) != 0 {
		t.Fatalf("single template creation: %v, %v", single, err)
	}
}

func TestExplicitTeamKeyDoesNotBypassMemberListFailure(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	ctx := context.Background()
	got, err := c.Template.Create(ctx, nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	def := got.Template.TemplateID
	f.fail["list templates"] = 403
	lists := f.listCalls
	req := CreateSandboxRequest{TeamID: "scope", TemplateID: &def}
	for _, explicit := range []bool{false, true} {
		if explicit {
			req.CPU, req.MemorySize = Ptr(float64(1)), Ptr(int32(2048))
		}
		sb, err := c.Sandbox.Create(ctx, req)
		wantSource := stringField(f.templates[def], "name")
		if explicit {
			wantSource = def
		}
		if err != nil || pointerValue(sb.Result.Sandbox.TemplateID) != wantSource {
			t.Fatal(sb, err)
		}
	}
	req.CPU, req.MemorySize = Ptr(float64(3)), Ptr(int32(6144))
	if _, err := c.Sandbox.Create(ctx, req); err == nil || !strings.Contains(err.Error(), "no matching") || f.listCalls != lists {
		t.Fatal(err, f.listCalls)
	}
	req.CPU, req.MemorySize = Ptr(float64(2)), Ptr(int32(4096))
	_, err = c.Sandbox.Create(ctx, req)
	var api *APIError
	if !errors.As(err, &api) || api.Code != "Forbidden" || !slices.Equal(f.selected, []string{def, def}) {
		t.Fatal(err)
	}
	before := len(f.writes)
	_, updateErr := c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "scope", TemplateID: def, RuntimeConfig: Some(TemplateRuntimeUpdateConfig{DiskSize: Some(int32(2048))})})
	_, deleteErr := c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: def})
	for _, err := range []error{updateErr, deleteErr} {
		var partial *TemplateOperationError
		if errors.As(err, &partial) || !errors.As(err, &api) || api.Code != "Forbidden" || len(f.writes) != before {
			t.Fatal(err, f.writes)
		}
	}
}

func TestManagedCreateWithMissingSourcePreservesSandboxID(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	ctx := context.Background()
	created, err := c.Template.Create(ctx, nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	f.sandboxReply = func(row map[string]any) { delete(row, "templateID") }
	_, err = c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: &created.Template.TemplateID, CPU: Ptr(float64(1)), MemorySize: Ptr(int32(2048))})
	var invalid *ContractError
	if !errors.As(err, &invalid) || invalid.SandboxID != "instance-1" || invalid.Field != "templateID" || len(f.selected) != 1 {
		t.Fatal(err, invalid)
	}
}

func TestFixedTemplateCreateReceiptID(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	const id = "fixed-physical"
	f.templates[id] = map[string]any{"templateID": id, "templateType": "layer", "teamID": "scope", "name": "fixed", "runtimeConfig": map[string]any{"cpu": 2, "memorySize": 2048, "sandboxConfig": map[string]any{"generation": 2}}}
	f.sandboxReply = func(row map[string]any) { row["templateID"] = "different-template" }
	_, err := f.client().Sandbox.Create(context.Background(), CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr(id), CPU: Ptr(float64(2)), MemorySize: Ptr(int32(2048))})
	var invalid *ContractError
	if !errors.As(err, &invalid) || invalid.SandboxID != "instance-1" || invalid.Field != "templateID" || len(f.selected) != 1 {
		t.Fatal(err)
	}
	f.sandboxReply = func(row map[string]any) { row["templateID"] = "" }
	sb, err := f.client().Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "scope", TemplateName: Ptr("fixed"), CPU: Ptr(float64(2)), MemorySize: Ptr(int32(2048))})
	if err != nil || sb.Result.Sandbox.TemplateID == nil || *sb.Result.Sandbox.TemplateID != "" || sb.SandboxID != "instance-2" {
		t.Fatalf("empty ID receipt: %v, %v", sb, err)
	}
}

func TestGatewayAliasRequiresVerifiedTemplateWhenSelectingSize(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	alias := "gateway-alias"

	sandbox, err := c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "scope", TemplateID: &alias})
	if err != nil || sandbox.SandboxID != "instance-1" || !slices.Equal(f.selected, []string{alias}) {
		t.Fatalf("launch without a selector: %v, %v, gateway calls %v", sandbox, err, f.selected)
	}

	_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{
		TeamID: "scope", TemplateID: &alias, CPU: Ptr(float64(2)), MemorySize: Ptr(int32(4096)),
	})
	var api *APIError
	if !errors.As(err, &api) || api.Code != "TemplateNotFound" || api.StatusCode != 404 || api.RequestID != "rejection" {
		t.Fatalf("sized launch lost the template service error: %v", err)
	}
	if !slices.Equal(f.templateReads, []string{alias}) || !slices.Equal(f.selected, []string{alias}) {
		t.Fatalf("template reads %v, gateway calls %v", f.templateReads, f.selected)
	}
}
