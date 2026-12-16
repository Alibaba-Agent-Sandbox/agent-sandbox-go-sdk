package sandbox

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSnapshotLiveVerifierUsesRAMAndCreationDeadline(t *testing.T) {
	calls := map[string]int{}
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		action := r.Header.Get("x-acs-action")
		label := action
		status := http.StatusOK
		body := `{"snapshot":{"snapshotID":"snap","name":"marker","teamID":"team","sourceSandboxID":"source","status":"Available"},"requestId":"local"}`
		deadline, ok := r.Context().Deadline()
		remaining := time.Until(deadline)
		want := 25 * time.Second
		if action == "CreateSnapshot" {
			want = 90 * time.Second
			status = http.StatusCreated
			var input liveObject
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input["sandboxID"] != "source" || input["name"] != "marker" {
				t.Error("snapshot creation did not preserve its input")
			}
		}
		if action != "" {
			if r.URL.Host != "pop.test" || !strings.HasPrefix(r.Header.Get("Authorization"), "ACS3-HMAC-SHA256 ") || r.Header.Get("X-API-Key") != "" {
				t.Error("snapshot verifier did not use signed POP")
			}
			switch action {
			case "CreateSnapshot", "GetSnapshot":
			case "ListSnapshots":
				body = `{"snapshots":[{"snapshotID":"snap","name":"marker","teamID":"team","sourceSandboxID":"source"}],"requestId":"local"}`
			case "DeleteSnapshot":
				body = `{"code":"200","requestId":"local"}`
			default:
				t.Errorf("unexpected POP action %q", action)
			}
		} else {
			if r.URL.Host != "gateway.test" || r.Header.Get("X-API-Key") != "fixture" || r.Header.Get("Authorization") != "" {
				t.Error("Team Key or injected transport was lost")
			}
			switch r.Method + " " + r.URL.Path {
			case "GET /sandboxes/source":
				label = "Sandbox.GetInfo"
				body = `{"sandboxID":"source","templateID":"template","state":"running","metadata":{"go-sdk-test":"marker"}}`
			case "GET /snapshots":
				label = "original-key-list"
				body = `[{"snapshotID":"snap","names":["team/marker"]}]`
			default:
				t.Errorf("unexpected gateway request %s %s", r.Method, r.URL.Path)
			}
		}
		if !ok || remaining > want || remaining < want-5*time.Second {
			t.Errorf("%s: request deadline %v, want approximately %v", label, remaining, want)
		}
		calls[label]++
		var response io.ReadCloser = io.NopCloser(strings.NewReader(body))
		if action == "CreateSnapshot" {
			// A context-only fix still hits the short client body-read timeout.
			reader, writer := io.Pipe()
			response = reader
			go func() {
				select {
				case <-time.After(75 * time.Millisecond):
					_, err := io.WriteString(writer, body)
					writer.CloseWithError(err)
				case <-r.Context().Done():
					writer.CloseWithError(r.Context().Err())
				}
			}()
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}, "X-Request-Id": {"local"}}, Body: response, Request: r}, nil
	})
	keyClient, err := NewClient(Config{Endpoint: "https://pop.test", SandboxEndpoint: "https://gateway.test", APIKey: "fixture", APIKeyTeamID: "team", HTTPClient: &http.Client{Transport: transport}, RequestTimeout: Ptr(25 * time.Millisecond)})
	if err != nil {
		t.Fatal(err)
	}
	// Replace the lazy default signer with synthetic credentials. Keep the
	// explicit-Key route and injected transport selected by NewClient intact.
	keyClient.credential = exampleRAM{}
	s := popLive{client: keyClient, team: "team", marker: "marker"}
	created, err := s.call(t, "Snapshot.Create", liveObject{"teamId": "team", "sandboxId": "source", "name": "marker"})
	if err != nil || popStr(popChild(created, "snapshot"), "snapshotId") != "snap" {
		t.Fatal("snapshot create did not reach POP", err)
	}
	detail, err := s.call(t, "Snapshot.GetInfo", liveObject{"teamId": "team", "snapshotId": "snap"})
	if err != nil || popStr(popChild(detail, "snapshot"), "sourceSandboxId") != "source" {
		t.Fatal("snapshot ownership fields were not available", err)
	}
	page, err := s.call(t, "Snapshot.List", liveObject{"teamId": "team", "sandboxId": "source", "name": "marker"})
	if err != nil || popStr(popFirst(page, "snapshots"), "teamId") != "team" {
		t.Fatal("snapshot recovery list did not reach POP", err)
	}
	if _, err = s.call(t, "Sandbox.GetInfo", liveObject{"teamId": "team", "sandboxId": "source"}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.call(t, "Snapshot.Delete", liveObject{"teamId": "team", "snapshotId": "snap"}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	if _, err = keyClient.Snapshot.List(ctx, ListSnapshotsRequest{TeamID: Ptr("team")}); err != nil {
		t.Fatal("test view changed the original key client", err)
	}
	for _, label := range []string{"CreateSnapshot", "GetSnapshot", "ListSnapshots", "DeleteSnapshot", "Sandbox.GetInfo", "original-key-list"} {
		if calls[label] != 1 {
			t.Errorf("%s called %d times", label, calls[label])
		}
	}
}

func TestLiveVerifierTimeoutDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"deadline", &url.Error{Op: "Post", URL: "https://private.invalid/?secret=redact", Err: context.DeadlineExceeded}, true},
		{"transport", &url.Error{Op: "Post", URL: "https://private.invalid/?secret=redact", Err: io.ErrUnexpectedEOF}, false},
		{"service", &APIError{StatusCode: 403, Code: "Forbidden", Message: "private message", RequestID: "request"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := popLiveError(tc.err)
			if row["timeout"] != tc.want || row["deadline_exceeded"] != tc.want {
				t.Fatal("incorrect safe timeout classification", row)
			}
			data, err := json.Marshal(row)
			if err != nil || strings.Contains(string(data), "private") || strings.Contains(string(data), "secret") {
				t.Fatal("diagnostic exposed raw error details")
			}
		})
	}
}

