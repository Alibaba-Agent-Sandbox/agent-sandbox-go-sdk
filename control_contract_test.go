package sandbox

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

// Contract examples are synthetic and independently maintained from the Go generator.
//
//go:embed internal/contract/testdata/operations.json
var controlExamples []byte

type controlExample struct {
	Action, Service, Method, Verb, Path string
	Input                               json.RawMessage
	Query                               url.Values
	Body                                any
	Status                              int
	Payload                             map[string]any
}

func examplesByOperation(t *testing.T) []controlExample {
	t.Helper()
	var examples []controlExample
	if err := json.Unmarshal(controlExamples, &examples); err != nil {
		t.Fatal(err)
	}
	if len(examples) != len(controlRoutes) || len(examples) != 45 {
		t.Fatalf("unexpected coverage: %d", len(examples))
	}
	visited := make(map[string]bool)
	for _, e := range examples {
		if _, ok := controlRoutes[e.Action]; !ok || visited[e.Action] {
			t.Fatalf("unmapped or repeated %s", e.Action)
		}
		visited[e.Action] = true
	}
	return examples
}

func TestExportedResourceMethods(t *testing.T) {
	expected := map[string]map[string]bool{}
	for _, operation := range examplesByOperation(t) {
		if expected[operation.Service] == nil {
			expected[operation.Service] = map[string]bool{}
		}
		expected[operation.Service][operation.Method] = true
	}
	// FromConnection binds an existing receipt and performs no resource operation.
	expected["Sandbox"]["FromConnection"] = true
	expected["Sandbox"]["GetMetrics"] = true
	resources := reflect.TypeFor[Resources]()
	if resources.NumField() != len(expected) {
		t.Fatalf("public resources %d, expected %d", resources.NumField(), len(expected))
	}
	for i := 0; i < resources.NumField(); i++ {
		field := resources.Field(i)
		service := reflect.PointerTo(field.Type)
		actual := map[string]bool{}
		for i := 0; i < service.NumMethod(); i++ {
			actual[service.Method(i).Name] = true
		}
		if !reflect.DeepEqual(actual, expected[field.Name]) {
			t.Errorf("%s public methods %v, expected %v", field.Name, actual, expected[field.Name])
		}
	}
}

func TestTargetControlMethods(t *testing.T) {
	for _, ex := range examplesByOperation(t) {
		t.Run(ex.Service+"."+ex.Method, func(t *testing.T) {
			var calls int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != ex.Verb || r.URL.EscapedPath() != ex.Path || r.Header.Get("x-acs-action") != ex.Action || r.Header.Get("x-acs-version") != strings.Split(ex.Path, "/")[2] || !strings.HasPrefix(r.Header.Get("Authorization"), "ACS3-HMAC-SHA256 ") {
					t.Errorf("incorrect route or signing: %s %s", r.Method, r.URL.EscapedPath())
				}
				actual := r.URL.Query()
				if !reflect.DeepEqual(actual, ex.Query) {
					t.Errorf("query = %v; want %v", actual, ex.Query)
				}
				data, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				var body any
				if len(data) > 0 {
					if err := json.Unmarshal(data, &body); err != nil {
						t.Error(err)
					}
				}
				if !reflect.DeepEqual(body, ex.Body) {
					t.Errorf("body = %#v; want %#v", body, ex.Body)
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("x-acs-request-id", "header-request")
				w.WriteHeader(ex.Status)
				if err := json.NewEncoder(w).Encode(ex.Payload); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			m := reflect.ValueOf(c.Resources).FieldByName(ex.Service).MethodByName(ex.Method)
			if !m.IsValid() {
				t.Fatalf("missing exported method %s.%s", ex.Service, ex.Method)
			}
			input := reflect.New(m.Type().In(1))
			decoder := json.NewDecoder(bytes.NewReader(ex.Input))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(input.Interface()); err != nil {
				t.Fatal(err)
			}
			out := m.Call([]reflect.Value{reflect.ValueOf(context.Background()), input.Elem()})
			if !out[1].IsNil() {
				t.Fatal(out[1].Interface())
			}
			if calls != 1 {
				t.Fatalf("sent %d calls", calls)
			}
			var result any = out[0].Interface()
			var expected any = ex.Payload
			if sb, ok := result.(*Sandbox); ok {
				if sb.SandboxID != "s" || sb.TeamID != "t" {
					t.Fatalf("wrong handle %s", sb.SandboxID)
				}
				result = sb.Result
			}
			switch ex.Action {
			case "CreateTemplate", "GetTemplate", "UpdateTemplate":
				projected := maps.Clone(ex.Payload)
				row := maps.Clone(projected["template"].(map[string]any))
				row["templateType"] = "default"
				projected["template"] = row
				expected = projected
			case "ListTemplates":
				projected := maps.Clone(ex.Payload)
				row := maps.Clone(projected["templates"].([]any)[0].(map[string]any))
				row["templateType"] = "default"
				projected["templates"] = []any{row}
				expected = projected
			case "ListSnapshots":
				projected := maps.Clone(ex.Payload)
				projected["requestId"] = "header-request"
				expected = projected
			case "GetSandbox", "UpdateSandbox":
				expected = ex.Payload["sandbox"]
			case "AllocateSandboxL4Endpoint":
				expected = ex.Payload["endpoint"]
			}
			meta := reflect.ValueOf(result).Elem().FieldByName("ResponseMetadata").Interface().(ResponseMetadata)
			if meta.StatusCode != ex.Status || meta.RequestID == "" {
				t.Fatalf("status %d requestID %q", meta.StatusCode, meta.RequestID)
			}
			raw, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, expected) {
				t.Errorf("result = %v; want %v", got, expected)
			}
		})
	}
}

