package sandbox

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/native"
)

func TestPreviewTemplateMixedPagesAndPrivateBuildSettings(t *testing.T) {
	row := func(id string, gen int) map[string]any {
		return map[string]any{"templateID": id, "teamID": "t", "status": map[string]any{"state": "ready", "futureStatus": "available", "reason": map[string]any{"futureReason": "handled"}}, "runtimeConfig": map[string]any{"sandboxConfig": map[string]any{
			"generation": gen, "image": "example.test/app", "registryType": "personal", "registryConfig": map[string]any{
				"authConfig": map[string]any{"password": "private"}, "certConfig": map[string]any{"insecure": true},
				"networkConfig": map[string]any{"vpcId": "vpc", "internalSecret": "private"},
			},
		}}}
	}
	query := url.Values{"maxResults": {"2"}}
	call := 0
	send := func(_ context.Context, action, ver, method, path string, q url.Values, body map[string]any) (wireResponse, error) {
		call++
		if action != "ListTemplates" || method != "GET" || body != nil || q.Get("teamID") != "t" {
			t.Fatal("unexpected template list request")
		}
		v := map[string]any{}
		switch call {
		case 1:
			if q.Get("maxResults") != "2" || q.Has("nextToken") {
				t.Fatal(q)
			}
			v["templates"] = []any{row("excluded", 1), row("first", 2)}
			v["nextToken"] = "after-2"
		default:
			t.Fatal("unexpected HTTP request")
		}
		return wireResponse{Body: v, Metadata: ResponseMetadata{StatusCode: 200}}, nil
	}
	r, err := invokePreviewPOP(context.Background(), send, "https://test.example", "ListTemplates", map[string]string{"teamId": "t"}, query, nil)
	if err != nil {
		t.Fatal(err)
	}
	items := r.Body["templates"].([]any)
	if len(items) != 2 || obj(items[0])["templateId"] != "excluded" || obj(items[1])["templateId"] != "first" || r.Body["nextToken"] != "after-2" || call != 1 {
		t.Fatalf("incorrect public page: %v", r.Body)
	}
	first := obj(items[0])
	build := obj(first["buildConfig"])
	if !reflect.DeepEqual(build, map[string]any{"image": "example.test/app", "registryType": "personal", "networkConfig": map[string]any{"vpcId": "vpc"}}) {
		t.Error("public result includes private settings or lost network fields")
	}
	if query.Get("maxResults") != "2" || query.Has("nextToken") {
		t.Fatal("caller query changed")
	}
	view := previewTemplateRecord(row("physical", 2))
	status := obj(view["status"])
	if status["futureStatus"] != "available" || obj(status["reason"])["futureReason"] != "handled" || obj(view["buildConfig"])["registryType"] != "personal" {
		t.Fatal("template conversion lost returned build/status fields")
	}

}

func TestPreviewNumberedCursorsAndFailingAcknowledgements(t *testing.T) {
	scope := map[string]string{"teamId": "t"}
	q := url.Values{"maxResults": {"1"}, "status": {"active"}}
	first := map[string]any{"pageNumber": 1, "pageSize": 1, "total": 2, "apiKeys": []any{map[string]any{"teamID": "t", "apiKeyID": "k"}}}
	call := 0
	send := func(_ context.Context, action, version, method, path string, query url.Values, body map[string]any) (wireResponse, error) {
		call++
		return wireResponse{Body: first, Metadata: ResponseMetadata{StatusCode: 200}}, nil
	}
	page, err := invokePreviewPOP(context.Background(), send, "https://one.test", "ListApiKeys", scope, q, nil)
	if err != nil {
		t.Fatal(err)
	}
	next, ok := page.Body["nextToken"].(string)
	if !ok || next != "2" || page.Metadata.EnvelopeFields["total"] != int64(2) {
		t.Fatalf("expected cursor and real counters: %v", page)
	}
	binding, _ := json.Marshal([]any{"https://one.test", "ListApiKeys", scope, "status=active", 1})
	q.Set("nextToken", fmt.Sprintf("preview-go.%x.2", sha256.Sum256(binding)))
	_, err = invokePreviewPOP(context.Background(), send, "https://two.test", "ListApiKeys", scope, q, nil)
	var unsupported *UnsupportedError
	if !errors.As(err, &unsupported) || call != 1 {
		t.Fatalf("cross-origin cursor reached the service: %v", err)
	}
	_, err = invokePreviewPOP(context.Background(), send, "https://one.test", "ListApiKeys", scope, q, nil)
	if err == nil || call != 2 {
		t.Fatal("inconsistent counters were accepted")
	}
	n := 0
	bad := func(_ context.Context, action, version, method, path string, query url.Values, body map[string]any) (wireResponse, error) {
		n++
		return wireResponse{Body: map[string]any{"code": "200", "httpStatusCode": 201, "snapshot": map[string]any{}}, Metadata: ResponseMetadata{StatusCode: 201}}, nil
	}
	_, err = invokePreviewPOP(context.Background(), bad, "https://one.test", "CreateSnapshot", scope, nil, map[string]any{"sandboxId": "source"})
	var malformed *ContractError
	if !errors.As(err, &malformed) || n != 1 {
		t.Fatalf("empty snapshot identity accepted or retried, calls=%d, err=%v", n, err)
	}
}

