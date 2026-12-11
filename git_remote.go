package sandbox

import (
	"context"
	"errors"
	"maps"
	"net/url"
	"strconv"
	"strings"
)

// These errors can be inspected with errors.Is. A failed Git process also
// returns the original command result and a CommandExitError.
var (
	ErrGitAuthentication = errors.New("git authentication failed")
	ErrGitUpstream       = errors.New("git branch has no upstream")
)

type GitCloneOptions struct {
	GitOptions
	Path, Branch                string
	Depth                       int
	Username, Password          string
	DangerouslyStoreCredentials bool
}

type GitRemoteAddOptions struct {
	GitOptions
	Fetch, Overwrite bool
}

type GitPullOptions struct {
	GitOptions
	Remote, Branch     string
	Username, Password string
}

type GitPushOptions struct {
	GitOptions
	Remote, Branch     string
	Username, Password string
	SetUpstream        *bool // defaults to true
}

type GitAuthenticateOptions struct {
	GitOptions
	Host, Protocol string
}

func gitSensitiveOptions(o GitOptions, entries map[string]string) GitOptions {
	o.Envs = maps.Clone(o.Envs)
	if o.Envs == nil {
		o.Envs = make(map[string]string, len(entries))
	}
	maps.Copy(o.Envs, entries)
	return o
}

func validateGitCredential(fields ...string) error {
	for _, field := range fields {
		if strings.ContainsAny(field, "\x00\r\n") {
			return errors.New("git credential fields cannot contain NUL or a line break")
		}
	}
	return nil
}

// Supply credentials only to Git's HTTP credential query for this URL and this
// command. In particular, concurrent commands never observe a modified .git/config.
func gitHTTPOptions(o GitOptions, target *url.URL, username, password string) (GitOptions, []string, error) {
	if target == nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
		return GitOptions{}, nil, errors.New("git username and password require an HTTP(S) repository URL")
	}
	if err := validateGitCredential(username, password); err != nil {
		return GitOptions{}, nil, err
	}
	scope := *target
	scope.User = nil
	scope.RawQuery, scope.Fragment = "", ""
	const helper = "!f() { if test \"$1\" = get; then printf '%s\\n' \"username=$SDK_GIT_USERNAME\" \"password=$SDK_GIT_PASSWORD\"; fi; }; f"
	o = gitSensitiveOptions(o, map[string]string{"SDK_GIT_USERNAME": username, "SDK_GIT_PASSWORD": password})
	return o, []string{"-c", "credential.helper=", "-c", "credential." + scope.String() + ".helper=" + helper}, nil
}

func gitRedact(result CommandResult, err error, passwords ...string) (CommandResult, error) {
	var exit *CommandExitError
	for _, password := range passwords {
		if password == "" {
			continue
		}
		for _, secret := range []string{password, url.PathEscape(password), url.QueryEscape(password), strings.TrimPrefix(url.UserPassword("", password).String(), ":")} {
			// A short password may be a letter in ordinary Git messages. Its
			// only SDK-created output representation is the URL userinfo.
			replacement := "[redacted]"
			if len(password) < 4 {
				secret, replacement = ":"+secret+"@", ":[redacted]@"
			}
			result.Stdout = strings.ReplaceAll(result.Stdout, secret, replacement)
			result.Stderr = strings.ReplaceAll(result.Stderr, secret, replacement)
			if result.Error != nil {
				message := strings.ReplaceAll(*result.Error, secret, replacement)
				result.Error = &message
			}
		}
	}
	if errors.As(err, &exit) {
		err = &CommandExitError{Result: result}
	}
	return result, err
}

// Classify the original diagnostics before removing credentials from public output.
// Short passwords can also occur in ordinary words such as "authentication".
func gitRemoteResult(result CommandResult, err error, upstream bool, passwords ...string) (CommandResult, error) {
	var exit *CommandExitError
	var reason error
	if errors.As(err, &exit) {
		reason = gitRemoteFailure(result.Stderr+"\n"+result.Stdout, upstream)
	}
	result, err = gitRedact(result, err, passwords...)
	if reason != nil {
		err = errors.Join(reason, err)
	}
	return result, err
}

