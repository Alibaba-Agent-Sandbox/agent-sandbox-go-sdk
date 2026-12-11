package sandbox

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	proc "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/process"
)

type notifiedWriter chan bool

func (n notifiedWriter) Write(data []byte) (int, error) {
	if len(data) > 0 {
		select {
		case n <- true:
		default:
		}
	}
	return len(data), nil
}

func startEvent(pid uint32) *proc.ProcessEvent {
	return &proc.ProcessEvent{Event: &proc.ProcessEvent_Start{Start: &proc.ProcessEvent_StartEvent{Pid: pid}}}
}
func endEvent(code int32) *proc.ProcessEvent {
	return &proc.ProcessEvent{Event: &proc.ProcessEvent_End{End: &proc.ProcessEvent_EndEvent{ExitCode: code, Exited: true}}}
}
func outputEvent(source string, b []byte) *proc.ProcessEvent {
	v := &proc.ProcessEvent_DataEvent{}
	switch source {
	case "out":
		v.Output = &proc.ProcessEvent_DataEvent_Stdout{Stdout: b}
	case "err":
		v.Output = &proc.ProcessEvent_DataEvent_Stderr{Stderr: b}
	case "pty":
		v.Output = &proc.ProcessEvent_DataEvent_Pty{Pty: b}
	}
	return &proc.ProcessEvent{Event: &proc.ProcessEvent_Data{Data: v}}
}

