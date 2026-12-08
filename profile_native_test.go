package sandbox

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func nativeCreateRequest() CreateTemplateRequest {
	r := profileCreateRequest()
	r.ClientToken = nil
	r.ResourceTags = []CreateTemplateResourceTagsItem{{TagKey: Ptr("business"), TagValue: Ptr("reports")}}
	return r
}

func TestNativeTemplateProfilesWithoutStore(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client(nil)
	ctx := context.Background()
	created, err := c.Template.Create(ctx, nativeCreateRequest())
	if err != nil || created.Template.TemplateID != "template-1" || pointerValue(created.Template.Name) != "reports" || len(f.templates) != 4 {
		t.Fatal(created, err)
	}
	expectedTags := map[string]string{"business": "reports", profileSizesTag: "1x2048.2x4096.4x8192.8x16384"}
	for i := 1; i <= 4; i++ {
		tags := f.templates[fmt.Sprintf("template-%d", i)]["resourceTags"].([]map[string]any)
		if len(tags) != 3 {
			t.Fatal(tags)
		}
		for _, tag := range tags {
			key, val := stringField(tag, "tagKey"), stringField(tag, "tagValue")
			if key == profileSetTag && i == 1 {
				if !nativeSetID.MatchString(val) {
					t.Fatal(val)
				}
				expectedTags[key] = val
			}
			if expectedTags[key] != val {
				t.Fatal(tags)
			}
		}
	}
	// The caller supplies a Team Key and leaves Credential unset. A separate
	// application can nevertheless read templates through the official RAM chain.
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_ID", "fixture-ram")
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET", "fixture-secret")
	fresh, err := NewClient(Config{Endpoint: f.server.URL, SandboxEndpoint: f.server.URL, APIKey: "fixture", APIKeyTeamID: "scope"})
	if err != nil {
		t.Fatal(err)
	}
	f.omitListBuild = true
	f.omitConnectMetadata = true
	info, err := fresh.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: "template-3"})
	if err != nil || info.Template.TemplateID != "template-1" || info.Template.BuildConfig == nil || len(info.Template.Profiles) != 4 || info.Template.Management.State != "active" || len(info.Template.ResourceTags) != 1 {
		t.Fatal(info, err)
	}
	list, err := fresh.Template.List(ctx, ListTemplatesRequest{TeamID: "scope", ResourceTags: []ListTemplatesResourceTagsItem{{TagKey: Ptr("business"), TagValue: Ptr("reports")}}})
	if err != nil || len(list.Templates) != 1 || len(list.Templates[0].ResourceTags) != 1 || pointerValue(list.Templates[0].Name) != "reports" {
		t.Fatal(list, err)
	}
	noMatch, err := fresh.Template.List(ctx, ListTemplatesRequest{TeamID: "scope", ResourceTags: []ListTemplatesResourceTagsItem{{TagKey: Ptr("business"), TagValue: Ptr("absent")}}})
	if err != nil || len(noMatch.Templates) != 0 {
		t.Fatal(noMatch, err)
	}
	selected, err := fresh.Template.ResolveID(ctx, ResolveTemplateIDRequest{TeamID: "scope", TemplateID: "template-2", CPU: Ptr(float32(4))})
	if err != nil || selected != "template-3" {
		t.Fatal(selected, err)
	}
	if _, err = fresh.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: &selected, CPU: Ptr(float32(16))}); err == nil || !strings.Contains(err.Error(), "no matching") || len(f.selected) != 0 {
		t.Fatal(err)
	}
	sb, err := fresh.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateName: Ptr("reports"), CPU: Ptr(float32(4)), MemorySize: Ptr(int32(8192)), Metadata: map[string]string{"report": "q1"}})
	if err != nil || pointerValue(sb.Result.Sandbox.TemplateID) != "template-1" || !slices.Equal(f.selected, []string{"template-3"}) || len(sb.Result.Sandbox.Metadata) != 1 {
		t.Fatal(sb, err)
	}
	connected, err := fresh.Sandbox.Connect(ctx, ConnectSandboxRequest{TeamID: "scope", SandboxID: sb.SandboxID})
	if err != nil || pointerValue(connected.Result.Sandbox.TemplateID) != "template-1" {
		t.Fatal(connected, err)
	}
	got, err := connected.GetInfo(ctx)
	if err != nil || pointerValue(got.TemplateID) != "template-1" || got.Metadata["report"] != "q1" || len(got.Metadata) != 1 {
		t.Fatal(got, err)
	}
	page, err := fresh.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: &selected})
	if err != nil || len(page.Sandboxes) != 1 || pointerValue(page.Sandboxes[0].TemplateID) != "template-1" {
		t.Fatal(page, err)
	}
	f.sandboxes["instance-0"] = map[string]any{"sandboxID": "instance-0", "teamID": "scope", "templateID": "plain", "state": "running"}
	pager, err := fresh.Sandbox.Pages(ListSandboxesRequest{TeamID: "scope", TemplateID: &selected, MaxResults: Ptr(1)})
	if err != nil {
		t.Fatal(err)
	}
	previous := f.sandboxPages
	empty, err := pager.NextPage(ctx)
	if err != nil || len(empty.Sandboxes) != 0 || empty.NextToken == nil || f.sandboxPages != previous+1 {
		t.Fatal(empty, err, f.sandboxPages)
	}
	next, err := pager.NextPage(ctx)
	if err != nil || len(next.Sandboxes) != 1 || pointerValue(next.Sandboxes[0].SandboxID) != sb.SandboxID || f.sandboxPages != previous+2 {
		t.Fatal(next, err)
	}
	sb2, err := fresh.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: &selected})
	if err != nil || sb2.SandboxID == sb.SandboxID || !slices.Equal(f.selected, []string{"template-3", "template-1"}) {
		t.Fatal(sb2, err)
	}
	if _, err := fresh.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: &selected, Metadata: map[string]string{profileNameMeta: "mine"}}); err == nil || len(f.selected) != 2 {
		t.Fatal("reserved key collided on grouped create", err)
	}
	ordinary, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("base"), Metadata: map[string]string{profileNameMeta: "mine"}})
	if err != nil || ordinary.Result.Sandbox.Metadata[profileNameMeta] != "mine" {
		t.Fatal(ordinary, err)
	}
	// Writable sandbox metadata is not an authoritative template identity.
	obj(f.sandboxes[sb.SandboxID]["metadata"])[profileDefaultMeta] = "unrelated-id"
	got, err = sb.GetInfo(ctx)
	if err != nil || pointerValue(got.TemplateID) != "abx_reports_4_8192" || got.Metadata[profileDefaultMeta] != "unrelated-id" {
		t.Fatal(got, err)
	}
	if _, err := fresh.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "scope", TemplateID: &selected}); err == nil {
		t.Fatal("unverified matching instance entered the filter")
	}
	updated, err := fresh.Template.Update(ctx, UpdateTemplateRequest{TeamID: "scope", TemplateID: selected, RuntimeConfig: Some(TemplateRuntimeUpdateConfig{DiskSize: Some(int32(3072))})})
	if err != nil || updated.Template.TemplateID != "template-1" || pointerValue(updated.RequestID) != "update template-1" {
		t.Fatal(updated, err)
	}
	for _, row := range f.templates {
		if obj(row["runtimeConfig"])["diskSize"] != float64(3072) {
			t.Fatal(row)
		}
	}
	f.templates["template-4"]["status"] = map[string]string{"state": "error"}
	bad, err := fresh.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: selected})
	if err != nil || bad.Template.Profiles[3].Status.State != "error" || bad.Template.Profiles[3].OperationState != "done" {
		t.Fatal(bad, err)
	}
	if _, err = fresh.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: &selected}); err == nil || len(f.selected) != 3 {
		t.Fatal("build error did not block new instance", err)
	}
}

