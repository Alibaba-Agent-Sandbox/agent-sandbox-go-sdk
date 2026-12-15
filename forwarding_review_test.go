package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func TestNullListCursorIsTerminal(t *testing.T) {
	for _, ex := range examplesByOperation(t) {
		if controlRoutes[ex.Action].items == "" {
			continue
		}
		t.Run(ex.Action, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				payload := map[string]any{}
				for k, v := range ex.Payload {
					payload[k] = v
				}
				payload["nextToken"] = nil
				payload["requestId"] = "terminal"
				w.Header().Set("x-acs-request-id", "terminal")
				json.NewEncoder(w).Encode(payload)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			m := reflect.ValueOf(c.Resources).FieldByName(ex.Service).MethodByName(ex.Method)
			input := reflect.New(m.Type().In(1))
			if err := json.Unmarshal(ex.Input, input.Interface()); err != nil {
				t.Fatal(err)
			}
			out := m.Call([]reflect.Value{reflect.ValueOf(context.Background()), input.Elem()})
			if !out[1].IsNil() {
				t.Fatal(out[1].Interface())
			}
			page := out[0].Elem()
			if !page.FieldByName("NextToken").IsNil() {
				t.Fatal("null cursor was not omitted")
			}
			meta := page.FieldByName("ResponseMetadata").Interface().(ResponseMetadata)
			if meta.RequestID != "terminal" || meta.StatusCode != 200 {
				t.Fatalf("metadata: %+v", meta)
			}
			next := out[0].MethodByName("NextPage").Call([]reflect.Value{reflect.ValueOf(context.Background())})
			if next[1].IsNil() || !errors.Is(next[1].Interface().(error), io.EOF) {
				t.Fatalf("not terminal: %v", next)
			}
			if calls != 1 {
				t.Fatalf("unexpected requests: %d", calls)
			}
		})
	}
}

func TestNumericDomainContinuationReplacesCursorSize(t *testing.T) {
	var queries []url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query())
		n := len(queries)
		names := []any{map[string]any{"domainName": "one.test"}, map[string]any{"domainName": "two.test"}}
		if n == 2 {
			names = []any{map[string]any{"domainName": "three.test"}}
		}
		w.Header().Set("x-acs-request-id", "domain-page")
		json.NewEncoder(w).Encode(map[string]any{"customDomains": names, "nextToken": nil, "pageNumber": n, "pageSize": 2, "total": 3, "hasMore": n == 1})
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := c.CustomDomain.List(context.Background(), ListCustomDomainsRequest{MaxResults: Ptr(int32(10)), NextToken: Ptr("initial")})
	if err != nil || len(page.CustomDomains) != 2 {
		t.Fatalf("first page %v %v", page, err)
	}
	page, err = page.NextPage(context.Background())
	if err != nil || len(page.CustomDomains) != 1 || pointerValue(page.CustomDomains[0].DomainName) != "three.test" {
		t.Fatalf("next page %v %v", page, err)
	}
	if page.ResponseMetadata.RequestID != "domain-page" {
		t.Fatal("lost request ID")
	}
	_, err = page.NextPage(context.Background())
	if !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	expected := []url.Values{{"maxResults": {"10"}, "nextToken": {"initial"}}, {"pageNumber": {"2"}, "pageSize": {"2"}}}
	if !reflect.DeepEqual(queries, expected) {
		t.Fatalf("queries: %v", queries)
	}
}

func TestTemplateCreateBusinessCombinationsReachService(t *testing.T) {
	cases := []struct {
		name    string
		kind    string
		qos     Optional[string]
		runtime Optional[TemplateRuntimeConfig]
		fields  map[string]any
	}{
		{"default-null-qos", "default", Null[string](), Optional[TemplateRuntimeConfig]{}, map[string]any{"qos": nil}},
		{"default-null-runtime", "default", Optional[string]{}, Null[TemplateRuntimeConfig](), map[string]any{"runtimeConfig": nil}},
		{"default-plan", "default", Some("future-plan"), Optional[TemplateRuntimeConfig]{}, map[string]any{"qos": "future-plan"}},
		{"layer-plan", "layer", Some("future-plan"), Optional[TemplateRuntimeConfig]{}, map[string]any{"qos": "future-plan"}},
		{"layer-runtime", "layer", Optional[string]{}, Some(TemplateRuntimeConfig{CPU: Ptr(0.5)}), map[string]any{"runtimeConfig": map[string]any{"cpu": 0.5}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				expected := map[string]any{"name": "demo", "templateType": tc.kind, "buildConfig": map[string]any{"image": "example.test/base"}}
				for k, v := range tc.fields {
					expected[k] = v
				}
				if !reflect.DeepEqual(body, expected) {
					t.Errorf("body=%v want=%v", body, expected)
				}
				w.Header().Set("x-acs-request-id", "template-service")
				w.WriteHeader(400)
				io.WriteString(w, `{"code":"InvalidParameter","message":"service decision"}`)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Template.Create(context.Background(), CreateTemplateRequest{TeamID: "t", Name: "demo", TemplateType: Ptr(tc.kind), BuildConfig: TemplateBuildConfig{Image: "example.test/base"}, QoS: tc.qos, RuntimeConfig: tc.runtime})
			var api *APIError
			if !errors.As(err, &api) || api.StatusCode != 400 || api.Code != "InvalidParameter" || api.RequestID != "template-service" {
				t.Fatalf("service error: %v", err)
			}
			if calls != 1 {
				t.Fatalf("calls=%d", calls)
			}
		})
	}
}