func TestControlInputPresence(t *testing.T) {
	id := UpdateAPIKeyRequest{TeamID: "team", APIKeyID: "key"}
	p, err := prepareControl("UpdateApiKey", id, false)
	if err != nil || p.body != nil {
		t.Fatalf("omitted body = %#v, %v", p.body, err)
	}
	p, err = prepareControl("UpdateApiKey", id, true)
	if err != nil || p.body == nil || len(p.body) != 0 {
		t.Fatalf("empty body = %#v, %v", p.body, err)
	}
	id.AllowedVPCs = Null[[]string]()
	p, err = prepareControl("UpdateApiKey", id, false)
	v, ok := p.body["allowedVpcs"]
	if err != nil || !ok || v != nil {
		t.Fatalf("null field = %#v, %v", p.body, err)
	}
	id.AllowedVPCs = Some([]string{})
	p, err = prepareControl("UpdateApiKey", id, false)
	if err != nil || !reflect.DeepEqual(p.body["allowedVpcs"], []any{}) {
		t.Fatalf("empty slice = %#v, %v", p.body, err)
	}
	if _, err := prepareControl("UpdateApiKey", id, true); err == nil {
		t.Error("accepted empty body and supplied fields")
	}
	p, err = prepareControl("CreateSandbox", CreateSandboxRequest{TeamID: "t", TemplateID: Ptr("tpl"), AutoResume: Ptr(false), Timeout: Ptr(int32(0)), Metadata: map[string]string{}}, false)
	if err != nil || p.body["autoResume"] != false || p.body["timeout"] != json.Number("0") || !reflect.DeepEqual(p.body["metadata"], map[string]any{}) {
		t.Fatalf("zero values lost: %#v, %v", p.body, err)
	}
	for _, bad := range []CreateSandboxRequest{
		{TeamID: "t"},
		{TeamID: "t", TemplateID: Ptr("tpl"), TemplateName: Ptr("name")},
		{TeamID: "t", SnapshotID: Ptr("invalid-uuid")},
		{TeamID: "t", TemplateID: Ptr("tpl"), Timeout: Ptr(int32(30)), IdleTimeout: Ptr(int64(60))},
	} {
		if _, err := prepareControl("CreateSandbox", bad, false); err == nil {
			t.Fatalf("accepted invalid source/timeout %#v", bad)
		}
	}
}

