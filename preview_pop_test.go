package sandbox

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/native"
	"github.com/aliyun/credentials-go/credentials"
)

// Local contract cases compiled from independently maintained Python SDK
// fixtures. The expected native route and receipt do not use the Go renderer.
//
//go:embed internal/native/testdata/routes.json
var previewRouteCases []byte

type nativeExample struct {
	Service, Method, Action, Verb, Path string
	Args                                json.RawMessage
	Query                               map[string]string
	Body                                any
	Status                              int
	Payload                             map[string]any
	Expect                              map[string]any
}

type exampleRAM struct{}

func (exampleRAM) GetCredential() (*credentials.CredentialModel, error) {
	return &credentials.CredentialModel{AccessKeyId: Ptr("unit-id"), AccessKeySecret: Ptr("unit-secret")}, nil
}

func readPOPExamples(t *testing.T) []nativeExample {
	t.Helper()
	var examples []nativeExample
	if err := json.Unmarshal(previewRouteCases, &examples); err != nil {
		t.Fatal(err)
	}
	remaining := make(map[string]bool)
	for action := range controlRoutes {
		if op, ok := native.Lookup(action); ok {
			remaining[op.Action] = true
		}
	}
	for _, ex := range examples {
		if !remaining[ex.Action] {
			t.Fatalf("unknown or duplicate native example %s", ex.Action)
		}
		delete(remaining, ex.Action)
	}
	if len(remaining) != 0 {
		t.Fatalf("no native examples for %v", remaining)
	}
	return examples
}

func TestPreviewNativePublicMethods(t *testing.T) {
	examples := readPOPExamples(t)
	byAction := map[string]nativeExample{}
	for _, ex := range examples {
		byAction[ex.Action] = ex
	}
	for _, ex := range examples {
		t.Run(ex.Service+"."+ex.Method, func(t *testing.T) {
			calls := []nativeExample{}
			switch ex.Action {
			case "UpdateApiKey", "ResetApiKey", "DeleteApiKey":
				calls = append(calls, byAction["DescribeApiKey"])
			case "UpdateTemplate", "DeleteTemplate":
				calls = append(calls, byAction["GetTemplate"])
			}
			calls = append(calls, ex)
			for _, deny := range []bool{false, true} {
				name := "success"
				if deny {
					name = "service-denied"
				}
				t.Run(name, func(t *testing.T) {
					count := 0
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if count >= len(calls) {
							t.Error("unexpected additional HTTP call")
							w.WriteHeader(500)
							return
						}
						want := calls[count]
						count++
						if r.Method != want.Verb || r.URL.EscapedPath() != want.Path || r.Header.Get("x-acs-action") != want.Action || r.Header.Get("x-acs-version") != "2026-08-20" || !strings.HasPrefix(r.Header.Get("Authorization"), "ACS3-HMAC-SHA256 ") {
							t.Errorf("incorrect signed request for %s: %s %s", want.Action, r.Method, r.URL.EscapedPath())
						}
						qs := url.Values{}
						for k, v := range want.Query {
							qs.Set(k, v)
						}
						if !reflect.DeepEqual(r.URL.Query(), qs) {
							t.Errorf("%s: query got %v, want %v", want.Action, r.URL.Query(), qs)
						}
						raw, err := io.ReadAll(r.Body)
						if err != nil {
							t.Error(err)
						}
						var actual any
						if len(raw) > 0 {
							if err := json.Unmarshal(raw, &actual); err != nil {
								t.Error(err)
							}
						}
						if !reflect.DeepEqual(actual, want.Body) {
							t.Errorf("%s: body got %v, want %v", want.Action, actual, want.Body)
						}
						w.Header().Set("x-acs-request-id", "header-request")
						w.Header().Set("content-type", "application/json")
						if deny {
							w.WriteHeader(403)
							_, _ = io.WriteString(w, `{"code":"Forbidden","message":"denied"}`)
							return
						}
						w.WriteHeader(want.Status)
						if err := json.NewEncoder(w).Encode(want.Payload); err != nil {
							t.Error(err)
						}
					}))
					defer server.Close()
					c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
					if err != nil {
						t.Fatal(err)
					}
					service := reflect.ValueOf(c.Resources).FieldByName(ex.Service)
					if !service.IsValid() {
						t.Fatal("missing resource", ex.Service)
					}
					method := service.MethodByName(ex.Method)
					if !method.IsValid() {
						t.Fatal("missing method", ex.Method)
					}
					req := reflect.New(method.Type().In(1))
					if err := json.Unmarshal(ex.Args, req.Interface()); err != nil {
						t.Fatal(err)
					}
					result := method.Call([]reflect.Value{reflect.ValueOf(context.Background()), req.Elem()})
					if deny {
						var expected *APIError
						if result[1].IsNil() || !errors.As(result[1].Interface().(error), &expected) || expected.StatusCode != 403 || count != 1 {
							t.Fatalf("HTTP 403 result %v, calls %d", result[1].Interface(), count)
						}
						return
					}
					if !result[1].IsNil() {
						t.Fatal(result[1].Interface())
					}
					if count != len(calls) {
						t.Fatalf("made %d calls; want %d", count, len(calls))
					}
					got := result[0].Interface()
					metadata := result[0].Elem().FieldByName("ResponseMetadata").Interface().(ResponseMetadata)
					if metadata.StatusCode != ex.Status || metadata.RequestID != ex.Expect["apiMetadata.requestId"] {
						t.Errorf("metadata: HTTP %d, request ID %q", metadata.StatusCode, metadata.RequestID)
					}
					raw, err := json.Marshal(got)
					if err != nil {
						t.Fatal(err)
					}
					var out map[string]any
					if err := json.Unmarshal(raw, &out); err != nil {
						t.Fatal(err)
					}
					for path, want := range ex.Expect {
						if strings.HasPrefix(path, "apiMetadata.") {
							continue
						}
						var current any = out
						for _, part := range strings.Split(path, ".") {
							switch v := current.(type) {
							case []any:
								i, err := strconv.Atoi(part)
								if err != nil || i < 0 || i >= len(v) {
									t.Fatalf("missing array member %s", path)
								}
								current = v[i]
							case map[string]any:
								current = v[part]
							default:
								t.Fatalf("missing field %s", path)
							}
						}
						if !reflect.DeepEqual(current, want) {
							t.Errorf("%s = %v; want %v", path, current, want)
						}
					}
				})
			}
		})
	}
}

