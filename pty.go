package sandbox

import (
	"context"
	"errors"
	"io"
	"time"

	proc "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/process"
)

// PTY creates and controls interactive terminals on the sandbox.
type PTY struct{ commands *Commands }

// PTYSize is the terminal window in character cells.
type PTYSize struct{ Rows, Cols uint32 }

// PTYOptions selects the shell environment, output writer and connection lifetime.
type PTYOptions struct {
	User, Cwd               string
	Envs                    map[string]string
	Timeout, RequestTimeout *time.Duration
	Output                  io.Writer
}

func (s PTYSize) wire() (*proc.PTY, error) {
	if s.Rows == 0 || s.Cols == 0 {
		return nil, errors.New("terminal rows and cols must be positive")
	}
	return &proc.PTY{Size: &proc.PTY_Size{Rows: s.Rows, Cols: s.Cols}}, nil
}

// Create starts an interactive login shell and returns its process handle.
func (p *PTY) Create(ctx context.Context, size PTYSize, options *PTYOptions) (*CommandHandle, error) {
	if err := p.commands.r.available(); err != nil {
		return nil, err
	}
	pty, err := size.wire()
	if err != nil {
		return nil, err
	}
	if options == nil {
		options = &PTYOptions{}
	}
	env := map[string]string{"TERM": "xterm-256color", "LANG": "C.UTF-8", "LC_ALL": "C.UTF-8"}
	for k, v := range options.Envs {
		env[k] = v
	}
	cfg := &proc.ProcessConfig{Cmd: "/bin/bash", Args: []string{"-i", "-l"}, Envs: env}
	if options.Cwd != "" {
		cfg.Cwd = &options.Cwd
	}
	return p.commands.start(ctx, &proc.StartRequest{Process: cfg, Pty: pty}, options.User, options.Timeout, options.RequestTimeout, &ProcessOutput{PTY: options.Output}, true)
}

// Connect receives output from an existing PTY.
func (p *PTY) Connect(ctx context.Context, pid uint32, options *ConnectOptions) (*CommandHandle, error) {
	return p.commands.attach(ctx, pid, options, true)
}

// Resize changes the terminal's rows and columns.
func (p *PTY) Resize(ctx context.Context, pid uint32, size PTYSize) error {
	if err := p.commands.r.available(); err != nil {
		return err
	}
	pty, err := size.wire()
	if err != nil {
		return err
	}
	_, err = p.commands.rpc.Update(ctx, dataRequest(p.commands.r, &proc.UpdateRequest{Process: processSelector(pid), Pty: pty}, "", false, false))
	return err
}

// SendStdin writes terminal bytes, including control characters, to a PTY.
func (p *PTY) SendStdin(ctx context.Context, pid uint32, data []byte) error {
	return p.commands.send(ctx, pid, &proc.ProcessInput{Input: &proc.ProcessInput_Pty{Pty: data}})
}

// Kill terminates the terminal process.
func (p *PTY) Kill(ctx context.Context, pid uint32) (bool, error) { return p.commands.Kill(ctx, pid) }
