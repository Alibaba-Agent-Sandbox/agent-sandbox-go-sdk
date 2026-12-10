# 使用 Sandbox 的命令、终端和文件

客户端的 `Config.RequestTimeout` 同时设置控制和实例请求的默认期限。`ctx, err := sandbox.WithRequestTimeout(ctx, limit)` 可覆盖一笔请求，传 0 关闭 SDK 的该期限。创建或连接时使用 `Connection.RequestTimeout` 可为新句柄设置默认值；对已有句柄调用 `sb.Connect` 时的超时仅限制本次控制请求。`DataConnection.URL`、`DirectURL` 分别用于 envd 请求与外部文件链接。`Proxy` 和 `Logger` 可在客户端或单次绑定时设置。实例 HTTP 使用 `APIHeaders` 中的 `User-Agent`，RPC 使用协议客户端的标识。

`client.Sandbox.Create` 和 `client.Sandbox.Connect` 返回的 `*sandbox.Sandbox` 都有 `Commands`、`Files` 和 `PTY`。使用标准地域端点时，SDK 使用实例返回的凭据读取 envd 版本。暂时读不到版本时，仍可操作实例生命周期，实例内的方法会返回 `ErrDataUnavailable`。以下示例中的 `sb` 是创建或连接成功的实例，`ctx` 是 `context.Context`。

```go
result, err := sb.Commands.Run(ctx, "printf ready", nil)
if err != nil {
    return err
}
fmt.Println(result.Stdout)
```

文中的实例内操作输出采自 Go 客户端与现行服务的实际连接。

## 命令

| 方法 | 入参 | 返回值 |
| --- | --- | --- |
| `sb.Commands.Run` | `ctx context.Context, cmd string, opts *CommandOptions` | `(RunResult, error)`。前台读取退出码与输出，后台读取 Handle。 |
| `sb.Commands.List` | `ctx` | `([]ProcessInfo, error)`。每项有 `PID uint32`、`Cmd string`、`Args []string`、`Envs map[string]string`、`Cwd *string`、`Tag *string`。 |
| `sb.Commands.Connect` | `ctx context.Context, pid uint32, opts *ConnectOptions` | `(*CommandHandle, error)`，连接已有进程的输出。 |
| `sb.Commands.SendStdin` | `ctx context.Context, pid uint32, data`（`string` 或 `[]byte`） | `error`，向启用了标准输入的进程写入数据。 |
| `sb.Commands.CloseStdin` | `ctx context.Context, pid uint32` | `error`，发送 EOF。要求 envd 0.5.2 或更高。 |
| `sb.Commands.Kill` | `ctx context.Context, pid uint32` | `(bool, error)`，发送 SIGKILL。进程不存在时返回 `false, nil`。 |

`CommandOptions` 可为 `nil`。

| 字段 | 类型 | 默认值或用途 |
| --- | --- | --- |
| `Cwd`, `User` | `string` | 空字符串使用实例默认工作目录或用户。 |
| `Envs` | `map[string]string` | 本次命令的环境变量。 |
| `Stdin` | `*bool` | 默认为关闭。显式关闭要求 envd 0.3.0 或更高。 |
| `Timeout` | `*time.Duration` | 输出连接默认 60 秒。传入指向 `0` 的指针可关闭这一时限。`ctx` 的期限仍然有效。 |
| `RequestTimeout` | `*time.Duration` | 等待服务确认 PID 的时限，默认 60 秒，指向 `0` 时仅受 `ctx` 和 `Timeout` 限制。 |
| `Stdout`, `Stderr` | `io.Writer` | 创建或连接时提供写入器会立即接收 UTF-8 输出。也可在等待时向 `handle.Wait` 提供写入器。 |

`CommandResult` 有 `Stdout string`、`Stderr string`、`ExitCode int`、`Error *string`。进程正常退出时 `err == nil`。进程以非零状态退出时仍会返回结果，可用 `errors.As(err, &exitErr)` 识别 `var exitErr *sandbox.CommandExitError`。`exitErr.Result` 含同一份输出和退出码。

```go
stdin := true
run, err := sb.Commands.Run(ctx, "cat", &sandbox.CommandOptions{Background: true, Stdin: &stdin})
h := run.Handle
if err != nil { return err }
defer h.Disconnect()
if err := h.SendStdin(ctx, []byte("hello\n")); err != nil { return err }
if err := h.CloseStdin(ctx); err != nil { return err }
result, err := h.Wait(ctx)
if err != nil { return err }
fmt.Print(result.Stdout)
```

### 命令句柄

