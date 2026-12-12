package sandbox

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	proc "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/process"
)

func TestCommandProgressSingleConsumer(t *testing.T) {
	const route = "/process.Process/Start"
	incoming := make(chan bool, 1)
	release := make(chan struct{})
	var starts atomic.Int32
	mux := http.NewServeMux()
	mux.Handle(route, connect.NewServerStreamHandler(route, func(ctx context.Context, _ *connect.Request[proc.StartRequest], stream *connect.ServerStream[proc.StartResponse]) error {
		starts.Add(1)
		for _, event := range []*proc.ProcessEvent{startEvent(17), outputEvent("out", []byte("one"))} {
			if err := stream.Send(&proc.StartResponse{Event: event}); err != nil {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-release:
		}
		if err := stream.Send(&proc.StartResponse{Event: outputEvent("err", []byte("two"))}); err != nil {
			return err
		}
		end := endEvent(7)
		end.GetEnd().Error = Ptr("bad exit")
		return stream.Send(&proc.StartResponse{Event: end})
	}))
	rt := localRuntime(t, mux, "0.6.1")
	opts := &CommandOptions{Background: true, Stdout: notifiedWriter(incoming)}
	res, err := rt.Commands.Run(t.Context(), "fixture", opts)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Handle.Disconnect()
	select {
	case <-incoming:
	case <-time.After(3 * time.Second):
		t.Fatal("stdout was not delivered")
	}
	before := res.Handle.Progress()
	if before.Stdout != "one" || before.Stderr != "" || before.ExitCode != nil || before.Error != nil {
		t.Fatal(before)
	}
	close(release)
	result, err := res.Handle.Wait(t.Context())
	var exit *CommandExitError
	if !errors.As(err, &exit) || result.Stdout != "one" || result.Stderr != "two" {
		t.Fatal(result, err)
	}
	after := res.Handle.Progress()
	if after.ExitCode == nil || *after.ExitCode != 7 || after.Error == nil || *after.Error != "bad exit" || after.Stdout != "one" || after.Stderr != "two" || before.Stderr != "" || starts.Load() != 1 {
		t.Fatal(before, after, starts.Load())
	}
	*after.ExitCode = 99
	*after.Error = "changed"
	if again := res.Handle.Progress(); *again.ExitCode != 7 || *again.Error != "bad exit" {
		t.Fatal(again)
	}
}

func TestCommandProgressDoesNotRead(t *testing.T) {
	h := &CommandHandle{next: func() (*proc.ProcessEvent, error) {
		t.Fatal("Progress consumed the command stream")
		return nil, nil
	}}
	if p := h.Progress(); p.ExitCode != nil || p.Error != nil || p.Stdout != "" || p.Stderr != "" {
		t.Fatal(p)
	}
}