func TestReceiptPresenceAndExtras(t *testing.T) {
	var contractErr *ContractError
	if err := validateControl("DeleteSandbox", "response", map[string]any{}); !errors.As(err, &contractErr) {
		t.Fatalf("accepted incomplete target receipt: %v", err)
	}
	for _, key := range []string{"alias", "clientID", "envdVersion", "memoryMB", "diskSizeMB"} {
		row := map[string]any{"sandboxId": "s", "teamId": "t", "state": "running", "onTimeout": "kill", "autoResume": false, key: nil}
		if err := validateControl("GetSandbox", "response", map[string]any{"code": "OK", "message": "", "requestId": "rid", "sandbox": row}); err != nil {
			t.Errorf("could not read returned instance property %s: %v", key, err)
		}
	}
	if _, err := decodeControl[SandboxInfo](wireResponse{Body: map[string]any{}}, "sandbox"); err == nil {
		t.Fatal("accepted absent instance")
	}
}

func TestControlPager(t *testing.T) {
	var tokens, overrides []string
	failOnce := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		tokens = append(tokens, q.Get("nextToken"))
		overrides = append(overrides, r.Header.Get("X-Single-Page"))
		w.Header().Set("X-Acs-Request-Id", "request-"+q.Get("nextToken"))
		if q.Get("name") != "before" {
			t.Errorf("changed original filter: %s", q.Get("name"))
		}
		if q.Get("nextToken") == "page2" && failOnce {
			failOnce = false
			w.WriteHeader(503)
			return
		}
		out := map[string]any{"code": "200", "message": "ok", "requestId": "rid", "teams": []any{}, "maxResults": 10}
		switch q.Get("nextToken") {
		case "":
			out["nextToken"] = "page2"
		case "loop":
			out["nextToken"] = "loop"
		}
		_ = json.NewEncoder(w).Encode(out)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	name := "before"
	firstCtx, cancel := context.WithCancel(t.Context())
	page, err := c.Team.List(firstCtx, ListTeamsRequest{Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	name = "after"
	if err != nil || len(page.Teams) != 0 {
		t.Fatalf("empty intermediary page: %v", err)
	}
	if _, err = page.NextPage(t.Context(), http.Header{"X-Single-Page": {"once"}}); err == nil {
		t.Fatal("lost 503")
	}
	if _, err = page.NextPage(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err = page.NextPage(t.Context()); !errors.Is(err, io.EOF) {
		t.Fatalf("end of pages: %v", err)
	}
	if !reflect.DeepEqual(tokens, []string{"", "page2", "page2"}) || !reflect.DeepEqual(overrides, []string{"", "once", ""}) {
		t.Fatalf("requests %v, overrides %v", tokens, overrides)
	}
	last, err := c.Team.List(t.Context(), ListTeamsRequest{Name: Ptr("before"), NextToken: Some("loop")})
	var paginationErr *PaginationError
	if !errors.As(err, &paginationErr) || last == nil || paginationErr.LastResult != last || paginationErr.RequestID != last.ResponseMetadata.RequestID || paginationErr.RequestID == "" {
		t.Fatalf("repeated cursor: %v", err)
	}
	if _, err = last.NextPage(t.Context()); !errors.Is(err, io.EOF) {
		t.Fatalf("pager kept invalid cursor: %v", err)
	}
}

func TestListPageCopiesSerializeContinuation(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("nextToken")
		out := map[string]any{"code": "200", "message": "ok", "requestId": "id-" + token, "teams": []any{}, "maxResults": 1}
		switch token {
		case "":
			out["nextToken"] = "two"
		case "two":
			close(entered)
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
			out["nextToken"] = "three"
		case "three":
		default:
			t.Errorf("unexpected page cursor %q", token)
		}
		_ = json.NewEncoder(w).Encode(out)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	first, err := c.Team.List(t.Context(), ListTeamsRequest{})
	if err != nil || first.ResponseMetadata.RequestID != "id-" {
		t.Fatal(first, err)
	}
	alias := *first
	type read struct {
		page *TeamPage
		err  error
	}
	done := make(chan read, 1)
	go func() {
		page, err := alias.NextPage(t.Context())
		done <- read{page, err}
	}()
	select {
	case <-entered:
	case early := <-done:
		t.Fatalf("second page finished before receiving the cursor: %v", early.err)
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	_, cancelledErr := first.NextPage(cancelled)
	close(release)
	if !errors.Is(cancelledErr, context.Canceled) {
		t.Fatalf("concurrent wait: %v", cancelledErr)
	}
	second := <-done
	if second.err != nil || second.page.ResponseMetadata.RequestID != "id-two" {
		t.Fatal(second)
	}
	third, err := second.page.NextPage(t.Context())
	if err != nil || third.ResponseMetadata.RequestID != "id-three" {
		t.Fatal(third, err)
	}
	if _, err = first.NextPage(t.Context()); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

func TestScopedIDsAndResponseMetadata(t *testing.T) {
	const team = "t/x +?汉"
	const path = "/pop/2026-12-15/teams/t%2Fx%20%2B%3F%E6%B1%89"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != path {
			t.Errorf("escaped path %q; want %q", r.URL.EscapedPath(), path)
		}
		w.Header().Set("X-Acs-Request-Id", "header-id")
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "200", "requestId": "body-id", "message": "ok", "team": map[string]any{"teamId": team, "futureField": true}})
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.Team.GetInfo(context.Background(), GetTeamRequest{TeamID: team})
	if err != nil {
		t.Fatal(err)
	}
	if pointerValue(out.RequestID) != "body-id" || out.ResponseMetadata.RequestID != "body-id" || out.Team.ResponseMetadata.RequestID != "body-id" || out.Team.ExtraFields["futureField"] != true {
		t.Fatal("unexpected receipt, nested metadata, or additional field")
	}
}

func TestMalformedCreateRetainsOnlyScopedID(t *testing.T) {
	for _, tc := range []struct{ team, id, want string }{{"t", "requested", "requested"}, {"other", "requested", ""}, {"t", "other", ""}, {"t", "invalid/id", ""}} {
		t.Run(tc.team+"-"+tc.id, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{"sandbox": map[string]any{"teamId": tc.team, "sandboxId": tc.id}})
			}))
			defer s.Close()
			c, err := NewClient(Config{Endpoint: s.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Sandbox.Create(context.Background(), CreateSandboxRequest{TeamID: "t", TemplateID: Ptr("tpl"), SandboxID: Ptr("requested")})
			var failure *ContractError
			if !errors.As(err, &failure) || failure.SandboxID != tc.want {
				t.Fatalf("invalid contract error = %#v, %v", failure, err)
			}
		})
	}
}