func TestPreviewQuotaUnitsAndVolumeFields(t *testing.T) {
	op, _ := native.Lookup("GetTeamQuota")
	for _, v := range []struct {
		in   string
		want float64
	}{{"0.1", 102.4}, {"1.5", 1536}, {"-1", -1}, {"0", 0}, {"2", 2048}} {
		data, err := op.Project(map[string]any{"quota": map[string]any{"memoryGB": json.Number("1")}, "usage": map[string]any{"memoryGB": json.Number(v.in)}})
		if err != nil || obj(data["usage"])["memorySize"] != v.want {
			t.Fatalf("%s GB: %v, %v", v.in, data, err)
		}
	}
	if _, err := native.MemoryMB(json.Number("0.0001")); err == nil {
		t.Fatal("fractional MB silently rounded")
	}
	volume, _ := native.Lookup("GetVolume")
	result, err := volume.Project(map[string]any{"volume": map[string]any{"volumeID": "v", "juiceFSVolumeConfig": map[string]any{"volumeName": "work", "token": "private-token"}}})
	b, _ := json.Marshal(result)
	if err != nil || !strings.Contains(string(b), "private-token") || !strings.Contains(string(b), `"name":"work"`) {
		t.Fatal("returned token or name missing")
	}
}

func TestPreviewCurrentInputRejectionAndSafeURL(t *testing.T) {
	op, _ := native.Lookup("UpdateVolume")
	makeRequest := func(id string) (previewPOPRequest, error) {
		return makePreviewPOPRequest(op, "https://example.test", "UpdateVolume",
			map[string]string{"teamId": "team", "volumeId": id}, nil,
			map[string]any{"ossVolumeConfig": map[string]any{"readOnly": "invalid"}})
	}
	for id, suffix := range map[string]string{"..": "%2E%2E", "a/b": "a%2Fb"} {
		req, err := makeRequest(id)
		if err != nil || !strings.HasSuffix(req.path, "/volumes/"+suffix) {
			t.Fatalf("volume path = %q, err = %v", req.path, err)
		}
	}
	req, err := makeRequest("volume")
	if err != nil {
		t.Fatal(err)
	}
	send := func(context.Context, string, string, string, string, url.Values, map[string]any) (wireResponse, error) {
		t.Fatal("invalid volume configuration reached the wire")
		return wireResponse{}, nil
	}
	_, err = req.send(context.Background(), send)
	var validation *ControlValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("expected local validation, got %v", err)
	}
}

func TestTemplateDeletionEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name     string
		success  bool
		embedded int
		denied   bool
	}{
		{"success", true, 200, false}, {"unsuccessful", false, 200, true}, {"embedded-error", true, 409, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method == http.MethodGet && r.Header.Get("x-acs-action") == "GetTemplate" {
					w.Header().Set("Content-Type", "application/json")
					_, _ = fmt.Fprint(w, `{"teamID":"t","templateID":"owned","name":"owned"}`)
					return
				}
				if r.Method != http.MethodDelete || r.Header.Get("x-acs-action") != "DeleteTemplate" {
					t.Error("unexpected template operation")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprintf(w, `{"requestId":"template-receipt","code":"200","message":"fixture","success":%t,"httpStatusCode":%d}`, tc.success, tc.embedded)
			}))
			defer server.Close()
			client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			result, err := client.Template.Delete(t.Context(), DeleteTemplateRequest{TeamID: "t", TemplateID: "owned", PhysicalOnly: true})
			if calls != 1 {
				t.Fatalf("sent %d requests", calls)
			}
			direct, directErr := (controlRequest{action: "DeleteTemplate", path: map[string]string{"teamId": "t", "templateId": "owned"}}).physical(t.Context(), client)
			if !tc.denied && (directErr != nil || direct.Metadata.RequestID != "template-receipt" || direct.Body["success"] != true) {
				t.Fatalf("physical receipt: %v", directErr)
			}
			if tc.denied && directErr == nil {
				t.Fatal("physical deletion accepted rejected receipt")
			}

			if tc.denied {
				var api *APIError
				if !errors.As(err, &api) || api.RequestID != "template-receipt" || api.StatusCode != 200 || result != nil {
					t.Fatalf("rejected receipt: result=%v err=%v", result, err)
				}
				return
			}
			if err != nil || result.ResponseMetadata.RequestID != "template-receipt" || result.ExtraFields["success"] != true {
				t.Fatalf("successful receipt: %v, %v", result, err)
			}
			status, ok := numberAsInt(result.ExtraFields["httpStatusCode"])
			if !ok || status != int64(tc.embedded) {
				t.Fatalf("missing returned embedded status %v", status)
			}
		})
	}
}
