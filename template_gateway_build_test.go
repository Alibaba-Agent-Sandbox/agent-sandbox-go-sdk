package sandbox

import (
	"archive/tar"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRegionalTemplateBuildPollsAndDrainsLogs(t *testing.T) {
	var paths, offsets []string
	mode := "background"
	disk := 0
	cpu := 0.5
	start := strings.Repeat("测", 5462)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.EscapedPath())
		if r.Header.Get("X-Api-Key") != "team-key" || r.Header.Get("X-Trace") != "mine" {
			t.Error("gateway headers missing")
		}
		var body map[string]any
		if r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v3/templates":
			w.Header().Set("x-request-id", "reserve")
			if body["name"] != "my-name:version" || body["minFreeDiskMb"] != float64(disk) || body["cpuCount"] != cpu || body["memoryMB"] != float64(2048) || !reflect.DeepEqual(body["tags"], []any{}) {
				t.Errorf("reserve %v", body)
			}
			w.WriteHeader(202)
			fmt.Fprint(w, `{"templateID":"tpl.dot","buildID":"build/one","public":false,"names":[],"aliases":[],"tags":["returned"],"future":9007199254740993}`)
		case "/v2/templates/tpl.dot/builds/build/one":
			if !strings.Contains(r.URL.EscapedPath(), "build%2Fone") {
				t.Error(r.URL.EscapedPath())
			}
			if body["fromImage"] != "alpine:3" || body["force"] != true || body["startCmd"] != start || body["readyCmd"] != "true" {
				t.Error("unexpected recipe settings")
			}
			steps := body["steps"].([]any)
			if len(steps) != 3 || !reflect.DeepEqual(obj(steps[0])["args"], []any{"echo test", "app:staff"}) ||
				!reflect.DeepEqual(obj(steps[1])["args"], []any{"0:users"}) ||
				!reflect.DeepEqual(obj(steps[2])["args"], []any{"build-label", "one\nRUN echo two"}) {
				t.Errorf("unexpected recipe steps %v", steps)
			}
			w.Header().Set("x-request-id", "start")
			w.WriteHeader(202)
		case "/templates/tpl.dot/builds/build/one/status":
			if mode == "background" {
				t.Error("background request polled")
			}
			offset := r.URL.Query().Get("logsOffset")
			offsets = append(offsets, offset)
			w.Header().Set("x-request-id", "poll-"+offset)
			item := map[string]any{"timestamp": "2026-12-12T09:15:07Z", "message": "\x1b[31mevent " + offset + "\x1b[0m", "level": "warn"}
			row := map[string]any{"templateID": "tpl.dot", "buildID": "build/one", "logs": []string{}, "status": "ready", "logEntries": []any{}}
			switch offset {
			case "0":
				item["level"] = "notice"
				row["status"], row["logEntries"] = "building", []any{item}
				switch mode {
				case "wait":
					row["status"] = "queued"
				case "missing-status":
					delete(row, "status")
				case "null-status":
					row["status"] = nil
				case "numeric-status":
					row["status"] = 1
				}
			case "1":
				row["logEntries"] = []any{item}
				if mode == "error" {
					row["status"] = "error"
					row["reason"] = map[string]any{"message": "image denied", "step": "FROM", "logEntries": []any{map[string]any{"extra": json.Number("9007199254740995")}}}
				}
			case "2":
			default:
				t.Error("unexpected poll offset", offset)
			}
			if mode == "wrong-ID" && offset == "1" {
				row["templateID"] = "different"
			}
			if mode == "wrong-tail" && offset == "2" {
				row["buildID"] = "different"
			}
			json.NewEncoder(w).Encode(row)
		default:
			t.Error(r.URL.Path)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "team-key", APIKeyTeamID: "t", APIHeaders: http.Header{"X-Trace": {"mine"}}})
	if err != nil {
		t.Fatal(err)
	}
	recipe, err := FromImage("alpine:3")
	if err != nil {
		t.Fatal(err)
	}
	recipe, err = recipe.RunCmd("echo test", "app:staff")
	if err != nil {
		t.Fatal(err)
	}
	recipe, err = recipe.SetUser("0:users")
	if err != nil {
		t.Fatal(err)
	}
	recipe, err = recipe.SetEnvs(map[string]string{"build-label": "one\nRUN echo two"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := recipe.ToDockerfile(); err == nil {
		t.Fatal("Dockerfile exported an ENV value as a new instruction")
	}
	recipe, err = recipe.SetStartCmd(start, "true")
	if err != nil {
		t.Fatal(err)
	}
	var events []slog.Record
	req := BuildTemplateRequest{TeamID: "t", Name: Ptr("my-name:version"), Alias: Ptr("ignored"), Tags: []string{}, Template: recipe, CPUCount: Ptr(0.5), MemoryMB: Ptr(2048), MinFreeDiskMB: Ptr(0), SkipCache: true, OnBuildLogs: func(r slog.Record) { events = append(events, r) }}
	res, err := c.Template.BuildInBackground(t.Context(), req)
	verify := func(r *TemplateBuildResult) {
		t.Helper()
		if r == nil || r.TemplateID != "tpl.dot" || r.BuildID != "build/one" || r.Name != pointerValue(req.Name) || r.Alias != pointerValue(req.Name) || !reflect.DeepEqual(r.Tags, []string{"returned"}) || r.RequestMetadata.RequestID != "reserve" || r.ResponseMetadata.RequestID != "start" || r.ExtraFields["future"] != json.Number("9007199254740993") {
			t.Fatalf("bad receipt %#v", r)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	verify(res)
	if len(paths) != 2 || len(events) != 4 {
		t.Fatal(paths, len(events))
	}
	mode, events = "wait", nil
	disk = 1536
	cpu = 1.5
	req.CPUCount = Ptr(1.5)
	req.MinFreeDiskMB = Ptr(disk)
	res, err = c.Template.Build(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	verify(res)
	if !reflect.DeepEqual(offsets, []string{"0", "1", "2"}) || len(events) != 9 || events[0].Message != "Build started" || events[len(events)-1].Message != "Build finished" || events[6].Message != "event 0" || events[7].Message != "event 1" || events[7].Level != slog.LevelWarn || events[7].Time.UTC().Year() != 2026 {
		t.Fatal(offsets, events)
	}
	var original slog.Attr
	events[6].Attrs(func(a slog.Attr) bool { original = a; return false })
	if events[6].Level != slog.LevelInfo || !original.Equal(slog.String("build_level", "notice")) {
		t.Fatal("unexpected log level mapping", events[6], events[7])
	}
	mode, events, offsets = "error", nil, nil
	cpu = 0
	req.CPUCount = Ptr(0.0)
	res, err = c.Template.Build(t.Context(), req)
	var fail *TemplateBuildError
	if res != nil || !errors.As(err, &fail) || fail.Error() != "image denied" || fail.BuildID != "build/one" || fail.TemplateID != "tpl.dot" || fail.ResponseMetadata.RequestID != "poll-1" || !reflect.DeepEqual(offsets, []string{"0", "1", "2"}) || events[len(events)-1].Message != "Build finished" {
		t.Fatal(err, offsets, events)
	}
	var api *APIError
	if !errors.As(err, &api) || api.StatusCode != 200 || api.RequestID != "poll-1" || api.Code != "error" || fail.RequestMetadata.RequestID != "reserve" {
		t.Fatal("missing terminal diagnostics", err)
	}
	reason := api.Details.(map[string]any)
	if reason["step"] != "FROM" || reason["logEntries"].([]any)[0].(map[string]any)["extra"] != json.Number("9007199254740995") {
		t.Fatal("incomplete build failure reason", reason)
	}
	for _, sample := range []struct{ which, id string }{
		{"wrong-ID", "poll-1"}, {"wrong-tail", "poll-2"},
		{"missing-status", "poll-0"}, {"null-status", "poll-0"}, {"numeric-status", "poll-0"},
	} {
		mode = sample.which
		res, err = c.Template.Build(t.Context(), req)
		var contract *ContractError
		if res != nil || !errors.As(err, &contract) || contract.RequestID != sample.id || !errors.As(err, &fail) || fail.BuildID != "build/one" {
			t.Fatalf("accepted a malformed build response or lost identifiers: %s %v", mode, err)
		}
	}
}

func TestTemplateBuildForwardsEmptyName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if r.Method != http.MethodPost || r.URL.Path != "/v3/templates" || json.NewDecoder(r.Body).Decode(&body) != nil || body["name"] != "" {
			t.Errorf("unexpected build request %s %s %v", r.Method, r.URL, body)
		}
		w.Header().Set("X-Request-Id", "name-error")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"code":"InvalidName","message":"empty name"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "team-key", APIKeyTeamID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	recipe, err := FromImage("alpine:3")
	if err != nil {
		t.Fatal(err)
	}
	for _, build := range []func(context.Context, BuildTemplateRequest) (*TemplateBuildResult, error){c.Template.Build, c.Template.BuildInBackground} {
		_, err := build(t.Context(), BuildTemplateRequest{TeamID: "t", Template: recipe, Name: Ptr("")})
		var api *APIError
		if !errors.As(err, &api) || api.StatusCode != 400 || api.Code != "InvalidName" || api.RequestID != "name-error" {
			t.Fatal("expected the gateway name error", err)
		}
	}
}

func TestRegionalTemplateBuildKeepsStageFailuresAndCancellation(t *testing.T) {
	mode := "start"
	reservations, triggers, polls := 0, 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v3/templates":
			reservations++
			if mode == "reserve" {
				w.Header().Set("Retry-After", "0")
				w.Header().Set("x-request-id", "reserve-failure")
				w.WriteHeader(429)
				fmt.Fprint(w, `{"message":"no quota"}`)
				return
			}
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			if len(body) != 1 || body["name"] != "alias" {
				t.Error(body)
			}
			w.Header().Set("x-request-id", "reserve")
			w.WriteHeader(202)
			fmt.Fprint(w, `{"templateID":"tpl","buildID":"b","tags":[],"public":false,"names":[],"aliases":[]}`)
		case "/v2/templates/tpl/builds/b":
			triggers++
			w.Header().Set("x-request-id", "start-response")
			if mode == "start" {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(429)
				fmt.Fprint(w, `{"message":"stage was refused"}`)
				return
			}
			w.WriteHeader(202)
		case "/templates/tpl/builds/b/status":
			polls++
			w.Header().Set("x-request-id", "poll-"+strconv.Itoa(polls))
			if mode == "poll" {
				w.WriteHeader(403)
				fmt.Fprint(w, `{"message":"status forbidden"}`)
				return
			}
			fmt.Fprint(w, `{"templateID":"tpl","buildID":"b","status":"waiting","logs":[],"logEntries":[]}`)
		default:
			t.Error(r.URL.Path)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "team-key", APIKeyTeamID: "t", Retries: Ptr(3)})
	if err != nil {
		t.Fatal(err)
	}
	recipe, err := FromImage("alpine:3")
	if err != nil {
		t.Fatal(err)
	}
	req := BuildTemplateRequest{TeamID: "t", Alias: Ptr("alias"), Template: recipe}
	_, err = c.Template.BuildInBackground(t.Context(), req)
	var api *APIError
	var build *TemplateBuildError
	if !errors.As(err, &api) || !errors.As(err, &build) || api.StatusCode != 429 || api.Message != "stage was refused" || build.BuildID != "b" || build.ResponseMetadata.RequestID != "start-response" || reservations != 1 || triggers != 1 || polls != 0 {
		t.Fatal(err, reservations, triggers, polls)
	}
	mode = "reserve"
	_, err = c.Template.BuildInBackground(t.Context(), req)
	if !errors.As(err, &api) || api.RequestID != "reserve-failure" || reservations != 2 || triggers != 1 {
		t.Fatal(err, reservations, triggers)
	}
	mode = "poll"
	_, err = c.Template.Build(t.Context(), req)
	if !errors.As(err, &api) || !errors.As(err, &build) || build.ResponseMetadata.RequestID != "poll-1" || api.Message != "status forbidden" || reservations != 3 || triggers != 2 || polls != 1 {
		t.Fatal(err, reservations, triggers, polls)
	}
	mode = "cancel"
	ctx, cancel := context.WithTimeout(t.Context(), 70*time.Millisecond)
	defer cancel()
	_, err = c.Template.Build(ctx, req)
	if !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &build) || build.TemplateID != "tpl" || reservations != 4 || triggers != 3 || polls != 2 {
		t.Fatal(err, reservations, triggers, polls)
	}
}

