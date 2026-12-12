package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd"
	proc "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/process"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// Commands executes shell commands in an instance.
type Commands struct {
	r   *Runtime
	rpc *envd.Process
}

// CommandOptions controls the shell, output delivery and lifetime of its output stream.
// Timeout defaults to one minute. A pointer to zero leaves the stream subject to ctx alone.
type CommandOptions struct {
	Background              bool
	User                    *string
	Cwd                     *string
	Envs                    map[string]string
	Stdin                   *bool
	Timeout, RequestTimeout *time.Duration
	Stdout, Stderr          io.Writer
}

// CommandResult is the final output of a command. ExitCode is the remote process exit code.
type CommandResult struct {
	Stdout, Stderr string
	ExitCode       int
	Error          *string
}

// CommandProgress is the output consumed so far. ExitCode is nil until envd
// sends an exit event, including when the connection ends prematurely.
type CommandProgress struct {
	Stdout, Stderr string
	ExitCode       *int
	Error          *string
}

// CommandExitError is returned along with the result when a remote process exits nonzero.
type CommandExitError struct{ Result CommandResult }

func (e *CommandExitError) Error() string {
	return fmt.Sprintf("command exited with code %d", e.Result.ExitCode)
}

// ProcessInfo describes a running command or terminal reported by envd.
type ProcessInfo struct {
	PID  uint32
	Tag  *string
	Cmd  string
	Args []string
	Envs map[string]string
	Cwd  *string
}

// List returns the instance's running commands and terminals.
func (c *Commands) List(ctx context.Context) ([]ProcessInfo, error) {
	if err := c.r.available(); err != nil {
		return nil, err
	}
	resp, err := c.rpc.List(ctx, dataRequest(c.r, &proc.ListRequest{}, nil, false, false))
	if err != nil {
		return nil, err
	}
	out := make([]ProcessInfo, 0, len(resp.Msg.Processes))
	for _, p := range resp.Msg.Processes {
		cfg := p.GetConfig()
		item := ProcessInfo{PID: p.GetPid(), Tag: p.Tag, Cmd: cfg.GetCmd(), Args: cfg.GetArgs(), Envs: cfg.GetEnvs()}
		if cfg != nil {
			item.Cwd = cfg.Cwd
		}
		out = append(out, item)
	}
	return out, nil
}

func processSelector(pid uint32) *proc.ProcessSelector {
	return &proc.ProcessSelector{Selector: &proc.ProcessSelector_Pid{Pid: pid}}
}

// Kill sends SIGKILL. It returns false when envd reports a missing process.
func (c *Commands) Kill(ctx context.Context, pid uint32) (bool, error) {
	if err := c.r.available(); err != nil {
		return false, err
	}
	_, err := c.rpc.SendSignal(ctx, dataRequest(c.r, &proc.SendSignalRequest{Process: processSelector(pid), Signal: proc.Signal_SIGNAL_SIGKILL}, nil, false, false))
	if connect.CodeOf(err) == connect.CodeNotFound {
		return false, nil
	}
	return err == nil, err
}

// SendStdin sends bytes to a command that was started with stdin enabled.
func (c *Commands) SendStdin(ctx context.Context, pid uint32, data any) error {
	var input []byte
	switch v := data.(type) {
	case string:
		input = []byte(v)
	case []byte:
		input = v
	default:
		return fmt.Errorf("command stdin must be string or []byte, got %T", data)
	}
	return c.send(ctx, pid, &proc.ProcessInput{Input: &proc.ProcessInput_Stdin{Stdin: input}})
}
func (c *Commands) send(ctx context.Context, pid uint32, input *proc.ProcessInput) error {
	if err := c.r.available(); err != nil {
		return err
	}
	_, err := c.rpc.SendInput(ctx, dataRequest(c.r, &proc.SendInputRequest{Process: processSelector(pid), Input: input}, nil, false, false))
	return err
}