func TestNativeTemplatePartialDeleteAndIndexDelay(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	ctx := context.Background()
	c := f.client(nil)
	receipt, err := c.Template.Create(ctx, nativeCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	id := receipt.Template.TemplateID
	f.fail["delete template-3"] = 409
	f.fail["delete template-4"] = 409
	f.omitTagID = "template-2" // unfiltered list still contains the real member
	_, err = c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: id})
	var partial *TemplateOperationIncomplete
	if !errors.As(err, &partial) || partial.OperationID != "" || partial.TemplateID != id || len(partial.Members) != 4 {
		t.Fatal(err)
	}
	for i, want := range []string{"pending", "done", "failed", "failed"} {
		m := partial.Members[i]
		if m.OperationState != want || m.TemplateID != fmt.Sprintf("template-%d", i+1) {
			t.Fatal(partial.Members)
		}
		if want == "failed" && (m.Error == nil || pointerValue(m.Error.Code) != "TemplateInUse" || pointerValue(m.Error.RequestID) != "rejection") {
			t.Fatal(m)
		}
	}
	if !slices.Equal(f.writes[4:], []string{"delete template-2", "delete template-3", "delete template-4"}) {
		t.Fatal(f.writes)
	}
	fresh := f.client(nil)
	got, err := fresh.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: id})
	if err != nil || got.Template.Management.State != "incomplete" || got.Template.Profiles[1].OperationState != "missing" || got.Template.Profiles[1].TemplateID != "" {
		t.Fatal(got, err)
	}
	// An old ID and a new template bearing the same name cannot authorize a write.
	if _, err = fresh.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "scope", TemplateID: "template-2"}); err == nil {
		t.Fatal("deleted member ID resolved from history")
	}
	replacement := map[string]any{"teamID": "scope", "templateID": "replacement", "name": "abx_reports_2_4096", "runtimeConfig": f.templates[id]["runtimeConfig"]}
	f.templates["replacement"] = replacement
	n := len(f.writes)
	if _, err = fresh.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: id}); !errors.As(err, &partial) || len(f.writes) != n {
		t.Fatal(err, f.writes)
	}
	delete(f.templates, "replacement")
	clear(f.fail)
	_, err = fresh.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: id})
	if err != nil || !slices.Equal(f.writes[n:], []string{"delete template-3", "delete template-4", "delete template-1"}) || len(f.templates) != 0 {
		t.Fatal(err, f.writes)
	}
}

