package sandbox

import (
	"context"
	"errors"
	"io"
	"sync"

	"connectrpc.com/connect"
	fs "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/filesystem"
)

type watchStream struct {
	stream   *connect.ServerStreamForClient[fs.WatchDirResponse]
	cancel   context.CancelFunc
	once     sync.Once
	closeErr error
	ctx      context.Context
}

func (f *Files) watchStream(ctx context.Context, path string, opts *WatchOptions) (*watchStream, error) {
	streamCtx, cancel, err := streamContext(ctx, opts.Timeout)
	if err != nil {
		return nil, err
	}
	watch, err := waitForIO(f.r.streamTimeout(ctx, opts.RequestTimeout), cancel, func() (*watchStream, error) {
		req := &fs.WatchDirRequest{Path: path, Recursive: opts.Recursive, IncludeEntry: opts.IncludeEntry, AllowNetworkMounts: opts.AllowNetworkMounts}
		stream, err := f.rpc.WatchDir(streamCtx, dataRequest(f.r, req, opts.User, true, true))
		if err != nil {
			return nil, err
		}
		watch := &watchStream{stream: stream, cancel: cancel, ctx: streamCtx}
		if !stream.Receive() {
			e := stream.Err()
			_ = watch.close()
			if e == nil {
				e = io.ErrUnexpectedEOF
			}
			return nil, e
		}
		if stream.Msg().GetStart() == nil {
			_ = watch.close()
			return nil, errors.New("envd directory watch did not confirm its start")
		}
		return watch, nil
	})
	if err != nil {
		cancel()
		if watch != nil {
			_ = watch.close()
		}
		return nil, err
	}
	go watch.consume(opts.OnEvent, opts.OnExit)
	return watch, nil
}

func (s *watchStream) consume(onEvent func(FilesystemEvent) error, onExit func(error)) {
	var err error
	for {
		var event FilesystemEvent
		event, err = s.nextEvent()
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) || s.ctx.Err() != nil && connect.CodeOf(err) == connect.CodeCanceled {
				err = nil
			}
			break
		}
		if err = onEvent(event); err != nil {
			break
		}
	}
	_ = s.close()
	if onExit != nil {
		onExit(err)
	}
}

func (s *watchStream) nextEvent() (FilesystemEvent, error) {
	for s.stream.Receive() {
		if event, ok := watchEvent(s.stream.Msg().GetFilesystem()); ok {
			return event, nil
		}
	}
	err := s.stream.Err()
	if err == nil {
		err = io.EOF
	}
	return FilesystemEvent{}, err
}

// Close ends the local stream and releases the associated remote watch.
func (s *watchStream) close() error {
	s.once.Do(func() { s.cancel(); s.closeErr = s.stream.Close() })
	return s.closeErr
}