| 方法或字段 | 返回值和用途 |
| --- | --- |
| `h.PID` | `uint32`，实例内的进程 ID。 |
| `h.Wait(ctx)` | `(CommandResult, error)`，读取输出直到进程退出。 |
| `h.Disconnect()` | `error`，释放本地输出连接。远端进程可以继续运行。 |
| `h.Kill(ctx)` | `(bool, error)`，终止这个 PID。 |
| `h.SendStdin(ctx, data)`、`h.CloseStdin(ctx)` | `error`，写入 `string` 或 `[]byte`，或关闭命令标准输入。交互终端写入使用 `sb.PTY.SendStdin`。 |

`ConnectOptions` 的 `Timeout` 和 `RequestTimeout` 与 `CommandOptions` 含义相同。`Output` 的类型为 `sandbox.ProcessOutput`。`Output.Stdout`、`Output.Stderr` 和 `Output.PTY` 都接受 `io.Writer`。创建或连接时传入的 `ctx` 需要在整个输出连接期间保持有效。取消该 `ctx` 会停止接收输出，需要结束进程时调用 `Kill`。通过 `Config.HTTPClient` 自行设置 `Transport` 时，该传输也用于命令流。默认配置为长连接使用 HTTP/1.1，使输出打开时可同时发送输入或查询 PID。

`Commands.Run` 返回 `RunResult`。前台读取 `Stdout`、`Stderr` 和 `ExitCode`，后台设置 `CommandOptions.Background: true` 并读取 `Handle`。`Handle.Wait(ctx, sandbox.ProcessOutput{Stdout: writer})` 可在等待时接收输出。

`Files.Read` 返回 `ReadResult`。省略 `ReadOptions.Format` 或选择 `sandbox.ReadText` 取 `Text`，选择 `sandbox.ReadBinary` 取 `Bytes`，选择 `sandbox.ReadStreaming` 取 `Stream`。

## 交互终端

| 方法 | 入参 | 返回值 |
| --- | --- | --- |
| `sb.PTY.Create` | `ctx context.Context, size PTYSize, opts *PTYOptions` | `(*CommandHandle, error)`，启动交互 shell。`size.Rows`、`size.Cols` 的类型为 `uint32`，单位为字符格。创建和调整终端时，SDK 会将零值传给 envd，由服务决定是否接受。 |
| `sb.PTY.Connect` | `ctx context.Context, pid uint32, opts *ConnectOptions` | `(*CommandHandle, error)`。`opts.Output.PTY` 接收终端原始字节。 |
| `sb.PTY.Resize` | `ctx context.Context, pid uint32, size PTYSize` | `error`。 |
| `sb.PTY.SendStdin` | `ctx context.Context, pid uint32, data []byte` | `error`。可以发送回车和终端控制字符。 |
| `sb.PTY.Kill` | `ctx context.Context, pid uint32` | `(bool, error)`。进程不存在时返回 `false, nil`。 |

`PTYOptions` 可设置 `User`、`Cwd`、`Envs`、`Timeout`、`RequestTimeout`，类型与 `CommandOptions` 相同。`Output io.Writer` 接收 `Wait` 读取的终端字节，包括控制序列。终端会合并标准输出和错误输出。

```go
h, err := sb.PTY.Create(ctx, sandbox.PTYSize{Rows: 24, Cols: 80}, &sandbox.PTYOptions{Output: os.Stdout})
if err != nil { return err }
defer h.Disconnect()
if err := sb.PTY.SendStdin(ctx, h.PID, []byte("pwd; exit\r")); err != nil { return err }
_, err = h.Wait(ctx)
return err
```

## 文件

`path` 是实例里的路径。`Write` 和 `WriteEntry.Data` 接受文本 `string`、二进制 `[]byte`、已打开的 `io.Reader`。字符串按内容写入。上传本地文件时，通过 `os.Open` 打开文件，在上传完成后关闭它。Base64 数据先用 `base64.StdEncoding.DecodeString` 解码，再将返回的 `[]byte` 传给 `Write`。

```go
f, err := os.Open("report.pdf")
if err != nil { return err }
defer f.Close()
info, err := sb.Files.Write(ctx, "/tmp/report.pdf", f, nil)
if err != nil { return err }
result, err := sb.Files.Read(ctx, info.Path, &sandbox.ReadOptions{Format: sandbox.ReadStreaming})
if err != nil { return err }
stream := result.Stream
defer stream.Close()
_, err = io.Copy(dst, stream) // dst 是调用方的 io.Writer。
return err
```

