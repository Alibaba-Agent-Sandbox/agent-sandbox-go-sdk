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
	Status                              int
	Payload                             map[string]any
}

func examplesByOperation(t *testing.T) []controlExample {
	t.Helper()
	var examples []controlExample
	if err := json.Unmarshal(controlExamples, &examples); err != nil {
		t.Fatal(err)
	}
	if len(examples) != len(controlRoutes) || len(examples) != 37 {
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

func TestPreviewResourceScope(t *testing.T) {
	for _, name := range []string{"TemplateCache", "WarmPool"} {
		if _, ok := reflect.TypeFor[Client]().FieldByName(name); ok {
			t.Errorf("unexpected preview client resource %s", name)
		}
	}
}

func TestTargetControlMethods(t *testing.T) {
	for _, ex := range examplesByOperation(t) {
		t.Run(ex.Service+"."+ex.Method, func(t *testing.T) {
			var calls int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != ex.Verb || r.URL.EscapedPath() != ex.Path || r.Header.Get("x-acs-action") != ex.Action || r.Header.Get("x-acs-version") != "2026-12-15" || !strings.HasPrefix(r.Header.Get("Authorization"), "ACS3-HMAC-SHA256 ") {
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
			c, err := newClient(Config{Endpoint: server.URL, Credential: exampleRAM{}}, true)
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
	if err := validateControl("DeleteSandbox", "preview response", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	var contractErr *ContractError
	if err := validateControl("DeleteSandbox", "response", map[string]any{}); !errors.As(err, &contractErr) {
		t.Fatalf("accepted incomplete target receipt: %v", err)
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
	var tokens []string
	failOnce := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		tokens = append(tokens, q.Get("nextToken"))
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
	c, err := newClient(Config{Endpoint: server.URL, Credential: exampleRAM{}}, true)
	if err != nil {
		t.Fatal(err)
	}
	name := "before"
	p, err := c.Team.Pages(ListTeamsRequest{Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	name = "after"
	page, err := p.NextPage(context.Background())
	if err != nil || len(page.Teams) != 0 {
		t.Fatalf("empty intermediary page: %v", err)
	}
	if _, err = p.NextPage(context.Background()); err == nil {
		t.Fatal("lost 503")
	}
	if _, err = p.NextPage(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err = p.NextPage(context.Background()); !errors.Is(err, io.EOF) {
		t.Fatalf("end of pages: %v", err)
	}
	if !reflect.DeepEqual(tokens, []string{"", "page2", "page2"}) {
		t.Fatalf("requests %v", tokens)
	}
	p, err = c.Team.Pages(ListTeamsRequest{Name: Ptr("before"), NextToken: Some("loop")})
	if err != nil {
		t.Fatal(err)
	}
	last, err := p.NextPage(context.Background())
	var paginationErr *PaginationError
	if !errors.As(err, &paginationErr) || last == nil || paginationErr.LastResult != last {
		t.Fatalf("repeated cursor: %v", err)
	}
	if _, err = p.NextPage(context.Background()); !errors.Is(err, io.EOF) {
		t.Fatalf("pager kept invalid cursor: %v", err)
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
	c, err := newClient(Config{Endpoint: server.URL, Credential: exampleRAM{}}, true)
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
	ack, err := decodeControl[OperationSuccessResult](wireResponse{Body: map[string]any{}, Metadata: ResponseMetadata{StatusCode: 204, RequestID: "header-only"}}, "")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(ack)
	if err != nil || string(data) != "{}" || pointerValue(ack.RequestID) != "header-only" || ack.Code != nil || ack.Message != nil {
		t.Fatalf("bad empty acknowledgement %s, %v", data, err)
	}
}

func TestMalformedCreateRetainsOnlyScopedID(t *testing.T) {
	for _, tc := range []struct{ team, id, want string }{{"t", "requested", "requested"}, {"other", "requested", ""}, {"t", "other", ""}, {"t", "invalid/id", ""}} {
		t.Run(tc.team+"-"+tc.id, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{"sandbox": map[string]any{"teamId": tc.team, "sandboxId": tc.id}})
			}))
			defer s.Close()
			c, err := newClient(Config{Endpoint: s.URL, Credential: exampleRAM{}}, true)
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
			if err := validateControl(action, "preview response", example.Payload); err == nil {
				t.Errorf("%s accepted an object with no identity", action)
			}
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"requestId": "rid", "code": "200", "message": "ok"})
	}))
	defer server.Close()
	c, err := newClient(Config{Endpoint: server.URL, Credential: exampleRAM{}}, true)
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
			c, err := newClient(Config{Endpoint: server.URL, Credential: exampleRAM{}}, true)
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
	c, err := newClient(Config{Endpoint: "https://example.invalid", Credential: exampleRAM{}}, true)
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
	c, err := newClient(Config{Endpoint: server.URL, Credential: exampleRAM{}}, true)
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
