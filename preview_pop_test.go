package sandbox

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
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