// CloseStdin signals end of input to a command. Requires envd 0.5.2.
func (c *Commands) CloseStdin(ctx context.Context, pid uint32) error {
	if err := c.r.require("closing standard input", "0.5.2"); err != nil {
		return err
	}
	_, err := c.rpc.CloseStdin(ctx, dataRequest(c.r, &proc.CloseStdinRequest{Process: processSelector(pid)}, nil, false, false))
	return err
}

// RunResult contains the finished process output, or Handle when Background is true.
type RunResult struct {
	CommandResult
	Handle *CommandHandle
}

// Run starts a command and waits for its exit, or returns its handle once the
// remote PID is confirmed when options.Background is true.
func (c *Commands) Run(ctx context.Context, cmd string, options *CommandOptions) (RunResult, error) {
	h, err := c.startCommand(ctx, cmd, options)
	if err != nil {
		return RunResult{}, err
	}
	if options != nil && options.Background {
		return RunResult{Handle: h}, nil
	}
	result, err := h.Wait(ctx)
	return RunResult{CommandResult: result}, err
}

func (c *Commands) startCommand(ctx context.Context, cmd string, options *CommandOptions) (*CommandHandle, error) {
	if err := c.r.available(); err != nil {
		return nil, err
	}
	if options == nil {
		options = &CommandOptions{}
	}
	if options.Stdin != nil && !*options.Stdin && !c.r.supports("0.3.0") {
		return nil, &EnvdVersionError{"disabling stdin", "0.3.0", c.r.version}
	}
	stdin := options.Stdin != nil && *options.Stdin
	msg := &proc.StartRequest{Process: &proc.ProcessConfig{Cmd: "/bin/bash", Args: []string{"-l", "-c", cmd}, Envs: options.Envs, Cwd: options.Cwd}, Stdin: &stdin}
	return c.start(ctx, msg, options.User, options.Timeout, options.RequestTimeout, &ProcessOutput{Stdout: options.Stdout, Stderr: options.Stderr}, false)
}

// ProcessOutput contains optional stream destinations. PTY data is written as raw bytes.
type ProcessOutput struct{ Stdout, Stderr, PTY io.Writer }

// ConnectOptions sets the stream timeout and output destinations when reconnecting to a PID.
type ConnectOptions struct {
	Timeout, RequestTimeout *time.Duration
	Output                  ProcessOutput
}

// Connect attaches to a process's existing output stream.
func (c *Commands) Connect(ctx context.Context, pid uint32, options *ConnectOptions) (*CommandHandle, error) {
	return c.attach(ctx, pid, options, false)
}

func streamContext(ctx context.Context, timeout *time.Duration) (context.Context, context.CancelFunc, error) {
	d := time.Minute
	if timeout != nil {
		d = *timeout
	}
	if d < 0 {
		return nil, nil, errors.New("a negative stream timeout is invalid")
	}
	if d == 0 {
		v, cancel := context.WithCancel(ctx)
		return v, cancel, nil
	}
	v, cancel := context.WithTimeout(ctx, d)
	return v, cancel, nil
}

func openCommandStream(ctx context.Context, timeout, requestTimeout *time.Duration, open func(context.Context, context.CancelFunc) (*CommandHandle, error)) (*CommandHandle, error) {
	streamCtx, cancel, err := streamContext(ctx, timeout)
	if err != nil {
		return nil, err
	}
	handle, err := waitForIO(requestTimeout, cancel, func() (*CommandHandle, error) { return open(streamCtx, cancel) })
	if err != nil {
		cancel()
		if handle != nil {
			_ = handle.Disconnect()
		}
		return nil, err
	}
	return handle, nil
}
func (c *Commands) start(ctx context.Context, msg *proc.StartRequest, user *string, timeout, requestTimeout *time.Duration, out *ProcessOutput, pty bool) (*CommandHandle, error) {
	return openCommandStream(ctx, timeout, c.r.streamTimeout(ctx, requestTimeout), func(streamCtx context.Context, cancel context.CancelFunc) (*CommandHandle, error) {
		stream, err := c.rpc.Start(streamCtx, dataRequest(c.r, msg, user, true, true))
		if err != nil {
			return nil, err
		}
		return newCommandHandle(c, stream, func(m *proc.StartResponse) *proc.ProcessEvent { return m.GetEvent() }, cancel, out, pty, 0)
	})
}
func (c *Commands) attach(ctx context.Context, pid uint32, options *ConnectOptions, pty bool) (*CommandHandle, error) {
	if err := c.r.available(); err != nil {
		return nil, err
	}
	if options == nil {
		options = &ConnectOptions{}
	}
	return openCommandStream(ctx, options.Timeout, c.r.streamTimeout(ctx, options.RequestTimeout), func(streamCtx context.Context, cancel context.CancelFunc) (*CommandHandle, error) {
		stream, err := c.rpc.Connect(streamCtx, dataRequest(c.r, &proc.ConnectRequest{Process: processSelector(pid)}, nil, false, true))
		if err != nil {
			return nil, err
		}
		return newCommandHandle(c, stream, func(m *proc.ConnectResponse) *proc.ProcessEvent { return m.GetEvent() }, cancel, &options.Output, pty, pid)
	})
}

