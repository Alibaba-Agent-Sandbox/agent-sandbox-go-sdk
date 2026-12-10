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
			_, err := invokePreviewPOP(context.Background(), send, "https://example.test", action, path, nil, write)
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
		{"UpdateVolume", map[string]any{"role": "acs:ram::role/x"}},
		{"CreateSnapshot", map[string]any{"clientToken": "token"}},
		{"CreateSnapshot", map[string]any{"snapshotRetention": 180}},
		{"CreateTemplate", map[string]any{"clientToken": "token"}},
		{"UpdateTemplate", map[string]any{"runtimeConfig": map[string]any{"egressVpcConfig": nil}}},
		{"UpdateTeam", map[string]any{"qos": "trial"}},
	} {
		t.Run(ex.action, func(t *testing.T) {
			send := func(context.Context, string, string, string, string, url.Values, map[string]any) (wireResponse, error) {
				t.Fatal("unexpected HTTP request")
				return wireResponse{}, nil
			}
			_, err := invokePreviewPOP(context.Background(), send, "https://example.test", ex.action, map[string]string{"teamId": "t", "templateId": "tpl"}, nil, ex.body)
			var unsupported *UnsupportedError
			if !errors.As(err, &unsupported) {
				t.Fatalf("want UnsupportedError, got %v", err)
			}
		})
	}
}

func TestPreviewPlanAndTemplateRegistryFields(t *testing.T) {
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
	created, err := c.Team.Create(ctx, CreateTeamRequest{Name: Ptr("demo"), Plan: Ptr("ent")})
	if err != nil || created.Team.Plan == nil || *created.Team.Plan != "ent" {
		t.Fatal("create plan missing", err)
	}
	if _, err := c.Team.Update(ctx, UpdateTeamRequest{TeamID: "team", Plan: Ptr("std")}); err != nil {
		t.Fatal(err)
	}
	pager, err := c.Team.Pages(ListTeamsRequest{Plan: Ptr("pro"), MaxResults: Ptr(int32(1))})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		page, err := pager.NextPage(ctx)
		if err != nil || len(page.Teams) != 1 || page.Teams[0].Plan == nil || *page.Teams[0].Plan != "pro" {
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
		Copy:           &TemplateImageCopyConfig{Enabled: false, Image: Ptr("target/image"), RegistryType: Ptr("acree"), ACRInstanceID: Ptr("target-acr"), RegistryConfig: dest},
	}
	if _, err := c.Template.Create(ctx, CreateTemplateRequest{TeamID: "team", Name: "demo", BuildConfig: source}); err != nil {
		t.Fatal(err)
	}
	patch := TemplateBuildUpdateConfig{Image: Some("source/image"), ACRInstanceID: source.ACRInstanceID, RegistryType: source.RegistryType, OSType: Ptr("linux-amd64"),
		Copy: &TemplateImageCopyUpdateConfig{Enabled: Ptr(false), Image: source.Copy.Image, RegistryType: source.Copy.RegistryType, ACRInstanceID: source.Copy.ACRInstanceID, RegistryConfig: dest}}
	if _, err := c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "team", TemplateID: "tpl", Plan: Ptr("std"), BuildConfig: Some(patch)}); err != nil {
		t.Fatal(err)
	}
	stored, err := c.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "team", TemplateID: "tpl"})
	if err != nil || stored.Template.BuildConfig == nil || stored.Template.BuildConfig.ACRInstanceID == nil || *stored.Template.BuildConfig.ACRInstanceID != "source-acr" {
		t.Fatal("source registry missing from receipt", err)
	}
	encoded, err := json.Marshal(stored)
	if err != nil || strings.Contains(string(encoded), "secret") || strings.Contains(string(encoded), `"copy"`) {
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
	key, err := c.APIKey.GetInfo(ctx, DescribeAPIKeyRequest{TeamID: "team", APIKeyID: "k"})
	if err != nil || key.APIKey.TeamPlan == nil || *key.APIKey.TeamPlan != "pro" {
		t.Fatal("key TeamPlan missing", err)
	}
	volume, err := c.Volume.GetInfo(ctx, GetVolumeRequest{TeamID: "team", VolumeID: "v"})
	if err != nil || volume.Volume.UserID == nil || *volume.Volume.UserID != "owner" {
		t.Fatal("volume creator missing", err)
	}
	before := len(actions)
	_, err = c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "team", TemplateID: "tpl", BuildConfig: Some(TemplateBuildUpdateConfig{Copy: &TemplateImageCopyUpdateConfig{}})})
	if err == nil {
		t.Fatal("accepted empty copy update")
	}
	_, err = c.Template.Create(ctx, CreateTemplateRequest{TeamID: "team", Name: "demo", BuildConfig: TemplateBuildConfig{Image: "img", RegistryType: Ptr("acree")}})
	if err == nil {
		t.Fatal("accepted enterprise source without its instance ID")
	}
	_, err = c.Quota.Update(ctx, UpdateTeamQuotaRequest{TeamID: "team", CPU: Ptr(float32(1 << 32))})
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
	page, err := client.Snapshot.List(ctx, ListSnapshotsRequest{TeamID: "team"})
	if err != nil || page.TotalCount == nil || *page.TotalCount != 9_007_199_254_740_993 ||
		page.Code == nil || *page.Code != "200" || page.Message == nil || *page.Message != "" ||
		page.RequestID == nil || *page.RequestID != "page-id" {
		t.Fatal(page, err)
	}
	named, err := client.Snapshot.List(ctx, ListSnapshotsRequest{TeamID: "team", Name: Ptr("named")})
	if err != nil || named.TotalCount != nil {
		t.Fatal(named, err)
	}
	templates, err := client.Template.List(ctx, ListTemplatesRequest{TeamID: "team", MaxResults: Ptr(int32(3))})
	if err != nil || templates.MaxResults == nil || *templates.MaxResults != 1 {
		t.Fatal(templates, err)
	}
}