func TestNativeTemplateCreateFailures(t *testing.T) {
	for _, status := range []int{400, 503} {
		f := newTemplateHTTPFixture(t)
		req := nativeCreateRequest()
		f.fail["create abx_reports_2_4096"] = status
		_, err := f.client(nil).Template.Create(context.Background(), req)
		var partial *TemplateOperationIncomplete
		want := "failed"
		if status == 503 {
			want = "unknown"
		}
		if !errors.As(err, &partial) || partial.TemplateID != "template-1" || partial.Members[0].OperationState != "done" || partial.Members[1].OperationState != want || partial.Members[2].OperationState != "pending" || len(f.writes) != 2 {
			t.Fatal(partial, err)
		}
	}
	f := newTemplateHTTPFixture(t)
	c := f.client(nil)
	req := nativeCreateRequest()
	req.ResourceTags = []CreateTemplateResourceTagsItem{{TagKey: Ptr(profileSetTag)}}
	if _, err := c.Template.Create(context.Background(), req); err == nil {
		t.Fatal("reserved tag accepted")
	}
	req.ResourceTags = nil
	for i := 0; i < 19; i++ {
		req.ResourceTags = append(req.ResourceTags, CreateTemplateResourceTagsItem{TagKey: Ptr(fmt.Sprint("k", i)), TagValue: Ptr("v")})
	}
	if _, err := c.Template.Create(context.Background(), req); err == nil || len(f.writes) != 0 {
		t.Fatal("accepted more than 18 user tags", err)
	}
	if _, err := c.Template.GetOperation(context.Background(), GetTemplateOperationRequest{TeamID: "scope", OperationID: "no-op"}); err == nil {
		t.Fatal("nonexistent operation was returned")
	}
}

