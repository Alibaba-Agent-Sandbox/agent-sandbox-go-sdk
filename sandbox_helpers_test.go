package sandbox

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMetricWindowsAndMCP(t *testing.T) {
	var fileCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sandboxes/instance/metrics":
			if r.URL.Query().Get("start") != "0" || r.URL.Query().Get("end") != "5" ||
				r.Header.Get("X-API-Key") != "team-key" || r.Header.Get("X-Test") != "per-call" || r.Header.Get("X-Access-Token") != "" {
				t.Error("incorrect metrics window or credential scope")
			}
			fmt.Fprint(w, `[{"timestamp":"2026-12-11T12:00:00Z","timestampUnix":1796990400,"cpuCount":2,"cpuUsedPct":6.25,"memTotal":16,"memUsed":8,"memCache":0,"diskUsed":9,"diskTotal":10}]`)
		case "/sandboxes/absent/metrics":
			w.Header().Set("X-Request-Id", "metrics-request")
			w.WriteHeader(404)
			fmt.Fprint(w, `{"code":404,"message":"missing"}`)
		case "/files":
			if r.URL.Query().Get("path") != "/etc/mcp-gateway/.token" || r.URL.Query().Get("username") != "root" ||
				r.Header.Get("X-Access-Token") != "envd-fixture" || r.Header.Get("X-API-Key") != "" {
				t.Error("incorrect gateway token file or credential scope")
			}
			call := fileCalls.Add(1)
			if call == 4 {
				http.NotFound(w, r)
				return
			}
			fmt.Fprintf(w, "gateway-fixture-%d\n", call)
		default:
			t.Error("unexpected request path")
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	t.Setenv("E2B_API_KEY", "environment-for-original-api")
	t.Setenv("E2B_API_URL", "")
	t.Setenv("E2B_DOMAIN", "")
	client, err := NewClient(Config{Endpoint: "https://sandbox.cn-hangzhou.aliyuncs.com"})
	if err != nil {
		t.Fatal(err)
	}
	key := "team-key"
	start, end := time.Unix(-1, 500000000), time.Unix(5, 999000000)
	options := &GetMetricsOptions{Start: &start, End: &end, APIParams: APIParams{APIURL: &server.URL, APIKey: &key,
		Headers: http.Header{"X-Test": {"old"}}, APIHeaders: http.Header{"X-Test": {"per-call"}}}}
	ctx := context.Background()
	runtime := newRuntime(server.Client(), "instance", "cn-hangzhou.e2b.fc.aliyuncs.com", "0.6.1", server.URL, "envd-fixture", "traffic-fixture")
	instance := &Sandbox{SandboxID: "instance", TeamID: "team", client: client, Runtime: runtime}
	for _, lookup := range []func() ([]SandboxMetrics, error){
		func() ([]SandboxMetrics, error) { return client.Sandbox.GetMetrics(ctx, "instance", options) },
		func() ([]SandboxMetrics, error) { return instance.GetMetrics(ctx, options) },
	} {
		rows, err := lookup()
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || rows[0].CPUUsedPct != 6.25 || rows[0].MemTotal != 16 || rows[0].DiskUsed != 9 || rows[0].Timestamp.Year() != 2026 {
			t.Fatalf("unexpected sample %+v", rows)
		}
	}
	_, err = client.Sandbox.GetMetrics(ctx, "absent", options)
	var failure *APIError
	if !errors.As(err, &failure) || failure.StatusCode != 404 || failure.RequestID != "metrics-request" {
		t.Fatalf("unexpected missing-instance response: %v", err)
	}
	if _, err := client.Sandbox.GetMetrics(ctx, "instance", &GetMetricsOptions{APIParams: APIParams{APIURL: &server.URL}}); err == nil {
		t.Fatal("reused key at foreign endpoint")
	}
	debug := true
	if rows, err := client.Sandbox.GetMetrics(ctx, "instance", &GetMetricsOptions{APIParams: APIParams{Debug: &debug}}); len(rows) != 0 || err != nil {
		t.Fatal(rows, err)
	}
	if url, err := instance.GetMCPURL(); err != nil || url != "https://50005-instance.cn-hangzhou.e2b.fc.aliyuncs.com/mcp" {
		t.Fatal(url, err)
	}
	view, err := instance.WithOptions(CallOptions{RequestTimeout: Ptr(5 * time.Second)})
	if err != nil {
		t.Fatal(err)
	}
	for i, handle := range []*Sandbox{instance, view, instance} {
		token, err := handle.GetMCPToken(ctx)
		if err != nil || token != fmt.Sprintf("gateway-fixture-%d\n", i+1) {
			t.Fatal("expected the current gateway token", err)
		}
	}
	token, err := view.GetMCPToken(ctx)
	var missing *EnvdHTTPError
	if token != "" || !errors.As(err, &missing) || missing.StatusCode != http.StatusNotFound {
		t.Fatal("expected the error for the deleted token file", err)
	}
}

