package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGatewayPreservesReturnedPublicFields(t *testing.T) {
	present := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		row := map[string]any{"sandboxID": "sample", "templateID": "physical", "teamID": "team", "state": "running", "domain": "test.example", "envdVersion": "0.6.1", "envdAccessToken": "instance-token", "trafficAccessToken": "traffic-token", "cpuCount": 1.5, "memoryMB": 2048, "diskSizeMB": 10240}
		if present {
			row["templateName"] = "actual-name"
			row["resourceTags"] = []any{map[string]any{"tagKey": "stage", "tagType": "custom"}}
			row["serviceExtension"] = map[string]any{"revision": 7}
			row["timeout"] = "future"
			row["apiKey"], row["accessKeySecret"], row["password"] = "secret", "secret", "secret"
			row["network"] = map[string]any{"egressProxy": map[string]any{"address": "proxy", "password": "secret"}}
		}
		w.Header().Set("X-Request-ID", "returned-fields")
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
	for _, present = range []bool{true, false} {
		created, err := c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("physical")})
		if err != nil {
			t.Fatal(err)
		}
		connected, err := c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "team", SandboxID: "sample"})
		if err != nil {
			t.Fatal(err)
		}
		detail, err := c.Sandbox.GetInfo(t.Context(), GetSandboxRequest{TeamID: "team", SandboxID: "sample"})
		if err != nil {
			t.Fatal(err)
		}
		page, err := c.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "team", Metadata: map[string]string{"marker": "value"}})
		if err != nil || len(page.Sandboxes) != 1 {
			t.Fatal(err, page)
		}
		for _, model := range []any{created.Result.Sandbox, connected.Result.Sandbox, *detail, page.Sandboxes[0]} {
			value := reflect.ValueOf(model)
			nameField := value.FieldByName("TemplateName").Interface().(Optional[string])
			tagsField := value.FieldByName("ResourceTags").Interface().(Optional[[]ResourceTagInfo])
			name, _ := nameField.Get()
			tags, _ := tagsField.Get()
			extras := value.FieldByName("ExtraFields").Interface().(map[string]any)
			if pointerValue(value.FieldByName("CPU").Interface().(*float64)) != 1.5 || extras["cpuCount"] != json.Number("1.5") || extras["memoryMB"] != json.Number("2048") || extras["diskSizeMB"] != json.Number("10240") {
				t.Fatal("lost returned allocation", model)
			}
			if present {
				if len(tags) != 1 {
					t.Fatal(tags)
				}
				key, _ := tags[0].TagKey.Get()
				if name != "actual-name" || key != "stage" || tags[0].TagValue.IsSet() || tags[0].ExtraFields["tagType"] != "custom" {
					t.Fatalf("lost returned fields: %#v", model)
				}
				if extras["serviceExtension"].(map[string]any)["revision"] != json.Number("7") {
					t.Fatal("lost safe extension", extras)
				}
				if extras["timeout"] != "future" || !value.FieldByName("Timeout").IsNil() {
					t.Fatal("unadapted service extension was treated as a typed field", model)
				}
			} else if nameField.IsSet() || tagsField.IsSet() {
				t.Fatal("invented absent values", name, tags)
			}
			for _, key := range []string{"apiKey", "accessKeySecret", "password", "accessToken", "trafficAccessToken", "network"} {
				if _, exists := extras[key]; exists {
					t.Fatalf("raw credentials/container retained: %s", key)
				}
			}
			if value.FieldByName("ResponseMetadata").Interface().(ResponseMetadata).RequestID != "returned-fields" {
				t.Fatal("request ID lost")
			}
		}
		if pointerValue(created.Result.Sandbox.AccessToken) != "instance-token" || pointerValue(connected.Result.Sandbox.TrafficAccessToken) != "traffic-token" {
			t.Fatal("connection credentials lost")
		}
	}
}

