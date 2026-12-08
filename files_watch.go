package sandbox

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"connectrpc.com/connect"
	fs "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/filesystem"
)

// WatchStreamOptions selects directory events and waiting times. Timeout bounds
// the stream; RequestTimeout bounds the wait for the first start event.
type WatchStreamOptions struct {
	WatchOptions
	Timeout, RequestTimeout *time.Duration
}

// WatchStream receives events pushed by the remote watcher. One goroutine may
// read from Next while another cancels the context or calls Close.
type WatchStream struct {
	stream   *connect.ServerStreamForClient[fs.WatchDirResponse]
	cancel   context.CancelFunc
	once     sync.Once
	closeErr error
}

// WatchDirStream opens a pushed event stream and waits for the remote start
// confirmation. Keep ctx active until all desired events have been received.
func (f *Files) WatchDirStream(ctx context.Context, path string, opts *WatchStreamOptions) (*WatchStream, error) {
	if opts == nil {
		opts = &WatchStreamOptions{}
	}
	if err := f.watchOptions(&opts.WatchOptions); err != nil {
		return nil, err
	}
	streamCtx, cancel, err := streamContext(ctx, opts.Timeout)
	if err != nil {
		return nil, err
	}
	watch, err := waitForIO(opts.RequestTimeout, cancel, func() (*WatchStream, error) {
		req := &fs.WatchDirRequest{Path: path, Recursive: opts.Recursive, IncludeEntry: opts.IncludeEntry, AllowNetworkMounts: opts.AllowNetworkMounts}
		stream, err := f.rpc.WatchDir(streamCtx, dataRequest(f.r, req, opts.User, true, true))
		if err != nil {
			return nil, err
		}
		watch := &WatchStream{stream: stream, cancel: cancel}
		if !stream.Receive() {
			e := stream.Err()
			_ = watch.Close()
			if e == nil {
				e = io.ErrUnexpectedEOF
			}
			return nil, e
		}
		if stream.Msg().GetStart() == nil {
			_ = watch.Close()
			return nil, errors.New("envd directory watch did not confirm its start")
		}
		return watch, nil
	})
	if err != nil {
		cancel()
		if watch != nil {
			_ = watch.Close()
		}
		return nil, err
	}
	return watch, nil
}

// Next blocks until the next filesystem event and returns io.EOF on a clean end.
func (s *WatchStream) Next() (FilesystemEvent, error) {
	for s.stream.Receive() {
		if event, ok := watchEvent(s.stream.Msg().GetFilesystem()); ok {
			return event, nil
		}
	}
	err := s.stream.Err()
	_ = s.Close()
	if err == nil {
		err = io.EOF
	}
	return FilesystemEvent{}, err
}

// Close ends the local stream and releases the associated remote watch.
func (s *WatchStream) Close() error {
	s.once.Do(func() { s.cancel(); s.closeErr = s.stream.Close() })
	return s.closeErr
}