func TestPrivateL4VerifierWithLocalTCP(t *testing.T) {
	for _, test := range []struct {
		name, reply string
		want        bool
	}{
		{"exact", "go-sdk-l4 proof\n", true}, {"wrong", "go-sdk-l4 other\n", false}, {"extra", "go-sdk-l4 proof\nx", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			done := make(chan error, 1)
			go func() {
				c, err := ln.Accept()
				if err != nil {
					done <- err
					return
				}
				defer c.Close()
				c.SetDeadline(time.Now().Add(2 * time.Second))
				request, err := bufio.NewReader(c).ReadString('\n')
				if err != nil || request != "proof\n" {
					done <- fmt.Errorf("incorrect challenge")
					return
				}
				_, err = io.WriteString(c, test.reply)
				done <- err
			}()
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			err = checkL4Marker(ctx, ln.Addr().String(), "proof")
			if (err == nil) != test.want {
				t.Errorf("response accepted=%v, want %v", err == nil, test.want)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLiveVerifierOwnership(t *testing.T) {
	sb := &SandboxInfo{SandboxID: Ptr("id"), Metadata: map[string]string{"go-sdk-test": "marker"}}
	if !matchesLiveSandbox(sb, "team", "id", "marker") || matchesLiveSandbox(sb, "team", "other", "marker") || matchesLiveSandbox(sb, "team", "id", "foreign") {
		t.Fatal("sandbox admission requires a matching, nonempty ID and marker")
	}
	sb.TeamID = Ptr("elsewhere")
	if matchesLiveSandbox(sb, "team", "id", "marker") {
		t.Fatal("accepted a foreign team")
	}
	if !ambiguousLiveCreate(&APIError{StatusCode: 503}) || !ambiguousLiveCreate(io.ErrUnexpectedEOF) || ambiguousLiveCreate(&APIError{StatusCode: 403}) || ambiguousLiveCreate(&UnsupportedError{Action: "local"}) {
		t.Fatal("cannot distinguish a lost receipt from a denied or unsupported request")
	}
}

func TestLiveVerifierRemoval(t *testing.T) {
	for _, tc := range []struct {
		group, code string
		status      int
		absent      bool
	}{
		{"Volume", "VolumeNotFound", 404, true},
		{"Volume", "InvalidAction", 404, false},
		{"Volume", "VolumeNotFound", 403, false},
		{"Template", "TemplateNotFound", 404, true},
		{"Template", "TeamNotFound", 404, false},
		{"Snapshot", "SnapshotNotFound", 404, true},
		{"Snapshot", "", 404, false},
		{"Sandbox", "", 404, true},
		{"Sandbox", "404", 404, true},
		{"Sandbox", "SandboxNotFound", 404, true},
		{"Sandbox", "ApiKeyNotFound", 404, false},
		{"Sandbox", "InvalidAction", 404, false},
		{"Sandbox", "404", 403, false},
	} {
		err := &APIError{StatusCode: tc.status, Code: tc.code}
		if popNotFound(tc.group, err) != tc.absent {
			t.Errorf("%s: unexpected removal verdict for HTTP %d %q", tc.group, tc.status, tc.code)
		}
	}
}

func TestLiveVerifierState(t *testing.T) {
	row := &SandboxInfo{SandboxID: Ptr("owned"), State: Ptr("running")}
	if !liveStateMatches(row, "owned", "running") || liveStateMatches(row, "other", "running") || liveStateMatches(row, "owned", "paused") {
		t.Fatal("expected both the requested instance ID and state")
	}
	row.State = nil
	if liveStateMatches(row, "owned", "running") {
		t.Fatal("a missing state does not confirm a running instance")
	}
}
