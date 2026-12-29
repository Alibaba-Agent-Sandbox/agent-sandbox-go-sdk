package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCreateSandboxSendsOnlyItsOwnIdempotencyKey(t *testing.T) {
	recorded := make(chan struct {
		headers []string
		body    map[string]any
	}, 6)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/sandboxes" || r.Header.Get("X-API-Key") != "fixture-key" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		recorded <- struct {
			headers []string
			body    map[string]any
		}{r.Header.Values("Idempotency-Key"), body}
		w.Header().Set("X-Request-ID", "gateway-request")
		w.Header().Add("Should-Retry", "true, false")
		w.WriteHeader(http.StatusConflict)
		fmt.Fprint(w, `{"code":1001,"error_code":"idempotency_conflict","sandboxID":"confirmed","teamID":"team"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture-key", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	req := CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("  名称  ")}
	for _, tc := range []struct {
		key  *string
		make func(*CreateSandboxRequest)
		want map[string]any
	}{
		{nil, func(*CreateSandboxRequest) {}, nil},
		{Ptr("unlisted:KEY"), func(r *CreateSandboxRequest) {
			r.NullFields = CreateSandboxNullFields{Metadata: true, EnvVars: true, Network: true}
		}, map[string]any{"metadata": nil, "envVars": nil, "network": nil}},
		{Ptr("other-key"), func(r *CreateSandboxRequest) {
			r.Metadata, r.EnvVars, r.Network = map[string]string{}, map[string]string{}, &SandboxNetworkCreate{}
		}, map[string]any{"metadata": map[string]any{}, "envVars": map[string]any{}, "network": map[string]any{}}},
	} {
		wantField, wantTemplate := "templateName", "  名称  "
		if tc.key == nil {
			// Use the ID selector to make this request independent of RAM discovery.
			req.TemplateID, req.TemplateName = Ptr("physical-id"), nil
			wantField, wantTemplate = "templateID", "physical-id"
		} else {
			req.TemplateID, req.TemplateName = nil, Ptr("  名称  ")
		}
		req.IdempotencyKey = tc.key
		call := req
		tc.make(&call)
		_, err := c.Sandbox.Create(t.Context(), call)
		var api *APIError
		if !errors.As(err, &api) || api.StatusCode != http.StatusConflict || api.RequestID != "gateway-request" ||
			api.ErrorCode != "idempotency_conflict" || api.Code != "1001" || api.SandboxID != "confirmed" {
			t.Fatalf("gateway error fields: %+v", err)
		}
		if retry, known := api.ShouldRetry(); retry || !known {
			t.Fatal("expected the service's false retry hint")
		}
		got := <-recorded
		var headers []string
		if tc.key != nil {
			headers = []string{*tc.key}
		}
		if !reflect.DeepEqual(got.headers, headers) {
			t.Fatalf("idempotency header %q, want %q", got.headers, headers)
		}
		otherField := "templateID"
		if wantField == "templateID" {
			otherField = "templateName"
		}
		if got.body[wantField] != wantTemplate || keyPresent(got.body, otherField) {
			t.Fatalf("changed template selector: %v", got.body)
		}
		for _, field := range []string{"metadata", "envVars", "network"} {
			want, wantPresent := tc.want[field]
			if v, ok := got.body[field]; ok != wantPresent || !reflect.DeepEqual(v, want) {
				t.Errorf("%s = %#v (present %t), want %#v (present %t)", field, v, ok, want, wantPresent)
			}
		}
		if _, sent := got.body["idempotencyKey"]; sent {
			t.Fatal("sent a key in the request body")
		}
	}
	for _, key := range []string{"", " padded ", "cannot\nsend"} {
		req.IdempotencyKey = Ptr(key)
		_, err = c.Sandbox.Create(t.Context(), req)
		var invalid *ControlValidationError
		if !errors.As(err, &invalid) || invalid.Field != "$.header.Idempotency-Key" || len(recorded) != 0 {
			t.Fatalf("expected a local header error for %q without a request, got %v", key, err)
		}
	}
}

func TestCreateSandboxExposesGatewayOutcome(t *testing.T) {
	for _, tc := range []struct {
		status     int
		code       string
		hint       string
		team       string
		returnedID string
		wantID     string
	}{
		{409, "idempotency_request_mismatch", "false", "team", "expected", "expected"},
		{409, "idempotency_in_progress", "true", "team", "expected", "expected"},
		{422, "idempotency_outcome_unknown", "false", "other-team", "expected", ""},
		{503, "idempotency_storage_unavailable", "true", "team", "", ""},
		{504, "create_outcome_unknown", "", "team", "expected", "expected"},
		{499, "request_cancelled", "false", "team", "other-sandbox", ""},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.Header().Set("X-Request-ID", "gateway-outcome")
				if tc.hint != "" {
					w.Header().Set("Should-Retry", tc.hint)
				}
				w.WriteHeader(tc.status)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"teamID": tc.team, "sandboxID": tc.returnedID, "error_code": tc.code,
				})
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL,
				APIKey: "fixture-key", APIKeyTeamID: "team", Retries: Ptr(2)})
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{
				TeamID: "team", TemplateID: Ptr("template"), SandboxID: Ptr("expected"), IdempotencyKey: Ptr("key"),
			})
			var outcome *APIError
			if !errors.As(err, &outcome) || outcome.StatusCode != tc.status || outcome.ErrorCode != tc.code ||
				outcome.RequestID != "gateway-outcome" || outcome.SandboxID != tc.wantID {
				t.Fatalf("unexpected gateway outcome: %#v", outcome)
			}
			if retry, known := outcome.ShouldRetry(); retry != (tc.hint == "true") || known != (tc.hint != "") {
				t.Fatalf("unexpected retry hint (%t, %t) for %q", retry, known, tc.hint)
			}
			if got := calls.Load(); got != 1 {
				t.Fatalf("sent %d creation requests, want one", got)
			}
		})
	}
}

func TestCreateSandboxDoesNotReplayAfterLosingResponse(t *testing.T) {
	for _, injected := range []bool{false, true} {
		t.Run(fmt.Sprint("api-client-", injected), func(t *testing.T) {
			var writes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" && r.URL.Path == "/v2/sandboxes" {
					if r.Header.Get("Idempotency-Key") != "" {
						t.Error("key escaped creation")
					}
					fmt.Fprint(w, "[]")
					return
				}
				writes.Add(1)
				if r.URL.Path != "/sandboxes" || r.Header.Get("Idempotency-Key") != "single-write" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if _, err := io.Copy(io.Discard, r.Body); err != nil {
					t.Error(err)
				}
				conn, _, err := w.(http.Hijacker).Hijack()
				if err != nil {
					t.Error(err)
					return
				}
				_ = conn.Close()
			}))
			defer server.Close()
			cfg := Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture-key", APIKeyTeamID: "team", Retries: Ptr(2)}
			if injected {
				conn, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &server.URL}})
				if err != nil {
					t.Fatal(err)
				}
				cfg.APIClient, err = NewAPIClient(conn)
				if err != nil {
					t.Fatal(err)
				}
			}
			c, err := NewClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = c.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: "team"}); err != nil {
				t.Fatal(err)
			}
			var reused atomic.Bool
			ctx := httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{
				GotConn: func(info httptrace.GotConnInfo) {
					if info.Reused {
						reused.Store(true)
					}
				},
			})
			_, err = c.Sandbox.Create(ctx, CreateSandboxRequest{
				TeamID: "team", TemplateID: Ptr("physical"), IdempotencyKey: Ptr("single-write"),
			})
			if !reused.Load() || writes.Load() != 1 || err == nil {
				t.Fatalf("reused=%t writes=%d err=%v", reused.Load(), writes.Load(), err)
			}
		})
	}
}

func TestTemplateLifecycleHookUsesPOPWireFields(t *testing.T) {
	var writes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Acs-Request-ID", "template-hook")
		if r.Method == "GET" {
			fmt.Fprint(w, `{"templateID":"physical","teamID":"team","name":"fixture"}`)
			return
		}
		writes.Add(1)
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		hook := obj(obj(obj(body["runtimeConfig"])["lifecycleHookConfig"])["preStop"])
		var expectedCommand []any
		var expectedTimeout any
		switch {
		case r.Method == "POST" && r.URL.Path == "/pop/2026-08-20/templates":
			expectedCommand = []any{"/bin/sh", "-c", "save"}
		case r.Method == "PUT" && r.URL.Path == "/pop/2026-08-20/templates/physical":
			expectedCommand, expectedTimeout = []any{}, float64(0)
		default:
			t.Errorf("unexpected operation: %s %s", r.Method, r.URL.Path)
		}
		if v, present := hook["timeoutSeconds"]; !present || v != expectedTimeout ||
			!reflect.DeepEqual(obj(hook["exec"])["command"], expectedCommand) {
			t.Errorf("unexpected hook: %#v", hook)
		}
		fmt.Fprint(w, `{"templateID":"physical"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	hook := func(command []string, timeout Optional[int32]) *TemplateLifecycleHookConfig {
		return &TemplateLifecycleHookConfig{PreStop: &TemplateLifecycleHookPreStop{
			Exec: &TemplateLifecycleHookExec{Command: command}, TimeoutSeconds: timeout,
		}}
	}
	created, err := c.Template.Create(t.Context(), CreateTemplateRequest{
		TeamID: Ptr("team"), Name: "fixture",
		RuntimeConfig: Some(TemplateRuntimeConfig{LifecycleHookConfig: hook([]string{"/bin/sh", "-c", "save"}, Null[int32]())}),
	})
	if err != nil || created.Template.TemplateID != "physical" || created.ResponseMetadata.RequestID != "template-hook" {
		t.Fatalf("create acknowledgement: %v %v", created, err)
	}
	updated, err := c.Template.Update(t.Context(), UpdateTemplateRequest{
		TeamID: "team", TemplateID: "physical",
		RuntimeConfig: Some(TemplateRuntimeUpdateConfig{LifecycleHookConfig: hook([]string{}, Some(int32(0)))}),
	})
	if err != nil || updated.ResponseMetadata.RequestID != "template-hook" || writes.Load() != 2 {
		t.Fatalf("update acknowledgement: %v %v writes=%d", updated, err, writes.Load())
	}
}

func TestCreateSandboxTemplateNameFallbackAndIdempotency(t *testing.T) {
	const image = "swe-env-registry-vpc.cn-shanghai.cr.aliyuncs.com/test/ubuntu-debug-amd64-gys:v2.1"
	const untaggedImage = "swe-env-registry-vpc.cn-shanghai.cr.aliyuncs.com/test/ubuntu-debug-amd64-gys"
	const setMarker = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

	var (
		listCalls    int
		getCalls     int
		keyListCalls int
		keyDescCalls int
		postBodies   []map[string]any
		postHeaders  []http.Header
		listStatus   int
		keyStatus    int
		gatewayMode  string
		sparseList   bool
		deletedOnGet bool
		managedNames map[string]string
	)
	reset := func() {
		listCalls, getCalls, keyListCalls, keyDescCalls = 0, 0, 0, 0
		postBodies, postHeaders = nil, nil
		listStatus, keyStatus = 0, 0
		gatewayMode = "direct-201"
		sparseList, deletedOnGet = false, false
		managedNames = map[string]string{}
	}
	reset()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sandboxes" {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			postBodies = append(postBodies, body)
			postHeaders = append(postHeaders, r.Header.Clone())
			w.Header().Set("X-Request-ID", fmt.Sprintf("gw-%d", len(postBodies)))
			if gatewayMode == "400" {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"code":"InvalidArgument","message":"bad option"}`)
				return
			}
			if _, byName := body["templateName"]; byName && gatewayMode == "404-on-name" {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"code":"TemplateNotFound","message":"template not found"}`)
				return
			}
			retID := stringField(body, "templateID")
			if retID == "" {
				retID = stringField(body, "templateName")
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sandboxID":       fmt.Sprintf("sb-%d", len(postBodies)),
				"teamID":          "team",
				"templateID":      retID,
				"domain":          "cn-test.sandbox.aliyuncs.com",
				"envdVersion":     "0.6.1",
				"envdAccessToken": "tok",
			})
			return
		}
		w.Header().Set("X-Acs-Request-ID", "pop-req")
		switch r.Header.Get("X-Acs-Action") {
		case "ListApiKeys":
			keyListCalls++
			if keyStatus != 0 {
				w.WriteHeader(keyStatus)
				fmt.Fprint(w, `{"code":"TeamNotFound","message":"no team"}`)
				return
			}
			fmt.Fprint(w, `{"code":"200","pageNumber":1,"pageSize":100,"total":1,"apiKeys":[{"apiKeyID":"k1","teamID":"team","status":"active"}]}`)
		case "DescribeApiKey":
			keyDescCalls++
			fmt.Fprint(w, `{"code":"200","apiKey":{"apiKeyID":"k1","teamID":"team","status":"active","apiKeyValue":"ram-resolved-key","apiKeyMask":"ram-***"}}`)
		case "ListTemplates":
			listCalls++
			if listStatus != 0 {
				w.WriteHeader(listStatus)
				fmt.Fprint(w, `{"code":"Rejected","message":"pop rejected"}`)
				return
			}
			prefix := r.URL.Query().Get("prefix")
			rows := []any{}
			for logical, tplID := range managedNames {
				if prefix == "abx_"+logical+"_" {
					row := map[string]any{
						"templateID":   tplID,
						"teamID":       "team",
						"templateType": "default",
						"name":         "abx_" + logical + "_2_2048_d",
						"resourceTags": []any{
							map[string]any{"tagKey": "abx-profile-set", "tagValue": setMarker},
							map[string]any{"tagKey": "abx-profile-sizes", "tagValue": "2x2048"},
						},
					}
					if !sparseList {
						row["runtimeConfig"] = map[string]any{"cpu": 2, "memorySize": 2048}
					}
					rows = append(rows, row)
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"code": "200", "templates": rows})
		case "GetTemplate":
			getCalls++
			if deletedOnGet {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"code":"TemplateNotFound","message":"gone"}`)
				return
			}
			for logical, tplID := range managedNames {
				if strings.HasSuffix(r.URL.Path, "/"+tplID) {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"code":       "200",
						"templateID": tplID,
						"teamID":     "team",
						"name":       "abx_" + logical + "_2_2048_d",
						"runtimeConfig": map[string]any{
							"cpu": 2, "memorySize": 2048,
						},
						"resourceTags": []any{
							map[string]any{"tagKey": "abx-profile-set", "tagValue": setMarker},
							map[string]any{"tagKey": "abx-profile-sizes", "tagValue": "2x2048"},
						},
					})
					return
				}
			}
			w.WriteHeader(http.StatusNotFound)
		default:
			t.Errorf("unexpected POP action %q", r.Header.Get("X-Acs-Action"))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	ramClient, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	teamKeyClient, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "direct-key", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	noRAMClient, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, Credential: nil, APIKey: "direct-key", APIKeyTeamID: "team"})
	noRAMClient.useTeamKeyResources = false

	// 1. Direct 201 fast path: 0 ListTemplates calls for ordinary, tagged, and image names (with or without :tag).
	for _, name := range []string{"ordinary", "ordinary:v1", image, untaggedImage} {
		reset()
		sb, err := ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr(name)})
		if err != nil || sb.SandboxID != "sb-1" || listCalls != 0 || len(postBodies) != 1 ||
			postBodies[0]["templateName"] != name || keyPresent(postBodies[0], "templateID") {
			t.Fatalf("fast path failed for %q: err=%v list=%d bodies=%v", name, err, listCalls, postBodies)
		}
	}

	// 2. Non-404 gateway error returns immediately with 0 ListTemplates calls.
	reset()
	gatewayMode = "400"
	managedNames["reports"] = "tpl-def"
	_, err = ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("reports")})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 400 || apiErr.RequestID != "gw-1" || listCalls != 0 || len(postBodies) != 1 {
		t.Fatalf("non-404 triggered fallback: err=%v list=%d posts=%d", err, listCalls, len(postBodies))
	}

	// 3. POP teamKey 404 must NOT trigger ListTemplates fallback.
	reset()
	keyStatus = 404
	managedNames["reports"] = "tpl-def"
	_, err = ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("reports")})
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 404 || apiErr.Code != "TeamNotFound" || listCalls != 0 || len(postBodies) != 0 {
		t.Fatalf("teamKey 404 triggered template fallback: err=%v list=%d posts=%d", err, listCalls, len(postBodies))
	}

	// 4. Unkeyed 404 -> managed default fallback (including ':'/'/' in Name, sparse ListTemplates, network/OAuth immutability, and teamKey reuse).
	for _, name := range []string{"reports", image} {
		reset()
		gatewayMode = "404-on-name"
		sparseList = true
		managedNames[name] = "tpl-default-id"
		sb, err := ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{
			TeamID:       "team",
			TemplateName: Ptr(name),
			Network:      &SandboxNetworkCreate{AllowInternetAccess: Ptr(false)},
			IAM: &SandboxIdentity{ManagedIdentity: &ManagedIdentity{
				Name:  "id",
				OAuth: &OAuthConfiguration{Jwt: Ptr("jwt-token")},
			}},
		})
		if err != nil {
			t.Fatalf("fallback create for %q failed: %v", name, err)
		}
		gotName, _ := sb.Result.Sandbox.TemplateName.Get()
		if pointerValue(sb.Result.Sandbox.TemplateID) != "tpl-default-id" || gotName != name {
			t.Fatalf("unexpected projected template identity: id=%v name=%q", sb.Result.Sandbox.TemplateID, gotName)
		}
		if listCalls != 1 || getCalls != 1 || keyListCalls != 1 || keyDescCalls != 1 || len(postBodies) != 2 {
			t.Fatalf("unexpected call counts: list=%d get=%d keyList=%d keyDesc=%d posts=%d", listCalls, getCalls, keyListCalls, keyDescCalls, len(postBodies))
		}
		if postBodies[0]["templateName"] != name || keyPresent(postBodies[0], "templateID") ||
			postBodies[1]["templateID"] != "tpl-default-id" || keyPresent(postBodies[1], "templateName") {
			t.Fatalf("unexpected fallback wire bodies: %v", postBodies)
		}
		for i, b := range postBodies {
			if b["allow_internet_access"] != false {
				t.Fatalf("attempt %d lost allow_internet_access: %v", i, b)
			}
			identityRules, _ := obj(obj(b["network"])["rules"])["@fc.sandbox.identity"].([]any)
			if len(identityRules) != 1 {
				t.Fatalf("attempt %d mutated OAuth identity rules: %v", i, identityRules)
			}
		}
	}

	// 5. Unkeyed 404 preserved on Team Key mode, empty name, no match, concurrent delete on GetTemplate, missing RAM, or POP 400/401/403.
	reset()
	gatewayMode = "404-on-name"
	managedNames["reports"] = "tpl-def"
	if _, err := teamKeyClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("reports")}); !errors.As(err, &apiErr) || apiErr.RequestID != "gw-1" || listCalls != 0 {
		t.Fatalf("team key mode queried POP: err=%v list=%d", err, listCalls)
	}
	reset()
	gatewayMode = "404-on-name"
	if _, err := ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("")}); !errors.As(err, &apiErr) || apiErr.RequestID != "gw-1" || listCalls != 0 {
		t.Fatalf("empty name queried POP: err=%v list=%d", err, listCalls)
	}
	reset()
	gatewayMode = "404-on-name"
	sparseList, deletedOnGet = true, true
	managedNames["reports"] = "tpl-def"
	if _, err := ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("reports")}); !errors.As(err, &apiErr) || apiErr.RequestID != "gw-1" || listCalls != 1 || getCalls != 1 || len(postBodies) != 1 {
		t.Fatalf("concurrent delete did not preserve original 404: err=%v list=%d get=%d posts=%d", err, listCalls, getCalls, len(postBodies))
	}
	reset()
	gatewayMode = "404-on-name"
	if _, err := noRAMClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("reports")}); !errors.As(err, &apiErr) || apiErr.RequestID != "gw-1" || len(postBodies) != 1 {
		t.Fatalf("missing RAM did not preserve original 404: err=%v", err)
	}
	for _, st := range []int{400, 401, 403} {
		reset()
		gatewayMode = "404-on-name"
		listStatus = st
		if _, err := ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("reports")}); !errors.As(err, &apiErr) || apiErr.RequestID != "gw-1" || listCalls != 1 || len(postBodies) != 1 {
			t.Fatalf("POP %d did not preserve original 404: err=%v", st, err)
		}
	}

	// 6. Keyed (IdempotencyKey) RAM mode: single POST /sandboxes whether managed default exists or not; fail fast on POP 403.
	reset()
	gatewayMode = "404-on-name"
	managedNames[image] = "tpl-img-def"
	sb, err := ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr(image), IdempotencyKey: Ptr("idem-1")})
	if err != nil || listCalls != 1 || len(postBodies) != 1 || postBodies[0]["templateID"] != "tpl-img-def" || postHeaders[0].Get("Idempotency-Key") != "idem-1" {
		t.Fatalf("keyed managed create failed: err=%v list=%d posts=%v", err, listCalls, postBodies)
	}
	if gotName, _ := sb.Result.Sandbox.TemplateName.Get(); pointerValue(sb.Result.Sandbox.TemplateID) != "tpl-img-def" || gotName != image {
		t.Fatalf("keyed managed projection mismatch: %+v", sb.Result.Sandbox)
	}
	for _, name := range []string{"base", "owned:stable", image, untaggedImage} {
		reset()
		sb, err := ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr(name), IdempotencyKey: Ptr("idem-2")})
		if err != nil || sb.SandboxID != "sb-1" || listCalls != 1 || len(postBodies) != 1 ||
			postBodies[0]["templateName"] != name || keyPresent(postBodies[0], "templateID") || postHeaders[0].Get("Idempotency-Key") != "idem-2" {
			t.Fatalf("keyed non-managed %q failed: err=%v list=%d posts=%v", name, err, listCalls, postBodies)
		}
	}
	reset()
	listStatus = 403
	if _, err := ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("reports"), IdempotencyKey: Ptr("idem-3")}); !errors.As(err, &apiErr) || apiErr.StatusCode != 403 || len(postBodies) != 0 {
		t.Fatalf("keyed POP 403 must not fall back to POST: err=%v posts=%d", err, len(postBodies))
	}

	// 7. Empty TemplateName WITH CPU + MemorySize fails locally with 0 HTTP calls.
	reset()
	if _, err := ramClient.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateName: Ptr(""), CPU: Ptr(2.0), MemorySize: Ptr(int32(2048))}); err == nil || !strings.Contains(err.Error(), "invalid template name") || listCalls != 0 || len(postBodies) != 0 {
		t.Fatalf("empty TemplateName with size should fail locally: err=%v list=%d posts=%d", err, listCalls, len(postBodies))
	}
}
