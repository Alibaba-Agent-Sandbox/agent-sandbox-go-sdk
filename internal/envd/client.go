// Package envd binds Agent Sandbox's data requests to the envd Connect endpoints.
package envd

import (
	"context"
	"time"

	"connectrpc.com/connect"
	fs "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/filesystem"
	proc "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/process"
)

// Leave the remote service names unchanged. The local message namespace only
// identifies descriptors in this binary and does not appear in protobuf payloads.
const ProcessPath = "/process.Process/"
const FilesystemPath = "/filesystem.Filesystem/"

type unary[Req, Resp any] func(context.Context, *connect.Request[Req]) (*connect.Response[Resp], error)
type stream[Req, Resp any] func(context.Context, *connect.Request[Req]) (*connect.ServerStreamForClient[Resp], error)

// The hosted service uses Connect's protobuf JSON mapping. Unknown response
// fields are ignored by the Go codec; command and PTY frames stay uncompressed.
func newClient[Req, Resp any](httpClient connect.HTTPClient, route string) *connect.Client[Req, Resp] {
	return connect.NewClient[Req, Resp](rpcHTTP{httpClient}, route, connect.WithProtoJSON(), connect.WithAcceptCompression("gzip", nil, nil))
}

// RequestContext applies envd's default timeout to a buffered request when the
// caller has not supplied an explicit deadline.
func RequestContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, exists := ctx.Deadline(); exists {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, time.Minute)
}
func newUnary[Req, Resp any](hc connect.HTTPClient, route string) unary[Req, Resp] {
	client := newClient[Req, Resp](hc, route)
	return func(ctx context.Context, req *connect.Request[Req]) (*connect.Response[Resp], error) {
		ctx, cancel := RequestContext(ctx)
		defer cancel()
		return client.CallUnary(ctx, req)
	}
}

// Process exposes the RPCs required by commands and interactive terminals.
type Process struct {
	List       unary[proc.ListRequest, proc.ListResponse]
	Start      stream[proc.StartRequest, proc.StartResponse]
	Connect    stream[proc.ConnectRequest, proc.ConnectResponse]
	Update     unary[proc.UpdateRequest, proc.UpdateResponse]
	SendInput  unary[proc.SendInputRequest, proc.SendInputResponse]
	SendSignal unary[proc.SendSignalRequest, proc.SendSignalResponse]
	CloseStdin unary[proc.CloseStdinRequest, proc.CloseStdinResponse]
}

func NewProcess(hc, streamHTTP connect.HTTPClient, origin string) *Process {
	base := origin + ProcessPath
	return &Process{
		List:       newUnary[proc.ListRequest, proc.ListResponse](hc, base+"List"),
		Start:      newClient[proc.StartRequest, proc.StartResponse](streamHTTP, base+"Start").CallServerStream,
		Connect:    newClient[proc.ConnectRequest, proc.ConnectResponse](streamHTTP, base+"Connect").CallServerStream,
		Update:     newUnary[proc.UpdateRequest, proc.UpdateResponse](hc, base+"Update"),
		SendInput:  newUnary[proc.SendInputRequest, proc.SendInputResponse](hc, base+"SendInput"),
		SendSignal: newUnary[proc.SendSignalRequest, proc.SendSignalResponse](hc, base+"SendSignal"),
		CloseStdin: newUnary[proc.CloseStdinRequest, proc.CloseStdinResponse](hc, base+"CloseStdin"),
	}
}

// Filesystem exposes metadata and watcher RPCs. File contents use the HTTP /files endpoint.
type Filesystem struct {
	WatchDir         stream[fs.WatchDirRequest, fs.WatchDirResponse]
	Stat             unary[fs.StatRequest, fs.StatResponse]
	MakeDir          unary[fs.MakeDirRequest, fs.MakeDirResponse]
	Move             unary[fs.MoveRequest, fs.MoveResponse]
	ListDir          unary[fs.ListDirRequest, fs.ListDirResponse]
	Remove           unary[fs.RemoveRequest, fs.RemoveResponse]
	CreateWatcher    unary[fs.CreateWatcherRequest, fs.CreateWatcherResponse]
	GetWatcherEvents unary[fs.GetWatcherEventsRequest, fs.GetWatcherEventsResponse]
	RemoveWatcher    unary[fs.RemoveWatcherRequest, fs.RemoveWatcherResponse]
}

func NewFilesystem(hc, streamHTTP connect.HTTPClient, origin string) *Filesystem {
	base := origin + FilesystemPath
	return &Filesystem{
		WatchDir:         newClient[fs.WatchDirRequest, fs.WatchDirResponse](streamHTTP, base+"WatchDir").CallServerStream,
		Stat:             newUnary[fs.StatRequest, fs.StatResponse](hc, base+"Stat"),
		MakeDir:          newUnary[fs.MakeDirRequest, fs.MakeDirResponse](hc, base+"MakeDir"),
		Move:             newUnary[fs.MoveRequest, fs.MoveResponse](hc, base+"Move"),
		ListDir:          newUnary[fs.ListDirRequest, fs.ListDirResponse](hc, base+"ListDir"),
		Remove:           newUnary[fs.RemoveRequest, fs.RemoveResponse](hc, base+"Remove"),
		CreateWatcher:    newUnary[fs.CreateWatcherRequest, fs.CreateWatcherResponse](hc, base+"CreateWatcher"),
		GetWatcherEvents: newUnary[fs.GetWatcherEventsRequest, fs.GetWatcherEventsResponse](hc, base+"GetWatcherEvents"),
		RemoveWatcher:    newUnary[fs.RemoveWatcherRequest, fs.RemoveWatcherResponse](hc, base+"RemoveWatcher"),
	}
}
