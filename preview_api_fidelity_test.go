package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
)

type failingRAMCredential struct{}

func (failingRAMCredential) GetCredential() (*credentials.CredentialModel, error) {
	return nil, errors.New("ambient credentials unavailable")
}

func TestTemplateExistsManagedFallbackAndConnectIdentityPreservation(t *testing.T) {
	const marker = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	aliasStatus := http.StatusNotFound
	popStatus := http.StatusOK
	keyStatus := http.StatusOK
	managed := true
	var popTemplateReads int

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		action := r.Header.Get("X-Acs-Action")
		switch action {
		case "ListApiKeys":
			if keyStatus != http.StatusOK {
				w.Header().Set("X-Acs-Request-Id", "pop-key-404")
				w.WriteHeader(keyStatus)
				fmt.Fprint(w, `{"code":"TeamNotFound"}`)
				return
			}
			// Include unknown status ("revoked_v2"), masked active key, and usable second active key.
			fmt.Fprint(w, `{"code":"200","pageNumber":1,"pageSize":100,"total":3,"apiKeys":[`+
				`{"apiKeyID":"k-revoked","teamID":"team","status":"revoked_v2"},`+
				`{"apiKeyID":"k-masked","teamID":"team","status":"active"},`+
				`{"apiKeyID":"k-usable","teamID":"team","status":"active"}]}`)
			return
		case "DescribeApiKey":
			if strings.HasSuffix(r.URL.Path, "/k-masked") {
				fmt.Fprint(w, `{"code":"200","apiKey":{"apiKeyID":"k-masked","teamID":"team","status":"active","apiKeyValue":"e2b_mask****1234","apiKeyMask":"e2b_mask****1234"}}`)
				return
			}
			fmt.Fprint(w, `{"code":"200","apiKey":{"apiKeyID":"k-usable","teamID":"team","status":"active","apiKeyValue":"usable-second-key","apiKeyMask":"usab****"}}`)
			return
		case "ListTemplates":
			popTemplateReads++
			if popStatus != http.StatusOK {
				w.WriteHeader(popStatus)
				fmt.Fprint(w, `{"code":"Denied"}`)
				return
			}
			rows := []any{}
			if managed && r.URL.Query().Get("prefix") == "abx_my-tpl_" {
				rows = append(rows, map[string]any{
					"templateID":   "tpl-def",
					"teamID":       "team",
					"templateType": "default",
					"name":         "abx_my-tpl_2_2048_d",
					"resourceTags": []any{
						map[string]any{"tagKey": "abx-profile-set", "tagValue": marker},
						map[string]any{"tagKey": "abx-profile-sizes", "tagValue": "2x2048.4x8192"},
					},
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"code": "200", "templates": rows})
			return
		case "GetTemplate":
			popTemplateReads++
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":          "200",
				"templateID":    "tpl-def",
				"teamID":        "team",
				"templateType":  "default",
				"name":          "abx_my-tpl_2_2048_d",
				"runtimeConfig": map[string]any{"cpu": 2, "memorySize": 2048},
				"resourceTags": []any{
					map[string]any{"tagKey": "abx-profile-set", "tagValue": marker},
					map[string]any{"tagKey": "abx-profile-sizes", "tagValue": "2x2048.4x8192"},
				},
			})
			return
		case "":
		default:
			t.Fatalf("unexpected POP action %q", action)
		}

		if gotKey := r.Header.Get("X-API-Key"); gotKey != "usable-second-key" && gotKey != "direct-key" {
			t.Fatalf("unexpected X-API-Key %q", gotKey)
		}
		longID := "sb_long_id_" + strings.Repeat("x", 60)
		switch {
		case strings.HasPrefix(r.URL.Path, "/templates/aliases/"):
			if aliasStatus == http.StatusOK {
				fmt.Fprint(w, `{"templateID":"tpl-alias","buildID":"b-1"}`)
				return
			}
			w.Header().Set("X-Request-Id", "gw-alias")
			w.WriteHeader(aliasStatus)
			fmt.Fprint(w, `{"code":"NotFound"}`)
		case r.URL.Path == "/sandboxes" && r.Method == http.MethodPost:
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if _, hasName := body["templateName"]; hasName {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"message":"template not found"}`)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sandboxID":       longID,
				"teamID":          "team",
				"templateID":      "abx_my-tpl_2_2048_d",
				"state":           "running",
				"envdVersion":     "v0.2.1-aliyun.1+build.7",
				"envdAccessToken": "tok",
				"domain":          "cn-hangzhou.future-svc.aliyuncs.com",
			})
		case strings.HasSuffix(r.URL.Path, "/connect") && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sandboxID":       longID,
				"teamID":          "team",
				"templateID":      "abx_my-tpl_2_2048_d",
				"state":           "running",
				"envdVersion":     "0.2",
				"envdAccessToken": "tok-2",
				"domain":          "cn-hangzhou.future-svc.aliyuncs.com",
			})
		case strings.HasSuffix(r.URL.Path, "/timeout") && r.Method == http.MethodPost:
			w.Header().Set("X-Request-Id", "upd-200")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sandboxID": longID,
				"teamID":    "team",
				"state":     "running",
			})
		default:
			t.Fatalf("unexpected gateway route %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	c, err := NewClient(Config{Endpoint: srv.URL, SandboxEndpoint: srv.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()

	// 1. Multi-active-key fallback + unknown status skip + Exists/AliasExists fallback to managed abx_ template.
	ok, err := c.Template.Exists(ctx, TemplateExistsRequest{TeamID: "team", Name: "my-tpl"})
	if err != nil || !ok {
		t.Fatalf("Exists expected true, got ok=%v err=%v", ok, err)
	}
	ok, err = c.Template.AliasExists(ctx, TemplateAliasExistsRequest{TeamID: "team", Alias: "my-tpl"})
	if err != nil || !ok {
		t.Fatalf("AliasExists expected true, got ok=%v err=%v", ok, err)
	}

	// 2. Empty Name fails locally; Team-Key-only view, missing managed match, or POP 403 return false cleanly.
	if _, err := c.Template.Exists(ctx, TemplateExistsRequest{TeamID: "team", Name: ""}); err == nil {
		t.Fatal("expected empty Name in Template.Exists to fail locally")
	}
	teamOnly, err := c.WithOptions(CallOptions{APIKey: "direct-key", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := teamOnly.Template.Exists(ctx, TemplateExistsRequest{TeamID: "team", Name: "my-tpl"}); err != nil || ok {
		t.Fatalf("team-only Exists expected false, got ok=%v err=%v", ok, err)
	}
	managed = false
	if ok, err := c.Template.Exists(ctx, TemplateExistsRequest{TeamID: "team", Name: "my-tpl"}); err != nil || ok {
		t.Fatalf("unmatched Exists expected false, got ok=%v err=%v", ok, err)
	}
	managed = true
	popStatus = http.StatusForbidden
	if ok, err := c.Template.Exists(ctx, TemplateExistsRequest{TeamID: "team", Name: "my-tpl"}); err != nil || ok {
		t.Fatalf("POP 403 Exists expected false, got ok=%v err=%v", ok, err)
	}
	popStatus = http.StatusOK

	// 3. POP teamKey 404 must surface APIError(404), NOT return false.
	keyStatus = http.StatusNotFound
	var apiErr *APIError
	if _, err := c.Template.Exists(ctx, TemplateExistsRequest{TeamID: "team", Name: "my-tpl"}); !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound || apiErr.RequestID != "pop-key-404" {
		t.Fatalf("POP teamKey 404 was swallowed: %v", err)
	}
	keyStatus = http.StatusOK

	// 4. Create sandbox -> bound sb.Connect() preserves normalized (TemplateID, TemplateName) with 0 extra POP queries.
	sb, err := c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "team", TemplateName: Ptr("my-tpl")})
	if err != nil {
		t.Fatal(err)
	}
	gotName, _ := sb.Result.Sandbox.TemplateName.Get()
	if val(sb.Result.Sandbox.TemplateID) != "tpl-def" || gotName != "my-tpl" {
		t.Fatalf("unexpected initial sandbox template identity: %+v", sb.Result.Sandbox)
	}
	popTemplateReads = 0
	refreshed, err := sb.Connect(ctx, ConnectSandboxRequest{Timeout: Ptr(180)})
	if err != nil || refreshed != sb {
		t.Fatalf("bound Connect failed: refreshed=%v err=%v", refreshed, err)
	}
	gotName, _ = sb.Result.Sandbox.TemplateName.Get()
	if val(sb.Result.Sandbox.TemplateID) != "tpl-def" || gotName != "my-tpl" || popTemplateReads != 0 {
		t.Fatalf("bound Connect lost identity or queried POP: id=%v name=%q reads=%d", val(sb.Result.Sandbox.TemplateID), gotName, popTemplateReads)
	}

	// 5. UpdateSandbox accepts HTTP 200 + JSON object receipt.
	longID := "sb_long_id_" + strings.Repeat("x", 60)
	upd, err := c.Sandbox.Update(ctx, UpdateSandboxRequest{TeamID: "team", SandboxID: longID, Timeout: Ptr(240)})
	if err != nil || val(upd.SandboxID) != longID || upd.ResponseMetadata.RequestID != "upd-200" {
		t.Fatalf("UpdateSandbox 200 receipt failed: upd=%+v err=%v", upd, err)
	}
}

func TestSparseMultiSizeListCRUDCollisionAndSandboxList(t *testing.T) {
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", `[{"cpu":2,"memory_size":2048},{"cpu":4,"memory_size":8192}]`)
	const marker = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	tags := []any{
		map[string]any{"tagKey": "abx-profile-set", "tagValue": marker},
		map[string]any{"tagKey": "abx-profile-sizes", "tagValue": "2x2048.4x8192"},
	}
	members := map[string]map[string]any{
		"tpl-2": {
			"templateID":    "tpl-2",
			"teamID":        "team",
			"templateType":  "default",
			"name":          "abx_sparse_2_2048_d",
			"status":        map[string]any{"phase": "READY"},
			"runtimeConfig": map[string]any{"cpu": 2, "memorySize": 2048},
			"resourceTags":  tags,
		},
		"tpl-4": {
			"templateID":    "tpl-4",
			"teamID":        "team",
			"templateType":  "default",
			"name":          "abx_sparse_4_8192",
			"status":        map[string]any{"phase": "READY"},
			"runtimeConfig": map[string]any{"cpu": 4, "memorySize": 8192},
			"resourceTags":  tags,
		},
	}
	updated := map[string]bool{}
	deleted := map[string]bool{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch action := r.Header.Get("X-Acs-Action"); action {
		case "ListTemplates":
			sparseRows := make([]any, 0, len(members))
			for _, id := range []string{"tpl-2", "tpl-4"} {
				row := map[string]any{}
				for k, v := range members[id] {
					if k != "runtimeConfig" {
						row[k] = v
					}
				}
				sparseRows = append(sparseRows, row)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"code": "200", "templates": sparseRows})
		case "GetTemplate":
			id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
			if row, ok := members[id]; ok {
				_ = json.NewEncoder(w).Encode(row)
				return
			}
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"code":"NotFound"}`)
		case "UpdateTemplate":
			id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
			updated[id] = true
			_ = json.NewEncoder(w).Encode(map[string]any{"code": "200", "templateID": id})
		case "DeleteTemplate":
			id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
			deleted[id] = true
			fmt.Fprint(w, `{"code":"200"}`)
		case "ListSandboxes":
			_ = json.NewEncoder(w).Encode(map[string]any{"code": "200", "sandboxes": []any{
				map[string]any{"sandboxID": "sb-large", "teamID": "team", "templateID": "tpl-4", "state": "running"},
				map[string]any{"sandboxID": "sb-other", "teamID": "team", "templateID": "tpl-unrelated", "state": "running"},
			}})
		default:
			t.Fatalf("unexpected POP action %q", action)
		}
	}))
	defer srv.Close()

	c, err := NewClient(Config{Endpoint: srv.URL, SandboxEndpoint: srv.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()

	// Template.List folds sparse multi-size rows into 1 logical entry.
	page, err := c.Template.List(ctx, ListTemplatesRequest{TeamID: "team"})
	if err != nil || len(page.Templates) != 1 || page.Templates[0].TemplateID != "tpl-2" || val(page.Templates[0].Name) != "sparse" {
		t.Fatalf("sparse Template.List failed: page=%+v err=%v", page, err)
	}

	// Template.GetInfo hydrates all members from sparse ListTemplates.
	info, err := c.Template.GetInfo(ctx, GetTemplateRequest{TeamID: "team", TemplateID: "tpl-2"})
	if err != nil || val(info.Template.Name) != "sparse" || len(info.Template.Profiles) != 2 {
		t.Fatalf("sparse Template.GetInfo failed: info=%+v err=%v", info, err)
	}

	// Template.Create collision check detects sparse existing family before writing.
	if _, err := c.Template.Create(ctx, CreateTemplateRequest{
		TeamID:        Ptr("team"),
		Name:          "sparse",
		RuntimeConfig: Some(TemplateRuntimeConfig{CPU: Ptr(2.0), MemorySize: Ptr(int32(2048))}),
	}); err == nil || !strings.Contains(err.Error(), "already uses this name") {
		t.Fatalf("expected sparse collision detection, got %v", err)
	}

	// Sandbox.List(TemplateID=default) hydrates sparse family and matches non-default profile instance.
	sbPage, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: "team", TemplateID: Ptr("tpl-2")})
	if err != nil || len(sbPage.Sandboxes) != 1 {
		t.Fatalf("sparse Sandbox.List failed: page=%+v err=%v", sbPage, err)
	}
	gotLogical, _ := sbPage.Sandboxes[0].TemplateName.Get()
	if val(sbPage.Sandboxes[0].SandboxID) != "sb-large" || val(sbPage.Sandboxes[0].TemplateID) != "tpl-2" || gotLogical != "sparse" {
		t.Fatalf("unexpected Sandbox.List item: %+v", sbPage.Sandboxes[0])
	}

	// Template.Update and Template.Delete hydrate sparse family cleanly.
	if _, err := c.Template.Update(ctx, UpdateTemplateRequest{
		TeamID:        "team",
		TemplateID:    "tpl-2",
		RuntimeConfig: Some(TemplateRuntimeUpdateConfig{DiskSize: Some(int32(10240))}),
	}); err != nil || !updated["tpl-2"] || !updated["tpl-4"] {
		t.Fatalf("sparse Template.Update failed: updated=%v err=%v", updated, err)
	}
	if _, err := c.Template.Delete(ctx, DeleteTemplateRequest{TeamID: "team", TemplateID: "tpl-2"}); err != nil || !deleted["tpl-2"] || !deleted["tpl-4"] {
		t.Fatalf("sparse Template.Delete failed: deleted=%v err=%v", deleted, err)
	}
}