func TestMissingListAndEnvelopeIdentities(t *testing.T) {
	for _, action := range []string{"GetTeam", "GetVolume", "DescribeApiKey", "GetSnapshot"} {
		for _, example := range examplesByOperation(t) {
			if example.Action != action {
				continue
			}
			for key, v := range example.Payload {
				if _, ok := v.(map[string]any); ok {
					example.Payload[key] = map[string]any{}
				}
			}
			if err := validateControl(action, "response", example.Payload); err == nil {
				t.Errorf("%s accepted an object with no identity", action)
			}
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"requestId": "rid", "code": "200", "message": "ok"})
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := c.Team.List(context.Background(), ListTeamsRequest{})
	var invalid *PaginationError
	if !errors.As(err, &invalid) || page == nil || invalid.LastResult != page || pointerValue(page.RequestID) != "rid" {
		t.Fatalf("missing list: %v", err)
	}
	nullSlice := Some([]string(nil))
	value, isValue := nullSlice.Get()
	if !nullSlice.IsNull() || isValue || value != nil {
		t.Fatal("nil slice should serialize and read as explicit null")
	}
}

// Fixed vectors from the Python SDK candidate and Alibaba Cloud Tea OpenAPI 0.4.8,
// using an offline test credential, fixed nonce/date, and the signed transmitted bytes.
//
//go:embed internal/contract/testdata/signatures.json
var pythonSignatures []byte

func TestPythonControlSignatures(t *testing.T) {
	var cases []struct {
		Name, URL string
		Headers   map[string]string
	}
	if err := json.Unmarshal(pythonSignatures, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, tc.URL, nil)
			if err != nil {
				t.Fatal(err)
			}
			for k, v := range tc.Headers {
				if k != "authorization" && k != "host" {
					req.Header.Set(k, v)
				}
			}
			got := authorization(req, tc.Headers["x-acs-content-sha256"], "test-id", "test-secret")
			if got != tc.Headers["authorization"] {
				t.Fatalf("signed headers or canonical bytes differ from Python: %s", tc.Name)
			}
		})
	}
}