func gitRemoteFailure(output string, upstream bool) error {
	text := strings.ToLower(output)
	for _, hint := range []string{"authentication failed", "terminal prompts disabled", "could not read username", "invalid username or password", "access denied", "permission denied", "not authorized"} {
		if strings.Contains(text, hint) {
			return ErrGitAuthentication
		}
	}
	if upstream {
		for _, hint := range []string{"no upstream branch", "no upstream configured", "no tracking information", "set the remote as upstream", "set the upstream branch", "please specify which branch you want to merge with"} {
			if strings.Contains(text, hint) {
				return ErrGitUpstream
			}
		}
	}
	return nil
}

// Clone clones a repository into the sandbox. HTTP credentials are transient
// unless DangerouslyStoreCredentials is explicitly enabled.
func (g *Git) Clone(ctx context.Context, urlString string, options *GitCloneOptions) (CommandResult, error) {
	o := pointerValue(options)
	if o.Password != "" && o.Username == "" {
		return CommandResult{}, errors.New("git clone requires a username when a password is supplied")
	}
	command := o.GitOptions
	target, _ := url.Parse(urlString)
	isHTTP := target != nil && (target.Scheme == "https" || target.Scheme == "http") && target.Host != ""
	var embeddedPassword string
	var hasEmbeddedPassword bool
	if isHTTP && target.User != nil {
		embeddedPassword, hasEmbeddedPassword = target.User.Password()
	}
	username, password := o.Username, o.Password
	var args []string
	usePrivateURL := false
	if isHTTP && target.User != nil && password == "" {
		username, password = target.User.Username(), embeddedPassword
	}
	if o.Password != "" || (isHTTP && target.User != nil) {
		var err error
		command, args, err = gitHTTPOptions(command, target, username, password)
		if err != nil {
			return CommandResult{}, err
		}
		target.User = nil
		urlString = target.String()
		if o.DangerouslyStoreCredentials {
			if o.Password != "" || hasEmbeddedPassword {
				target.User = url.UserPassword(username, password)
			} else {
				target.User = url.User(username)
			}
			command = gitSensitiveOptions(command, map[string]string{"SDK_GIT_ORIGIN": target.String()})
			usePrivateURL = true
		}
	}
	args = append(args, "clone")
	if o.Branch != "" {
		args = append(args, "--branch", o.Branch, "--single-branch")
	}
	if o.Depth != 0 {
		args = append(args, "--depth", strconv.Itoa(o.Depth))
	}
	args = append(args, "--")
	script := gitCommand("", args...) + " "
	if usePrivateURL {
		script += "\"$SDK_GIT_ORIGIN\""
	} else {
		script += gitWord(urlString)
	}
	if o.Path != "" {
		script += " " + gitWord(o.Path)
	}
	result, err := g.shell(ctx, command, script)
	return gitRemoteResult(result, err, false, o.Password, embeddedPassword)
}

// RemoteAdd adds a named remote and can overwrite or fetch it.
func (g *Git) RemoteAdd(ctx context.Context, path, name, urlString string, options *GitRemoteAddOptions) (CommandResult, error) {
	if name == "" || urlString == "" {
		return CommandResult{}, errors.New("git remote add requires a name and URL")
	}
	o := pointerValue(options)
	args := []string{"remote", "add"}
	if o.Fetch {
		args = append(args, "-f")
	}
	var embeddedPassword string
	urlArg := gitWord(urlString)
	if target, err := url.Parse(urlString); err == nil && target.User != nil {
		embeddedPassword, _ = target.User.Password()
		if embeddedPassword != "" {
			urlArg = "\"$SDK_GIT_ORIGIN\""
			o.GitOptions = gitSensitiveOptions(o.GitOptions, map[string]string{"SDK_GIT_ORIGIN": urlString})
		}
	}
	args = append(args, "--", name)
	command := gitCommand(path, args...) + " " + urlArg
	if o.Overwrite {
		command += " || " + gitCommand(path, "remote", "set-url", "--", name) + " " + urlArg
		if o.Fetch {
			command = "(" + command + ") && " + gitCommand(path, "fetch", "--", name)
		}
	}
	result, err := g.shell(ctx, o.GitOptions, command)
	return gitRedact(result, err, embeddedPassword)
}

// RemoteGet returns the URL for a named remote or nil if none is configured.
func (g *Git) RemoteGet(ctx context.Context, path, name string, options *GitOptions) (*string, error) {
	if name == "" {
		return nil, errors.New("a remote name is required")
	}
	result, err := g.shell(ctx, pointerValue(options), gitCommand(path, "remote", "get-url", "--", name)+" || true")
	return gitOptionalText(result.Stdout), err
}

