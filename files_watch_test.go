package sandbox

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"
	fs "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/filesystem"
	proc "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/process"
)

func TestPushedDirectoryWatch(t *testing.T) {
	const route = "/filesystem.Filesystem/WatchDir"
	mux := http.NewServeMux()
	release := make(chan struct{})
	defer close(release)
	mux.Handle(route, connect.NewServerStreamHandler(route, func(ctx context.Context, r *connect.Request[fs.WatchDirRequest], s *connect.ServerStream[fs.WatchDirResponse]) error {
		if r.Msg.Path == "/never" {
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if !r.Msg.Recursive || !r.Msg.IncludeEntry || r.Header().Get("Keepalive-Ping-Interval") != "50" {
			t.Error("incorrect watch options")
		}
		if err := s.Send(&fs.WatchDirResponse{Event: &fs.WatchDirResponse_Start{Start: &fs.WatchDirResponse_StartEvent{}}}); err != nil {
			return err
		}
		if err := s.Send(&fs.WatchDirResponse{Event: &fs.WatchDirResponse_Keepalive{Keepalive: &fs.WatchDirResponse_KeepAlive{}}}); err != nil {
			return err
		}
		ev := &fs.FilesystemEvent{Name: "f", Type: fs.EventType_EVENT_TYPE_CREATE, Entry: &fs.EntryInfo{Name: "f", Type: fs.FileType_FILE_TYPE_FILE}}
		return s.Send(&fs.WatchDirResponse{Event: &fs.WatchDirResponse_Filesystem{Filesystem: ev}})
	}))
	rt := localRuntime(t, mux, "0.6.4")
	events := make(chan FilesystemEvent, 1)
	exits := make(chan error, 1)
	watched, err := rt.Files.WatchDir(t.Context(), "/", &WatchOptions{
		Recursive: true, IncludeEntry: true,
		OnEvent: func(e FilesystemEvent) error { events <- e; return errors.New("stop after event") },
		OnExit:  func(err error) { exits <- err },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := watched.GetNewEvents(t.Context()); err == nil {
		t.Fatal("two consumers on callback stream")
	}
	select {
	case ev := <-events:
		if ev.Name != "f" || ev.Type != "create" || ev.Entry == nil || ev.Entry.Name != "f" {
			t.Fatal(ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("missing callback")
	}
	select {
	case exit := <-exits:
		if exit == nil || exit.Error() != "stop after event" {
			t.Fatal(exit)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("missing exit")
	}
	for range 2 {
		if err := watched.Stop(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	timeout := 20 * time.Millisecond
	if _, err = rt.Files.WatchDir(t.Context(), "/never", &WatchOptions{RequestTimeout: &timeout, OnEvent: func(FilesystemEvent) error { return nil }}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestFileReadIdleAndProcessOpenDeadlines(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	mux := http.NewServeMux()
	mux.HandleFunc("/files", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("path") == "/body" {
			w.WriteHeader(200)
			w.(http.Flusher).Flush()
		}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	const route = "/process.Process/Start"
	mux.Handle(route, connect.NewServerStreamHandler(route, func(ctx context.Context, r *connect.Request[proc.StartRequest], s *connect.ServerStream[proc.StartResponse]) error {
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}))
	rt := localRuntime(t, mux, "0.6.1")
	timeout := 30 * time.Millisecond
	if _, err := rt.Files.Read(t.Context(), "/headers", &ReadOptions{Format: ReadStreaming, StreamIdleTimeout: &timeout}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("headers", err)
	}
	// Allow the real HTTP connection to deliver headers even on a loaded host.
	bodyTimeout := time.Second
	streamOutput, err := rt.Files.Read(t.Context(), "/body", &ReadOptions{Format: ReadStreaming, StreamIdleTimeout: &bodyTimeout})
	stream := streamOutput.Stream
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if _, err = io.ReadAll(stream); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("body", err)
	}
	if _, err := rt.Commands.Run(t.Context(), "wait", &CommandOptions{Background: true, RequestTimeout: &timeout}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("first process event", err)
	}
}