// A response can disappear after the service receives a Team Key reset. Replaying
// the bodyless POST could rotate the key twice even when a caller supplied a trace key.
func TestLostBodylessMutationWithIdempotencyHeader(t *testing.T) {
	for _, header := range []string{"Idempotency-Key", "X-Idempotency-Key"} {
		t.Run(header, func(t *testing.T) {
			var count atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Header.Get("x-acs-action") {
				case "ListTeams":
					_, _ = io.WriteString(w, `{"teams":[]}`)
				case "ResetApiKey":
					count.Add(1)
					if r.Header.Get(header) != "operation-1" {
						t.Error("application header was lost")
					}
					body, err := io.ReadAll(r.Body)
					if err != nil || len(body) != 0 {
						t.Errorf("mutation body: %v", err)
					}
					conn, _, err := w.(http.Hijacker).Hijack()
					if err != nil {
						t.Error(err)
						return
					}
					_ = conn.Close()
				default:
					t.Errorf("unexpected action")
				}
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			c, err = c.WithAPIHeaders(http.Header{header: []string{"operation-1"}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = c.Team.List(context.Background(), ListTeamsRequest{}); err != nil {
				t.Fatal(err)
			}
			_, err = c.APIKey.Reset(context.Background(), ResetAPIKeyRequest{TeamID: "t", APIKeyID: "key"})
			if writes := count.Load(); err == nil || writes != 1 {
				t.Fatalf("received %d writes after response loss, error present=%t", writes, err != nil)
			}
		})
	}
}

func TestControlApplicationHeaders(t *testing.T) {
	c, err := NewClient(Config{Endpoint: "https://example.invalid", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range []http.Header{
		{"X-Trace": {"a"}, "x-trace": {"b"}}, {"X-Trace": {" trailing "}}, {"X-Trace": {"bad\nvalue"}},
		{"X-Acs-Signature-Nonce": {"override"}}, {"Authorization": {"override"}}, {"E2b-Traffic-Access-Token": {"override"}},
	} {
		if _, err := c.WithAPIHeaders(h); err == nil {
			t.Fatal("accepted invalid or reserved application header")
		}
	}
	view, err := c.WithAPIHeaders(http.Header{"X-Acs-Trace-Id": {"request-header"}, "X-Tab": {"a\tb"}})
	if err != nil || view.headers.Get("X-Acs-Trace-Id") != "request-header" || view.headers.Get("X-Tab") != "a\tb" || len(c.headers) != 0 {
		t.Fatalf("unexpected header view %v", err)
	}
}

func TestControlExplicitGzip(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept-Encoding") != "gzip" {
			t.Error("missing explicit gzip header")
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("X-Acs-Request-Id", "compressed-page")
		compressed := gzip.NewWriter(w)
		_, err := io.WriteString(compressed, `{"teams":[]}`)
		if err != nil {
			t.Error(err)
		}
		if err := compressed.Close(); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	c, err = c.WithAPIHeaders(http.Header{"Accept-Encoding": {"gzip"}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := c.Team.List(context.Background(), ListTeamsRequest{})
	if err != nil || page.ResponseMetadata.RequestID != "compressed-page" || len(page.Teams) != 0 {
		t.Fatalf("explicit gzip page: %v", err)
	}
}

func TestTargetExplicitTemplateTypeIsNotDefaulted(t *testing.T) {
	for name, value := range map[string]any{"layer": "layer", "unknown": "future", "empty": "", "null": nil} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				row := map[string]any{"templateId": "tpl", "name": "app", "teamId": "t", "templateType": value,
					"status": map[string]any{"state": "ready"}, "resourceTags": []any{}}
				if value != "layer" {
					row["qos"] = "economy"
				}
				json.NewEncoder(w).Encode(map[string]any{"template": row, "code": "200", "message": "ok", "requestId": "request"})
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			result, err := c.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: "t", TemplateID: "tpl"})
			if value == "layer" {
				if err != nil || pointerValue(result.Template.TemplateType) != "layer" {
					t.Fatal(result, err)
				}
				return
			}
			var invalid *ContractError
			if !errors.As(err, &invalid) {
				t.Fatalf("invalid template type accepted: %v", err)
			}
		})
	}
}

func TestTemplatePagesRetainPrefixAndExtendedBuildReceipt(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Query().Has("prefix") || r.URL.Query().Get("maxResults") != "1" {
			t.Error(r.URL.Query())
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		next, name := "second", "app"
		if r.URL.Query().Get("nextToken") == "second" {
			next, name = "", "App"
		}
		row := map[string]any{"templateId": "t1", "name": name, "teamId": "t", "status": map[string]any{"state": "ready"}, "resourceTags": []any{}, "qos": "economy",
			"runtimeConfig": map[string]any{"sandboxConfig": map[string]any{"generation": 1}},
			"buildConfig":   map[string]any{"copy": map[string]any{"enabled": false, "image": "image"}, "envdInject": map[string]any{"enabled": true}, "acrInstanceId": "source"}}
		body := map[string]any{"code": "200", "message": "ok", "requestId": "page", "templates": []any{row}, "maxResults": 1}
		if next != "" {
			body["nextToken"] = next
		}
		json.NewEncoder(w).Encode(body)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	prefix := "App"
	page, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "t", Prefix: &prefix, MaxResults: Ptr(int32(1))})
	if err != nil {
		t.Fatal(err)
	}
	prefix = "changed" // Pagination retains the filter used to create it.
	if err != nil || len(page.Templates) != 0 || pointerValue(page.NextToken) != "second" {
		t.Fatal(page, err)
	}
	page, err = page.NextPage(t.Context())
	if err != nil || len(page.Templates) != 1 {
		t.Fatal(page, err)
	}
	item := page.Templates[0]
	if pointerValue(item.BuildConfig.EnvdInject.Enabled) != true || item.BuildConfig.Copy.Enabled == nil || *item.BuildConfig.Copy.Enabled ||
		pointerValue(item.RuntimeConfig.SandboxConfig.Generation) != 1 || pointerValue(item.BuildConfig.Copy.Image) != "image" || calls != 2 {
		t.Fatal(item)
	}
	for _, value := range []*string{nil, Ptr("")} {
		first, err := c.Template.List(t.Context(), ListTemplatesRequest{TeamID: "t", Prefix: value, MaxResults: Ptr(int32(1))})
		if err != nil || len(first.Templates) != 1 || pointerValue(first.Templates[0].Name) != "app" {
			t.Fatal(first, err)
		}
	}
}