func TestRegionalTemplateCopyUploadAndCachedContract(t *testing.T) {
	const fileText = "exact COPY input"
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "input.txt"), []byte(fileText), 0600); err != nil {
		t.Fatal(err)
	}
	recipe, err := NewTemplateRecipe(&RecipeOptions{FileContextPath: dir}).FromImage("alpine:3")
	if err != nil {
		t.Fatal(err)
	}
	recipe, err = recipe.CopyFiles("input.txt", "/work/input.txt", RecipeCopyOptions{Gzip: Ptr(false)})
	if err != nil {
		t.Fatal(err)
	}
	mode := "upload"
	reservations, uploads, triggers := 0, 0, 0
	var hash string
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uploads++
		if r.Method != "PUT" || r.URL.RequestURI() != "/object?signed=yes" || r.Header.Get("X-Signed") != "storage-only" || r.ContentLength <= int64(len(fileText)) || r.ContentLength == 7 || r.Header.Get("X-API-Key") != "" || r.Header.Get("X-Gateway-Only") != "" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("unexpected upload request", r.Method, r.ContentLength)
		}
		reader := tar.NewReader(r.Body)
		found := false
		for {
			header, err := reader.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Error(err)
				break
			}
			if filepath.Base(header.Name) == "input.txt" {
				data, e := io.ReadAll(reader)
				if e != nil || string(data) != fileText {
					t.Error("archive body differs", e)
				}
				found = true
			}
		}
		if !found {
			t.Error("COPY archive did not contain file")
		}
		w.Header().Set("X-Request-ID", "storage")
		if mode == "write-refused" {
			w.WriteHeader(403)
			fmt.Fprint(w, `{"code":"Expired","message":"expired URL","details":{"bucketReason":9007199254740993},"requestId":"storage-body"}`)
			return
		}
		w.WriteHeader(200)
	}))
	defer storage.Close()
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "key" || r.Header.Get("X-Gateway-Only") != "true" {
			t.Error("gateway request missing configured headers")
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/v3/templates":
			reservations++
			w.WriteHeader(202)
			fmt.Fprint(w, `{"templateID":"t","buildID":"b","tags":[]}`)
		case strings.HasPrefix(r.URL.Path, "/templates/t/files/"):
			hash = strings.TrimPrefix(r.URL.Path, "/templates/t/files/")
			if len(hash) != 64 {
				t.Error("file hash", hash)
			}
			w.Header().Set("x-request-id", "cache-lookup")
			switch mode {
			case "cached":
				fmt.Fprint(w, `{"present":true,"url":""}`)
			case "missing-address":
				fmt.Fprint(w, `{"present":false}`)
			case "unavailable":
				w.WriteHeader(400)
				fmt.Fprint(w, `{"message":"file context unavailable"}`)
			default:
				w.WriteHeader(201)
				json.NewEncoder(w).Encode(map[string]any{"present": false, "url": storage.URL + "/object?signed=yes", "headers": map[string]string{"X-Signed": "storage-only", "content-length": "7"}})
			}
		case r.URL.Path == "/v2/templates/t/builds/b":
			triggers++
			var body struct {
				Steps []struct {
					Type      string
					FilesHash string
				}
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Steps) != 1 || body.Steps[0].Type != "COPY" || body.Steps[0].FilesHash != hash {
				t.Error("trigger lacks uploaded hash", err, body)
			}
			w.WriteHeader(202)
		default:
			t.Error(r.URL.Path)
		}
	}))
	defer gateway.Close()
	client, err := NewClient(Config{Endpoint: gateway.URL, SandboxEndpoint: gateway.URL, APIKey: "key", APIKeyTeamID: "team", APIHeaders: http.Header{"X-Gateway-Only": {"true"}}})
	if err != nil {
		t.Fatal(err)
	}
	req := BuildTemplateRequest{TeamID: "team", Name: Ptr("copy"), Template: recipe}
	for _, m := range []string{"upload", "cached", "missing-address", "unavailable", "write-refused"} {
		mode = m
		_, err = client.Template.BuildInBackground(t.Context(), req)
		switch mode {
		case "upload", "cached":
			if err != nil {
				t.Fatal(mode, err)
			}
		case "missing-address":
			var build *TemplateBuildError
			var contract *ContractError
			if !errors.As(err, &build) || !errors.As(err, &contract) || build.BuildID != "b" || contract.RequestID != "cache-lookup" || contract.StatusCode != 200 {
				t.Fatal(mode, err)
			}
		default:
			var api *APIError
			if !errors.As(err, &api) || (mode == "unavailable" && api.RequestID != "cache-lookup") || (mode == "write-refused" && (api.RequestID != "storage-body" || api.Code != "Expired" || api.Message != "expired URL" || obj(api.Details)["bucketReason"] != json.Number("9007199254740993") || api.Headers.Get("X-Request-Id") != "storage")) {
				t.Fatal(mode, err)
			}
		}
	}
	if err := os.Remove(filepath.Join(dir, "input.txt")); err != nil {
		t.Fatal(err)
	}
	before := reservations
	if _, err := client.Template.BuildInBackground(t.Context(), req); err == nil || reservations != before {
		t.Fatalf("missing file: %v, reservations %d", err, reservations)
	}
	if uploads != 2 || triggers != 2 {
		t.Fatalf("uploads %d, starts %d", uploads, triggers)
	}
}
