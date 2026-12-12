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
			updated, err := c.Template.Update(t.Context(), UpdateTemplateRequest{TeamID: "t", TemplateID: "tpl", PhysicalOnly: true, RuntimeConfig: Some(input.update)})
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

func TestRegionalRuntimeCPUHonorsFloatRangeAndMultiSizeIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s", r.URL)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, cpu := range []float64{math.Nextafter(math.MaxFloat32, math.Inf(1)), -2.0 * math.MaxFloat32} {
		var invalid *ControlValidationError
		_, err = c.Template.Create(t.Context(), CreateTemplateRequest{Name: "fixture", RuntimeConfig: Some(TemplateRuntimeConfig{CPU: &cpu})})
		if !errors.As(err, &invalid) {
			t.Fatalf("out-of-range create value %v: %v", cpu, err)
		}
		_, err = c.Template.Update(t.Context(), UpdateTemplateRequest{TeamID: "t", TemplateID: "tpl", PhysicalOnly: true, RuntimeConfig: Some(TemplateRuntimeUpdateConfig{CPU: Some(cpu)})})
		if !errors.As(err, &invalid) {
			t.Fatalf("out-of-range update value %v: %v", cpu, err)
		}
	}
	for _, cpu := range []float64{0.1, 2.5, 16777217} {
		_, err = c.Template.Create(t.Context(), CreateTemplateRequest{
			TeamID: Ptr("t"), Name: "fixture", RuntimeConfig: Some(TemplateRuntimeConfig{CPU: &cpu, MemorySize: Ptr(int32(2048))}),
		})
		if err == nil {
			t.Fatalf("accepted multi-size CPU %v", cpu)
		}
	}
}
