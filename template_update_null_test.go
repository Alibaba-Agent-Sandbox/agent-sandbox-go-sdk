package sandbox

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestTemplateUpdateExplicitNulls(t *testing.T) {
	var bodies []map[string]any
	reads := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-acs-action") == "GetTemplate" {
			reads++
			io.WriteString(w, `{"teamID":"team","templateID":"tpl"}`)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || r.Header.Get("x-acs-action") != "UpdateTemplate" {
			t.Errorf("unexpected request %s: %v", r.URL, err)
		}
		bodies = append(bodies, body)
		w.Header().Set("x-acs-request-id", "write-id")
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"code":"InvalidPatch"}`)
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		input UpdateTemplateRequest
		want  string
	}{
		{UpdateTemplateRequest{RuntimeConfig: Null[TemplateRuntimeUpdateConfig](), BuildConfig: Null[TemplateBuildUpdateConfig]()},
			`{"runtimeConfig":null,"buildConfig":null}`},
		{UpdateTemplateRequest{RuntimeConfig: Some(TemplateRuntimeUpdateConfig{}), BuildConfig: Some(TemplateBuildUpdateConfig{})},
			`{"runtimeConfig":{},"buildConfig":{}}`},
		{UpdateTemplateRequest{RuntimeConfig: Some(TemplateRuntimeUpdateConfig{SandboxConfig: &TemplateGenerationConfig{}})},
			`{"runtimeConfig":{"sandboxConfig":{}}}`},
		{UpdateTemplateRequest{RuntimeConfig: Null[TemplateRuntimeUpdateConfig](), BuildConfig: Some(TemplateBuildUpdateConfig{InstallStorageClients: Some(false)})},
			`{"runtimeConfig":null,"buildConfig":{"installStorageClients":false}}`},
		{UpdateTemplateRequest{RuntimeConfig: Some(TemplateRuntimeUpdateConfig{CPU: Null[float64](), MemorySize: Null[int32](),
			EgressVPCConfig: Null[PublicUpdateTemplateVPCConfig](), LogConfig: Some(PublicUpdateTemplateLogConfig{Project: Null[string]()}), AllowInternetAccess: Some(false)})},
			`{"runtimeConfig":{"cpu":null,"memorySize":null,"vpcConfig":null,"logConfig":{"project":null},"internetAccess":false}}`},
		{UpdateTemplateRequest{BuildConfig: Some(TemplateBuildUpdateConfig{Steps: Null[[]TemplateBuildStep](),
			RegistryConfig: Null[PublicUpdateTemplateRegistryConfig](), InstallStorageClients: Null[bool]()})},
			`{"runtimeConfig":{"sandboxConfig":{"steps":null,"registryConfig":null}},"buildConfig":{"installStorageClients":null}}`},
		{UpdateTemplateRequest{BuildConfig: Some(TemplateBuildUpdateConfig{
			RegistryConfig: Some(PublicUpdateTemplateRegistryConfig{AuthConfig: Some(PublicUpdateTemplateRegistryAuthConfig{Password: Null[string]()})}),
			NetworkConfig:  Null[PublicUpdateTemplateBuildNetworkConfig]()})},
			`{"runtimeConfig":{"sandboxConfig":{"registryConfig":{"authConfig":{"password":null},"networkConfig":null}}}}`},
		{UpdateTemplateRequest{RuntimeConfig: Null[TemplateRuntimeUpdateConfig](), BuildConfig: Some(TemplateBuildUpdateConfig{Steps: Null[[]TemplateBuildStep]()})}, ""},
		{UpdateTemplateRequest{BuildConfig: Some(TemplateBuildUpdateConfig{RegistryConfig: Null[PublicUpdateTemplateRegistryConfig](), NetworkConfig: Null[PublicUpdateTemplateBuildNetworkConfig]()})}, ""},
	} {
		tc.input.TeamID, tc.input.TemplateID = "team", "tpl"
		before := len(bodies)
		_, err = client.Template.Update(t.Context(), tc.input)
		if tc.want == "" {
			var conflict *UnsupportedError
			if !errors.As(err, &conflict) || reads != before || len(bodies) != before {
				t.Errorf("conflicting null sent: %v", err)
			}
			continue
		}
		var want map[string]any
		if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
			t.Fatal(err)
		}
		var refusal *APIError
		if !errors.As(err, &refusal) || refusal.Code != "InvalidPatch" || refusal.RequestID != "write-id" ||
			reads != before+1 || len(bodies) != before+1 || !reflect.DeepEqual(bodies[before], want) {
			t.Errorf("expected %s, got %v, error %v", tc.want, bodies[before:], err)
		}
	}
}
