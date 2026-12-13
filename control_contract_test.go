package sandbox

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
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
	Payload                             map[string]any
}

func examplesByOperation(t *testing.T) []controlExample {
	t.Helper()
	var examples []controlExample
	if err := json.Unmarshal(controlExamples, &examples); err != nil {
		t.Fatal(err)
	}
	if len(examples) != len(controlRoutes) {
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
	for _, method := range []string{"ListAvailable", "Exists", "AliasExists", "GetTags", "GetBuildStatus", "AssignTags", "RemoveTags", "Build", "BuildInBackground"} {
		expected["Template"][method] = true
	}
	expected["Volume"]["ListAvailable"] = true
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

func TestPreviewResourceScope(t *testing.T) {
	for _, name := range []string{"TemplateCache", "WarmPool"} {
		if _, ok := reflect.TypeFor[Client]().FieldByName(name); ok {
			t.Errorf("unexpected preview client resource %s", name)
		}
	}
}

func TestPreviewRequestFields(t *testing.T) {
	for request, unavailable := range map[reflect.Type][]string{
		reflect.TypeFor[CreateSandboxRequest]():    {"ClientToken", "IdleTimeout", "PausedRetention", "ResourceTags"},
		reflect.TypeFor[UpdateSandboxRequest]():    {"IdleTimeout", "VolumeMounts"},
		reflect.TypeFor[CreateTemplateRequest]():   {"ClientToken"},
		reflect.TypeFor[OAuthConfiguration]():      {"UserAssertionRef"},
		reflect.TypeFor[OAuthProvider]():           {"CredentialRef"},
		reflect.TypeFor[OAuthFederationProvider](): {"CredentialRef", "Scopes", "CustomParameters"},
		reflect.TypeFor[CreateSnapshotRequest]():   {"ClientToken", "SnapshotRetention"},
	} {
		for _, name := range unavailable {
			if _, ok := request.FieldByName(name); ok {
				t.Errorf("%s exposes unsupported field %s", request.Name(), name)
			}
		}
	}
}

// Public arguments and models follow the supplied OpenAPI. Separate HTTP tests
// exercise the actual preview routes with their native service fixtures.
func TestPublicControlExamples(t *testing.T) {
	client, err := NewClient(Config{Endpoint: "https://example.test", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, ex := range examplesByOperation(t) {
		t.Run(ex.Service+"."+ex.Method, func(t *testing.T) {
			method := reflect.ValueOf(client.Resources).FieldByName(ex.Service).MethodByName(ex.Method)
			if !method.IsValid() {
				t.Fatalf("missing method %s.%s", ex.Service, ex.Method)
			}
			input := reflect.New(method.Type().In(1))
			d := json.NewDecoder(bytes.NewReader(ex.Input))
			d.DisallowUnknownFields()
			if err := d.Decode(input.Interface()); err != nil {
				t.Fatal(err)
			}
			req, err := prepareControl(ex.Action, input.Elem().Interface(), false)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(req.query, ex.Query) {
				t.Fatalf("query %v, want %v", req.query, ex.Query)
			}
			var supplied map[string]any
			if err := json.Unmarshal(ex.Input, &supplied); err != nil {
				t.Fatal(err)
			}
			wantPath := map[string]string{}
			body, _ := ex.Body.(map[string]any)
			for key, value := range supplied {
				_, inBody := body[key]
				if _, inQuery := ex.Query[key]; inQuery || inBody {
					continue
				}
				id, ok := value.(string)
				if !ok {
					t.Fatalf("unexpected path field %s", key)
				}
				wantPath[key] = id
			}
			if !reflect.DeepEqual(req.path, wantPath) {
				t.Fatalf("path fields %v, want %v", req.path, wantPath)
			}
			got, err := json.Marshal(req.body)
			if err != nil {
				t.Fatal(err)
			}
			want, err := json.Marshal(ex.Body)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("body %s, want %s", got, want)
			}
			if err := validateControl(ex.Action, "preview response", ex.Payload); err != nil {
				t.Fatal(err)
			}
			shape := method.Type().Out(0).Elem()
			var payload any = ex.Payload
			switch ex.Action {
			case "CreateSandbox", "ConnectSandbox":
				shape = reflect.TypeFor[SandboxConnectionResult]()
			case "GetSandbox", "UpdateSandbox":
				payload = ex.Payload["sandbox"]
			case "AllocateSandboxL4Endpoint":
				payload = ex.Payload["endpoint"]
			}
			data, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			out := reflect.New(shape)
			if err := json.Unmarshal(data, out.Interface()); err != nil {
				t.Fatal(err)
			}
			actual, err := json.Marshal(out.Interface())
			if err != nil {
				t.Fatal(err)
			}
			var decoded any
			if err := json.Unmarshal(actual, &decoded); err != nil || !reflect.DeepEqual(decoded, payload) {
				t.Fatalf("result %s, want %s", actual, data)
			}
		})
	}
}

func TestControlInputPresence(t *testing.T) {
	id := UpdateAPIKeyRequest{TeamID: Ptr("team"), APIKeyID: "key"}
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
	} {
		if _, err := prepareControl("CreateSandbox", bad, false); err == nil {
			t.Fatalf("accepted invalid source %#v", bad)
		}
	}
}

func TestReceiptPresenceAndExtras(t *testing.T) {
	if err := validateControl("DeleteSandbox", "preview response", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	r := wireResponse{Body: map[string]any{"sandbox": map[string]any{"sandboxId": "s", "alias": nil, "memoryMB": json.Number("9007199254740993"), "accessToken": "private"}}}
	out, err := decodeControl[SandboxInfo](r, "sandbox")
	if err != nil {
		t.Fatal(err)
	}
	if out.ExtraFields["memoryMB"] != json.Number("9007199254740993") {
		t.Fatal("numeric extension changed")
	}
	if val, ok := out.ExtraFields["alias"]; !ok || val != nil {
		t.Fatal("lost explicit null")
	}
	if _, ok := out.ExtraFields["accessToken"]; ok {
		t.Fatal("included secret as extra")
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
		if q.Get("volumeName") != "before" {
			t.Errorf("changed original filter: %s", q.Get("volumeName"))
		}
		if q.Get("nextToken") == "page2" && failOnce {
			failOnce = false
			w.WriteHeader(503)
			return
		}
		out := map[string]any{"code": "200", "message": "ok", "requestId": "rid", "volumes": []any{}, "maxResults": 10}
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
	page, err := c.Volume.List(firstCtx, ListVolumesRequest{TeamID: Ptr("t"), Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	name = "after"
	if err != nil || len(page.Volumes) != 0 {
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
	last, err := c.Volume.List(t.Context(), ListVolumesRequest{TeamID: Ptr("t"), Name: Ptr("before"), NextToken: Some("loop")})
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
		out := map[string]any{"code": "200", "message": "ok", "requestId": "id-" + token, "volumes": []any{}, "maxResults": 1}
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
	first, err := c.Volume.List(t.Context(), ListVolumesRequest{TeamID: Ptr("t")})
	if err != nil || first.ResponseMetadata.RequestID != "id-" {
		t.Fatal(first, err)
	}
	alias := *first
	type read struct {
		page *VolumePage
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
	const path = "/pop/2026-08-20/teams/t%2Fx%20%2B%3F%E6%B1%89"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != path {
			t.Errorf("escaped path %q; want %q", r.URL.EscapedPath(), path)
		}
		w.Header().Set("X-Acs-Request-Id", "header-id")
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "200", "requestId": "body-id", "message": "ok", "team": map[string]any{"teamID": team, "teamName": "from-wire"}})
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
	if pointerValue(out.RequestID) != "body-id" || out.ResponseMetadata.RequestID != "body-id" || out.Team.ResponseMetadata.RequestID != "body-id" || pointerValue(out.Team.Name) != "from-wire" {
		t.Fatal("unexpected receipt, nested metadata, or additional field")
	}
	ack, err := decodeControl[OperationSuccessResult](wireResponse{Body: map[string]any{}, Metadata: ResponseMetadata{StatusCode: 204, RequestID: "header-only"}}, "")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(ack)
	if err != nil || string(data) != "{}" || pointerValue(ack.RequestID) != "header-only" || ack.Code != nil || ack.Message != nil {
		t.Fatalf("bad empty acknowledgement %s, %v", data, err)
	}
}

func TestMalformedPreviewConnectionRetainsOnlyScopedID(t *testing.T) {
	for _, tc := range []struct{ team, id, want string }{{"t", "requested", "requested"}, {"other", "requested", ""}, {"t", "other", ""}, {"t", "invalid/id", ""}} {
		t.Run(tc.team+"-"+tc.id, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{"teamID": tc.team, "sandboxID": tc.id})
			}))
			defer server.Close()
			client, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "example", APIKeyTeamID: "t"})
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.Sandbox.Connect(context.Background(), ConnectSandboxRequest{TeamID: "t", SandboxID: "requested"})
			var failure *ContractError
			if !errors.As(err, &failure) || failure.SandboxID != tc.want {
				t.Fatalf("invalid receipt error %#v, %v", failure, err)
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
			if err := validateControl(action, "preview response", example.Payload); err == nil {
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
	var invalid *ContractError
	if !errors.As(err, &invalid) || page != nil {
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
				case "DescribeApiKey":
					_, _ = io.WriteString(w, `{"code":"200","requestId":"rid","message":"ok","apiKey":{"teamID":"t","apiKeyID":"key"}}`)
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
			_, err = c.APIKey.Reset(context.Background(), ResetAPIKeyRequest{TeamID: Ptr("t"), APIKeyID: "key"})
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
		{"E2b-Sandbox-Id": {"reserved"}}, {"e2B-Sandbox-PoRt": {"8000"}},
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
		_, err := io.WriteString(compressed, `{"code":"200","message":"ok","requestId":"compressed-page","teams":[],"pageNumber":1,"pageSize":20,"total":0}`)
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

// Run each regional fixture through the public, signed client. The independent
// fixture describes the production version, including the two JSON array queries.
func TestRegionalPublicRoutes(t *testing.T) {
	for _, ex := range examplesByOperation(t) {
		if !strings.HasPrefix(ex.Path, "/pop/2026-08-20/") {
			continue
		}
		t.Run(ex.Action, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != ex.Verb || r.URL.EscapedPath() != ex.Path || r.Header.Get("x-acs-action") != ex.Action ||
					r.Header.Get("x-acs-version") != "2026-08-20" || !strings.HasPrefix(r.Header.Get("Authorization"), "ACS3-HMAC-SHA256 ") {
					t.Error("unexpected regional operation or signature")
				}
				if !reflect.DeepEqual(r.URL.Query(), ex.Query) {
					t.Fatalf("query %v, want %v", r.URL.Query(), ex.Query)
				}
				raw, err := io.ReadAll(r.Body)
				var body any
				if err != nil {
					t.Error(err)
				}
				if len(raw) > 0 {
					if err := json.Unmarshal(raw, &body); err != nil {
						t.Error(err)
					}
				}
				if !reflect.DeepEqual(body, ex.Body) {
					t.Error("unexpected regional request body")
				}
				w.Header().Set("x-acs-request-id", "regional-http")
				if err := json.NewEncoder(w).Encode(ex.Payload); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			method := reflect.ValueOf(c.Resources).FieldByName(ex.Service).MethodByName(ex.Method)
			input := reflect.New(method.Type().In(1))
			if err := json.Unmarshal(ex.Input, input.Interface()); err != nil {
				t.Fatal(err)
			}
			out := method.Call([]reflect.Value{reflect.ValueOf(context.Background()), input.Elem()})
			if !out[1].IsNil() {
				t.Fatal(out[1].Interface())
			}
			result := out[0].Interface()
			meta := out[0].Elem().FieldByName("ResponseMetadata").Interface().(ResponseMetadata)
			if meta.StatusCode != 200 || meta.RequestID == "" {
				t.Fatal("missing response metadata")
			}
			raw, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, ex.Payload) {
				t.Error("unexpected typed regional response")
			}
		})
	}
}