| 方法 | 入参 | 返回值 |
| --- | --- | --- |
| `sb.Files.Read` | `ctx context.Context, path string, opts *ReadOptions` | `(ReadResult, error)`。按 Format 读取 Text、Bytes 或 Stream。 |
| `sb.Files.Write` | `ctx context.Context, path string, data, opts *WriteOptions` | `(WriteInfo, error)`，创建或覆盖文件。 |
| `sb.Files.WriteFiles` | `ctx context.Context, files []WriteEntry, opts *WriteOptions` | `([]WriteInfo, error)`。每项填写 `Path` 和 `Data`。逐文件上传时会返回失败前已收到的回执。 |
| `sb.Files.List` | `ctx context.Context, path string, opts *ListOptions` | `([]EntryInfo, error)`。省略 `Depth` 查询一层。`Depth: sandbox.Some(uint32(n))` 查询正数 `n` 层，`Depth: sandbox.Null[uint32]()` 查询全部层级。 |
| `sb.Files.GetInfo` | `ctx context.Context, path string, opts *FileOptions` | `(EntryInfo, error)`。 |
| `sb.Files.Exists` | `ctx context.Context, path string, opts *FileOptions` | `(bool, error)`。找不到路径时返回 `false, nil`。 |
| `sb.Files.MakeDir` | `ctx context.Context, path string, opts *FileOptions` | `(bool, error)`。成功为 `true`。服务报告目录已存在时为 `false`。 |
| `sb.Files.Rename` | `ctx context.Context, oldPath, newPath string, opts *FileOptions` | `(EntryInfo, error)`，包含新路径。 |
| `sb.Files.Remove` | `ctx context.Context, path string, opts *FileOptions` | `error`，删除文件或目录。 |
| `sb.Files.WatchDir` | `ctx context.Context, path string, opts *WatchOptions` | `(*WatchHandle, error)`，开始监听目录。 |

所有文件操作的 `opts` 均可传 `nil`。`User string` 可指定实例内用户。`ReadOptions.Gzip` 表示接受 gzip 下载。流式读取的 `StreamIdleTimeout *time.Duration` 限制等待响应头以及每次读取的时间，默认 60 秒，传指向 `0` 的指针可关闭；`ctx` 的期限限制整个下载。`WriteOptions` 的其他字段如下。

| 字段 | 类型 | 用途 |
| --- | --- | --- |
| `Gzip` | `bool` | 请求压缩上传。envd 0.5.7 之前使用未压缩的 multipart。 |
| `OctetStream` | `*bool` | 在 envd 0.5.7 及以上，默认对含 `io.Reader` 的上传逐文件发送二进制数据，纯字符串或字节批量使用 multipart。开启 gzip 时使用二进制上传。 |
| `Metadata` | `map[string]string` | 同批各文件共享的自定义属性。要求 envd 0.6.2 或更高。 |

`WriteInfo` 提供 `Name string`、`Path string`、`Type *FileType`、`Metadata map[string]string`。服务未返回类型或属性时，对应字段为 `nil`。`EntryInfo` 另有 `Size int64`（字节）、`Mode uint32`、`Permissions string`、`Owner string`、`Group string`、`ModifiedTime time.Time`、`SymlinkTarget *string`。类型值包括 `file`、`dir` 和 `symlink`。

`WatchOptions` 有 `Recursive bool`（envd ≥ 0.1.4）、`IncludeEntry bool`（≥ 0.6.3）和 `AllowNetworkMounts bool`（≥ 0.6.4）。版本门槛在启用该项时生效。

| 监听句柄方法 | 返回值 |
| --- | --- |
| `watch.GetNewEvents(ctx)` | `([]FilesystemEvent, error)`。每项有 `Name string`、`Type string` 和 `Entry *EntryInfo`。事件类型为 `create`、`write`、`remove`、`rename`、`chmod`。 |
| `watch.Stop(ctx)` | `error`，释放实例内的监听器。 |

监听持续推送时，`WatchOptions.OnEvent` 接收事件，可以同时设置相同的筛选条件。`Timeout *time.Duration` 控制流的时长，`RequestTimeout *time.Duration` 控制等候首次确认的时长，两者均默认为 60 秒。给其中一项传指向 `0` 的指针即可关闭该项时限。

```go
events := make(chan sandbox.FilesystemEvent, 1)
watch, err := sb.Files.WatchDir(ctx, dir, &sandbox.WatchOptions{
    OnEvent: func(e sandbox.FilesystemEvent) error {
        select { case events <- e: return nil; case <-ctx.Done(): return ctx.Err() }
    },
})
if err != nil { return err }
defer watch.Stop(ctx)
if _, err := sb.Files.Write(ctx, dir+"/push", "push", nil); err != nil { return err }
select {
case e := <-events: fmt.Println(e.Name, e.Type)
case <-ctx.Done(): return ctx.Err()
}
```

