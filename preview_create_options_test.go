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
		wantTemplate := "  名称  "
		if tc.key == nil {
			// Use the ID selector to make this request independent of RAM discovery.
			req.TemplateID, req.TemplateName = Ptr("physical-id"), nil
			wantTemplate = "physical-id"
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
		if got.body["templateID"] != wantTemplate {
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