func TestTargetInstanceDetailExtensionsAndRecovery(t *testing.T) {
	base := map[string]any{"sandboxId": "instance", "teamId": "team", "state": "running", "onTimeout": "kill", "autoResume": false}
	detail := maps.Clone(base)
	for key, value := range map[string]any{"alias": nil, "clientID": "client", "accountID": "account", "userID": "user",
		"envdVersion": "0.6.1", "envdAccessToken": "instance-test", "memoryMB": 1024, "diskSizeMB": 2048, "sandboxIdleTimeoutInSeconds": 0,
		"network":      map[string]any{"rules": map[string]any{"service.test": []any{map[string]any{"transform": map[string]any{"headers": map[string]any{"X": "case"}}}}}},
		"volumeMounts": []any{map[string]any{"name": "vol", "path": "/mnt/vol"}}} {
		detail[key] = value
	}
	foreign := maps.Clone(base)
	foreign["teamId"] = "another-team"
	remaining := []map[string]any{detail, base, foreign}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Acs-Request-Id", "case-request")
		value := remaining[0]
		remaining = remaining[1:]
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "OK", "message": "", "requestId": "case-request", "sandbox": value})
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	info, err := client.Sandbox.GetInfo(t.Context(), GetSandboxRequest{TeamID: "team", SandboxID: "instance"})
	if err != nil {
		t.Fatal(err)
	}
	account, _ := info.AccountID.Get()
	token, _ := info.EnvdAccessToken.Get()
	uid, _ := info.UserID.Get()
	mem, _ := info.MemoryMB.Get()
	idle, hasIdle := info.SandboxIdleTimeoutInSeconds.Get()
	rules, hasRules := info.Network.Rules.Get()
	if !info.Alias.IsNull() || uid != "user" || account != "account" || token != "instance-test" || mem != 1024 || !hasIdle || idle != 0 || !hasRules || len(rules["service.test"]) != 1 || info.VolumeMounts[0].Path != "/mnt/vol" {
		t.Fatal(info)
	}
	for _, want := range []string{"instance", ""} {
		_, err = client.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("tpl")})
		var failure *ContractError
		if !errors.As(err, &failure) || failure.SandboxID != want || failure.RequestID != "case-request" {
			t.Fatal(err, failure)
		}
	}
	if len(remaining) != 0 {
		t.Fatal("requests left", len(remaining))
	}

}

