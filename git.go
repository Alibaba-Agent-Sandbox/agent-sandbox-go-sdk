// Package sandbox runs these Git operations using the Git installed in an instance.
package sandbox

import (
	"context"
	"errors"
	"maps"
	"strings"
	"time"
)

// Git runs repository operations through the sandbox command connection.
type Git struct{ commands gitCommands }

type gitCommands interface {
	Run(context.Context, string, *CommandOptions) (RunResult, error)
}

// GitOptions applies to every command a Git operation runs. The two timeouts
// are durations. Nil Timeout or a pointer to zero leaves the stream bounded by ctx.
type GitOptions struct {
	Envs                    map[string]string
	User, Cwd               *string
	Timeout, RequestTimeout *time.Duration
}

type GitInitOptions struct {
	GitOptions
	Bare          bool
	InitialBranch string
}

type GitAddOptions struct {
	GitOptions
	Files []string
	All   *bool // defaults to true
}

type GitCommitOptions struct {
	GitOptions
	AuthorName, AuthorEmail string
	AllowEmpty              bool
}

type GitDeleteBranchOptions struct {
	GitOptions
	Force bool
}

type GitResetOptions struct {
	GitOptions
	Mode, Target string
	Paths        []string
}

type GitRestoreOptions struct {
	GitOptions
	Staged, Worktree *bool
	Source           string
}

type GitConfigOptions struct {
	GitOptions
	Scope, Path string
}