// The native key mutation only takes the key ID. A mismatched Team must not
// cause the follow-up write, including when the user explicitly requests one.
func TestPreviewStopsBeforeForeignMutation(t *testing.T) {
	for _, action := range []string{"UpdateApiKey", "ResetApiKey", "DeleteApiKey", "UpdateTemplate", "DeleteTemplate"} {
		t.Run(action, func(t *testing.T) {
			calls := 0
			path := map[string]string{"teamId": "requested"}
			write := map[string]any(nil)
			if strings.Contains(action, "ApiKey") {
				path["apiKeyId"] = "protected"
			} else {
				path["templateId"] = "protected"
			}
			send := func(ctx context.Context, remote, version, method, path string, query url.Values, b map[string]any) (wireResponse, error) {
				calls++
				if method != "GET" {
					t.Fatal("mutation reached the wire")
				}
				var data map[string]any
				if remote == "DescribeApiKey" {
					data = map[string]any{"apiKey": map[string]any{"apiKeyID": "protected", "teamID": "foreign"}}
				} else {
					data = map[string]any{"templateID": "protected", "teamID": "foreign", "runtimeConfig": map[string]any{"sandboxConfig": map[string]any{"generation": 2}}}
				}
				return wireResponse{Body: data, Metadata: ResponseMetadata{StatusCode: 200}}, nil
			}
			_, err := invokePreviewPOP(context.Background(), send, action, path, nil, write)
			if err == nil || calls != 1 {
				t.Fatalf("wanted refusal after one GET; err=%v calls=%d", err, calls)
			}
		})
	}
}

func TestPreviewRefusesLossyInputBeforeHTTP(t *testing.T) {
	for _, ex := range []struct {
		action string
		body   map[string]any
	}{
		{"UpdateTeamQuota", map[string]any{"memorySize": 1536}},
		{"UpdateTeamQuota", map[string]any{"cpu": 1.5}},
		{"UpdateTemplate", map[string]any{"runtimeConfig": nil, "buildConfig": map[string]any{"image": "image"}}},
	} {
		t.Run(ex.action, func(t *testing.T) {
			send := func(context.Context, string, string, string, string, url.Values, map[string]any) (wireResponse, error) {
				t.Fatal("unexpected HTTP request")
				return wireResponse{}, nil
			}
			_, err := invokePreviewPOP(context.Background(), send, ex.action, map[string]string{"teamId": "t", "templateId": "tpl"}, nil, ex.body)
			var unsupported *UnsupportedError
			if !errors.As(err, &unsupported) {
				t.Fatalf("want UnsupportedError, got %v", err)
			}
		})
	}
}

