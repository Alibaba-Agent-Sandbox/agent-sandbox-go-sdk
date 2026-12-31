package sandbox

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestTemplateCreateBuildPresence(t *testing.T) {
	var wire map[string]any
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&wire); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"templateID": "tpl"})
	}))
	defer service.Close()
	c, err := NewClient(Config{Endpoint: service.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name           string
		input          TemplateBuildConfig
		actions, image any
	}{
		{"omitted", TemplateBuildConfig{}, nil, nil},
		{"empty", EmptyTemplateBuildConfig(), map[string]any{}, nil},
		{"source", TemplateBuildConfig{Image: "src"}, nil, "src"},
		{"empty-image", TemplateBuildConfig{}.WithImage(""), nil, ""},
		{"omitted-flags", TemplateBuildConfig{Copy: &TemplateImageCopyConfig{}, EnvdInject: &TemplateEnvdInjectCreateConfig{}}, map[string]any{"copy": map[string]any{}, "envdInject": map[string]any{}}, nil},
		{"disabled-copy", TemplateBuildConfig{Copy: &TemplateImageCopyConfig{Enabled: Ptr(false)}}, map[string]any{"copy": map[string]any{"enabled": false}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wire = nil
			req := CreateTemplateRequest{Name: "demo", BuildConfig: tc.input}
			payload, err := json.Marshal(req)
			if err != nil {
				t.Fatal(err)
			}
			// JSON configuration and a typed Go call preserve the same choices.
			var received CreateTemplateRequest
			if err := json.Unmarshal(payload, &received); err != nil {
				t.Fatal(err)
			}
			for _, actual := range []CreateTemplateRequest{req, received} {
				wire = nil
				if _, err := c.Template.Create(t.Context(), actual); err != nil {
					t.Fatal(err)
				}
				source := obj(obj(wire["runtimeConfig"])["sandboxConfig"])
				_, hasGeneration := source["generation"]
				_, hasRuntime := wire["runtimeConfig"]
				actions, hasActions := wire["buildConfig"]
				image, hasImage := source["image"]
				if hasGeneration || hasRuntime != (tc.image != nil) || hasImage != (tc.image != nil) || !reflect.DeepEqual(image, tc.image) || hasActions != (tc.actions != nil) || !reflect.DeepEqual(actions, tc.actions) {
					t.Errorf("unexpected request for %s: %#v", tc.name, wire)
				}
			}
		})
	}
	for _, raw := range []string{`{"image":null}`, `null`} {
		var build TemplateBuildConfig
		if json.Unmarshal([]byte(raw), &build) == nil {
			t.Error("invalid create config accepted", raw)
		}
	}
}

func TestTemplateBuildStepTypePresence(t *testing.T) {
	for _, raw := range []string{`{}`, `{"type":""}`, `{"type":"NEW"}`} {
		var step TemplateBuildStep
		if err := json.Unmarshal([]byte(raw), &step); err != nil {
			t.Fatal(err)
		}
		if payload, err := json.Marshal(step); err != nil || string(payload) != raw {
			t.Errorf("step %s became %s, error %v", raw, payload, err)
		}
	}
	for _, raw := range []string{`{"type":null}`, `{"type":42}`} {
		var step TemplateBuildStep
		if json.Unmarshal([]byte(raw), &step) == nil {
			t.Error("non-string type accepted", raw)
		}
	}
}

func TestTemplateBuildCombinationsReachService(t *testing.T) {
	var writes []map[string]any
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("x-acs-action") == "GetTemplate" {
			json.NewEncoder(w).Encode(map[string]string{"templateID": "tpl", "teamID": "team", "name": "demo"})
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		writes = append(writes, body)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"code": "BuildRejected", "requestId": "regional", "message": "service rejected the build"})
	}))
	defer service.Close()
	c, err := NewClient(Config{Endpoint: service.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	check := func(err error) {
		t.Helper()
		var serviceErr *APIError
		if !errors.As(err, &serviceErr) || serviceErr.Code != "BuildRejected" || serviceErr.RequestID != "regional" {
			t.Fatal("lost the builder's response", err)
		}
	}
	steps := []TemplateBuildStep{
		{Type: Ptr("ENV"), Args: []string{"odd\x00arg"}},
		{Type: Ptr("RUN"), Args: []string{"run", "user:group"}},
		{}, {Type: Ptr("RUN")}, {Args: []string{}},
		{Type: Ptr("COPY"), Args: []string{"src", "dest"}},
		{Type: Ptr("")},
	}
	longCommand := strings.Repeat("x", 17*1024)
	create := TemplateBuildConfig{OSType: Ptr("android-36-osworld"), Steps: steps, StartCommand: &longCommand, InstallStorageClients: Ptr(true), EnvdInject: &TemplateEnvdInjectCreateConfig{Enabled: Ptr(false)}, Copy: &TemplateImageCopyConfig{Enabled: Ptr(true), Image: Ptr("dest")}}
	for _, kind := range []string{"default", "layer"} {
		_, err := c.Template.Create(t.Context(), CreateTemplateRequest{TeamID: Ptr("team"), Name: "demo", TemplateType: &kind, BuildConfig: create})
		check(err)
	}
	_, err = c.Template.Update(t.Context(), UpdateTemplateRequest{TeamID: "team", TemplateID: "tpl", BuildConfig: Some(TemplateBuildUpdateConfig{StartCommand: Some(longCommand), Steps: Some(steps), Copy: &TemplateImageCopyUpdateConfig{}})})
	check(err)
	if len(writes) != 3 {
		t.Fatal("unexpected number of cloud writes", len(writes))
	}
	for i, body := range writes {
		image := obj(obj(body["runtimeConfig"])["sandboxConfig"])
		wireSteps := image["steps"].([]any)
		if image["startCommand"] != longCommand || len(wireSteps) != 7 || obj(wireSteps[0])["args"].([]any)[0] != "odd\x00arg" || obj(wireSteps[1])["args"].([]any)[1] != "user:group" {
			t.Fatal("build arguments were modified")
		}
		if !reflect.DeepEqual(wireSteps[2:], []any{map[string]any{}, map[string]any{"type": "RUN"}, map[string]any{"args": []any{}}, map[string]any{"type": "COPY", "args": []any{"src", "dest"}}, map[string]any{"type": ""}}) {
			t.Fatal("missing and empty step fields were changed")
		}
		actions := obj(body["buildConfig"])
		if i == 2 {
			if !reflect.DeepEqual(actions, map[string]any{"copy": map[string]any{}}) {
				t.Fatal("empty update block lost")
			}
		} else if actions["installStorageClients"] != true || obj(actions["envdInject"])["enabled"] != false || obj(actions["copy"])["image"] != "dest" {
			t.Fatal("build actions were modified")
		}
	}
}

func TestTemplateCreateForwardsSuppliedACRInstanceID(t *testing.T) {
	var ids []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		value, ok := obj(obj(body["runtimeConfig"])["sandboxConfig"])["acrInstanceId"].(string)
		if !ok {
			t.Error("supplied ACR ID was missing")
		}
		ids = append(ids, value)
		_, _ = w.Write([]byte(`{"templateID":"tpl"}`))
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", "  ", " source "} {
		_, err = c.Template.Create(t.Context(), CreateTemplateRequest{Name: "fixture", BuildConfig: TemplateBuildConfig{Image: "img", RegistryType: Ptr("acree"), ACRInstanceID: &id}})
		if err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(ids, []string{"", "  ", " source "}) {
		t.Fatalf("ACR input changed on the wire: %q", ids)
	}
}
