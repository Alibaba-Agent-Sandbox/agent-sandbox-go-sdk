package sandbox

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	proc "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/process"
)

type testGitRunner struct {
	t             *testing.T
	dir, password string
}

func (r testGitRunner) Run(ctx context.Context, command string, o *CommandOptions) (RunResult, error) {
	r.t.Helper()
	if pointerValue(o.Cwd) != r.dir || pointerValue(o.User) != "guest" || o.Envs["GIT_TERMINAL_PROMPT"] != "0" ||
		o.Timeout == nil || *o.Timeout != 0 || pointerValue(o.RequestTimeout) != 5*time.Second || strings.Contains(command, r.password) || strings.Contains(command, strings.TrimPrefix(url.UserPassword("", r.password).String(), ":")) {
		r.t.Fatal("incorrect Git command context or credential passed in the command string")
	}
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", command)
	cmd.Dir = r.dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "LC_ALL=C"}
	for key, value := range o.Envs {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	out := CommandResult{Stdout: stdout.String(), Stderr: stderr.String()}
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		out.ExitCode = failed.ExitCode()
		err = &CommandExitError{Result: out}
	}
	return RunResult{CommandResult: out}, err
}

func TestGitPublicWorkflow(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	username, password := "alice", "fixture /?#@:'% value"
	user := "guest"
	timeout, requestTimeout := time.Duration(0), 5*time.Second
	base := GitOptions{User: &user, Cwd: &dir, Envs: map[string]string{"HOME": dir, "GIT_CONFIG_GLOBAL": filepath.Join(dir, "gitconfig"), "GIT_CONFIG_NOSYSTEM": "1"}, Timeout: &timeout, RequestTimeout: &requestTimeout}
	local := testGitRunner{t, dir, password}
	git := &Git{commands: local}
	repo, bare, clone := "work 'tree", "remote.git", "clone 'dir"
	filename := "quote ' and space.txt"
	path := filepath.Join(dir, repo, filename)
	check := func(r CommandResult, err error) {
		t.Helper()
		if err != nil || r.ExitCode != 0 {
			t.Fatalf("git: %v (%s)", err, r.Stderr)
		}
	}
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name, want string) {
		t.Helper()
		data, err := os.ReadFile(name)
		if err != nil || string(data) != want {
			t.Fatalf("unexpected file %q: %v", name, err)
		}
	}
	check(git.Init(ctx, repo, &GitInitOptions{GitOptions: base, InitialBranch: "main"}))
	check(git.Init(ctx, bare, &GitInitOptions{GitOptions: base, InitialBranch: "main", Bare: true}))
	check(git.Init(ctx, "-reports", &GitInitOptions{GitOptions: base, InitialBranch: "reports", Bare: true}))
	read(filepath.Join(dir, "-reports", "HEAD"), "ref: refs/heads/reports\n")
	conf := &GitConfigOptions{GitOptions: base, Scope: "local", Path: repo}
	check(git.ConfigureUser(ctx, "Author", "dev@example.invalid", conf))
	check(git.SetConfig(ctx, "demo.value", "two words", conf))
	if v, err := git.GetConfig(ctx, "demo.value", conf); err != nil || pointerValue(v) != "two words" {
		t.Fatal("stored value", v, err)
	}
	if v, err := git.GetConfig(ctx, "demo.absent", conf); err != nil || v != nil {
		t.Fatal("absent value", v, err)
	}
	write("first\n")
	if s, err := git.Status(ctx, repo, &base); err != nil || !s.HasUntracked() || s.UntrackedCount() != 1 || pointerValue(s.CurrentBranch) != "main" {
		t.Fatal(s, err)
	}
	check(git.Add(ctx, repo, &GitAddOptions{GitOptions: base, Files: []string{filename}}))
	if s, err := git.Status(ctx, repo, &base); err != nil || s.StagedCount() != 1 || !s.HasStaged() {
		t.Fatal(s, err)
	}
	check(git.Commit(ctx, repo, "quoted ' message", &GitCommitOptions{GitOptions: base, AuthorName: "Committer", AuthorEmail: "test@example.invalid", AllowEmpty: true}))
	if s, err := git.Status(ctx, repo, &base); err != nil || !s.IsClean() {
		t.Fatal(s, err)
	}
	branch := "feature/quoted'branch"
	check(git.CreateBranch(ctx, repo, branch, &base))
	if b, err := git.Branches(ctx, repo, &base); err != nil || pointerValue(b.CurrentBranch) != branch || !slices.Contains(b.Branches, "main") {
		t.Fatal(b, err)
	}
	check(git.CheckoutBranch(ctx, repo, "main", &base))
	check(git.DeleteBranch(ctx, repo, branch, &GitDeleteBranchOptions{GitOptions: base, Force: true}))
	if _, err := git.CreateBranch(ctx, repo, "invalid branch", &base); err == nil {
		t.Fatal("invalid Git branch accepted")
	}
	write("changed\n")
	falseValue, trueValue := false, true
	check(git.Add(ctx, repo, &GitAddOptions{GitOptions: base, All: &falseValue}))
	check(git.Reset(ctx, repo, &GitResetOptions{GitOptions: base, Mode: "mixed", Target: "HEAD", Paths: []string{filename}}))
	check(git.Restore(ctx, repo, []string{filename}, &GitRestoreOptions{GitOptions: base, Staged: &falseValue, Worktree: &trueValue, Source: "HEAD"}))
	read(path, "first\n")
	if _, err := git.Restore(ctx, repo, []string{filename}, &GitRestoreOptions{GitOptions: base, Staged: &falseValue, Worktree: &falseValue}); err == nil {
		t.Fatal("restore with both destinations disabled")
	}
	if _, err := git.Pull(ctx, repo, &GitPullOptions{GitOptions: base}); !errors.Is(err, ErrGitUpstream) {
		t.Fatal("missing upstream", err)
	}
	if v, err := git.RemoteGet(ctx, repo, "origin", &base); err != nil || v != nil {
		t.Fatal(v, err)
	}
	remote := filepath.Join(dir, bare)
	check(git.RemoteAdd(ctx, repo, "origin", remote, &GitRemoteAddOptions{GitOptions: base, Fetch: true, Overwrite: true}))
	if v, err := git.RemoteGet(ctx, repo, "origin", &base); err != nil || pointerValue(v) != remote {
		t.Fatal(v, err)
	}
	check(git.Push(ctx, repo, &GitPushOptions{GitOptions: base, Remote: "origin", Branch: "main"}))
	check(git.Clone(ctx, remote, &GitCloneOptions{GitOptions: base, Path: clone, Branch: "main"}))
	write("second\n")
	check(git.Add(ctx, repo, &GitAddOptions{GitOptions: base}))
	check(git.Commit(ctx, repo, "second", &GitCommitOptions{GitOptions: base}))
	check(git.Push(ctx, repo, &GitPushOptions{GitOptions: base, SetUpstream: &falseValue}))
	check(git.Pull(ctx, clone, &GitPullOptions{GitOptions: base}))
	read(filepath.Join(dir, clone, filename), "second\n")
	// Use file:// for depth and a branch with different contents from remote HEAD.
	check(git.CreateBranch(ctx, repo, "topic", &base))
	write("topic only\n")
	check(git.Add(ctx, repo, &GitAddOptions{GitOptions: base}))
	check(git.Commit(ctx, repo, "topic", &GitCommitOptions{GitOptions: base}))
	check(git.Push(ctx, repo, &GitPushOptions{GitOptions: base, Remote: "origin", Branch: "topic"}))
	check(git.CheckoutBranch(ctx, repo, "main", &base))
	source := url.URL{Scheme: "file", Path: "/" + strings.TrimPrefix(filepath.ToSlash(remote), "/")}
	check(git.Clone(ctx, source.String(), &GitCloneOptions{GitOptions: base, Path: "shallow", Depth: 1, Branch: "topic"}))
	read(filepath.Join(dir, "shallow", filename), "topic only\n")
	if s, err := git.Status(ctx, "shallow", &base); err != nil || pointerValue(s.CurrentBranch) != "topic" {
		t.Fatal(s, err)
	}
	count, err := git.run(ctx, "shallow", base, "rev-list", "--count", "HEAD")
	check(count, err)
	if strings.TrimSpace(count.Stdout) != "1" {
		t.Fatalf("depth=1 returned %s commits", strings.TrimSpace(count.Stdout))
	}

	check(git.run(ctx, bare, base, "update-server-info"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		if user != username || pass != password {
			w.Header().Set("WWW-Authenticate", `Basic realm="test-git"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method != "GET" {
			http.NotFound(w, r)
			return
		}
		r.URL.Path = "/" + strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/remote.git/"), "/")
		http.FileServer(http.Dir(remote)).ServeHTTP(w, r)
	}))
	defer server.Close()
	addr := server.URL + "/remote.git"
	if out, err := git.Clone(ctx, addr, &GitCloneOptions{GitOptions: base, Path: "refused", Username: username, Password: "a"}); !errors.Is(err, ErrGitAuthentication) || strings.Contains(out.Stderr, "alice:a@") {
		t.Fatal("expected a sanitized authentication error", err)
	}
	check(git.Clone(ctx, addr, &GitCloneOptions{GitOptions: base, Path: "private", Username: username, Password: password}))
	read(filepath.Join(dir, "private", filename), "second\n")
	check(git.Pull(ctx, "private", &GitPullOptions{GitOptions: base, Username: username, Password: password}))
	check(git.Commit(ctx, "private", "unpublished", &GitCommitOptions{GitOptions: base, AuthorName: "Author", AuthorEmail: "a@example.invalid", AllowEmpty: true}))
	if _, err := git.Push(ctx, "private", &GitPushOptions{GitOptions: base, Remote: "origin", Branch: "main", Username: username, Password: password}); err == nil {
		t.Fatal("read-only Git server accepted push")
	}
	if v, err := git.RemoteGet(ctx, "private", "origin", &base); err != nil || pointerValue(v) != addr {
		t.Fatal("transient credential changed the repository")
	}
	check(git.Clone(ctx, addr, &GitCloneOptions{GitOptions: base, Path: "stored", Username: username, Password: password, DangerouslyStoreCredentials: true}))
	v, err := git.RemoteGet(ctx, "stored", "origin", &base)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(pointerValue(v))
	if err != nil || parsed.User == nil {
		t.Fatal("missing stored Git credential")
	}
	p, _ := parsed.User.Password()
	if p != password {
		t.Fatal("stored unexpected credential")
	}
	check(git.RemoteAdd(ctx, "private", "configured", *v, &GitRemoteAddOptions{GitOptions: base, Overwrite: true}))
	if configured, err := git.RemoteGet(ctx, "private", "configured", &base); err != nil || pointerValue(configured) != *v {
		t.Fatal("unexpected configured remote")
	}
	check(git.Clone(ctx, server.URL+"/", &GitCloneOptions{GitOptions: base, Username: username, Password: password, DangerouslyStoreCredentials: true}))
	matches, err := filepath.Glob(filepath.Join(dir, "127.0.0.1*", filename))
	if err != nil || len(matches) != 1 {
		t.Fatal("Git could not choose its default clone directory", err)
	}
	read(matches[0], "second\n")
	check(git.CheckoutBranch(ctx, repo, "HEAD~1", &base))
	if s, err := git.Status(ctx, repo, &base); err != nil || !s.Detached || s.CurrentBranch != nil {
		t.Fatal(s, err)
	}
	if b, err := git.Branches(ctx, repo, &base); err != nil || !strings.Contains(pointerValue(b.CurrentBranch), "detached") || !slices.Contains(b.Branches, pointerValue(b.CurrentBranch)) {
		t.Fatal(b, err)
	}
	check(git.DangerouslyAuthenticate(ctx, username, password, &GitAuthenticateOptions{GitOptions: base, Host: "git.example.invalid", Protocol: "https"}))
	secret, err := os.ReadFile(filepath.Join(dir, ".git-credentials"))
	stored, _ := url.PathUnescape(string(secret))
	if err != nil || !strings.Contains(stored, password) {
		t.Fatal("credential not stored in isolated Git home", err)
	}
}

func TestGitUsesBoundCommandConnection(t *testing.T) {
	const route = "/process.Process/Start"
	mux := http.NewServeMux()
	mux.Handle(route, connect.NewServerStreamHandler(route, func(ctx context.Context, r *connect.Request[proc.StartRequest], s *connect.ServerStream[proc.StartResponse]) error {
		p := r.Msg.Process
		if p.Cmd != "/bin/bash" || !strings.Contains(p.Args[len(p.Args)-1], "'status'") || p.Envs["GIT_TERMINAL_PROMPT"] != "0" || p.GetCwd() != "/work" {
			t.Error("git was not dispatched to the bound envd process")
		}
		for _, ev := range []*proc.ProcessEvent{startEvent(6), outputEvent("out", []byte("## main...origin/main [ahead 2, behind 1]\nR  before -> after\nUU both\n?? new\n")), endEvent(0)} {
			if err := s.Send(&proc.StartResponse{Event: ev}); err != nil {
				return err
			}
		}
		return nil
	}))
	rt := localRuntime(t, mux, "0.6.1")
	where := "/work"
	status, err := rt.Git.Status(t.Context(), ".", &GitOptions{Cwd: &where})
	if err != nil || status.Ahead != 2 || status.Behind != 1 || pointerValue(status.Upstream) != "origin/main" || status.TotalCount() != 3 || status.StagedCount() != 2 || status.UnstagedCount() != 1 || status.ConflictCount() != 1 || !status.HasConflicts() || !status.HasChanges() || pointerValue(status.FileStatus[0].RenamedFrom) != "before" {
		t.Fatal(status, err)
	}
}