func TestPreviewQoSAndTemplateRegistryFields(t *testing.T) {
	ctx := context.Background()
	var actions []string
	var bodies []map[string]any
	var queries []url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := r.Header.Get("x-acs-action")
		var body map[string]any
		if r.ContentLength > 0 {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
		}
		actions = append(actions, action)
		bodies = append(bodies, body)
		queries = append(queries, r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "CreateTeam", "UpdateTeam":
			io.WriteString(w, `{"team":{"teamID":"team","plan":"ent"}}`)
		case "ListTeams":
			fmt.Fprintf(w, `{"teams":[{"teamID":"team","plan":"pro"}],"total":2,"pageSize":1,"pageNumber":%s}`, r.URL.Query().Get("pageNumber"))
		case "CreateTemplate", "UpdateTemplate":
			io.WriteString(w, `{"templateID":"tpl"}`)
		case "GetTemplate":
			io.WriteString(w, `{"templateID":"tpl","teamID":"team","name":"demo","runtimeConfig":{"sandboxConfig":{"generation":2,"image":"source/image","acrInstanceId":"source-acr","registryConfig":{"authConfig":{"password":"source-secret"}}}},"buildConfig":{"copy":{"registryConfig":{"authConfig":{"password":"target-secret"}}}}}`)
		case "DescribeApiKey":
			io.WriteString(w, `{"apiKey":{"apiKeyID":"k","teamID":"team","teamPlan":"pro"}}`)
		case "GetVolume":
			io.WriteString(w, `{"volume":{"volumeID":"v","teamID":"team","userID":"owner"}}`)
		default:
			t.Error("unexpected request", action)
			w.WriteHeader(400)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	created, err := c.Team.Create(ctx, CreateTeamRequest{Name: Ptr("demo"), QoS: Ptr("ent")})
	if err != nil || created.Team.QoS == nil || *created.Team.QoS != "ent" {
		t.Fatal("create plan missing", err)
	}
	if _, err := c.Team.Update(ctx, UpdateTeamRequest{TeamID: "team", QoS: Ptr("std")}); err != nil {
		t.Fatal(err)
	}
	page, err := c.Team.List(ctx, ListTeamsRequest{QoS: Ptr("pro"), MaxResults: Ptr(int32(1)), PageNumber: Ptr(int32(1))})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if i > 0 {
			page, err = page.NextPage(ctx)
		}
		if err != nil || len(page.Teams) != 1 || page.Teams[0].QoS == nil || *page.Teams[0].QoS != "pro" {
			t.Fatal("list plan missing", err)
		}
		if queries[2+i].Get("plan") != "pro" || queries[2+i].Get("pageNumber") != strconv.Itoa(i+1) {
			t.Fatal("filter changed while paging")
		}
	}
	if bodies[0]["plan"] != "ent" || bodies[1]["plan"] != "std" {
		t.Fatal("missing plan in signed Team request")
	}
	dest := &TemplateCopyRegistryConfig{
		AuthConfig:    &CreateTemplateRegistryAuthConfig{Password: Ptr("target-secret")},
		CertConfig:    &CreateTemplateRegistryCertConfig{Insecure: Ptr(false)},
		NetworkConfig: &CreateTemplateBuildNetworkConfig{VPCID: Ptr("dest-vpc")},
	}
	source := TemplateBuildConfig{
		Image: "source/image", RegistryType: Ptr("acree"), ACRInstanceID: Ptr("source-acr"),
		VPCConfig:      &CreateTemplateBuildNetworkConfig{VPCID: Ptr("source-vpc")},
		RegistryConfig: &CreateTemplateRegistryConfig{AuthConfig: &CreateTemplateRegistryAuthConfig{Password: Ptr("source-secret")}},
		Copy:           &TemplateImageCopyConfig{Enabled: Ptr(false), Image: Ptr("target/image"), RegistryType: Ptr("acree"), ACRInstanceID: Ptr("target-acr"), RegistryConfig: dest},
	}
	if _, err := c.Template.Create(ctx, CreateTemplateRequest{TeamID: Ptr("team"), Name: "demo", BuildConfig: source}); err != nil {
		t.Fatal(err)
	}
	patch := TemplateBuildUpdateConfig{Image: Some("source/image"), ACRInstanceID: source.ACRInstanceID, RegistryType: source.RegistryType, OSType: Ptr("linux-amd64"),
		Copy: &TemplateImageCopyUpdateConfig{Enabled: Ptr(false), Image: source.Copy.Image, RegistryType: source.Copy.RegistryType, ACRInstanceID: source.Copy.ACRInstanceID, RegistryConfig: dest}}
	if _, err := c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "team", TemplateID: "tpl", QoS: Ptr("std"), BuildConfig: Some(patch)}); err != nil {
		t.Fatal(err)
	}
	stored, err := c.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "team", TemplateID: "tpl"})
	if err != nil || stored.Template.BuildConfig == nil || stored.Template.BuildConfig.ACRInstanceID == nil || *stored.Template.BuildConfig.ACRInstanceID != "source-acr" {
		t.Fatal("source registry missing from receipt", err)
	}
	if pointerValue(stored.Template.TemplateType) != "default" {
		t.Fatal(stored.Template.TemplateType)
	}
	encoded, err := json.Marshal(stored)
	if err != nil || strings.Contains(string(encoded), "secret") || !strings.Contains(string(encoded), `"copy"`) {
		t.Fatal("unexpected write configuration in receipt", err)
	}
	createBody, updateBody := bodies[4], bodies[6]
	for _, body := range []map[string]any{createBody, updateBody} {
		s := obj(obj(body["runtimeConfig"])["sandboxConfig"])
		d := obj(obj(body["buildConfig"])["copy"])
		if s["image"] != "source/image" || s["acrInstanceId"] != "source-acr" || s["registryType"] != "acree" ||
			d["image"] != "target/image" || d["acrInstanceId"] != "target-acr" || d["registryType"] != "acree" || d["enabled"] != false ||
			obj(obj(d["registryConfig"])["authConfig"])["password"] != "target-secret" || obj(obj(d["registryConfig"])["certConfig"])["insecure"] != false ||
			obj(obj(d["registryConfig"])["networkConfig"])["vpcId"] != "dest-vpc" {
			t.Fatal("source and destination fields differ from caller configuration")
		}
	}
	srcReg := obj(obj(obj(createBody["runtimeConfig"])["sandboxConfig"])["registryConfig"])
	if obj(srcReg["authConfig"])["password"] != "source-secret" || obj(srcReg["networkConfig"])["vpcId"] != "source-vpc" ||
		updateBody["plan"] != "std" || obj(obj(updateBody["runtimeConfig"])["sandboxConfig"])["osType"] != "linux-amd64" {
		t.Fatal("wrong source configuration or template plan")
	}
	key, err := c.APIKey.GetInfo(ctx, DescribeAPIKeyRequest{TeamID: Ptr("team"), APIKeyID: "k"})
	if err != nil || key.APIKey.TeamQoS == nil || *key.APIKey.TeamQoS != "pro" {
		t.Fatal("key TeamQoS missing", err)
	}
	volume, err := c.Volume.GetInfo(ctx, GetVolumeRequest{TeamID: "team", VolumeID: "v"})
	if err != nil || volume.Volume.UserID == nil || *volume.Volume.UserID != "owner" {
		t.Fatal("volume creator missing", err)
	}
	_, err = c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "team", TemplateID: "tpl", BuildConfig: Some(TemplateBuildUpdateConfig{Copy: &TemplateImageCopyUpdateConfig{}})})
	if err != nil || !reflect.DeepEqual(obj(bodies[len(bodies)-1]["buildConfig"])["copy"], map[string]any{}) {
		t.Fatal("missing explicit empty copy update", err)
	}
	_, err = c.Template.Create(ctx, CreateTemplateRequest{TeamID: Ptr("team"), Name: "demo", BuildConfig: TemplateBuildConfig{Image: "img", RegistryType: Ptr("acree")}})
	src := obj(obj(bodies[len(bodies)-1]["runtimeConfig"])["sandboxConfig"])
	if err != nil || src["registryType"] != "acree" || keyPresent(src, "acrInstanceId") {
		t.Fatal(err, src)
	}
	before := len(actions)
	var invalidQuota UpdateTeamQuotaRequest
	err = json.Unmarshal([]byte(`{"teamId":"team","cpu":4294967296}`), &invalidQuota)
	if err == nil || len(actions) != before {
		t.Fatal("invalid input reached the service", err)
	}
}

