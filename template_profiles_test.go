package sandbox

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTemplateProfilePlan(t *testing.T) {
	f := filepath.Join(t.TempDir(), "profiles.json")
	if err := os.WriteFile(f, []byte(`[{"cpu":4.0,"memory_size":12288},{"cpu":2,"memory_size":4096}]`), 0600); err != nil {
		t.Fatal(err)
	}
	sizes, err := creationSizes("foo_bar", TemplateSize{4, 8192}, f)
	want := []TemplateSize{{4, 8192}, {2, 4096}, {4, 12288}, {8, 16384}}
	if err != nil || !reflect.DeepEqual(sizes, want) {
		t.Fatal(sizes, err)
	}
	if name, err := profileName("x", TemplateSize{134217728, 2048}, true); err != nil || name != "abx_x_134217728_2048_d" {
		t.Fatal("rounded integer in cloud name", name, err)
	}
	if _, err := creationSizes("x", TemplateSize{CPU: float32(math.Exp2(63)), MemorySize: 2048}, ""); err == nil {
		t.Fatal("accepted a CPU beyond the common registry type")
	}
	for i, size := range sizes {
		name, err := profileName("foo_bar", size, i == 0)
		if err != nil || strings.HasSuffix(name, "_d") != (i == 0) {
			t.Fatal(name, err)
		}
	}
	for _, bad := range []string{`[{"cpu":2,"cpu":4,"memory_size":8192}]`, `null`, "{}", `[{"cpu":false,"memory_size":2048}]`, `[{"cpu":4.00000001,"memory_size":2048}]`, `[{"cpu":16777217,"memory_size":2048}]`, `[{"cpu":4,"memory_size":2048.0}]`,
		`[{"cpu":2,"memory_size":0}]`, `[{"cpu":4,"memory_size":4096,"extra":1}]`, `[{"CPU":4,"memory_size":4096}]`} {
		if err := os.WriteFile(f, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := creationSizes("reports", TemplateSize{2, 4096}, f); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	if _, err := creationSizes(strings.Repeat("x", 29), TemplateSize{2, 4096}, ""); err == nil {
		t.Fatal("one or more physical names exceed 36 characters")
	}
}

func TestSelectTemplateProfile(t *testing.T) {
	ps := []TemplateProfile{{TemplateSize: TemplateSize{1, 2048}, TemplateID: "t1"}, {TemplateSize: TemplateSize{4, 8192}, TemplateID: "t4"}, {TemplateSize: TemplateSize{4, 12288}, TemplateID: "t4-more"}}
	for _, tc := range []struct {
		cpu     *float32
		memory  *int32
		id      string
		errText string
	}{
		{nil, nil, "t1", ""}, {nil, Ptr(int32(12288)), "t4-more", ""}, {Ptr(float32(4)), Ptr(int32(8192)), "t4", ""},
		{Ptr(float32(4)), nil, "", "4/8192, 4/12288"}, {Ptr(float32(8)), nil, "", "CPU=8"},
		{Ptr(float32(math.Inf(1))), nil, "", "whole number"}, {Ptr(float32(2.5)), nil, "", "whole number"},
		{nil, Ptr(int32(-1)), "", "positive integer"},
	} {
		p, err := selectTemplateProfile(ps, tc.cpu, tc.memory)
		if tc.errText == "" && (err != nil || p.TemplateID != tc.id) || tc.errText != "" && (err == nil || !strings.Contains(err.Error(), tc.errText)) {
			t.Fatal(p, err)
		}
	}
}

func TestSingleTemplateSizeSelectionUsesReadBeforeOneLaunch(t *testing.T) {
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		switch r.Header.Get("x-acs-action") {
		case "GetTemplate":
			if r.URL.Query().Get("teamID") != "scope" || !strings.HasSuffix(r.URL.Path, "/single") {
				t.Errorf("incorrect template scope or ID: %s", r.URL)
			}
			fmt.Fprint(w, `{"templateID":"single","teamID":"scope","name":"one","runtimeConfig":{"cpu":4,"memorySize":8192,"sandboxConfig":{"generation":2}}}`)
		default:
			if r.Method != "POST" || r.URL.Path != "/sandboxes" {
				t.Fatalf("unexpected call %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if !reflect.DeepEqual(body, map[string]any{"templateID": "single", "secure": true, "metadata": map[string]any{profileDefaultMeta: "single", profilePhysicalMeta: "single", profileNameMeta: "one"}}) {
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
	req := CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("single"), CPU: Ptr(float32(4)), MemorySize: Ptr(int32(8192))}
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
}