## 健康检查、端口和文件链接

| 方法 | 入参 | 返回值 |
| --- | --- | --- |
| `sb.IsRunning` | `ctx` | `(bool, error)`。envd 的健康请求成功时返回 `true`，网关返回 502 时为 `false, nil`。 |
| `sb.GetHost` | `port int`，实例内服务监听的端口 | `(string, error)`，返回端口主机名。受保护的业务端口使用请求头 `e2b-traffic-access-token`，值由 `sb.TrafficAccessToken()` 取得。 |
| `sb.SandboxDomain()` | 无 | `string`，实例回执中的域名，未提供时为空字符串。 |
| `sb.EnvdAPIURL()` | 无 | `(string, error)`，命令和文件操作使用的地址。 |
| `sb.EnvdDirectURL()` | 无 | `(string, error)`，生成文件上传、下载链接时使用的地址。 |
| `sb.DownloadURL` | `path string, opts *FileURLOptions` | `(string, error)`，文件下载 URL，使用 HTTP GET。 |
| `sb.UploadURL` | `path string, opts *FileURLOptions` | `(string, error)`，文件上传 URL，使用 HTTP POST 和 `multipart/form-data` 的 `file` 字段。 |

`FileURLOptions` 可省略。`User string` 指定实例内用户。`SignatureExpirationSeconds *int64` 设置签名从现在起的有效秒数。受保护实例的网关可能还要求该实例的 `X-Access-Token`。直接用 `sb.Files` 上传或下载时，SDK 会附上实例凭据。

`errors.Is(err, sandbox.ErrDataUnavailable)` 表示实例连接信息不足。请求使用实例未提供的 envd 功能时，可用 `errors.As` 检查 `*sandbox.EnvdVersionError`，读取 `Option`、`Required` 和 `Actual`。

### 从本地路径或 Base64 取得内容

`Files.Write` 的字符串参数表示文件正文。上传本地文件时，用 `os.Open` 得到流，传给 `Files.Write` 并在上传结束后关闭。已知内容是标准 Base64 时可用 `sandbox.FileContent.FromBase64` 得到原始字节，再传给 `Files.Write`。此函数要求正确的填充，拒绝空白和换行。

```go
content, err := sandbox.FileContent.FromBase64("aGVsbG8K")
if err != nil { return err }
_, err = sb.Files.Write(ctx, "/tmp/hello.txt", content, nil)
return err
```

## 调用和返回示例

以下结果来自 Go 数据客户端连接现行杭州服务中的真实实例。

下面的值来自一次杭州实例调用。`dir` 是该次使用的临时目录，`file := dir + "/payload"`。示例用 `<test-dir>` 和 `<instance>` 代替临时目录名和实例 ID。表中写 `nil` 的方法只返回 `error`。