func TestPreviewSnapshotReceiptFieldsAndTemplatePageLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Header.Get("x-acs-action") {
		case "CreateSnapshot", "GetSnapshot":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
			}
			io.WriteString(w, `{"snapshot":{"teamID":"team","snapshotID":"snap"},"success":true,"httpStatusCode":200}`)
		case "ListSnapshots":
			if r.URL.Query().Has("name") {
				io.WriteString(w, `{"snapshots":[]}`)
			} else {
				io.WriteString(w, `{"snapshots":[],"totalCount":9007199254740993,"code":"200","message":"","requestId":"page-id"}`)
			}
		case "ListTemplates":
			io.WriteString(w, `{"templates":[],"maxResults":1}`)
		default:
			t.Error("unexpected POP action", r.Header.Get("x-acs-action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	made, err := client.Snapshot.Create(ctx, CreateSnapshotRequest{TeamID: "team", SandboxID: "source"})
	if err != nil || made.ResponseMetadata.StatusCode != 201 {
		t.Fatal(made, err)
	}
	read, err := client.Snapshot.GetInfo(ctx, GetSnapshotRequest{TeamID: "team", SnapshotID: "snap"})
	if err != nil {
		t.Fatal(err)
	}
	for _, meta := range []ResponseMetadata{made.ResponseMetadata, read.ResponseMetadata} {
		if meta.EnvelopeFields["success"] != true || meta.EnvelopeFields["httpStatusCode"] != json.Number("200") {
			t.Fatal(meta.EnvelopeFields)
		}
	}
	page, err := client.Snapshot.List(ctx, ListSnapshotsRequest{TeamID: Ptr("team")})
	if err != nil || page.TotalCount == nil || *page.TotalCount != 9_007_199_254_740_993 ||
		page.Code == nil || *page.Code != "200" || page.Message == nil || *page.Message != "" ||
		page.RequestID == nil || *page.RequestID != "page-id" {
		t.Fatal(page, err)
	}
	named, err := client.Snapshot.List(ctx, ListSnapshotsRequest{TeamID: Ptr("team"), Name: Ptr("named")})
	if err != nil || named.TotalCount != nil {
		t.Fatal(named, err)
	}
	templates, err := client.Template.List(ctx, ListTemplatesRequest{TeamID: "team", MaxResults: Ptr(int32(3))})
	if err != nil || templates.MaxResults == nil || *templates.MaxResults != 1 {
		t.Fatal(templates, err)
	}
}

func TestOrdinaryTemplateWritesAndFirstGenerationReceipts(t *testing.T) {
	actions := []string{}
	replies := []string{
		`{"templateID":"t1"}`, `{"templateID":"t1","teamID":"t"}`,
		`{"templateID":"t1"}`, `{"templateID":"t1","teamID":"t"}`, `{}`,
		`{"templates":[{"templateID":"t1","teamID":"t","name":"plain","runtimeConfig":{"sandboxConfig":{"generation":1}},"status":{},"resourceTags":[{"tagKey":"abx-profile-set"}],"buildConfig":{"envdInject":{"enabled":false},"copy":{"image":"r/destination","registryType":"acr"}}}]}`,
	}
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := r.Header.Get("x-acs-action")
		actions = append(actions, action)
		var body map[string]any
		if r.Body != nil && r.ContentLength > 0 {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
		}
		switch action {
		case "CreateTemplate":
			if _, has := body["teamID"]; has || obj(obj(body["runtimeConfig"])["sandboxConfig"])["generation"] != float64(1) ||
				obj(obj(body["buildConfig"])["envdInject"])["enabled"] != false {
				t.Error("create input", body)
			}
		case "UpdateTemplate":
			runtime := obj(body["runtimeConfig"])
			if raw, exists := runtime["vpcBindings"]; !exists || raw != nil || body["plan"] != "pro" {
				t.Error("update input", body)
			}
		case "ListTemplates":
			if r.URL.Query().Has("maxResults") {
				t.Errorf("list added a limit")
			}
		case "GetTemplate", "DeleteTemplate":
		default:
			t.Errorf("unexpected action %s", action)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, replies[len(actions)-1])
	}))
	defer backend.Close()
	c, err := NewClient(Config{Endpoint: backend.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Template.Create(t.Context(), CreateTemplateRequest{Name: "plain", BuildConfig: TemplateBuildConfig{Image: "r/image", EnvdInject: &TemplateEnvdInjectCreateConfig{Enabled: Ptr(false)}},
		RuntimeConfig: Some(TemplateRuntimeConfig{SandboxConfig: &TemplateGenerationConfig{Generation: Ptr(int32(1))}})})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Template.Update(t.Context(), UpdateTemplateRequest{TemplateID: "t1", TeamID: "t", QoS: Ptr("pro"),
		RuntimeConfig: Some(TemplateRuntimeUpdateConfig{AllowedVPCs: Null[[]string]()})})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Template.Delete(t.Context(), DeleteTemplateRequest{TemplateID: "t1", TeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	list, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Templates) != 1 || list.MaxResults != nil {
		t.Fatal(list)
	}
	item := list.Templates[0]
	if pointerValue(item.TemplateType) != "default" || item.Status.State != nil || item.ResourceTags[0].TagValue != nil ||
		pointerValue(item.RuntimeConfig.SandboxConfig.Generation) != 1 || item.BuildConfig.EnvdInject.Enabled == nil ||
		*item.BuildConfig.EnvdInject.Enabled || pointerValue(item.BuildConfig.Copy.Image) != "r/destination" {
		t.Fatal(item)
	}
	if !reflect.DeepEqual(actions, []string{"CreateTemplate", "GetTemplate", "UpdateTemplate", "GetTemplate", "DeleteTemplate", "ListTemplates"}) {
		t.Fatal(actions)
	}
}

func TestServiceEvaluatesQuotaAndKeyCombinations(t *testing.T) {
	var bodies []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		bodies = append(bodies, body)
		w.Header().Set("X-Acs-Request-Id", "decision")
		w.WriteHeader(400)
		io.WriteString(w, `{"code":"InvalidParameter"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Quota.Update(t.Context(), UpdateTeamQuotaRequest{TeamID: "t", CPU: Ptr(int32(-1)), ScalingCPUPerMinute: Some(int64(-2))})
	var api *APIError
	if !errors.As(err, &api) || api.RequestID != "decision" || len(bodies) != 1 || bodies[0]["cpuCores"] != float64(-1) || bodies[0]["scalingCpuCoresPerMinute"] != float64(-2) || keyPresent(bodies[0], "memoryGB") {
		t.Fatal(err, bodies)
	}
	rules := Some([]IPConfig{{IPAddress: Ptr("192.0.2.1")}})
	_, err = c.APIKey.Update(t.Context(), UpdateAPIKeyRequest{APIKeyID: "k", IPWhitelist: rules, IPBlacklist: rules})
	if !errors.As(err, &api) || api.RequestID != "decision" || len(bodies) != 2 || !reflect.DeepEqual(bodies[1]["ipWhitelist"], bodies[1]["ipBlacklist"]) || bodies[1]["ipBlacklist"] == nil {
		t.Fatal(err, bodies)
	}
	_, err = c.Quota.Update(t.Context(), UpdateTeamQuotaRequest{TeamID: "t", MemorySize: Ptr(int64(-1024))})
	var unsupported *UnsupportedError
	if !errors.As(err, &unsupported) || len(bodies) != 2 {
		t.Fatal(err, bodies)
	}
	for mb, gb := range map[int64]float64{-1: -1, -2048: -2, 1 << 41: 1 << 31} {
		_, err = c.Quota.Update(t.Context(), UpdateTeamQuotaRequest{TeamID: "t", MemorySize: &mb})
		if !errors.As(err, &api) || bodies[len(bodies)-1]["memoryGB"] != gb {
			t.Fatal(err, bodies)
		}
	}
}

func TestAccountPagesAndNativeQuotaValues(t *testing.T) {
	var actions []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := r.Header.Get("x-acs-action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Acs-Request-Id", "wire-id")
		switch action {
		case "ListApiKeys":
			if got := r.URL.Query().Encode(); got != "pageNumber=2" {
				t.Errorf("query=%q", got)
			}
			io.WriteString(w, `{"pageNumber":2,"pageSize":10,"total":16,"apiKeys":[{"apiKeyID":"key","lastModifiedTime":"time"}],"success":true,"httpStatusCode":200}`)
		case "UpdateApiKey":
			io.WriteString(w, `{"apiKey":{"apiKeyID":"key","ipBlacklist":[]},"ipBlacklist":[{"ipAddress":"192.0.2.1"}]}`)
		case "UpdateQuota":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if value, present := body["pauseConcurrency"]; !present || value != nil || body["memoryGB"] != float64(2097152) || body["cpuCores"] != float64(16777217) {
				t.Error("quota conversion lost the explicit null or whole GB")
			}
			io.WriteString(w, `{"quota":{"tagValue":"t","memoryGB":2097152,"cpuCores":16777217}}`)
		case "DescribeQuota":
			io.WriteString(w, `{"quota":{"tagValue":"t"},"usage":{"memoryGB":0.1,"cpuCores":100000.1}}`)
		default:
			w.WriteHeader(403)
			io.WriteString(w, `{"requestId":"","code":"Denied"}`)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	page, err := c.APIKey.List(ctx, ListAPIKeysRequest{PageNumber: Ptr(int32(2))})
	if err != nil || len(page.APIKeys) != 1 || pointerValue(page.APIKeys[0].LastModifiedTime) != "time" ||
		page.APIKeys[0].TeamID != nil || page.ResponseMetadata.EnvelopeFields["success"] != true {
		t.Fatalf("account-scoped page: %v", err)
	}
	receipt, err := c.APIKey.Update(ctx, UpdateAPIKeyRequest{APIKeyID: "key", Name: Ptr("example")})
	if err != nil || len(actions) != 2 || len(receipt.APIKey.IPBlacklist) != 0 || receipt.ResponseMetadata.EnvelopeFields["ipBlacklist"] == nil {
		t.Fatalf("ID-only update or envelope projection: %v", err)
	}
	result, err := c.Quota.Update(ctx, UpdateTeamQuotaRequest{TeamID: "t", CPU: Ptr(int32(16777217)), MemorySize: Ptr(int64(2147483648)), PauseConcurrency: Null[int32]()})
	if err != nil || pointerValue(result.Quota.MemorySize) != 2147483648 || pointerValue(result.Quota.CPU) != 16777217 {
		t.Fatalf("quota range: %v", err)
	}
	usage, err := c.Quota.GetInfo(ctx, GetTeamQuotaRequest{TeamID: "t"})
	if err != nil || pointerValue(usage.Usage.MemorySize) != 102.4 || pointerValue(usage.Usage.CPU) != 100000.1 {
		t.Fatalf("fractional usage: %v", err)
	}
	_, err = c.Team.GetInfo(ctx, GetTeamRequest{TeamID: "t"})
	var refused *APIError
	if !errors.As(err, &refused) || refused.RequestID != "wire-id" {
		t.Fatal("missing server error request ID", err)
	}
	before := len(actions)
	if _, err = c.APIKey.List(ctx, ListAPIKeysRequest{TeamID: Ptr("")}); err == nil || len(actions) != before {
		t.Fatal("empty explicit scope became an account-level request")
	}
}

func TestLayerCreateUsesAccountDefaultTeam(t *testing.T) {
	for _, status := range []int{http.StatusCreated, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				if _, supplied := body["teamID"]; supplied || body["templateType"] != "layer" || body["name"] != "demo" ||
					r.Method != http.MethodPost || r.Header.Get("x-acs-action") != "CreateTemplate" || r.URL.RawQuery != "" {
					t.Errorf("unexpected request: %s %s %#v", r.Method, r.URL, body)
				}
				w.Header().Set("x-acs-request-id", "create-layer")
				w.WriteHeader(status)
				if status == http.StatusCreated {
					fmt.Fprint(w, `{"templateID":"service-id"}`)
				} else {
					fmt.Fprint(w, `{"code":"Forbidden","message":"denied"}`)
				}
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			result, err := c.Template.Create(t.Context(), CreateTemplateRequest{
				Name: "demo", TemplateType: Ptr("layer"),
				RuntimeConfig: Some(TemplateRuntimeConfig{CPU: Ptr(float64(2)), MemorySize: Ptr(int32(2048))}),
			})
			if calls != 1 {
				t.Fatalf("sent %d requests, expected one Layer creation", calls)
			}
			if status == http.StatusCreated {
				if err != nil || result.Template.TemplateID != "service-id" || result.Template.TeamID != nil || result.Template.TemplateType != nil || result.ResponseMetadata.RequestID != "create-layer" {
					t.Fatal(result, err)
				}
			} else {
				var service *APIError
				if !errors.As(err, &service) || service.StatusCode != status || service.Code != "Forbidden" || service.RequestID != "create-layer" {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestLayerUpdateReturnsNativeWriteReceipt(t *testing.T) {
	for _, accepted := range []bool{false, true} {
		t.Run(fmt.Sprintf("accepted=%t", accepted), func(t *testing.T) {
			var methods []string
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				methods = append(methods, r.Method)
				if r.URL.Path != "/pop/2026-08-20/templates/tpl" || r.URL.Query().Get("teamID") != "team" {
					t.Errorf("unexpected target %s", r.URL)
				}
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodGet {
					w.Header().Set("X-Acs-Request-Id", "detail")
					io.WriteString(w, `{"templateID":"tpl","teamID":"team","templateType":"layer"}`)
					return
				}
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !reflect.DeepEqual(body, map[string]any{"runtimeConfig": map[string]any{"memorySize": float64(3072)}}) {
					t.Errorf("write body %v, %v", body, err)
				}
				w.Header().Set("X-Acs-Request-Id", "layer-write")
				if accepted {
					io.WriteString(w, `{"templateID":"tpl"}`)
				} else {
					w.WriteHeader(http.StatusForbidden)
					io.WriteString(w, `{"Code":"Forbidden","Message":"denied"}`)
				}
			}))
			defer backend.Close()
			c, err := NewClient(Config{Endpoint: backend.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			result, err := c.Template.Update(t.Context(), UpdateTemplateRequest{TeamID: "team", TemplateID: "tpl", RuntimeConfig: Some(TemplateRuntimeUpdateConfig{MemorySize: Some(int32(3072))})})
			if accepted {
				if err != nil || result.Template.TemplateID != "tpl" || result.Template.TemplateType != nil || result.ResponseMetadata.RequestID != "layer-write" {
					t.Fatal(result, err)
				}
			} else {
				var service *APIError
				if !errors.As(err, &service) || service.StatusCode != 403 || service.Code != "Forbidden" || service.RequestID != "layer-write" {
					t.Fatal(err)
				}
			}
			want := []string{http.MethodGet, http.MethodPut}
			if !reflect.DeepEqual(methods, want) {
				t.Fatalf("service calls %v, expected %v", methods, want)
			}
		})
	}
}

func TestPreviewTemplateTypeOnRead(t *testing.T) {
	rows := []map[string]any{
		{"templateID": "one", "teamID": "team"},
		{"templateID": "two", "teamID": "team", "templateType": ""},
		{"templateID": "three", "teamID": "team", "templateType": "future"},
		{"templateID": "four", "teamID": "team", "templateType": "layer"},
	}
	// A matching name and tags do not make a non-runtime type a managed member.
	for _, row := range rows[2:] {
		row["name"] = "abx_" + row["templateID"].(string) + "_2_4096"
		row["runtimeConfig"] = map[string]any{"cpu": 2, "memorySize": 4096}
		row["resourceTags"] = []map[string]string{
			{"tagKey": "abx-profile-set", "tagValue": strings.Repeat("a", 32)},
			{"tagKey": "abx-profile-sizes", "tagValue": "1x2048.2x4096"},
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-acs-request-id", "request")
		if r.Header.Get("x-acs-action") == "ListTemplates" {
			json.NewEncoder(w).Encode(map[string]any{"templates": rows, "nextToken": "more"})
			return
		}
		for _, row := range rows {
			if strings.HasSuffix(r.URL.Path, "/"+row["templateID"].(string)) {
				json.NewEncoder(w).Encode(row)
				return
			}
		}
		t.Errorf("unexpected request %s", r.URL.Path)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "team"})
	if err != nil || len(page.Templates) != len(rows) || pointerValue(page.NextToken) != "more" || pointerValue(page.RequestID) != "request" {
		t.Fatal(page, err)
	}
	for i, want := range []string{"default", "default", "future", "layer"} {
		result, err := c.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "team", TemplateID: rows[i]["templateID"].(string)})
		if err != nil || pointerValue(result.Template.TemplateType) != want || pointerValue(page.Templates[i].TemplateType) != want ||
			pointerValue(result.Template.Name) != stringField(rows[i], "name") || len(result.Template.Profiles) != 0 {
			t.Fatal(i, result, page.Templates[i], err)
		}
	}
}

func TestPreviewNonStringTemplateTypeIsNotDefaulted(t *testing.T) {
	for name, value := range map[string]any{"number": 123, "null": nil} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("x-acs-request-id", "request")
				row := map[string]any{"templateID": "tpl", "teamID": "team", "name": "app", "templateType": value}
				if r.Header.Get("x-acs-action") == "ListTemplates" {
					row = map[string]any{"templates": []any{map[string]any{"templateID": "ok", "teamID": "team"}, row}}
				}
				json.NewEncoder(w).Encode(row)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "team", TemplateID: "tpl"})
			var invalid *ContractError
			if !errors.As(err, &invalid) || invalid.Field != "$.templateType" || invalid.RequestID != "request" {
				t.Fatal(err, invalid)
			}
			_, err = c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "team"})
			if !errors.As(err, &invalid) || invalid.Field != "$.templates[1].templateType" || invalid.RequestID != "request" {
				t.Fatal(err, invalid)
			}
		})
	}
}

func TestTemplateListKeepsPhysicalRowsWithIncompleteProfileTags(t *testing.T) {
	const tagged = `{"templateID":"tagged","teamID":"t","name":"abx_owned_1_2048_d","resourceTags":[{"tagKey":"abx-profile-set","tagValue":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-acs-request-id", "bad-item")
		if r.Header.Get("x-acs-action") == "ListTemplates" {
			io.WriteString(w, `{"templates":[{"templateID":"plain","teamID":"t"},`+tagged+`]}`)
			return
		}
		io.WriteString(w, tagged)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "t"})
	if err != nil || len(page.Templates) != 2 || page.Templates[0].TemplateID != "plain" || pointerValue(page.RequestID) != "bad-item" {
		t.Fatal(page, err)
	}
	item := page.Templates[1]
	if item.TemplateID != "tagged" || pointerValue(item.Name) != "abx_owned_1_2048_d" || len(item.ResourceTags) != 1 {
		t.Fatal(item)
	}
	detail, err := c.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "t", TemplateID: "tagged"})
	if err != nil || detail.Template.TemplateID != "tagged" || pointerValue(detail.Template.Name) != "abx_owned_1_2048_d" || len(detail.Template.ResourceTags) != 1 || detail.ResponseMetadata.RequestID != "bad-item" {
		t.Fatal(detail, err)
	}
	for _, write := range []func() error{
		func() error {
			_, err := c.Template.Update(t.Context(), UpdateTemplateRequest{TeamID: "t", TemplateID: "tagged", QoS: Ptr("std")})
			return err
		},
		func() error {
			_, err := c.Template.Delete(t.Context(), DeleteTemplateRequest{TeamID: "t", TemplateID: "tagged"})
			return err
		},
	} {
		var issue *ContractError
		if err := write(); !errors.As(err, &issue) || issue.Field != "$.template.resourceTags" || issue.RequestID != "bad-item" {
			t.Fatal(err, issue)
		}
	}
}

func TestScopedKeyWritesNeedOwningTeamFromRead(t *testing.T) {
	var actions []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Header.Get("x-acs-action"))
		w.Header().Set("x-acs-request-id", "lookup-only")
		fmt.Fprint(w, `{"requestId":"  ","apiKey":{"apiKeyID":"key"}}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	info, err := c.APIKey.GetInfo(ctx, DescribeAPIKeyRequest{TeamID: Ptr("team"), APIKeyID: "key"})
	if err != nil || info.APIKey.TeamID != nil {
		t.Fatal(info, err)
	}
	for _, op := range []func() error{
		func() error {
			_, err := c.APIKey.Update(ctx, UpdateAPIKeyRequest{TeamID: Ptr("team"), APIKeyID: "key", Name: Ptr("next")})
			return err
		},
		func() error {
			_, err := c.APIKey.Reset(ctx, ResetAPIKeyRequest{TeamID: Ptr("team"), APIKeyID: "key"})
			return err
		},
		func() error {
			_, err := c.APIKey.Delete(ctx, DeleteAPIKeyRequest{TeamID: Ptr("team"), APIKeyID: "key"})
			return err
		},
	} {
		err := op()
		var failure *ContractError
		if !errors.As(err, &failure) || failure.Field != "$.apiKey.teamID" || failure.RequestID != "lookup-only" {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(actions, []string{"DescribeApiKey", "DescribeApiKey", "DescribeApiKey", "DescribeApiKey"}) {
		t.Fatal(actions)
	}
}

func TestSparseVolumeRequestKeepsOmissionsAndExplicitEmptyValues(t *testing.T) {
	var got map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = map[string]any{}
		if e := json.NewDecoder(r.Body).Decode(&got); e != nil {
			t.Error(e)
		}
		w.Header().Set("X-Request-Id", "volume-receipt")
		w.WriteHeader(400)
		fmt.Fprint(w, `{"Code":"InvalidParameter","Message":"missing field"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		role Optional[string]
		want map[string]any
	}{
		{Optional[string]{}, map[string]any{"vpcConfig": map[string]any{}}},
		{Some(""), map[string]any{"vpcConfig": map[string]any{}, "role": ""}},
		{Null[string](), map[string]any{"vpcConfig": map[string]any{}, "role": nil}},
	} {
		_, err = c.Volume.Update(t.Context(), UpdateVolumeRequest{
			TeamID: "team", VolumeID: "volume", Role: tc.role, VPCConfig: &UpdateVolumeVPCConfig{},
		})
		var api *APIError
		if !errors.As(err, &api) || api.StatusCode != 400 || api.RequestID != "volume-receipt" {
			t.Fatal("missing service error for volume role", err)
		}
		if !reflect.DeepEqual(got, map[string]any{"mountConfig": tc.want}) {
			t.Fatalf("got %#v, expected mountConfig %#v", got, tc.want)
		}
	}
	cases := []struct {
		name   string
		values map[string]any
	}{
		{"ossVolumeConfig", map[string]any{"readOnly": false}},
		{"ossVolumeConfig", map[string]any{"bucketName": ""}},
		{"agenticFsVolumeConfig", map[string]any{"userId": float64(0)}},
		{"agenticBucketVolumeConfig", map[string]any{}},
		{"vpcConfig", map[string]any{"vSwitchIds": []any{}}},
	}
	for _, tc := range cases {
		raw, _ := json.Marshal(map[string]any{tc.name: tc.values})
		var create CreateVolumeRequest
		var update UpdateVolumeRequest
		if err = json.Unmarshal(raw, &create); err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(raw, &update); err != nil {
			t.Fatal(err)
		}
		create.TeamID, create.Name, update.TeamID, update.VolumeID = "team", "fixture", "team", "volume"
		for _, send := range []func() error{func() error { _, e := c.Volume.Create(t.Context(), create); return e }, func() error { _, e := c.Volume.Update(t.Context(), update); return e }} {
			got = nil
			err = send()
			var api *APIError
			if !errors.As(err, &api) || api.RequestID != "volume-receipt" {
				t.Fatal(tc.name, err)
			}
			key, want := tc.name, tc.values
			if key == "vpcConfig" {
				key, want = "mountConfig", map[string]any{"vpcConfig": tc.values}
			}
			if key == "agenticFsVolumeConfig" {
				key, want = "agenticFSVolumeConfig", map[string]any{"userID": float64(0)}
			}
			if !reflect.DeepEqual(got[key], want) {
				t.Errorf("%s: got %#v, expected %#v", key, got[key], want)
			}
		}
	}
}

func TestPreviewPOPRejectsOnlyTopLevelFailureSignals(t *testing.T) {
	for _, tc := range []struct {
		name      string
		envelope  string
		wantError bool
	}{
		{"omitted", "", false},
		{"ok", `"code":"200",`, false},
		{"unsuccessful", `"code":"200","success":false,`, true},
		{"client error", `"httpStatusCode":403,`, true},
		{"server error", `"httpStatusCode":503,`, true},
		{"business error", `"code":"AccessDenied",`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{%s"requestId":"pop-id","message":"sample","templateID":"tpl","teamID":"t","name":"plain","status":{"success":false,"httpStatusCode":409}}`, tc.envelope)
			}))
			defer server.Close()
			client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			result, err := client.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "t", TemplateID: "tpl"})
			if tc.wantError {
				var api *APIError
				if !errors.As(err, &api) || api.StatusCode != 200 || api.RequestID != "pop-id" || api.Message != "sample" || result != nil {
					t.Fatalf("service refusal: result=%v err=%v", result, err)
				}
			} else if err != nil || result.ResponseMetadata.RequestID != "pop-id" {
				t.Fatalf("nested data must not alter the receipt: %v", err)
			}
		})
	}
}