// CommandHandle owns the local output stream for a single remote PID.
// Wait can be repeated and returns the same final result. Disconnect releases the stream.
type CommandHandle struct {
	outputDone     chan struct{}
	PID            uint32
	commands       *Commands
	pty            bool
	next           func() (*proc.ProcessEvent, error)
	cancel         context.CancelFunc
	close          func() error
	disconnectOnce sync.Once
	closeErr       error
	waitSlot       chan struct{}
	done           bool
	output         ProcessOutput
	result         CommandResult
	waitErr        error
	progressMu     sync.RWMutex
	stdout, stderr strings.Builder
	exited         bool
}

// Progress returns already consumed output without reading or blocking on the
// stream. Output is consumed by Wait or by the writers supplied when opening.
func (h *CommandHandle) Progress() CommandProgress {
	h.progressMu.RLock()
	defer h.progressMu.RUnlock()
	p := CommandProgress{Stdout: h.stdout.String(), Stderr: h.stderr.String()}
	if h.exited {
		p.ExitCode = Ptr(h.result.ExitCode)
		if h.result.Error != nil {
			p.Error = Ptr(*h.result.Error)
		}
	}
	return p
}

func newCommandHandle[T any](c *Commands, stream *connect.ServerStreamForClient[T], event func(*T) *proc.ProcessEvent, cancel context.CancelFunc, out *ProcessOutput, pty bool, expectedPID uint32) (*CommandHandle, error) {
	next := func() (*proc.ProcessEvent, error) {
		if !stream.Receive() {
			if err := stream.Err(); err != nil {
				return nil, err
			}
			return nil, io.ErrUnexpectedEOF
		}
		return event(stream.Msg()), nil
	}
	first, err := next()
	pid := first.GetStart().GetPid()
	if err != nil || pid == 0 || expectedPID != 0 && pid != expectedPID {
		cancel()
		_ = stream.Close()
		if err != nil {
			return nil, err
		}
		return nil, errors.New("envd did not send the expected process start event")
	}
	handle := &CommandHandle{PID: pid, commands: c, pty: pty, next: next, cancel: cancel, close: stream.Close, waitSlot: make(chan struct{}, 1), output: *out}
	if out.PTY != nil || out.Stdout != nil || out.Stderr != nil {
		// Writers supplied when opening a stream receive output immediately.
		handle.outputDone = make(chan struct{})
		go func() {
			defer close(handle.outputDone)
			_, _ = handle.wait(context.Background(), nil)
		}()
	}
	return handle, nil
}

// Disconnect stops receiving output. The remote process keeps its own lifecycle.
func (h *CommandHandle) Disconnect() error {
	h.disconnectOnce.Do(func() { h.cancel(); h.closeErr = h.close() })
	return h.closeErr
}

// Kill terminates this handle's process by PID.
func (h *CommandHandle) Kill(ctx context.Context) (bool, error) { return h.commands.Kill(ctx, h.PID) }

// SendStdin writes to a command handle. Terminal input uses PTY.SendStdin.
func (h *CommandHandle) SendStdin(ctx context.Context, data any) error {
	if h.pty {
		return errors.New("use PTY.SendStdin for a terminal")
	}
	return h.commands.SendStdin(ctx, h.PID, data)
}

