package sandbox

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGatewayNullableTemplateValues(t *testing.T) {
	for _, sample := range []struct {
		name   string
		fields map[string]any
	}{
		{"name", map[string]any{"templateName": nil}},
		{"tags", map[string]any{"resourceTags": nil}},
		{"tag-value", map[string]any{"resourceTags": []any{map[string]any{"tagKey": "stage", "tagValue": nil}}}},
		{"tag-key", map[string]any{"resourceTags": []any{map[string]any{"tagKey": nil, "tagValue": "stage"}}}},
		{"empty-values", map[string]any{"templateName": "", "resourceTags": []any{}}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				row := map[string]any{"sandboxID": "sample", "templateID": "physical", "teamID": "team", "state": "running", "domain": "test.example", "envdVersion": "0.6.1", "envdAccessToken": "instance-token"}
				for key, value := range sample.fields {
					row[key] = value
				}
				w.Header().Set("X-Request-ID", "nullable-fields")
				if r.URL.Path == "/v2/sandboxes" {
					json.NewEncoder(w).Encode([]any{row})
					return
				}
				if r.URL.Path == "/sandboxes" {
					w.WriteHeader(201)
				}
				json.NewEncoder(w).Encode(row)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "team"})
			if err != nil {
				t.Fatal(err)
			}
			for _, operation := range []struct {
				name string
				call func() (any, error)
			}{
				{"create", func() (any, error) {
					value, err := c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("physical")})
					if err != nil {
						return nil, err
					}
					return value.Result.Sandbox, nil
				}},
				{"connect", func() (any, error) {
					value, err := c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "team", SandboxID: "sample"})
					if err != nil {
						return nil, err
					}
					return value.Result.Sandbox, nil
				}},
				{"detail", func() (any, error) {
					value, err := c.Sandbox.GetInfo(t.Context(), GetSandboxRequest{TeamID: "team", SandboxID: "sample"})
					if err != nil {
						return nil, err
					}
					return *value, nil
				}},
				{"list", func() (any, error) {
					value, err := c.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "team", Metadata: map[string]string{"marker": "value"}})
					if err != nil {
						return nil, err
					}
					if len(value.Sandboxes) != 1 {
						return nil, fmt.Errorf("wrong list count")
					}
					return value.Sandboxes[0], nil
				}},
			} {
				t.Run(operation.name, func(t *testing.T) {
					value, err := operation.call()
					if err != nil {
						t.Fatal(err)
					}
					encoded, err := json.Marshal(value)
					if err != nil {
						t.Fatal(err)
					}
					var actual map[string]any
					if err := json.Unmarshal(encoded, &actual); err != nil {
						t.Fatal(err)
					}
					for key, want := range sample.fields {
						got, present := actual[key]
						if !present || !reflect.DeepEqual(got, want) {
							t.Fatalf("changed %s: %#v", key, actual)
						}
					}
					if reflect.ValueOf(value).FieldByName("ResponseMetadata").Interface().(ResponseMetadata).RequestID != "nullable-fields" {
						t.Fatal("request ID lost")
					}
				})
			}
		})
	}
}

func TestDomainCursorContinuationClearsNumericPageSize(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		q := r.URL.Query()
		w.Header().Set("X-Acs-Request-ID", fmt.Sprint(calls))
		if calls == 1 {
			if q.Get("pageNumber") != "1" || q.Get("pageSize") != "10" || q.Has("nextToken") {
				t.Error("changed initial query", q)
			}
			fmt.Fprint(w, `{"customDomains":[],"pageNumber":1,"pageSize":10,"total":20,"nextToken":"opaque:cursor"}`)
			return
		}
		if q.Has("pageNumber") || q.Has("pageSize") || q.Get("nextToken") != "opaque:cursor" {
			t.Error("stale numeric arguments", q)
		}
		fmt.Fprint(w, `{"customDomains":[]}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := c.CustomDomain.List(t.Context(), ListCustomDomainsRequest{PageNumber: Ptr(1), PageSize: Ptr(10)})
	if err != nil {
		t.Fatal(err)
	}
	page, err = page.NextPage(t.Context())
	if err != nil || page.ResponseMetadata.RequestID != "2" || calls != 2 {
		t.Fatal(page, err, calls)
	}
}