func gitWord(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func gitCommand(path string, args ...string) string {
	words := []string{"git"}
	if path != "" {
		words = append(words, "-C", path)
	}
	words = append(words, args...)
	for i := range words {
		words[i] = gitWord(words[i])
	}
	return strings.Join(words, " ")
}

func (g *Git) shell(ctx context.Context, options GitOptions, command string) (CommandResult, error) {
	envs := map[string]string{"GIT_TERMINAL_PROMPT": "0"}
	maps.Copy(envs, options.Envs)
	timeout := options.Timeout
	if timeout == nil {
		// Git in E2B passes an explicit None to commands.run; its stream has no deadline.
		timeout = new(time.Duration)
	}
	result, err := g.commands.Run(ctx, command, &CommandOptions{
		Envs: envs, User: options.User, Cwd: options.Cwd,
		Timeout: timeout, RequestTimeout: options.RequestTimeout,
	})
	return result.CommandResult, err
}

func (g *Git) run(ctx context.Context, path string, options GitOptions, args ...string) (CommandResult, error) {
	return g.shell(ctx, options, gitCommand(path, args...))
}

// Init creates a working repository or a bare repository.
func (g *Git) Init(ctx context.Context, path string, options *GitInitOptions) (CommandResult, error) {
	o := pointerValue(options)
	args := []string{"init"}
	if o.InitialBranch != "" {
		args = append(args, "--initial-branch", o.InitialBranch)
	}
	if o.Bare {
		args = append(args, "--bare")
	}
	return g.run(ctx, "", o.GitOptions, append(args, "--", path)...)
}

// CreateBranch creates a branch and checks it out.
func (g *Git) CreateBranch(ctx context.Context, path, branch string, options *GitOptions) (CommandResult, error) {
	return g.run(ctx, path, pointerValue(options), "checkout", "-b", branch)
}

// CheckoutBranch checks out an existing branch.
func (g *Git) CheckoutBranch(ctx context.Context, path, branch string, options *GitOptions) (CommandResult, error) {
	return g.run(ctx, path, pointerValue(options), "checkout", branch)
}

// DeleteBranch deletes a local branch, optionally forcing deletion.
func (g *Git) DeleteBranch(ctx context.Context, path, branch string, options *GitDeleteBranchOptions) (CommandResult, error) {
	o := pointerValue(options)
	flag := "-d"
	if o.Force {
		flag = "-D"
	}
	return g.run(ctx, path, o.GitOptions, "branch", flag, "--", branch)
}

// Add stages named files, all changes, or changes in the current directory.
func (g *Git) Add(ctx context.Context, path string, options *GitAddOptions) (CommandResult, error) {
	o := pointerValue(options)
	args := []string{"add"}
	switch {
	case len(o.Files) > 0:
		args = append(append(args, "--"), o.Files...)
	case o.All != nil && !*o.All:
		args = append(args, ".")
	default:
		args = append(args, "-A")
	}
	return g.run(ctx, path, o.GitOptions, args...)
}

// Commit records a revision, optionally overriding the author for this command.
func (g *Git) Commit(ctx context.Context, path, message string, options *GitCommitOptions) (CommandResult, error) {
	o := pointerValue(options)
	var args []string
	if o.AuthorName != "" {
		args = append(args, "-c", "user.name="+o.AuthorName)
	}
	if o.AuthorEmail != "" {
		args = append(args, "-c", "user.email="+o.AuthorEmail)
	}
	args = append(args, "commit", "-m", message)
	if o.AllowEmpty {
		args = append(args, "--allow-empty")
	}
	return g.run(ctx, path, o.GitOptions, args...)
}

// Reset moves HEAD or resets selected paths. Mode accepts Git's five standard reset modes.
func (g *Git) Reset(ctx context.Context, path string, options *GitResetOptions) (CommandResult, error) {
	o := pointerValue(options)
	args := []string{"reset"}
	switch o.Mode {
	case "":
	case "soft", "mixed", "hard", "merge", "keep":
		args = append(args, "--"+o.Mode)
	default:
		return CommandResult{}, errors.New("git reset: mode must be soft, mixed, hard, merge or keep")
	}
	if o.Target != "" {
		args = append(args, o.Target)
	}
	if len(o.Paths) > 0 {
		args = append(append(args, "--"), o.Paths...)
	}
	return g.run(ctx, path, o.GitOptions, args...)
}

// Restore restores the working tree or index from a tree or the index.
func (g *Git) Restore(ctx context.Context, path string, paths []string, options *GitRestoreOptions) (CommandResult, error) {
	o := pointerValue(options)
	if len(paths) == 0 {
		return CommandResult{}, errors.New("git restore requires at least one path")
	}
	if o.Worktree != nil && !*o.Worktree && !pointerValue(o.Staged) {
		return CommandResult{}, errors.New("git restore requires the index or working tree")
	}
	args := []string{"restore"}
	if pointerValue(o.Worktree) || (o.Staged == nil && o.Worktree == nil) {
		args = append(args, "--worktree")
	}
	if pointerValue(o.Staged) {
		args = append(args, "--staged")
	}
	if o.Source != "" {
		args = append(args, "--source", o.Source)
	}
	return g.run(ctx, path, o.GitOptions, append(append(args, "--"), paths...)...)
}

func (o GitConfigOptions) scope() (flag, path string, err error) {
	if o.Scope == "" {
		return "--global", "", nil
	}
	switch strings.ToLower(strings.TrimSpace(o.Scope)) {
	case "global":
		return "--global", "", nil
	case "system":
		return "--system", "", nil
	case "local":
		if o.Path == "" {
			return "", "", errors.New("a repository path is required for local git config")
		}
		return "--local", o.Path, nil
	default:
		return "", "", errors.New("git config scope must be global, local or system")
	}
}

// SetConfig writes a value to the selected Git configuration.
func (g *Git) SetConfig(ctx context.Context, key, value string, options *GitConfigOptions) (CommandResult, error) {
	if key == "" {
		return CommandResult{}, errors.New("git config key is required")
	}
	o := pointerValue(options)
	scope, path, err := o.scope()
	if err != nil {
		return CommandResult{}, err
	}
	return g.run(ctx, path, o.GitOptions, "config", scope, "--", key, value)
}

// GetConfig returns nil when the requested value is absent or empty.
func (g *Git) GetConfig(ctx context.Context, key string, options *GitConfigOptions) (*string, error) {
	if key == "" {
		return nil, errors.New("git config key is required")
	}
	o := pointerValue(options)
	scope, path, err := o.scope()
	if err != nil {
		return nil, err
	}
	result, err := g.shell(ctx, o.GitOptions, gitCommand(path, "config", scope, "--get", "--", key)+" || true")
	return gitOptionalText(result.Stdout), err
}

func gitOptionalText(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

// ConfigureUser sets the name and email used for new commits.
func (g *Git) ConfigureUser(ctx context.Context, name, email string, options *GitConfigOptions) (CommandResult, error) {
	if name == "" || email == "" {
		return CommandResult{}, errors.New("git name and email are required")
	}
	if result, err := g.SetConfig(ctx, "user.name", name, options); err != nil {
		return result, err
	}
	return g.SetConfig(ctx, "user.email", email, options)
}
