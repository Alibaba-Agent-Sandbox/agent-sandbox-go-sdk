package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func selectionTemplate(id, name string, cpu float64, memory int32, manifest string) map[string]any {
	tags := []any{}
	if manifest != "" {
		tags = []any{map[string]any{"tagKey": "abx-profile-set", "tagValue": strings.Repeat("a", 32)}, map[string]any{"tagKey": "abx-profile-sizes", "tagValue": manifest}}
	}
	return map[string]any{"templateId": id, "name": name, "teamId": "team", "templateType": "default", "resourceTags": tags,
		"runtimeConfig": map[string]any{"cpu": cpu, "memorySize": memory}, "status": map[string]any{"state": "ready"}}
}

func selectionResponse(w http.ResponseWriter, value map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	value["code"], value["message"], value["requestId"] = "OK", "", "selection-request"
	_ = json.NewEncoder(w).Encode(value)
}

func selectionCreated(w http.ResponseWriter, id string) {
	selectionResponse(w, map[string]any{"sandbox": map[string]any{"sandboxId": "instance", "teamId": "team", "state": "running", "onTimeout": "kill", "autoResume": false,
		"domain": "", "accessToken": "token", "templateId": id}})
}

func TestTargetSandboxSizeSelectionPreservesOmissionAndValues(t *testing.T) {
	for _, test := range []struct {
		name   string
		cpu    *float64
		memory *int32
	}{
		{"omitted", nil, nil},
		{"fractional", Ptr(1.5), Ptr(int32(2048))},
		{"zero", Ptr(0.0), Ptr(int32(0))},
		{"negative", Ptr(-1.5), Ptr(int32(-1024))},
	} {
		t.Run(test.name, func(t *testing.T) {
			var actions []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				action := r.Header.Get("X-Acs-Action")
				actions = append(actions, action)
				if r.Header.Get("X-Selection") != "one-call" || r.Header.Get("X-Acs-Version") != "2026-12-15" {
					t.Error("lost per-call headers or target version")
				}
				if action == "GetTemplate" {
					row := selectionTemplate("physical", "abx_broken_1_2048_d", *test.cpu, *test.memory, "")
					row["resourceTags"] = []any{map[string]any{"tagKey": "abx-profile-set", "tagValue": strings.Repeat("a", 32)}}
					selectionResponse(w, map[string]any{"template": row})
					return
				}
				if action != "CreateSandbox" {
					t.Errorf("unexpected lookup %s", action)
					w.WriteHeader(500)
					return
				}
				var body map[string]any
				_ = json.NewDecoder(r.Body).Decode(&body)
				want := map[string]any{"templateId": "physical", "timeout": float64(0), "metadata": map[string]any{"user": "unchanged"}, "resourceTags": []any{map[string]any{"tagKey": "stage", "tagValue": ""}}}
				if !reflect.DeepEqual(body, want) {
					t.Errorf("changed wire body: %#v", body)
				}
				selectionCreated(w, "service-physical")
			}))
			defer server.Close()
			client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			sb, err := client.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("physical"), CPU: test.cpu, MemorySize: test.memory,
				Timeout: Ptr(int32(0)), Metadata: map[string]string{"user": "unchanged"}, ResourceTags: []ResourceTag{{TagKey: "stage", TagValue: ""}},
				Connection: &DataConnection{APIHeaders: http.Header{"X-Selection": {"one-call"}}}})
			if err != nil {
				t.Fatal(err)
			}
			if pointerValue(sb.Result.Sandbox.TemplateID) != "service-physical" || sb.Result.ResponseMetadata.RequestID != "selection-request" {
				t.Fatal("rewrote service receipt")
			}
			want := []string{"CreateSandbox"}
			if test.cpu != nil {
				want = []string{"GetTemplate", "CreateSandbox"}
			}
			if !reflect.DeepEqual(actions, want) {
				t.Fatalf("actions %v, want %v", actions, want)
			}
		})
	}
}