func TestCommandsAndPTY(t *testing.T) {
	const base = "/process.Process/"
	mux := http.NewServeMux()
	release := make(chan struct{})
	defer close(release)
	var signals atomic.Int32
	var inputs, ptys, closes atomic.Int32
	mux.Handle(base+"Start", connect.NewServerStreamHandler(base+"Start", func(ctx context.Context, r *connect.Request[proc.StartRequest], s *connect.ServerStream[proc.StartResponse]) error {
		if r.Header().Get("Keepalive-Ping-Interval") != "50" || r.Msg.Process.Cmd != "/bin/bash" {
			t.Error("incorrect keepalive or shell")
		}
		if err := s.Send(&proc.StartResponse{Event: startEvent(17)}); err != nil {
			return err
		}
		if r.Msg.Pty != nil {
			if r.Msg.Pty.Size.Rows != 24 || r.Msg.Process.Envs["TERM"] != "xterm-256color" || !slices.Equal(r.Msg.Process.Args, []string{"-i", "-l"}) {
				t.Error("wrong PTY wire config")
			}
			if err := s.Send(&proc.StartResponse{Event: outputEvent("pty", []byte{0, 255})}); err != nil {
				return err
			}
			return s.Send(&proc.StartResponse{Event: endEvent(0)})
		}
		if r.Msg.Process.Args[2] == "block" {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-release:
				return nil
			}
		}
		if !slices.Equal(r.Msg.Process.Args, []string{"-l", "-c", "command"}) || r.Msg.Process.GetCwd() != "/tmp" || !r.Msg.GetStdin() || r.Msg.Process.Envs["K"] != "V" || r.Header().Get("Authorization") != "Basic Z3Vlc3Q6" {
			t.Error("wrong shell env/user/stdin/cwd")
		}
		for _, ev := range []*proc.ProcessEvent{outputEvent("out", []byte{0xc3}), outputEvent("err", []byte{'e', 0xff}), outputEvent("out", []byte{0xa9}), endEvent(7)} {
			if err := s.Send(&proc.StartResponse{Event: ev}); err != nil {
				return err
			}
		}
		return nil
	}))
	mux.Handle(base+"Connect", connect.NewServerStreamHandler(base+"Connect", func(ctx context.Context, r *connect.Request[proc.ConnectRequest], s *connect.ServerStream[proc.ConnectResponse]) error {
		if err := s.Send(&proc.ConnectResponse{Event: startEvent(r.Msg.Process.GetPid())}); err != nil {
			return err
		}
		return s.Send(&proc.ConnectResponse{Event: endEvent(0)})
	}))
	addUnary(mux, base+"List", func(*connect.Request[proc.ListRequest]) (*proc.ListResponse, error) {
		return &proc.ListResponse{Processes: []*proc.ProcessInfo{{Pid: 17, Config: &proc.ProcessConfig{Cmd: "bash"}}}}, nil
	})
	addUnary(mux, base+"SendSignal", func(r *connect.Request[proc.SendSignalRequest]) (*proc.SendSignalResponse, error) {
		if r.Msg.Process.GetPid() == 999 {
			return nil, connect.NewError(connect.CodeNotFound, errors.New("missing"))
		}
		if r.Msg.Signal != proc.Signal_SIGNAL_SIGKILL {
			t.Error("wrong signal")
		}
		signals.Add(1)
		return &proc.SendSignalResponse{}, nil
	})
	addUnary(mux, base+"SendInput", func(r *connect.Request[proc.SendInputRequest]) (*proc.SendInputResponse, error) {
		if r.Msg.Process.GetPid() != 17 {
			t.Error("wrong PID")
		}
		if bytes.Equal(r.Msg.Input.GetStdin(), []byte("x")) {
			inputs.Add(1)
		} else if bytes.Equal(r.Msg.Input.GetPty(), []byte{0, 255}) {
			ptys.Add(1)
		} else {
			t.Error("incorrect input variant or bytes")
		}
		return &proc.SendInputResponse{}, nil
	})
	addUnary(mux, base+"CloseStdin", func(r *connect.Request[proc.CloseStdinRequest]) (*proc.CloseStdinResponse, error) {
		closes.Add(1)
		return &proc.CloseStdinResponse{}, nil
	})
	addUnary(mux, base+"Update", func(r *connect.Request[proc.UpdateRequest]) (*proc.UpdateResponse, error) {
		if r.Msg.Pty.Size.Rows != 35 || r.Msg.Pty.Size.Cols != 90 {
			t.Error("wrong PTY resize")
		}
		return &proc.UpdateResponse{}, nil
	})
	rt := localRuntime(t, mux, "0.6.1")
	ctx := t.Context()
	enabled := true
	var std, errOut strings.Builder
	opts := &CommandOptions{Stdin: &enabled, Cwd: Ptr("/tmp"), Envs: map[string]string{"K": "V"}, User: Ptr("guest"), Stdout: &std, Stderr: &errOut}
	v, err := rt.Commands.Run(ctx, "command", opts)
	var ex *CommandExitError
	if !errors.As(err, &ex) || v.ExitCode != 7 || v.Stdout != "é" || v.Stderr != "e�" || std.String() != v.Stdout || errOut.String() != v.Stderr {
		t.Fatal(v, err)
	}
	hOutput, err := rt.Commands.Run(ctx, "block", &CommandOptions{Background: true})
	h := hOutput.Handle
	if err != nil {
		t.Fatal(err)
	}
	if err := h.SendStdin(ctx, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := h.CloseStdin(ctx); err != nil {
		t.Fatal(err)
	}
	if err := h.Disconnect(); err != nil {
		t.Fatal(err)
	}
	if signals.Load() != 0 {
		t.Fatal("disconnect terminated remote process")
	}
	if ok, err := h.Kill(ctx); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if ok, err := rt.Commands.Kill(ctx, 999); err != nil || ok {
		t.Fatal(ok, err)
	}
	p, err := rt.Commands.List(ctx)
	if err != nil || len(p) != 1 || p[0].PID != 17 || p[0].Cmd != "bash" {
		t.Fatal(p, err)
	}
	connected, err := rt.Commands.Connect(ctx, 17, nil)
	if err != nil {
		t.Fatal(err)
	}
	firstResult, err := connected.Wait(ctx)
	again, err2 := connected.Wait(ctx)
	if err != nil || err2 != nil || firstResult != again {
		t.Fatal(firstResult, again, err, err2)
	}
	var terminal bytes.Buffer
	notified := make(notifiedWriter, 1)
	h, err = rt.PTY.Create(ctx, PTYSize{Rows: 24, Cols: 80}, &PTYOptions{Output: io.MultiWriter(&terminal, notified)})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.SendStdin(ctx, []byte("x")); err == nil {
		t.Fatal("allowed command stdin for PTY")
	}
	if err := h.CloseStdin(ctx); err == nil {
		t.Fatal("allowed close-stdin for PTY")
	}
	if err := rt.PTY.SendStdin(ctx, h.PID, []byte{0, 255}); err != nil {
		t.Fatal(err)
	}
	if err := rt.PTY.Resize(ctx, h.PID, PTYSize{Rows: 35, Cols: 90}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-notified:
	case <-time.After(time.Second):
		t.Fatal("output writer did not receive data before Wait")
	}
	if _, err = h.Wait(ctx); err != nil || !bytes.Equal(terminal.Bytes(), []byte{0, 255}) {
		t.Fatal(terminal.Bytes(), err)
	}
	h, err = rt.PTY.Connect(ctx, 17, nil)
	if err != nil {
		t.Fatal(err)
	}
	var waited bytes.Buffer
	if _, err = h.Wait(ctx, ProcessOutput{PTY: &waited}); err != nil {
		t.Fatal(err)
	}
	if ok, err := rt.PTY.Kill(ctx, 17); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if inputs.Load() != 1 || closes.Load() != 1 || ptys.Load() != 1 || signals.Load() != 2 {
		t.Fatal("unexpected process input/close/kill counts")
	}
	hOutput, err = rt.Commands.Run(ctx, "block", &CommandOptions{Background: true})
	h = hOutput.Handle
	if err != nil {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(ctx, 25*time.Millisecond)
	defer cancel()
	if _, err = h.Wait(short); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if signals.Load() != 2 {
		t.Fatal("cancelling output terminated the process")
	}
}

func TestPTYZeroDimensionReachesEnvd(t *testing.T) {
	const start, update = "/process.Process/Start", "/process.Process/Update"
	mux := http.NewServeMux()
	mux.Handle(start, connect.NewServerStreamHandler(start, func(_ context.Context, r *connect.Request[proc.StartRequest], stream *connect.ServerStream[proc.StartResponse]) error {
		size := r.Msg.GetPty().GetSize()
		if size == nil || size.Rows != 0 || size.Cols != 80 {
			t.Errorf("wrong create size: %v", size)
		}
		return stream.Send(&proc.StartResponse{Event: startEvent(17)})
	}))
	addUnary(mux, update, func(r *connect.Request[proc.UpdateRequest]) (*proc.UpdateResponse, error) {
		size := r.Msg.GetPty().GetSize()
		if r.Msg.GetProcess().GetPid() != 17 || size == nil || size.Rows != 24 || size.Cols != 0 {
			t.Errorf("wrong resize request: %v", r.Msg)
		}
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("fixture refused resize"))
	})
	rt := localRuntime(t, mux, "0.6.1")
	handle, err := rt.PTY.Create(t.Context(), PTYSize{Rows: 0, Cols: 80}, nil)
	if err != nil {
		t.Errorf("create: %v", err)
	} else {
		defer handle.Disconnect()
		if handle.PID != 17 {
			t.Errorf("unexpected terminal PID: %d", handle.PID)
		}
	}
	err = rt.PTY.Resize(t.Context(), 17, PTYSize{Rows: 24, Cols: 0})
	var rpcErr *connect.Error
	if !errors.As(err, &rpcErr) || rpcErr.Code() != connect.CodeInvalidArgument || rpcErr.Message() != "fixture refused resize" {
		t.Fatalf("resize lost the service error: %v", err)
	}
}

func TestCommandAndPTYWorkingDirectory(t *testing.T) {
	const route = "/process.Process/Start"
	for _, want := range []*string{nil, Ptr(""), Ptr("/tmp")} {
		check := func(ctx context.Context, r *connect.Request[proc.StartRequest], s *connect.ServerStream[proc.StartResponse]) error {
			got := r.Msg.Process.Cwd
			if (got == nil) != (want == nil) || (got != nil && *got != *want) {
				t.Error("server received a different optional working directory")
			}
			if err := s.Send(&proc.StartResponse{Event: startEvent(17)}); err != nil {
				return err
			}
			return s.Send(&proc.StartResponse{Event: endEvent(0)})
		}
		mux := http.NewServeMux()
		mux.Handle(route, connect.NewServerStreamHandler(route, check))
		rt := localRuntime(t, mux, "0.6.1")
		if _, err := rt.Commands.Run(t.Context(), "pwd", &CommandOptions{Cwd: want}); err != nil {
			t.Fatal(err)
		}
		h, err := rt.PTY.Create(t.Context(), PTYSize{Rows: 24, Cols: 80}, &PTYOptions{Cwd: want})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.Wait(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
}
