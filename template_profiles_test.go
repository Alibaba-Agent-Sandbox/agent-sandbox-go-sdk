package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestTemplateProfilePlan(t *testing.T) {
	sizes, err := creationSizes("foo_bar", TemplateSize{4, 8192}, `[{"cpu":4.0,"memory_size":12288},{"cpu":2,"memory_size":4096},{"cpu":4,"memory_size":8192},{"cpu":2,"memory_size":4096}]`)
	want := []TemplateSize{{4, 8192}, {2, 4096}, {4, 12288}}
	if err != nil || !reflect.DeepEqual(sizes, want) {
		t.Fatal(sizes, err)
	}
	if name := profileName("x", TemplateSize{134217728, 2048}, true); name != "abx_x_134217728_2048_d" {
		t.Fatal("rounded integer in cloud name", name)
	}
	if _, err := creationSizes("x", TemplateSize{CPU: float32(math.Exp2(63)), MemorySize: 2048}, ""); err == nil {
		t.Fatal("accepted a CPU beyond the common registry type")
	}
	for i, size := range sizes {
		name := profileName("foo_bar", size, i == 0)
		if strings.HasSuffix(name, "_d") != (i == 0) {
			t.Fatal(name)
		}
	}
	for config, want := range map[string][]TemplateSize{
		"":   {{2, 4096}, {4, 8192}, {8, 16384}},
		"[]": {{2, 4096}},
	} {
		got, err := creationSizes("reports", TemplateSize{2, 4096}, config)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatal(got, err)
		}
	}
	for _, bad := range []string{" ", "profiles.json", `[{"cpu":2,"cpu":4,"memory_size":8192}]`, `null`, "{}", `[{"cpu":false,"memory_size":2048}]`, `[{"cpu":4.00000001,"memory_size":2048}]`, `[{"cpu":16777217,"memory_size":2048}]`, `[{"cpu":4,"memory_size":2048.0}]`,
		`[{"cpu":2,"memory_size":0}]`, `[{"cpu":4,"memory_size":4096,"extra":1}]`, `[{"CPU":4,"memory_size":4096}]`} {
		if _, err := creationSizes("reports", TemplateSize{2, 4096}, bad); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestProfileNameAndTagLimitsAreDecidedByPOP(t *testing.T) {
	f := newTemplateHTTPFixture(t)
	c := f.client()
	var sizes []TemplateSize
	for mb := int32(1024); mb < 1042; mb++ {
		sizes = append(sizes, TemplateSize{CPU: 2, MemorySize: mb})
	}
	config, err := json.Marshal(sizes)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(templateProfilesEnv, string(config))
	req := nativeCreateRequest()
	req.Name = "_group.实验_" + strings.Repeat("x", 37) + "_1_2048_d"
	for i := 0; i < 18; i++ {
		req.ResourceTags = append(req.ResourceTags, CreateTemplateResourceTagsItem{TagKey: Ptr(fmt.Sprintf("k%d", i)), TagValue: Ptr("v")})
	}
	result, err := c.Template.Create(t.Context(), req)
	if err != nil || len(result.Template.Profiles) != 19 {
		t.Fatal(result, err)
	}
	raw := f.templates[result.Template.TemplateID]
	tags := raw["resourceTags"].([]map[string]any)
	if raw["name"] != "abx_"+req.Name+"_1_2048_d" || len(tags) != 21 || len(stringField(tags[20], "tagValue")) <= 128 {
		t.Fatal(raw)
	}
	read, err := c.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "scope", TemplateID: result.Template.Profiles[18].TemplateID})
	if err != nil || pointerValue(read.Template.Name) != req.Name || len(read.Template.Profiles) != 19 || len(read.Template.ResourceTags) != 19 {
		t.Fatal(read, err)
	}
	page, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "scope"})
	if err != nil || len(page.Templates) != 1 || pointerValue(page.Templates[0].Name) != req.Name {
		t.Fatal(page, err)
	}
	req.Name += "x"
	f.fail["create abx_"+req.Name+"_1_2048_d"] = 400
	_, err = c.Template.Create(t.Context(), req)
	var service *APIError
	if !errors.As(err, &service) || service.StatusCode != 400 || service.RequestID != "rejection" {
		t.Fatal(err)
	}
}

func TestTemplateTypeIsForwardedWithoutProfileSelection(t *testing.T) {
	for _, kind := range []string{"future", ""} {
		f := newTemplateHTTPFixture(t)
		c := f.client()
		req := nativeCreateRequest()
		req.TemplateType = Ptr(kind)
		result, err := c.Template.Create(t.Context(), req)
		if err != nil || len(result.Template.Profiles) != 0 || f.listCalls != 0 || len(f.writes) != 1 {
			t.Fatal(result, err, f.writes)
		}
		row := f.templates[result.Template.TemplateID]
		rt := obj(row["runtimeConfig"])
		sandbox := obj(rt["sandboxConfig"])
		if row["name"] != req.Name || row["templateType"] != kind || rt["cpu"] != float64(1) || rt["memorySize"] != float64(2048) ||
			sandbox["image"] != req.BuildConfig.Image || sandbox["generation"] != nil {
			t.Fatal(row)
		}
		f.fail["create "+req.Name] = 400
		_, err = c.Template.Create(t.Context(), req)
		var service *APIError
		if !errors.As(err, &service) || service.StatusCode != 400 || service.RequestID != "rejection" {
			t.Fatal(err)
		}
	}
}