func TestTargetSandboxSizeSelectionAcrossPagesWithoutDefault(t *testing.T) {
	for _, duplicate := range []bool{false, true} {
		t.Run(fmt.Sprint("duplicate=", duplicate), func(t *testing.T) {
			var actions []string
			lists, creates := 0, 0
			const manifest = "1x2048.2x4096.4x8192"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				action := r.Header.Get("X-Acs-Action")
				actions = append(actions, action)
				switch action {
				case "GetTemplate":
					row := selectionTemplate("member-two", "abx_demo_2_4096", 2, 4096, manifest)
					if strings.HasSuffix(r.URL.Path, "/member-four") {
						row = selectionTemplate("member-four", "abx_demo_4_8192", 4, 8192, manifest)
					}
					selectionResponse(w, map[string]any{"template": row})
				case "ListTemplates":
					lists++
					query := r.URL.Query()
					if query.Get("resourceTags") != `[{"tagKey":"abx-profile-set","tagValue":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]` || query.Has("prefix") || query.Has("maxResults") {
						t.Errorf("incorrect group query %v", query)
					}
					if lists == 1 {
						selectionResponse(w, map[string]any{"templates": []any{}, "nextToken": "next-page"})
						return
					}
					if query.Get("nextToken") != "next-page" {
						t.Error("lost opaque cursor")
					}
					row := selectionTemplate("member-four", "abx_demo_4_8192", 4, 8192, manifest)
					delete(row, "runtimeConfig")
					rows := []any{row}
					if duplicate {
						rows = append(rows, selectionTemplate("another-four", "abx_demo_4_8192", 4, 8192, manifest))
					}
					selectionResponse(w, map[string]any{"templates": rows})
				case "CreateSandbox":
					creates++
					var body map[string]any
					_ = json.NewDecoder(r.Body).Decode(&body)
					if !reflect.DeepEqual(body, map[string]any{"templateId": "member-four"}) {
						t.Errorf("wrong selection %#v", body)
					}
					selectionCreated(w, "member-four")
				default:
					t.Errorf("unexpected action %s", action)
					w.WriteHeader(500)
				}
			}))
			defer server.Close()
			client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			sb, err := client.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("member-two"), CPU: Ptr(4.0), MemorySize: Ptr(int32(8192))})
			if duplicate {
				if err == nil || creates != 0 {
					t.Fatalf("ambiguous size reached create: %v", err)
				}
			} else if err != nil || creates != 1 || pointerValue(sb.Result.Sandbox.TemplateID) != "member-four" {
				t.Fatalf("selection failed: %v, actions=%v", err, actions)
			}
			if lists != 2 {
				t.Fatalf("empty continuation was not followed: %d", lists)
			}
		})
	}
}