// CloseStdin closes a command handle's standard input.
func (h *CommandHandle) CloseStdin(ctx context.Context) error {
	if h.pty {
		return errors.New("a PTY has no closable command stdin")
	}
	return h.commands.CloseStdin(ctx, h.PID)
}

type commandCapture struct {
	mu   *sync.RWMutex
	text *strings.Builder
}

func (b commandCapture) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.Write(data)
}

func commandTextWriter(capture io.Writer, destination io.Writer) io.WriteCloser {
	var output io.Writer = capture
	if destination != nil {
		output = io.MultiWriter(capture, destination)
	}
	return transform.NewWriter(output, unicode.UTF8.NewDecoder())
}

// Wait reads through the exit event and returns the accumulated stdout and stderr.
func (h *CommandHandle) Wait(ctx context.Context, output ...ProcessOutput) (CommandResult, error) {
	if len(output) > 1 {
		return CommandResult{}, errors.New("at most one set of output writers is allowed")
	}
	if h.outputDone != nil {
		if len(output) > 0 {
			return CommandResult{}, errors.New("output writers were already set when opening this command")
		}
		select {
		case <-h.outputDone:
			return h.result, h.waitErr
		case <-ctx.Done():
			return CommandResult{}, ctx.Err()
		}
	}
	return h.wait(ctx, output)
}

func (h *CommandHandle) wait(ctx context.Context, output []ProcessOutput) (CommandResult, error) {
	select {
	case h.waitSlot <- struct{}{}:
		defer func() { <-h.waitSlot }()
	case <-ctx.Done():
		return CommandResult{}, ctx.Err()
	}
	if h.done {
		return h.result, h.waitErr
	}
	h.done = true
	stop := context.AfterFunc(ctx, h.cancel)
	defer stop()
	defer h.Disconnect()
	destination := h.output
	if len(output) > 0 {
		if output[0].Stdout != nil {
			destination.Stdout = output[0].Stdout
		}
		if output[0].Stderr != nil {
			destination.Stderr = output[0].Stderr
		}
		if output[0].PTY != nil {
			destination.PTY = output[0].PTY
		}
	}
	out := commandTextWriter(commandCapture{&h.progressMu, &h.stdout}, destination.Stdout)
	errOut := commandTextWriter(commandCapture{&h.progressMu, &h.stderr}, destination.Stderr)
	var endEvent *proc.ProcessEvent_EndEvent
	for {
		ev, err := h.next()
		if err != nil {
			if ctx.Err() != nil {
				err = ctx.Err()
			}
			h.waitErr = err
			break
		}
		if end := ev.GetEnd(); end != nil {
			endEvent = end
			break
		}
		d := ev.GetData()
		if d == nil {
			continue
		}
		var writer io.Writer
		var b []byte
		switch channel := d.Output.(type) {
		case *proc.ProcessEvent_DataEvent_Stdout:
			b = channel.Stdout
			writer = out
		case *proc.ProcessEvent_DataEvent_Stderr:
			b = channel.Stderr
			writer = errOut
		case *proc.ProcessEvent_DataEvent_Pty:
			b = channel.Pty
			writer = destination.PTY
		}
		if writer != nil {
			n, werr := writer.Write(b)
			if werr == nil && n != len(b) {
				werr = io.ErrShortWrite
			}
			if werr != nil {
				h.waitErr = werr
				break
			}
		}
	}
	if closeErr := errors.Join(out.Close(), errOut.Close()); h.waitErr == nil && closeErr != nil {
		h.waitErr = closeErr
	}
	h.progressMu.Lock()
	h.result.Stdout = h.stdout.String()
	h.result.Stderr = h.stderr.String()
	if endEvent != nil {
		h.exited = true
		h.result.ExitCode = int(endEvent.ExitCode)
		h.result.Error = endEvent.Error
	}
	h.progressMu.Unlock()
	if h.waitErr == nil && h.result.ExitCode != 0 {
		h.waitErr = &CommandExitError{h.result}
	}
	return h.result, h.waitErr
}