func TestSelectTemplateProfile(t *testing.T) {
	ps := []TemplateProfile{{TemplateSize: TemplateSize{1, 2048}, TemplateID: "t1"}, {TemplateSize: TemplateSize{4, 8192}, TemplateID: "t4"}, {TemplateSize: TemplateSize{4, 12288}, TemplateID: "t4-more"}}
	for _, tc := range []struct {
		size    TemplateSize
		id      string
		errText string
	}{
		{TemplateSize{1, 2048}, "t1", ""}, {TemplateSize{4, 8192}, "t4", ""}, {TemplateSize{4, 12288}, "t4-more", ""},
		{TemplateSize{8, 8192}, "", "CPU=8, MemorySize=8192"},
	} {
		index, err := templateProfileIndex(ps, float64(tc.size.CPU), tc.size.MemorySize)
		if tc.errText == "" && (err != nil || ps[index].TemplateID != tc.id) || tc.errText != "" && (err == nil || !strings.Contains(err.Error(), tc.errText)) {
			t.Fatal(index, err)
		}
	}
}

func TestSingleTemplateSizeSelectionUsesReadBeforeOneLaunch(t *testing.T) {
	var calls []string
	customerCPU := 4.0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		switch r.Header.Get("x-acs-action") {
		case "GetTemplate":
			if r.URL.Query().Get("teamID") != "scope" || !strings.HasSuffix(r.URL.Path, "/single") {
				t.Errorf("incorrect template scope or ID: %s", r.URL)
			}
			fmt.Fprintf(w, `{"templateID":"single","teamID":"scope","name":"one","runtimeConfig":{"cpu":%g,"memorySize":8192,"sandboxConfig":{"generation":2}}}`, customerCPU)
		default:
			if r.Method != "POST" || r.URL.Path != "/sandboxes" {
				t.Fatalf("unexpected call %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if !reflect.DeepEqual(body, map[string]any{"templateID": "single", "secure": true}) {
				t.Errorf("unexpected template launch request: %v", body)
			}
			w.WriteHeader(201)
			fmt.Fprint(w, `{"sandboxID":"instance","templateID":"single","teamID":"scope","envdVersion":"0.6.1","envdAccessToken":"sample","domain":"cn-test.e2b.fc.aliyuncs.com"}`)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "scope", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	req := CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("single"), CPU: Ptr(float64(4)), MemorySize: Ptr(int32(8192))}
	sb, err := c.Sandbox.Create(ctx, req)
	if err != nil || sb == nil || sb.SandboxID != "instance" || len(calls) != 2 {
		t.Fatalf("matched size: %v; calls %v", err, calls)
	}
	req.MemorySize = Ptr(int32(4096))
	if _, err := c.Sandbox.Create(ctx, req); err == nil || !strings.Contains(err.Error(), "4/8192") || len(calls) != 3 {
		t.Fatalf("mismatching size: %v; calls %v", err, calls)
	}
	req.TemplateID = nil
	req.SnapshotName = Ptr("Team/saved")
	if _, err := c.Sandbox.Create(ctx, req); err == nil || !strings.Contains(err.Error(), "snapshot") || len(calls) != 3 {
		t.Fatalf("snapshot selection: %v; calls %v", err, calls)
	}
	req = CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("single"), MemorySize: Ptr(int32(8192))}
	for _, cpu := range []float64{0.5, 0.1, 0.50000001, 16777217, -1, 0} {
		customerCPU = cpu
		req.CPU = Ptr(cpu)
		before := len(calls)
		if sb, err := c.Sandbox.Create(ctx, req); err != nil || sb.SandboxID != "instance" || len(calls) != before+2 {
			t.Fatalf("matched %v: %v, calls %v", cpu, err, calls)
		}
	}
	customerCPU = 0.50000001
	req.CPU = Ptr(float64(0.5))
	before := len(calls)
	if _, err := c.Sandbox.Create(ctx, req); err == nil || len(calls) != before+1 {
		t.Fatalf("nearby CPU must not match: %v, calls %v", err, calls)
	}
	customerCPU = 16777217
	req = CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("single"), CPU: Ptr(float64(16777216)), MemorySize: Ptr(int32(8192))}
	if _, err := c.Sandbox.Create(ctx, req); err == nil || len(calls) != before+2 {
		t.Fatalf("a different returned CPU must never select the template: %v, calls %v", err, calls)
	}
}

func TestSandboxCreateRejectsInvalidSizeBeforeAnyRequest(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		http.Error(w, "unexpected request", http.StatusBadRequest)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		req     CreateSandboxRequest
		message string
	}{
		{CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("single"), CPU: Ptr(float64(4))}, "together"},
		{CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("single"), MemorySize: Ptr(int32(8192))}, "together"},
		{CreateSandboxRequest{TeamID: "scope", TemplateName: Ptr("reports"), CPU: Ptr(float64(4))}, "together"},
		{CreateSandboxRequest{TeamID: "scope", SnapshotName: Ptr("Team/saved"), MemorySize: Ptr(int32(8192))}, "together"},
	} {
		if _, err := c.Sandbox.Create(t.Context(), tc.req); err == nil || !strings.Contains(err.Error(), tc.message) || calls != 0 {
			t.Fatalf("expected %q; got %v; calls %d", tc.message, err, calls)
		}
	}
}