func TestEntryFactoryAndReadyCmd(t *testing.T) {
	payload := map[string]any{"name": "link", "path": "/link", "type": "symlink", "size": 3, "mode": 511, "permissions": "rwxrwxrwx",
		"owner": "user", "group": "group", "modified_time": "2026-12-11T12:00:00Z", "symlink_target": "dst", "metadata": map[string]string{"x": "y"}}
	payload["local_context"] = func() {} // Ignored caller data can be any Go value.
	if written, err := WriteInfoFromMap(payload); err != nil || written.Path != "/link" {
		t.Fatal(written, err)
	}
	info, err := EntryInfoFromMap(payload)
	if err != nil || info.Type == nil || *info.Type != FileSymlink || info.ModifiedTime.Year() != 2026 || info.Size != 3 || info.Mode != 511 ||
		info.SymlinkTarget == nil || *info.SymlinkTarget != "dst" || info.Metadata["x"] != "y" {
		t.Fatal(info, err)
	}
	original := payload["metadata"]
	payload["metadata"] = map[string]any{"missing": nil}
	if _, err := EntryInfoFromMap(payload); err == nil {
		t.Fatal("null metadata value accepted as empty string")
	}
	payload["metadata"] = original
	payload["modified_time"] = "2026-12-11T12:00:00.1Z"
	withFraction, err := EntryInfoFromMap(payload)
	if err != nil || withFraction.ModifiedTime.Nanosecond() != 100000000 {
		t.Fatal(withFraction.ModifiedTime, err)
	}
	delete(payload, "size")
	if _, err := EntryInfoFromMap(payload); err == nil || !strings.Contains(err.Error(), "size") {
		t.Fatal(err)
	}
	if ReadyCmd("test -f /tmp/ready").GetCmd() != "test -f /tmp/ready" {
		t.Fatal("command changed")
	}
}

func TestMetricsOriginComparison(t *testing.T) {
	const api = "https://api.cn-hangzhou.e2b.fc.aliyuncs.com"
	if !sameMetricOrigin(api+"/", api) || sameMetricOrigin(api, "https://api.example.com") {
		t.Fatal("unexpected metrics origin comparison")
	}
}

func TestMetricsRejectsWrongBoundTeam(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("metrics sent a bound key to a different Team")
	}))
	defer server.Close()
	t.Setenv("E2B_API_KEY", "known-key")
	t.Setenv("E2B_API_URL", server.URL+"/")
	client, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "known-key", APIKeyTeamID: "another-team"})
	if err != nil {
		t.Fatal(err)
	}
	bound := &Sandbox{client: client, SandboxID: "instance", TeamID: "this-team"}
	_, err = bound.GetMetrics(context.Background(), nil)
	if err == nil || !strings.Contains(err.Error(), "Team API key") {
		t.Fatal(err)
	}
}