func TestCreateKeepsNetworkOmissionAndExplicitEmpty(t *testing.T) {
	var actual map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actual = nil
		json.NewDecoder(r.Body).Decode(&actual)
		w.Header().Set("X-Request-ID", "network-refusal")
		w.WriteHeader(400)
		fmt.Fprint(w, `{"code":"ServiceRejected","message":"service decides"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct {
		network *SandboxNetworkCreate
		present bool
		allow   *bool
	}{
		{nil, false, nil}, {&SandboxNetworkCreate{}, true, nil},
		{&SandboxNetworkCreate{AllowInternetAccess: Ptr(false)}, false, Ptr(false)},
		{&SandboxNetworkCreate{AllowInternetAccess: Ptr(true)}, false, Ptr(true)},
		{&SandboxNetworkCreate{AllowInternetAccess: Ptr(false), AllowPublicTraffic: Ptr(false)}, true, Ptr(false)},
	} {
		_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("physical"), Network: sample.network})
		var api *APIError
		if !errors.As(err, &api) || api.Code != "ServiceRejected" || api.RequestID != "network-refusal" {
			t.Fatal(err)
		}
		_, present := actual["network"]
		if present != sample.present {
			t.Fatal("changed network presence", actual)
		}
		if sample.allow != nil && actual["allow_internet_access"] != *sample.allow {
			t.Fatal("lost allow flag", actual)
		}
	}
}

func TestBuildNamePresence(t *testing.T) {
	var actual map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actual = nil
		json.NewDecoder(r.Body).Decode(&actual)
		w.Header().Set("X-Request-ID", "build-refusal")
		w.WriteHeader(400)
		fmt.Fprint(w, `{"code":"InvalidName","message":"service decides"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	recipe, err := FromImage("image")
	if err != nil {
		t.Fatal(err)
	}
	for _, build := range []func(context.Context, BuildTemplateRequest) (*TemplateBuildResult, error){c.Template.Build, c.Template.BuildInBackground} {
		for _, sample := range []struct{ name, alias, want *string }{
			{}, {name: Ptr(""), want: Ptr("")}, {alias: Ptr(""), want: Ptr("")},
			{name: Ptr(""), alias: Ptr("alias"), want: Ptr("alias")},
			{name: Ptr("name"), alias: Ptr("alias"), want: Ptr("name")},
		} {
			_, err := build(t.Context(), BuildTemplateRequest{TeamID: "team", Template: recipe, Name: sample.name, Alias: sample.alias})
			var api *APIError
			if !errors.As(err, &api) || api.RequestID != "build-refusal" {
				t.Fatal(err)
			}
			value, present := actual["name"]
			if present != (sample.want != nil) || present && value != *sample.want {
				t.Fatal("changed name presence", actual)
			}
		}
	}
}

func TestDomainNumericContinuationDropsCursorPageSize(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		q := r.URL.Query()
		n := 1
		if calls == 1 {
			if q.Get("maxResults") != "10" || q.Get("nextToken") != "start" {
				t.Error(q)
			}
		} else {
			n = 2
			if q.Has("maxResults") || q.Has("nextToken") || q.Get("pageNumber") != "2" || q.Get("pageSize") != "5" {
				t.Error(q)
			}
		}
		rows := []any{}
		for i := 0; i < map[int]int{1: 5, 2: 3}[n]; i++ {
			rows = append(rows, map[string]any{"domainName": fmt.Sprintf("%d-%d.test", n, i)})
		}
		w.Header().Set("X-Acs-Request-ID", fmt.Sprint(n))
		json.NewEncoder(w).Encode(map[string]any{"customDomains": rows, "nextToken": nil, "pageNumber": n, "pageSize": 5, "total": 8})
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := c.CustomDomain.List(t.Context(), ListCustomDomainsRequest{MaxResults: Ptr(int32(10)), NextToken: Ptr("start")})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.CustomDomains) != 5 {
		t.Fatal(page)
	}
	page, err = page.NextPage(t.Context())
	if err != nil || len(page.CustomDomains) != 3 || page.ResponseMetadata.RequestID != "2" {
		t.Fatal(page, err)
	}
	_, err = page.NextPage(t.Context())
	if !errors.Is(err, io.EOF) || calls != 2 {
		t.Fatal(err, calls)
	}
}

func TestListNullCursorEndsPage(t *testing.T) {
	for _, sample := range []struct {
		name, items string
		fetch       func(*Client) (any, error)
	}{
		{"Team", "teams", func(c *Client) (any, error) { return c.Team.List(t.Context(), ListTeamsRequest{}) }},
		{"APIKey", "apiKeys", func(c *Client) (any, error) {
			return c.APIKey.List(t.Context(), ListAPIKeysRequest{TeamID: Ptr("team")})
		}},
		{"Template", "templates", func(c *Client) (any, error) {
			return c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "team"})
		}},
		{"Snapshot", "snapshots", func(c *Client) (any, error) {
			return c.Snapshot.List(t.Context(), ListSnapshotsRequest{TeamID: Ptr("team")})
		}},
		{"Volume", "volumes", func(c *Client) (any, error) {
			return c.Volume.List(t.Context(), ListVolumesRequest{TeamID: Ptr("team")})
		}},
		{"CustomDomain", "customDomains", func(c *Client) (any, error) {
			return c.CustomDomain.List(t.Context(), ListCustomDomainsRequest{})
		}},
		{"Sandbox", "sandboxes", func(c *Client) (any, error) {
			return c.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "team", ResourceTags: []ResourceTag{{TagKey: Ptr("stage")}}})
		}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("X-Acs-Request-ID", "terminal-cursor")
				body := map[string]any{sample.items: []any{}, "nextToken": nil}
				if sample.name == "Team" || sample.name == "APIKey" {
					body["pageNumber"], body["pageSize"], body["total"] = 1, 5, 0
				}
				json.NewEncoder(w).Encode(body)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			page, err := sample.fetch(c)
			if err != nil {
				t.Fatal(err)
			}
			value := reflect.ValueOf(page)
			if !value.Elem().FieldByName("NextToken").IsNil() || value.Elem().FieldByName("ResponseMetadata").Interface().(ResponseMetadata).RequestID != "terminal-cursor" {
				t.Fatal("lost terminal cursor or request ID", page)
			}
			result := value.MethodByName("NextPage").Call([]reflect.Value{reflect.ValueOf(t.Context())})
			if result[1].IsNil() || !errors.Is(result[1].Interface().(error), io.EOF) || calls != 1 {
				t.Fatal("terminal page requested continuation", result, calls)
			}
		})
	}
}

