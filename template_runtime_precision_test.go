package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestOrdinaryTemplateWritesKeepRegionalRuntimeNumbers(t *testing.T) {
	for _, input := range []struct {
		name   string
		config TemplateRuntimeConfig
		update TemplateRuntimeUpdateConfig
		wire   string
		number string
	}{
		{"fraction", TemplateRuntimeConfig{CPU: Ptr(0.1)}, TemplateRuntimeUpdateConfig{CPU: Some(0.1)}, "cpu", "0.1"},
		{"half-core", TemplateRuntimeConfig{CPU: Ptr(2.5)}, TemplateRuntimeUpdateConfig{CPU: Some(2.5)}, "cpu", "2.5"},
		{"exact-integer", TemplateRuntimeConfig{CPU: Ptr(16777217.0)}, TemplateRuntimeUpdateConfig{CPU: Some(16777217.0)}, "cpu", "16777217"},
		{"zero-memory", TemplateRuntimeConfig{MemorySize: Ptr(int32(0))}, TemplateRuntimeUpdateConfig{MemorySize: Some(int32(0))}, "memorySize", "0"},
		{"negative-disk", TemplateRuntimeConfig{DiskSize: Ptr(int32(-1))}, TemplateRuntimeUpdateConfig{DiskSize: Some(int32(-1))}, "diskSize", "-1"},
	} {
		t.Run(input.name, func(t *testing.T) {
			writes := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("X-Acs-Action") == "GetTemplate" {
					fmt.Fprint(w, `{"teamID":"t","templateID":"tpl"}`)
					return
				}
				writes++
				var body struct {
					RuntimeConfig map[string]json.RawMessage `json:"runtimeConfig"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || string(body.RuntimeConfig[input.wire]) != input.number {
					t.Errorf("got %s for %s, error %v", body.RuntimeConfig[input.wire], input.wire, err)
				}
				w.Header().Set("x-acs-request-id", "runtime-write")
				fmt.Fprint(w, `{"templateID":"tpl"}`)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			created, err := c.Template.Create(t.Context(), CreateTemplateRequest{Name: "fixture", RuntimeConfig: Some(input.config)})
			if err != nil || created.ResponseMetadata.RequestID != "runtime-write" {
				t.Fatal(created, err)
			}
			updated, err := c.Template.Update(t.Context(), UpdateTemplateRequest{TeamID: "t", TemplateID: "tpl", RuntimeConfig: Some(input.update)})
			if err != nil || updated.ResponseMetadata.RequestID != "runtime-write" || writes != 2 {
				t.Fatal(updated, err, writes)
			}
		})
	}
}

func TestTemplateAndSnapshotReadsPreserveRegionalCPU(t *testing.T) {
	for _, cpu := range []float64{0.1, 2.5, 16777217} {
		t.Run(strconv.FormatFloat(cpu, 'g', -1, 64), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				action := r.Header.Get("x-acs-action")
				w.Header().Set("x-acs-request-id", action)
				template := map[string]any{"templateID": "tpl", "teamID": "t", "runtimeConfig": map[string]any{"cpu": cpu}}
				snapshot := map[string]any{"snapshotID": "snap", "teamID": "t", "cpuCount": cpu}
				encoder := json.NewEncoder(w)
				switch action {
				case "GetTemplate":
					encoder.Encode(template)
				case "ListTemplates":
					encoder.Encode(map[string]any{"templates": []any{template}})
				case "GetSnapshot":
					encoder.Encode(map[string]any{"snapshot": snapshot})
				case "ListSnapshots":
					encoder.Encode(map[string]any{"snapshots": []any{snapshot}})
				default:
					t.Errorf("unexpected action %s", action)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			template, err := c.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "t", TemplateID: "tpl"})
			if err != nil || template.Template.RuntimeConfig == nil || pointerValue(template.Template.RuntimeConfig.CPU) != cpu || template.ResponseMetadata.RequestID != "GetTemplate" {
				t.Fatal(template, err)
			}
			templates, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "t"})
			if err != nil || len(templates.Templates) != 1 || templates.Templates[0].RuntimeConfig == nil ||
				pointerValue(templates.Templates[0].RuntimeConfig.CPU) != cpu || templates.ResponseMetadata.RequestID != "ListTemplates" {
				t.Fatal(templates, err)
			}
			snapshot, err := c.Snapshot.GetInfo(t.Context(), GetSnapshotRequest{TeamID: "t", SnapshotID: "snap"})
			if err != nil || pointerValue(snapshot.Snapshot.CPUCount) != cpu || snapshot.ResponseMetadata.RequestID != "GetSnapshot" {
				t.Fatal(snapshot, err)
			}
			snapshots, err := c.Snapshot.List(t.Context(), ListSnapshotsRequest{TeamID: Ptr("t")})
			if err != nil || len(snapshots.Snapshots) != 1 || pointerValue(snapshots.Snapshots[0].CPUCount) != cpu || snapshots.ResponseMetadata.RequestID != "ListSnapshots" {
				t.Fatal(snapshots, err)
			}
		})
	}
}

func TestTemplateSizeWithDefaultTeam(t *testing.T) {
	t.Setenv(templateProfilesEnv, `[{"cpu":4,"memory_size":8192}]`)
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || r.Header.Get("X-Acs-Action") != "CreateTemplate" || body["name"] != "ordinary" || keyPresent(body, "teamID") || keyPresent(body, "resourceTags") || obj(body["runtimeConfig"])["cpu"] != 2.0 || obj(body["runtimeConfig"])["memorySize"] != 4096.0 {
			t.Error("unexpected default team request", body, err)
		}
		fmt.Fprint(w, `{"templateID":"fixed"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	result, err := c.Template.Create(t.Context(), CreateTemplateRequest{Name: "ordinary", RuntimeConfig: Some(TemplateRuntimeConfig{CPU: Ptr(2.0), MemorySize: Ptr(int32(4096))})})
	if err != nil || result.Template.TemplateID != "fixed" || calls != 1 {
		t.Fatal(err, calls)
	}
}

func TestTemplateSizesReachTheServiceUnchanged(t *testing.T) {
	t.Setenv(templateProfilesEnv, "[]")
	for _, size := range []struct {
		cpu    float64
		memory int32
	}{
		{0.5, 2048}, {0.1, 2048}, {0, 2048}, {-2, 1024}, {1, 0}, {1, -1}, {16777217, 2048},
		{math.Nextafter(math.MaxFloat32, math.Inf(1)), 2048}, {-2 * math.MaxFloat32, 2048},
	} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			var actions []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				action := r.Header.Get("X-Acs-Action")
				actions = append(actions, action)
				if action == "GetTemplate" {
					fmt.Fprint(w, `{"teamID":"t","templateID":"tpl"}`)
					return
				}
				var body struct {
					Name          string
					ResourceTags  []any
					RuntimeConfig struct {
						CPU        *float64
						MemorySize *int32
					}
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil ||
					body.RuntimeConfig.CPU == nil || *body.RuntimeConfig.CPU != size.cpu ||
					body.RuntimeConfig.MemorySize == nil || *body.RuntimeConfig.MemorySize != size.memory ||
					(action == "CreateTemplate" && (body.Name != "fixture" || body.ResourceTags != nil)) {
					t.Errorf("unexpected %s payload: %+v (%v)", action, body, err)
				}
				w.Header().Set("X-Acs-Request-Id", "size-error")
				w.WriteHeader(400)
				fmt.Fprint(w, `{"Code":"InvalidParameter"}`)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			_, createErr := c.Template.Create(t.Context(), CreateTemplateRequest{TeamID: Ptr("t"), Name: "fixture",
				RuntimeConfig: Some(TemplateRuntimeConfig{CPU: &size.cpu, MemorySize: &size.memory})})
			_, updateErr := c.Template.Update(t.Context(), UpdateTemplateRequest{TeamID: "t", TemplateID: "tpl",
				RuntimeConfig: Some(TemplateRuntimeUpdateConfig{CPU: Some(size.cpu), MemorySize: Some(size.memory)})})
			for _, err := range []error{createErr, updateErr} {
				var api *APIError
				if !errors.As(err, &api) || api.StatusCode != 400 || api.RequestID != "size-error" || api.Code != "InvalidParameter" {
					t.Fatalf("service error lost: %v", err)
				}
			}
			if fmt.Sprint(actions) != "[CreateTemplate GetTemplate UpdateTemplate]" {
				t.Fatal(actions)
			}
		})
	}
}