func (g *Git) transfer(ctx context.Context, action, path string, o GitPullOptions, setUpstream bool) (CommandResult, error) {
	if o.Password != "" && o.Username == "" {
		return CommandResult{}, errors.New("git remote authentication requires a username with a password")
	}
	if action == "pull" && o.Remote == "" && o.Branch == "" {
		r, err := g.run(ctx, path, o.GitOptions, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
		var exit *CommandExitError
		if err != nil && !errors.As(err, &exit) {
			return r, err
		}
		if err != nil || strings.TrimSpace(r.Stdout) == "" {
			return r, errors.Join(ErrGitUpstream, err)
		}
	}
	command := o.GitOptions
	var args []string
	if o.Username != "" && o.Password != "" {
		if o.Remote == "" {
			r, err := g.run(ctx, path, command, "remote")
			if err != nil {
				return r, err
			}
			remotes := strings.Split(strings.TrimSpace(r.Stdout), "\n")
			if len(remotes) != 1 || remotes[0] == "" {
				return CommandResult{}, errors.New("specify the remote when authenticating a repository without a single remote")
			}
			o.Remote = remotes[0]
		}
		getURL := []string{"remote", "get-url"}
		if action == "push" {
			getURL = append(getURL, "--push")
		}
		r, err := g.run(ctx, path, command, append(getURL, "--", o.Remote)...)
		if err != nil {
			return r, err
		}
		target, _ := url.Parse(strings.TrimSpace(r.Stdout))
		command, args, err = gitHTTPOptions(command, target, o.Username, o.Password)
		if err != nil {
			return CommandResult{}, err
		}
	}
	args = append(args, action)
	if setUpstream && o.Remote != "" {
		args = append(args, "--set-upstream")
	}
	args = append(args, "--")
	if o.Remote != "" {
		args = append(args, o.Remote)
	}
	if o.Branch != "" {
		args = append(args, o.Branch)
	}
	result, err := g.run(ctx, path, command, args...)
	return gitRemoteResult(result, err, true, o.Password)
}

// Pull fetches and integrates changes into the current branch.
func (g *Git) Pull(ctx context.Context, path string, options *GitPullOptions) (CommandResult, error) {
	return g.transfer(ctx, "pull", path, pointerValue(options), false)
}

// Push publishes commits. SetUpstream defaults to true for a named remote.
func (g *Git) Push(ctx context.Context, path string, options *GitPushOptions) (CommandResult, error) {
	o := pointerValue(options)
	return g.transfer(ctx, "push", path, GitPullOptions{GitOptions: o.GitOptions, Remote: o.Remote, Branch: o.Branch, Username: o.Username, Password: o.Password}, o.SetUpstream == nil || *o.SetUpstream)
}

// DangerouslyAuthenticate persists caller-supplied Git credentials in the
// sandbox user's credential store. Other processes of that user can read it.
func (g *Git) DangerouslyAuthenticate(ctx context.Context, username, password string, options *GitAuthenticateOptions) (CommandResult, error) {
	if username == "" || password == "" {
		return CommandResult{}, errors.New("git username and password are required")
	}
	o := pointerValue(options)
	host, protocol := strings.TrimSpace(o.Host), strings.TrimSpace(o.Protocol)
	if host == "" {
		host = "github.com"
	}
	if protocol == "" {
		protocol = "https"
	}
	if err := validateGitCredential(username, password, host, protocol); err != nil {
		return CommandResult{}, err
	}
	if result, err := g.SetConfig(ctx, "credential.helper", "store", &GitConfigOptions{GitOptions: o.GitOptions}); err != nil {
		return result, err
	}
	command := gitSensitiveOptions(o.GitOptions, map[string]string{"SDK_GIT_USERNAME": username, "SDK_GIT_PASSWORD": password, "SDK_GIT_HOST": host, "SDK_GIT_PROTOCOL": protocol})
	const approve = "printf '%s\\n' \"protocol=$SDK_GIT_PROTOCOL\" \"host=$SDK_GIT_HOST\" \"username=$SDK_GIT_USERNAME\" \"password=$SDK_GIT_PASSWORD\" '' | git credential approve"
	result, err := g.shell(ctx, command, approve)
	return gitRedact(result, err, password)
}