func TestBoundSandboxControlCalls(t *testing.T) {
	byAction := map[string]controlExample{}
	for _, example := range examplesByOperation(t) {
		byAction[example.Action] = example
	}
	for _, action := range []string{"GetSandbox", "UpdateSandbox", "PauseSandbox", "AllocateSandboxL4Endpoint", "DeleteSandbox"} {
		t.Run(action, func(t *testing.T) {
			ex := byAction[action]
			count := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count++
				if r.URL.EscapedPath() != ex.Path || r.Method != ex.Verb || r.Header.Get("x-acs-action") != action {
					t.Errorf("wrong bound request %s %s", r.Method, r.URL.EscapedPath())
				}
				var body any
				if r.ContentLength > 0 {
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Error(err)
					}
				}
				if !reflect.DeepEqual(body, ex.Body) {
					t.Errorf("wrong arguments: %v; want %v", body, ex.Body)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(ex.Status)
				if e := json.NewEncoder(w).Encode(ex.Payload); e != nil {
					t.Error(e)
				}
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			receipt := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{TeamID: Ptr("t"), SandboxID: "s"}}
			sb, err := c.Sandbox.FromConnection(receipt, DataConnection{URL: server.URL, DirectURL: server.URL, Version: "0.6.1"})
			if err != nil {
				t.Fatal(err)
			}
			var meta ResponseMetadata
			ctx := t.Context()
			switch action {
			case "GetSandbox":
				r, e := sb.GetInfo(ctx)
				if e != nil || pointerValue(r.SandboxID) != "s" {
					t.Fatal("wrong sandbox", e)
				}
				meta = r.ResponseMetadata
			case "UpdateSandbox":
				if _, e := sb.Update(ctx, UpdateSandboxRequest{SandboxID: "foreign"}); e == nil || count != 0 {
					t.Fatal("foreign instance made a request")
				}
				var req UpdateSandboxRequest
				if e := json.Unmarshal(ex.Input, &req); e != nil {
					t.Fatal(e)
				}
				req.SandboxID, req.TeamID = "", ""
				r, e := sb.Update(ctx, req)
				if e != nil || pointerValue(r.SandboxID) != "s" {
					t.Fatal("wrong update", e)
				}
				meta = r.ResponseMetadata
			case "PauseSandbox":
				r, e := sb.Pause(ctx, Ptr(false))
				if e != nil {
					t.Fatal(e)
				}
				meta = r.ResponseMetadata
			case "AllocateSandboxL4Endpoint":
				r, e := sb.AllocateL4Endpoint(ctx, 8080, Ptr("tcp"))
				if e != nil || r.InternalPort != 8080 || r.Port != 12345 {
					t.Fatal("wrong endpoint", e)
				}
				meta = r.ResponseMetadata
			case "DeleteSandbox":
				r, e := sb.Kill(ctx)
				if e != nil {
					t.Fatal(e)
				}
				meta = r.ResponseMetadata
			}
			if count != 1 || meta.StatusCode != ex.Status || meta.RequestID != "body-request" {
				t.Fatalf("unexpected per-call response, HTTP %d, request ID %q, count %d", meta.StatusCode, meta.RequestID, count)
			}
		})
	}
}