func TestTargetSandboxSizeSelectionNameAndFailures(t *testing.T) {
	for _, mode := range []string{"physical-name", "empty-name", "public-name", "ambiguous-name", "denied", "missing-size", "partial-size", "snapshot-size"} {
		t.Run(mode, func(t *testing.T) {
			calls, creates := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				action := r.Header.Get("X-Acs-Action")
				if mode == "denied" {
					w.WriteHeader(403)
					_, _ = w.Write([]byte(`{"code":"Forbidden","message":"missing permission","requestId":"denied-selection"}`))
					return
				}
				switch action {
				case "GetTemplate":
					selectionResponse(w, map[string]any{"template": selectionTemplate("ordinary", "physical", 1.5, 2048, "")})
				case "ListTemplates":
					query := r.URL.Query()
					if query.Has("prefix") || query.Has("templateName") {
						t.Error("invented native name filter")
					}
					rows := []any{selectionTemplate("ordinary", "physical", 1.5, 2048, "")}
					if mode == "empty-name" {
						rows = []any{selectionTemplate("ordinary", "", 1.5, 2048, "")}
					}
					if mode == "public-name" {
						rows = []any{selectionTemplate("default-size", "abx_demo_1p5_2048_d", 1.5, 2048, "1p5x2048")}
					}
					if mode == "ambiguous-name" {
						rows = append(rows, selectionTemplate("duplicate", "physical", 1.5, 2048, ""))
					}
					selectionResponse(w, map[string]any{"templates": rows})
				case "CreateSandbox":
					creates++
					var body map[string]any
					_ = json.NewDecoder(r.Body).Decode(&body)
					wantID := "ordinary"
					if mode == "public-name" {
						wantID = "default-size"
					}
					if !reflect.DeepEqual(body, map[string]any{"templateId": wantID}) {
						t.Errorf("wrong selection: %#v", body)
					}
					selectionCreated(w, wantID)
				default:
					t.Errorf("unexpected action %s", action)
					w.WriteHeader(500)
				}
			}))
			defer server.Close()
			client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			req := CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("physical"), CPU: Ptr(1.5), MemorySize: Ptr(int32(2048))}
			switch mode {
			case "empty-name":
				req.TemplateName = Ptr("")
			case "public-name":
				req.TemplateName = Ptr("demo")
			case "denied", "missing-size":
				req.TemplateName, req.TemplateID = nil, Ptr("ordinary")
				if mode == "missing-size" {
					req.CPU = Ptr(2.0)
				}
			case "partial-size":
				req.MemorySize = nil
			case "snapshot-size":
				req.TemplateName, req.SnapshotID = nil, Ptr("snapshot")
			}
			_, err = client.Sandbox.Create(t.Context(), req)
			if mode == "physical-name" || mode == "empty-name" || mode == "public-name" {
				if err != nil || creates != 1 {
					t.Fatalf("name selection: %v", err)
				}
				return
			}
			if err == nil || creates != 0 {
				t.Fatalf("unresolved selection reached create: %v", err)
			}
			if (mode == "partial-size" || mode == "snapshot-size") && calls != 0 {
				t.Fatal("unrepresentable selection made an HTTP request")
			}
			if mode == "denied" {
				var api *APIError
				if !errors.As(err, &api) || api.StatusCode != 403 || api.Code != "Forbidden" || api.RequestID != "denied-selection" || calls != 1 {
					t.Fatalf("changed read error: %v", err)
				}
			}
		})
	}
}

func TestTargetSandboxSizeSelectionContractErrorsKeepRequestID(t *testing.T) {
	for _, mode := range []string{"missing-list", "null-list", "object-list", "changed-detail", "foreign-team"} {
		t.Run(mode, func(t *testing.T) {
			creates := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Header.Get("X-Acs-Action") {
				case "ListTemplates":
					body := map[string]any{}
					switch mode {
					case "null-list":
						body["templates"] = nil
					case "object-list":
						body["templates"] = map[string]any{}
					case "changed-detail", "foreign-team":
						row := selectionTemplate("ordinary", "physical", 1.5, 2048, "")
						if mode == "changed-detail" {
							delete(row, "runtimeConfig")
						} else {
							row["teamId"] = "other"
						}
						body["templates"] = []any{row}
					}
					selectionResponse(w, body)
				case "GetTemplate":
					selectionResponse(w, map[string]any{"template": selectionTemplate("different", "physical", 1.5, 2048, "")})
				default:
					creates++
					selectionCreated(w, "ordinary")
				}
			}))
			defer server.Close()
			client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("physical"), CPU: Ptr(1.5), MemorySize: Ptr(int32(2048))})
			var contract *ContractError
			if !errors.As(err, &contract) || contract.RequestID != "selection-request" || contract.StatusCode != 200 || creates != 0 {
				t.Fatalf("lost contract error metadata or created instance: %v", err)
			}
			wantAction := "ListTemplates"
			if mode == "changed-detail" {
				wantAction = "GetTemplate"
			}
			if contract.Action != wantAction {
				t.Errorf("misattributed %s to %s", wantAction, contract.Action)
			}
		})
	}
}