func TestNativeNameInUseAfterPartialCreate(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client(nil)
	req := nativeCreateRequest()
	f.fail["create abx_reports_2_4096"] = 409
	if _, e := c.Template.Create(context.Background(), req); e == nil {
		t.Fatal("expected first create to stop after default")
	}
	before := len(f.writes)
	clear(f.fail)
	req.RuntimeConfig = Some(TemplateRuntimeConfig{CPU: Ptr(float32(3)), MemorySize: Ptr(int32(6144))})
	if _, e := c.Template.Create(context.Background(), req); e == nil || len(f.writes) != before {
		t.Fatal("reused a public name from a partial existing batch", e, f.writes)
	}
}

func TestNativeLegacyIdentityAndLayer(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client(nil)
	ctx := context.Background()
	f.templates["old-id"] = map[string]any{"templateID": "old-id", "teamID": "scope", "name": "abx_old_2_4096_d", "runtimeConfig": map[string]any{"cpu": 2, "memorySize": 4096, "sandboxConfig": map[string]any{"generation": 2}}}
	if _, e := c.Template.ResolveID(ctx, ResolveTemplateIDRequest{TeamID: "scope", TemplateID: "old-id"}); e == nil {
		t.Fatal("unmarked legacy name authorized resolving the source")
	}
	f.templates["old-id"]["name"] = "plain"
	f.fail["read old-id"] = 403
	if _, e := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateName: Ptr("plain")}); e != nil {
		t.Fatal("ordinary name needs only ListTemplates", e)
	}
	if _, e := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("old-id")}); e != nil {
		t.Fatal("explicit Team key direct-ID launch failed", e)
	}
	if _, e := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("old-id"), CPU: Ptr(float32(2))}); e == nil {
		t.Fatal("no template permission on a size request")
	}
	f.templates["layer"] = map[string]any{"templateID": "layer", "teamID": "scope", "name": "layer", "templateType": "layer"}
	if _, e := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("layer")}); e == nil || len(f.selected) != 2 {
		t.Fatal("Layer cannot be launched", e, f.selected)
	}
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
	for _, err := range []error{syscall.ECONNRESET, io.ErrUnexpectedEOF, &net.DNSError{IsTimeout: true}} {
		if !transientProfileRead(&url.Error{Op: "GET", Err: err}) {
			t.Fatal(err)
		}
	}
}

func TestExplicitStoreCannotMutateNativePhysicalMember(t *testing.T) {
	for _, action := range []string{"update", "delete"} {
		t.Run(action, func(t *testing.T) {
			f := newTemplateHTTPFixture(t)
			ctx := context.Background()
			if _, err := f.client(nil).Template.Create(ctx, nativeCreateRequest()); err != nil {
				t.Fatal(err)
			}
			before := len(f.writes)
			legacy := f.client(f.store)
			var err error
			if action == "delete" {
				_, err = legacy.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "scope", TemplateID: "template-3"})
			} else {
				_, err = legacy.Template.Update(ctx, UpdateTemplateRequest{TeamID: "scope", TemplateID: "template-3", RuntimeConfig: Some(TemplateRuntimeUpdateConfig{DiskSize: Some(int32(3072))})})
			}
			var unsupported *UnsupportedError
			if !errors.As(err, &unsupported) || len(f.writes) != before || len(f.templates) != 4 {
				t.Fatalf("%s: error %v, additional writes %d", action, err, len(f.writes)-before)
			}
		})
	}
}