func TestMalformedProfileNameKeepsOriginalGatewayName(t *testing.T) {
	const physical = "abx_owned_1_2048_d"
	var submitted map[string]any
	gatewayCalls := 0
	listCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Acs-Request-ID", "profile-name")
		if r.URL.Path == "/sandboxes" {
			gatewayCalls++
			submitted = nil
			json.NewDecoder(r.Body).Decode(&submitted)
			w.WriteHeader(404)
			fmt.Fprint(w, `{"code":"NameRejected","message":"service decides"}`)
			return
		}
		if r.Header.Get("X-Acs-Action") != "ListTemplates" {
			t.Errorf("unexpected request %s %s (action %s)", r.Method, r.URL, r.Header.Get("X-Acs-Action"))
		}
		listCalls++
		if r.URL.Query().Get("prefix") == "abx_owned_" {
			fmt.Fprint(w, `{"templates":[{"templateID":"tagged","teamID":"team","name":"`+physical+`","resourceTags":[{"tagKey":"abx-profile-set","tagValue":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]}]}`)
			return
		}
		fmt.Fprint(w, `{"templates":[{"templateID":"tagged","teamID":"team","name":"`+physical+`","runtimeConfig":{"cpu":1,"memorySize":2048},"resourceTags":[{"tagKey":"abx-profile-set","tagValue":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]}]}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, Credential: exampleRAM{}, APIKey: "fixture", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{physical, "owned"} {
		_, err := c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr(name)})
		var api *APIError
		if !errors.As(err, &api) || api.StatusCode != 404 || api.Code != "NameRejected" || api.RequestID != "profile-name" || submitted["templateName"] != name || keyPresent(submitted, "templateID") {
			t.Fatal("original name did not reach service", submitted, err)
		}
	}
	if gatewayCalls != 2 || listCalls != 2 {
		t.Fatalf("unexpected fallback calls: gateway=%d list=%d", gatewayCalls, listCalls)
	}
	_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr(physical), CPU: Ptr(1.0), MemorySize: Ptr(int32(2048))})
	var invalid *ContractError
	if !errors.As(err, &invalid) || invalid.RequestID != "profile-name" || gatewayCalls != 2 {
		t.Fatal("size selection used malformed group", err, gatewayCalls)
	}
}
