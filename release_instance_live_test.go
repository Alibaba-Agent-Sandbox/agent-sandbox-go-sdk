package sandbox

import (
	"crypto/rand"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func releaseInstanceMetrics(t *testing.T, c *Client, sb *Sandbox, start time.Time) {
	id := os.Getenv("SANDBOX_METRICS_ID")
	var end time.Time
	if id != "" {
		parse := func(key string) time.Time {
			v, e := time.Parse(time.RFC3339, releaseEnv(t, key))
			releaseCheck(t, key, e, true)
			return v
		}
		start, end = parse("SANDBOX_METRICS_FROM"), parse("SANDBOX_METRICS_TO")
		if !end.After(start) {
			t.Fatal("invalid sample period")
		}
	}
	popUntil(t, 3*time.Minute, func() (bool, error) {
		var rows []SandboxMetrics
		var err error
		if id != "" {
			rows, err = c.Sandbox.GetMetrics(t.Context(), id, &GetMetricsOptions{Start: &start, End: &end})
		} else {
			end = time.Now().UTC()
			rows, err = sb.GetMetrics(t.Context(), &GetMetricsOptions{Start: &start, End: &end})
		}
		if err != nil {
			return false, err
		}
		for _, r := range rows {
			if r.CPUCount <= 0 || r.MemTotal <= 0 || r.Timestamp.Before(start) || r.Timestamp.After(end) {
				t.Fatal("invalid instance metric sample")
			}
		}
		return len(rows) > 0, nil
	})
}

// The fixture checks URL routing, the business traffic token and changes to the
// token file. No managed MCP gateway is required or exercised.
func releaseMCP(t *testing.T, sb *Sandbox, marker string) {
	ctx := t.Context()
	addr, err := sb.GetMCPURL()
	releaseCheck(t, "GetMCPURL", err, strings.HasPrefix(addr, "https://50005-"+sb.SandboxID+".") && strings.HasSuffix(addr, "/mcp") && sb.TrafficAccessToken() != "")
	options := &CommandOptions{User: Ptr("root")}
	write := func(v string, create bool) string {
		cmd := "printf %s " + v + " > /etc/mcp-gateway/.token"
		if create {
			cmd = "umask 077; mkdir -p /etc/mcp-gateway && (set -C; " + cmd + ")"
		}
		r, e := sb.Commands.Run(ctx, cmd, options)
		releaseCheck(t, "write token fixture", e, r.ExitCode == 0)
		value, e := sb.GetMCPToken(ctx)
		releaseCheck(t, "GetMCPToken", e, value == v)
		return value
	}
	first := write(rand.Text(), true)
	current := write(rand.Text(), false)
	const listener = `exec python3 - <<'PYTHON'
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path

class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        if self.path != "/mcp":
            self.send_error(404)
            return
        token = Path("/etc/mcp-gateway/.token").read_text()
        if self.headers.get("Authorization") != "Bearer " + token:
            self.send_error(401)
            return
        self.send_response(200)
        self.end_headers()
        self.wfile.write(self.rfile.read(int(self.headers["Content-Length"])))

HTTPServer(("0.0.0.0", 50005), Handler).serve_forever()
PYTHON`
	server, err := sb.Commands.Run(ctx, listener, &CommandOptions{Background: true, User: Ptr("root")})
	releaseCheck(t, "start test HTTP service", err, server.Handle != nil)
	defer server.Handle.Kill(ctx)
	httpClient := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	post := func(token string) (int, string) {
		request, e := http.NewRequestWithContext(ctx, "POST", addr, strings.NewReader(marker))
		releaseCheck(t, "test MCP URL", e, true)
		request.Header.Set("e2b-traffic-access-token", sb.TrafficAccessToken())
		request.Header.Set("Authorization", "Bearer "+token)
		response, e := httpClient.Do(request)
		releaseCheck(t, "contact MCP test endpoint", e, true)
		defer response.Body.Close()
		data, e := io.ReadAll(io.LimitReader(response.Body, 1024))
		releaseCheck(t, "read MCP test endpoint", e, true)
		return response.StatusCode, string(data)
	}
	popUntil(t, 30*time.Second, func() (bool, error) {
		status, _ := post(first)
		if status == 502 || status == 503 {
			return false, nil
		}
		releaseCheck(t, "old fixture token rejected", nil, status == 401)
		return true, nil
	})
	status, reply := post(current)
	releaseCheck(t, "current token accepted and marker echoed", nil, status == 200 && reply == marker)
}

func releaseGit(t *testing.T, sb *Sandbox) {
	ctx := t.Context()
	g := sb.Git
	check := func(r CommandResult, e error) {
		t.Helper()
		releaseCheck(t, "git command", e, r.ExitCode == 0)
	}
	cmd := func(q string) string {
		t.Helper()
		r, e := sb.Commands.Run(ctx, q, nil)
		releaseCheck(t, "check git side effect", e, r.ExitCode == 0)
		return strings.TrimSpace(r.Stdout)
	}
	const dir = "/tmp/go-release-git"
	repo, remote, dest := dir+"/work", "file://"+dir+"/bare", dir+"/dest"
	cmd("mkdir " + dir + " && git init --bare -q --initial-branch=main " + dir + "/bare")
	cfg := &GitConfigOptions{Scope: "local", Path: repo}
	check(g.Init(ctx, repo, &GitInitOptions{InitialBranch: "main"}))
	check(g.ConfigureUser(ctx, "Test", "git@example.invalid", cfg))
	check(g.SetConfig(ctx, "sdk.label", "good", cfg))
	value, e := g.GetConfig(ctx, "sdk.label", cfg)
	releaseCheck(t, "Git.GetConfig", e, val(value) == "good")
	write := func(v string) {
		_, e := sb.Files.Write(ctx, repo+"/f", strings.NewReader(v), nil)
		releaseCheck(t, "write git fixture", e, true)
	}
	commit := func(v string) {
		check(g.Add(ctx, repo, &GitAddOptions{Files: []string{"f"}}))
		check(g.Commit(ctx, repo, v, nil))
	}
	write("one")
	st, e := g.Status(ctx, repo, nil)
	releaseCheck(t, "Git.Status", e, st.HasUntracked())
	commit("one")
	check(g.RemoteAdd(ctx, repo, "origin", remote, nil))
	addr, e := g.RemoteGet(ctx, repo, "origin", nil)
	releaseCheck(t, "Git.RemoteGet", e, val(addr) == remote)
	push := func(branch string) { check(g.Push(ctx, repo, &GitPushOptions{Remote: "origin", Branch: branch})) }
	push("main")
	check(g.CreateBranch(ctx, repo, "topic", nil))
	br, e := g.Branches(ctx, repo, nil)
	releaseCheck(t, "Git.Branches", e, val(br.CurrentBranch) == "topic")
	write("two")
	check(g.Add(ctx, repo, &GitAddOptions{Files: []string{"f"}}))
	check(g.Reset(ctx, repo, &GitResetOptions{Mode: "mixed", Target: "HEAD", Paths: []string{"f"}}))
	st, e = g.Status(ctx, repo, nil)
	releaseCheck(t, "Git.Reset", e, !st.HasStaged())
	check(g.Restore(ctx, repo, []string{"f"}, &GitRestoreOptions{Staged: Ptr(false), Worktree: Ptr(true), Source: "HEAD"}))
	releaseCheck(t, "Git.Restore", nil, cmd("cat "+repo+"/f") == "one")
	write("two")
	commit("two")
	push("topic")
	check(g.Clone(ctx, remote, &GitCloneOptions{Path: dest, Branch: "topic", Depth: 1}))
	releaseCheck(t, "Git.Clone branch and depth", nil, cmd("git -C "+repo+" rev-list --count HEAD") == "2" && cmd("git -C "+dest+" rev-list --count HEAD") == "1" && cmd("cat "+dest+"/f") == "two" && cmd("git -C "+dest+" branch --show-current") == "topic")
	write("three")
	commit("three")
	push("topic")
	check(g.Pull(ctx, dest, nil))
	releaseCheck(t, "Git.Pull", nil, cmd("cat "+dest+"/f") == "three")
	check(g.CheckoutBranch(ctx, repo, "main", nil))
	releaseCheck(t, "Git.CheckoutBranch", nil, cmd("cat "+repo+"/f") == "one")
	check(g.DeleteBranch(ctx, repo, "topic", &GitDeleteBranchOptions{Force: true}))
	br, e = g.Branches(ctx, repo, nil)
	releaseCheck(t, "Git.DeleteBranch", e, len(br.Branches) == 1 && br.Branches[0] == "main")
	check(g.DangerouslyAuthenticate(ctx, "test", "fake", &GitAuthenticateOptions{Host: "fixture.invalid", Protocol: "https"}))
	releaseCheck(t, "Git.DangerouslyAuthenticate", nil, cmd("printf 'protocol=https\\nhost=fixture.invalid\\n\\n' | GIT_TERMINAL_PROMPT=0 git credential fill | grep -c '^password=fake$'") == "1")
}