func TestKeyedCreateWithoutRAMWriteOnlyEchoMetricsTimestampSnapshotAndRouting(t *testing.T) {
	var posts []map[string]any
	var postIdem []string
	var metricQueries []url.Values

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch action := r.Header.Get("X-Acs-Action"); action {
		case "GetMetricData":
			metricQueries = append(metricQueries, r.URL.Query())
			fmt.Fprint(w, `{"code":"200","metrics":[]}`)
			return
		case "":
		default:
			t.Fatalf("unexpected POP action %q", action)
		}

		switch {
		case r.URL.Path == "/sandboxes/sb-echo" && r.Method == http.MethodGet:
			// Echo writeOnly envVars and network.rules.*[].transform.headers in GetSandbox response.
			fmt.Fprint(w, `{"sandboxID":"sb-echo","teamID":"team","state":"running","envVars":{"APP_SECRET":"redacted"},"network":{"rules":{"api.example.com":[{"transform":{"tlsSkipVerify":false,"headers":{"Authorization":"Bearer ***"}}}]}}}`)
		case r.URL.Path == "/sandboxes" && r.Method == http.MethodPost:
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			posts = append(posts, body)
			postIdem = append(postIdem, r.Header.Get("Idempotency-Key"))
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sandboxID":       "sb_new_id_with_underscores_" + strings.Repeat("a", 50),
				"teamID":          "team",
				"templateID":      "base",
				"state":           "running",
				"envdVersion":     "0.6",
				"envdAccessToken": "tok",
				"domain":          "cn-chengdu.nextgen.aliyuncs.com",
			})
		case r.URL.Path == "/sandboxes/sb-1/metrics" && r.Method == http.MethodGet:
			// Omit timestampUnix; timestamp alone must satisfy GetMetrics.
			fmt.Fprint(w, `[{"timestamp":"2026-12-01T00:00:00Z","cpuCount":2,"cpuUsedPct":12.5,"memCache":10,"memUsed":100,"memTotal":2048,"diskUsed":50,"diskTotal":1024}]`)
		case r.URL.Path == "/sandboxes/sb-ack/timeout" && r.Method == http.MethodPost:
			w.Header().Set("X-Request-Id", "upd-ack")
			fmt.Fprint(w, `{}`)
		case r.URL.Path == "/sandboxes/sb-bad/timeout" && r.Method == http.MethodPost:
			fmt.Fprint(w, `{"sandboxID":"foreign","teamID":"team","state":"running"}`)
		case r.URL.Path == "/sandboxes/sb-1/snapshots" && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"snapshotID":"snap-1","teamID":"team","sandboxID":"sb-1","resourceGroupID":"rg-1","status":"Available"}`)
		case r.URL.Path == "/snapshots" && r.Method == http.MethodGet:
			fmt.Fprint(w, `[{"snapshotID":"snap-2","teamID":"team","sandboxID":"sb-shadowed","sourceSandboxID":"sb-2","resourceGroupID":null,"userID":"u-2","status":"Available"}]`)
		default:
			t.Fatalf("unexpected route %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	ctx := t.Context()

	// 1. Keyed Sandbox.Create when RAM signing credentials are unavailable falls back to POST /sandboxes {"templateName": ...}.
	noRAM, err := NewClient(Config{Endpoint: srv.URL, SandboxEndpoint: srv.URL, Credential: failingRAMCredential{}, APIKey: "direct-key", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	noRAM.useTeamKeyResources = false
	created, err := noRAM.Sandbox.Create(ctx, CreateSandboxRequest{
		TeamID:         "team",
		TemplateName:   Ptr("base"),
		IdempotencyKey: Ptr("idem-no-ram"),
	})
	if err != nil || len(posts) != 1 || posts[0]["templateName"] != "base" || postIdem[0] != "idem-no-ram" {
		t.Fatalf("keyed fallback without RAM failed: posts=%v idem=%v err=%v", posts, postIdem, err)
	}

	// 2. Custom https://api.<domain> routes automatically with explicit APIKey, while untrusted *.aliyuncs.com
	//    never passes official-gateway RAM Team-Key auto-lookup without explicit APIKey; 2-part/4-part Semver comparisons match Python.
	officialRAM, err := NewClient(Config{Endpoint: "https://sandbox.cn-chengdu.aliyuncs.com", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := officialRAM.WithOptions(CallOptions{SandboxEndpoint: "https://api.cn-chengdu.attacker.fc.aliyuncs.com"}); err == nil {
		t.Fatal("untrusted *.aliyuncs.com endpoint must not inherit RAM Team-Key auto-lookup")
	}
	if (&Runtime{version: "0.6.2-1"}).supports("0.6.2") {
		t.Fatal("0.6.2-1 prerelease must compare < 0.6.2")
	}
	if !(&Runtime{version: "0.6.2.1-rc.1"}).supports("0.6.2") {
		t.Fatal("0.6.2.1-rc.1 must compare >= 0.6.2")
	}
	if parts, pre, ok := envdVersionParts("0.6"); !ok || pre || parts != [3]int{0, 6, 0} {
		t.Fatalf("2-part envdVersionParts failed: %v %v %v", parts, pre, ok)
	}
	if parts, pre, ok := envdVersionParts("v0.6.1.9-aliyun.1+b2"); !ok || !pre || parts != [3]int{0, 6, 1} {
		t.Fatalf("4-part pre-release envdVersionParts failed: %v %v %v", parts, pre, ok)
	}
	fut, err := NewClient(Config{
		Endpoint:        "https://sandbox.cn-chengdu.aliyuncs.com",
		SandboxEndpoint: "https://api.cn-chengdu.nextgen.aliyuncs.com",
		APIKey:          "direct-key",
		APIKeyTeamID:    "team",
	})
	if err != nil {
		t.Fatal(err)
	}
	longID := "sb_new_id_with_underscores_" + strings.Repeat("a", 50)
	if d, u := fut.automaticRoute(longID, "cn-chengdu.nextgen.aliyuncs.com"); d != "cn-chengdu.nextgen.aliyuncs.com" || u != "https://49983-"+longID+".cn-chengdu.nextgen.aliyuncs.com" {
		t.Fatalf("generalized automaticRoute failed: d=%q u=%q", d, u)
	}
	if d, u := fut.automaticRoute(longID, "api.cn-chengdu.nextgen.aliyuncs.com"); d != "" || u != "" {
		t.Fatalf("api.* must not match instance domain: d=%q u=%q", d, u)
	}
	if _, err := fut.Sandbox.FromConnection(created.Result, DataConnection{
		URL: "https://49983-" + longID + ".cn-chengdu.nextgen.aliyuncs.com", Version: "0.6",
	}); err != nil {
		t.Fatalf("FromConnection rejected generalized ID/domain/2-part version: %v", err)
	}

	// 3. Non-RFC3339 date-time passes through to POP without client-side AssertFormat interception.
	ramClient, err := NewClient(Config{Endpoint: srv.URL, SandboxEndpoint: srv.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ramClient.Metrics.GetInfo(ctx, GetMetricDataRequest{
		MetricNames: []string{"cpuUsedCores"},
		Period:      60,
		StartTime:   Ptr("2026-12-01 00:00:00"),
		EndTime:     Ptr("2026-12-01 01:00:00"),
	}); err != nil || len(metricQueries) != 1 || metricQueries[0].Get("startTime") != "2026-12-01 00:00:00" {
		t.Fatalf("Metrics.GetInfo blocked date-time format client-side: queries=%v err=%v", metricQueries, err)
	}

	// 4. Echoed writeOnly fields in GetSandbox succeed without exposing typed secrets; GetMetrics succeeds without timestampUnix; Team-Key Snapshot normalizes IDs.
	tkClient, err := ramClient.WithOptions(CallOptions{APIKey: "direct-key", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	sbEcho, err := tkClient.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: "team", SandboxID: "sb-echo"})
	if err != nil || val(sbEcho.SandboxID) != "sb-echo" {
		t.Fatalf("GetSandbox with echoed writeOnly fields failed: %v", err)
	}
	rules, ok := sbEcho.Network.Rules.Get()
	if !ok || len(rules["api.example.com"]) != 1 || obj(rules["api.example.com"][0]["transform"])["tlsSkipVerify"] != false {
		t.Fatalf("expected network rules on GetSandbox, got %+v", sbEcho.Network)
	}
	samples, err := tkClient.Sandbox.GetMetrics(ctx, "sb-1", nil)
	if err != nil || len(samples) != 1 || samples[0].CPUCount != 2 {
		t.Fatalf("GetMetrics without timestampUnix failed: samples=%+v err=%v", samples, err)
	}
	ack, err := tkClient.Sandbox.Update(ctx, UpdateSandboxRequest{TeamID: "team", SandboxID: "sb-ack", Timeout: Ptr(120)})
	if err != nil || ack.SandboxID != nil || ack.ResponseMetadata.RequestID != "upd-ack" {
		t.Fatalf("UpdateSandbox 200 {} ack failed: ack=%+v err=%v", ack, err)
	}
	var contractErr *ContractError
	if _, err := tkClient.Sandbox.Update(ctx, UpdateSandboxRequest{TeamID: "team", SandboxID: "sb-bad", Timeout: Ptr(120)}); !errors.As(err, &contractErr) {
		t.Fatalf("UpdateSandbox 200 foreign ID must return ContractError, got %v", err)
	}
	s1, err := tkClient.Snapshot.Create(ctx, CreateSnapshotRequest{TeamID: "team", SandboxID: "sb-1", Name: Ptr("daily")})
	if err != nil || s1.Snapshot.SnapshotID != "snap-1" || val(s1.Snapshot.TeamID) != "team" || val(s1.Snapshot.SourceSandboxID) != "sb-1" || val(s1.Snapshot.ResourceGroupID) != "rg-1" {
		t.Fatalf("Team-Key Snapshot.Create normalization failed: snap=%+v err=%v", s1, err)
	}
	sList, err := tkClient.Snapshot.List(ctx, ListSnapshotsRequest{TeamID: Ptr("team")})
	if err != nil || len(sList.Snapshots) != 1 || sList.Snapshots[0].SnapshotID != "snap-2" || val(sList.Snapshots[0].TeamID) != "team" || val(sList.Snapshots[0].SourceSandboxID) != "sb-2" || sList.Snapshots[0].ResourceGroupID != nil || val(sList.Snapshots[0].UserID) != "u-2" {
		t.Fatalf("Team-Key Snapshot.List normalization failed: list=%+v err=%v", sList, err)
	}
}