| 调用 | 实际返回或读取的字段 |
| --- | --- |
| `sb.IsRunning(ctx)` | `true, nil` |
| `sb.GetHost(8080)` | `"8080-<instance>.cn-hangzhou.e2b.fc.aliyuncs.com", nil` |
| `sb.Commands.Run(ctx, "printf go-stdout; printf go-stderr >&2; exit 7", nil)` | `Stdout="go-stdout"`，`Stderr="go-stderr"`，`ExitCode=7`，`*Error="exit status 7"`。错误类型为 `*sandbox.CommandExitError`。 |
| `run, err := sb.Commands.Run(ctx, "cat", &sandbox.CommandOptions{Background: true, Stdin: sandbox.Ptr(true)})` | `run.Handle.PID == 559`，`err == nil`。下面四次命令调用使用这个 PID。 |
| `sb.Commands.List(ctx)` | 在 `[]sandbox.ProcessInfo` 中读到 `PID=559`、`Cmd="/bin/bash"`、`Args=[]string{"-l", "-c", "cat"}`。 |
| `sb.Commands.Connect(ctx, 559, nil)` | 返回的 `*sandbox.CommandHandle` 的 `PID` 为 `559`。 |
| `sb.Commands.SendStdin(ctx, 559, []byte("go-stdin"))` | `nil` |
| `sb.Commands.CloseStdin(ctx, 559)` | `nil`。随后 `h.Wait(ctx)` 返回 `Stdout="go-stdin"`、`Stderr=""`、`ExitCode=0`、`Error=nil`。 |
| `sb.Commands.Kill(ctx, process.PID)` | 对另一个运行中的 `sleep 60` 进程返回 `true, nil`。 |
| `term, err := sb.PTY.Create(ctx, sandbox.PTYSize{Rows: 24, Cols: 80}, opts)` | `term.PID == 567`，`err == nil`。`opts.Output` 接收终端字节。 |
| `sb.PTY.Resize(ctx, 567, sandbox.PTYSize{Rows: 28, Cols: 90})` | `nil` |
| `sb.PTY.Connect(ctx, 567, nil)` | 返回的终端句柄 `PID` 为 `567`。 |
| `sb.PTY.SendStdin(ctx, 567, []byte("printf '%s' terminal-result > " + dir + "/pty; exit\r"))` | `nil`。等待退出后，`sb.Files.Read(ctx, dir+"/pty", nil)` 读到 `"terminal-result"`。 |
| `sb.PTY.Kill(ctx, otherTerm.PID)` | 对另一个仍在运行的终端返回 `true, nil`。 |
| 文件调用 | 实际返回或读取的字段 |
| --- | --- |
| `sb.Files.MakeDir(ctx, dir, nil)` | `true, nil` |
| `sb.Files.WatchDir(ctx, dir, opts)` | 提供 `opts.OnEvent` 后，回调收到相应文件的事件。`watch.Stop(ctx)` 结束监听。 |
| `w, err := sb.Files.WatchDir(ctx, dir, nil)` | 返回 `*sandbox.WatchHandle`。写文件后调用 `w.GetNewEvents(ctx)`，其中一项为 `Name="payload"`、`Type="write"`、`Entry=nil`。`w.Stop(ctx)` 返回 `nil`。 |
| `sb.Files.Write(ctx, file, bytes.NewReader([]byte{'G', 'o', 0, 255, '\r', '\n'}), nil)` | `Name="payload"`、`Path="/tmp/<test-dir>/payload"`、`*Type="file"`。 |
| `sb.Files.WriteFiles(ctx, []sandbox.WriteEntry{{Path: dir+"/a", Data: strings.NewReader("a")}, {Path: dir+"/b", Data: strings.NewReader("b")}}, nil)` | 返回两个 `WriteInfo`。`Name` 依次为 `"a"`、`"b"`，`Path` 为 `dir+"/a"`、`dir+"/b"`，`*Type` 均为 `"file"`。 |
| `sb.Files.Read(ctx, dir+"/a", nil)` | `result.Text == "a"` |
| `sb.Files.Read(ctx, file, &sandbox.ReadOptions{Format: sandbox.ReadBinary})` | `result.Bytes == []byte{0x47, 0x6f, 0x00, 0xff, 0x0d, 0x0a}` |
| `result, err := sb.Files.Read(ctx, file, &sandbox.ReadOptions{Format: sandbox.ReadStreaming, Gzip: true})` | `io.ReadAll(result.Stream)` 读出 `[]byte{0x47, 0x6f, 0x00, 0xff, 0x0d, 0x0a}`。 |
| `sb.Files.GetInfo(ctx, file, nil)` | `Name="payload"`、`Size=6`、`Mode=420`（八进制 `0644`）、`Permissions="-rw-r--r--"`、`Owner="user"`、`Group="user"`、`ModifiedTime=2026-12-08T09:08:36.841652327Z`、`SymlinkTarget=nil`。 |
| `sb.Files.Exists(ctx, file, nil)` | `true, nil` |
| `sb.Files.List(ctx, dir, nil)` | 本次三个 `EntryInfo` 的名称和字节数依次为 `("a", 1)`、`("b", 1)`、`("payload", 6)`。 |
| `sb.DownloadURL(file, nil)` | 返回签名 URL。该次 GET 携带实例令牌后下载的内容为 `47 6f 00 ff 0d 0a`（十六进制）。 |
| `sb.UploadURL(dir+"/signed", nil)` | 返回签名 URL。该次 multipart POST 后，从 `dir+"/signed"` 读回 `47 6f 00 ff 0d 0a`（十六进制）。 |
| `sb.Files.Rename(ctx, file, dir+"/moved", nil)` | `Name="moved"`、`Path="/tmp/<test-dir>/moved"`、`Size=6`。 |
| `sb.Files.Remove(ctx, dir+"/moved", nil)` | `nil`。随后 `sb.Files.Exists(ctx, dir+"/moved", nil)` 返回 `false, nil`。 |


`sandbox.FileContent.FromPath(path)` 和 `FromBase64(value)` 以 `[]byte` 返回原字节。第二个参数可给文本编码名，如 `"utf-8"`、`"latin-1"`，也可以传入实现 `golang.org/x/text/encoding.Encoding` 的解码器，结果为 `string`。`sandbox.FileContent.Open(path)` 返回由调用方关闭的文件流。
