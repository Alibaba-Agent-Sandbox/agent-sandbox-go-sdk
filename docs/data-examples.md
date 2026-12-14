# 实例方法和本地工具的输入与返回

以下实例调用使用 Go 客户端连到杭州已有的 envd 0.6.1 实例。示例中的 `ctx` 是 `context.Context`，`dir` 是可写的临时目录，`file := dir + "/payload"`。`<instance>` 和 `<test-dir>` 代表实际实例与临时目录。请用自己创建的进程或终端的 PID。[连接和准备实例](data.md)

本页的实例调用展示已获得连接信息后的操作。创建和连接实例还需所选地域支持对应的控制接口。[检查地域版本](README.md#判断地域是否提供此版本)

## Sandbox 数据方法

默认超时可以在客户端或单次 context 设置。读取二进制文件时选 `sandbox.ReadBinary`，流式读取选 `sandbox.ReadStreaming` 并在使用后关闭流。运行后台命令时保存 `run.Handle`，操作现有命令与终端时使用各自的 PID。

### 参数和返回对象

需要指定实例内用户时传 `User: sandbox.Ptr("guest")`。在 envd 0.4.0 之前，省略用户时客户端使用默认用户名，显式传 `sandbox.Ptr("")` 会省略用户名。从 0.4.0 起，未指定用户由实例决定。

| 参数 | Go 类型与约定 |
| --- | --- |
| 路径、命令、工作目录 | 实例路径和命令使用 `string`。命令和 PTY 的 `Cwd *string` 可以区分省略与空字符串。 |
| 进程、端口、终端尺寸 | 进程用 `PID uint32`。端口用整数，终端用 `sandbox.PTYSize{Rows: 24, Cols: 80}`。 |
| 执行、事件和超时 | 前台读取 `RunResult` 的输出和退出码，后台保留 `Handle`。输出可传 `io.Writer`。命令或监听使用 `Timeout`、`RequestTimeout` 和调用的 `context.Context`。 |
| 文件内容 | 写入可用 `string`、`[]byte` 或 `io.Reader`。读取的 `ReadResult` 按格式提供 `Text`、`Bytes` 或须关闭的 `Stream`。 |
| 文件和目录信息 | 写入取得 `WriteInfo`。列目录或查询详情取得 `EntryInfo`，其中可读取名称、路径和类型。 |

### `sb.IsRunning`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |

**出参**

`(bool, error)`。实例内 envd 健康检查成功时为 `true, nil`，网关返回 502 时为 `false, nil`。认证失败或请求超时返回错误。

**调用示例**

```go
result, err := sb.IsRunning(ctx)
if err != nil { return err }
fmt.Println(result)
```

**实际返回**　`true, nil`

### `sb.DownloadURL`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileURLOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 访问文件的实例内用户 |
| `opts.SignatureExpirationSeconds` | `*int64` | 非必填 | 签名的有效时长，单位为秒。省略时不指定过期时间 |

**出参**

`(string, error)`。返回文件下载 URL。访问受保护实例时，外部程序须将实例令牌放入 `X-Access-Token` 请求头。

**调用示例**

```go
result, err := sb.DownloadURL(file, nil)
if err != nil { return err }
origin, err := url.Parse(result)
if err != nil { return err }
fmt.Println(origin.Path)
```

**实际返回**　返回签名 URL。该次 GET 携带实例令牌后下载的内容为 `47 6f 00 ff 0d 0a`（十六进制）。

### `sb.UploadURL`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileURLOptions` | 非必填 | 可传 `nil`。字段见 [DownloadURL](#sbdownloadurl) |

**出参**

`(string, error)`。返回文件上传 URL。访问受保护实例时，外部程序须将实例令牌放入 `X-Access-Token` 请求头。

**调用示例**

```go
result, err := sb.UploadURL(dir+"/signed", nil)
if err != nil { return err }
origin, err := url.Parse(result)
if err != nil { return err }
fmt.Println(origin.Path)
```

**实际返回**　返回签名 URL。该次 multipart POST 后，从 `dir+"/signed"` 读回 `47 6f 00 ff 0d 0a`（十六进制）。

### `sb.GetHost`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `port` | `int` | 必填 | 实例中业务服务监听的端口 |

**出参**

`(string, error)`。返回业务端口主机名，需要已确认的实例端口域名。

**调用示例**

```go
result, err := sb.GetHost(8080)
if err != nil { return err }
fmt.Println(result)
```

**实际返回**　`"8080-<instance>.cn-hangzhou.e2b.fc.aliyuncs.com", nil`

### `sb.Commands.List`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |

**出参**

`([]ProcessInfo, error)`。每项记录一个正在运行的进程。

| 出参字段 | Go 类型 | 含义 |
| --- | --- | --- |
| `PID` | `uint32` | 进程 ID |
| `Cmd` | `string` | 执行的程序 |
| `Args` | `[]string` | 程序参数 |
| `Envs` | `map[string]string` | 进程环境变量 |
| `Cwd` | `*string` | 工作目录，可为 `nil` |
| `Tag` | `*string` | 进程标签，可为 `nil` |

**调用示例**

```go
result, err := sb.Commands.List(ctx)
if err != nil { return err }
for _, process := range result {
    if process.PID == h.PID { fmt.Println(process.PID, process.Cmd, process.Args) }
}
```

**实际返回**　在 `[]sandbox.ProcessInfo` 中读到 `PID=559`、`Cmd="/bin/bash"`、`Args=[]string{"-l", "-c", "cat"}`。

### `sb.Commands.Kill`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |

**出参**

`(bool, error)`。终止信号发送成功时为 `true, nil`。服务报告进程不存在时为 `false, nil`。

**调用示例**

```go
result, err := sb.Commands.Kill(ctx, process.PID)
if err != nil { return err }
fmt.Println(result)
```

**实际返回**　对另一个运行中的 `sleep 60` 进程返回 `true, nil`。

### `sb.Commands.SendStdin`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |
| `data` | `any` | 必填 | 写入已启用标准输入的进程，接受 `string` 或 `[]byte` |

**出参**

`error`。写入成功时为 `nil`。

**调用示例**

```go
err := sb.Commands.SendStdin(ctx, h.PID, []byte("go-stdin"))
if err != nil { return err }
```

**实际返回**　`nil`

### `sb.Commands.CloseStdin`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |

**出参**

`error`。成功后进程可读到 EOF。要求 envd 0.5.2 或更高。

**调用示例**

```go
err := sb.Commands.CloseStdin(ctx, h.PID)
if err != nil { return err }
```

**实际返回**　`nil`。随后 `h.Wait(ctx)` 返回 `Stdout="go-stdin"`、`Stderr=""`、`ExitCode=0`、`Error=nil`。

### `sb.Commands.Run`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `cmd` | `string` | 必填 | 在实例中运行的 shell 命令 |
| `opts` | `*CommandOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.Cwd` | `*string` | 非必填 | 实例内的工作目录。传 `nil` 省略，`sandbox.Ptr("")` 提交空字符串，`sandbox.Ptr("/tmp")` 指定目录 |
| `opts.Envs` | `map[string]string` | 非必填 | 进程环境变量 |
| `opts.Stdin` | `*bool` | 非必填 | 是否开启标准输入，默认关闭。显式传 false 要求 envd 0.3.0 或更高 |
| `opts.Timeout` | `*time.Duration` | 非必填 | 输出连接的总时限，默认 60 秒。指向 0 时仅受调用方时限约束 |
| `opts.RequestTimeout` | `*time.Duration` | 非必填 | 等待服务确认启动或连接的时限，默认 60 秒。指向 0 时由 `ctx` 和 `Timeout` 限制 |
| `opts.Stdout` | `io.Writer` | 非必填 | 接收标准输出 |
| `opts.Stderr` | `io.Writer` | 非必填 | 接收标准错误输出 |
| `opts.Background` | `bool` | 非必填 | 默认为 false。设为 true 后，通过返回对象的 Handle 取得命令句柄 |

**出参**

`(RunResult, error)`。命令以非零状态退出时，仍可读取结果，`err` 为 `*sandbox.CommandExitError`。

| 出参字段 | Go 类型 | 含义 |
| --- | --- | --- |
| `Stdout` | `string` | 标准输出 |
| `Stderr` | `string` | 标准错误输出 |
| `ExitCode` | `int` | 进程退出码 |
| `Error` | `*string` | 服务提供的错误说明，可为 `nil` |

**调用示例**

```go
result, err := sb.Commands.Run(ctx, "printf go-stdout; printf go-stderr >&2; exit 7", nil)
var exitErr *sandbox.CommandExitError
if !errors.As(err, &exitErr) { return fmt.Errorf("unexpected command outcome: %v", err) }
fmt.Println(result.ExitCode, result.Stdout, result.Stderr)
```

**实际返回**　`Stdout="go-stdout"`，`Stderr="go-stderr"`，`ExitCode=7`，`*Error="exit status 7"`。错误类型为 `*sandbox.CommandExitError`。

**调用示例**

```go
run, err := sb.Commands.Run(ctx, "cat", &sandbox.CommandOptions{Background: true, Stdin: sandbox.Ptr(true)})
if err != nil { return err }
h := run.Handle
fmt.Println(h.PID)
```

**实际返回**　`run.Handle.PID == 559`，`err == nil`。

### `sb.Commands.Connect`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |
| `opts` | `*ConnectOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.Timeout` | `*time.Duration` | 非必填 | 输出连接的总时限，默认 60 秒。指向 0 时仅受调用方时限约束 |
| `opts.RequestTimeout` | `*time.Duration` | 非必填 | 等待服务确认启动或连接的时限，默认 60 秒。指向 0 时由 `ctx` 和 `Timeout` 限制 |
| `opts.Output` | `ProcessOutput` | 非必填 | 命令的输出目标 |
| `opts.Output.Stdout` | `io.Writer` | 非必填 | 调用句柄的 `Wait(ctx)` 时接收标准输出 |
| `opts.Output.Stderr` | `io.Writer` | 非必填 | 调用句柄的 `Wait(ctx)` 时接收标准错误输出 |

**出参**

`(*CommandHandle, error)`。连接到该 PID 的输出，用 `Wait(ctx)` 读取。[命令句柄](#命令句柄)

**调用示例**

```go
result, err := sb.Commands.Connect(ctx, h.PID, nil)
if err != nil { return err }
fmt.Println(result.PID)
```

**实际返回**　返回的 `*sandbox.CommandHandle` 的 `PID` 为 `559`。

### `sb.PTY.Kill`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |

**出参**

`(bool, error)`。终止信号发送成功时为 `true, nil`。服务报告进程不存在时为 `false, nil`。

**调用示例**

```go
result, err := sb.PTY.Kill(ctx, otherTerm.PID)
if err != nil { return err }
fmt.Println(result)
```

**实际返回**　对另一个仍在运行的终端返回 `true, nil`。

### `sb.PTY.SendStdin`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |
| `data` | `[]byte` | 必填 | 写入终端的原始字节，可包含回车或终端控制字符 |

**出参**

`error`。写入成功时为 `nil`。

**调用示例**

```go
err := sb.PTY.SendStdin(ctx, term.PID, []byte("printf '%s' terminal-result > " + dir + "/pty; exit\r"))
if err != nil { return err }
```

**实际返回**　`nil`。等待退出后，`sb.Files.Read(ctx, dir+"/pty", nil)` 读到 `"terminal-result"`。

### `sb.PTY.Create`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `size` | `PTYSize` | 必填 | `Rows` 和 `Cols` 的类型均为 `uint32`，单位为字符格。传 0 时由实例的 envd 决定是否接受 |
| `opts` | `*PTYOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.Cwd` | `*string` | 非必填 | 实例内的工作目录。传 `nil` 省略，`sandbox.Ptr("")` 提交空字符串，`sandbox.Ptr("/tmp")` 指定目录 |
| `opts.Envs` | `map[string]string` | 非必填 | 进程环境变量 |
| `opts.Timeout` | `*time.Duration` | 非必填 | 输出连接的总时限，默认 60 秒。指向 0 时仅受调用方时限约束 |
| `opts.RequestTimeout` | `*time.Duration` | 非必填 | 等待服务确认启动或连接的时限，默认 60 秒。指向 0 时由 `ctx` 和 `Timeout` 限制 |
| `opts.Output` | `io.Writer` | 非必填 | 调用句柄的 `Wait(ctx)` 时接收终端的原始字节 |

**出参**

`(*CommandHandle, error)`。`term.PID` 是新终端的进程 ID。输入通过 `sb.PTY.SendStdin` 发送。[终端句柄](#命令句柄)

**调用示例**

```go
opts := &sandbox.PTYOptions{Output: os.Stdout}
term, err := sb.PTY.Create(ctx, sandbox.PTYSize{Rows: 24, Cols: 80}, opts)
if err != nil { return err }
fmt.Println(term.PID)
```

**实际返回**　`term.PID == 567`，`err == nil`。`opts.Output` 接收终端字节。

### `sb.PTY.Connect`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |
| `opts` | `*ConnectOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.Timeout` | `*time.Duration` | 非必填 | 输出连接的总时限，默认 60 秒。指向 0 时仅受调用方时限约束 |
| `opts.RequestTimeout` | `*time.Duration` | 非必填 | 等待服务确认启动或连接的时限，默认 60 秒。指向 0 时由 `ctx` 和 `Timeout` 限制 |
| `opts.Output` | `ProcessOutput` | 非必填 | 终端的输出目标 |
| `opts.Output.PTY` | `io.Writer` | 非必填 | 调用句柄的 `Wait(ctx)` 时接收终端的原始字节 |

**出参**

`(*CommandHandle, error)`。连接已有终端。[终端句柄](#命令句柄)

**调用示例**

```go
result, err := sb.PTY.Connect(ctx, term.PID, nil)
if err != nil { return err }
fmt.Println(result.PID)
```

**实际返回**　返回的终端句柄 `PID` 为 `567`。

### `sb.PTY.Resize`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |
| `size` | `PTYSize` | 必填 | `Rows` 和 `Cols` 的类型均为 `uint32`，单位为字符格。传 0 时由实例的 envd 决定是否接受 |

**出参**

`error`。调整尺寸成功时为 `nil`。

**调用示例**

```go
err := sb.PTY.Resize(ctx, term.PID, sandbox.PTYSize{Rows: 28, Cols: 90})
if err != nil { return err }
```

**实际返回**　`nil`

### `sb.Files.Read`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*ReadOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.Gzip` | `bool` | 非必填 | 接受 gzip 下载，服务也可能返回未压缩内容 |
| `opts.Format` | `ReadFormat` | 非必填 | 默认文本。ReadBinary 读取全部字节，ReadStreaming 持续读取 |
| `opts.StreamIdleTimeout` | `*time.Duration` | 非必填 | 流式读取时等待响应头或下一个数据块的时限 |

**出参**

`(ReadResult, error)`。按服务声明的字符集解码，默认 UTF-8。

**调用示例**

```go
result, err := sb.Files.Read(ctx, dir+"/a", nil)
if err != nil { return err }
fmt.Println(result.Text)
```

**实际返回**　`result.Text == "a"`

**调用示例**

```go
result, err := sb.Files.Read(ctx, file, &sandbox.ReadOptions{Format: sandbox.ReadBinary})
if err != nil { return err }
fmt.Printf("%x\n", result.Bytes)
```

**实际返回**　`result.Bytes == []byte{0x47, 0x6f, 0x00, 0xff, 0x0d, 0x0a}`

**调用示例**

```go
result, err := sb.Files.Read(ctx, file, &sandbox.ReadOptions{Format: sandbox.ReadStreaming, Gzip: true})
if err != nil { return err }
defer result.Stream.Close()
contents, err := io.ReadAll(result.Stream)
if err != nil { return err }
fmt.Printf("%x\n", contents)
```

**实际返回**　`io.ReadAll(result.Stream)` 读出 `[]byte{0x47, 0x6f, 0x00, 0xff, 0x0d, 0x0a}`。

### `sb.Files.Write`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `data` | `any` | 必填 | 文本 `string`、二进制 `[]byte` 或 `io.Reader`。字符串是文件内容，本地文件可用 `os.Open` 打开后传入 |
| `opts` | `*WriteOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.OctetStream` | `*bool` | 非必填 | 逐文件发送二进制。envd 0.5.7 起，传入 `io.Reader` 或开启 gzip 时默认启用，其他情况默认使用 multipart |
| `opts.Gzip` | `bool` | 非必填 | 使用 gzip 压缩上传。早于 envd 0.5.7 时使用未压缩的 multipart |
| `opts.Metadata` | `map[string]string` | 非必填 | 随内容上传的文件属性。设置非空属性要求 envd 0.6.2 或更高。批量上传时各文件使用同一份属性 |

**出参**

`(WriteInfo, error)`。文件创建或覆盖成功后返回以下字段。在内存中传入字符串或字节时，每个上传请求的默认时限为 60 秒。传入打开的 `io.Reader` 时，上传由 `ctx` 或 `HTTPClient.Timeout` 控制。[文件上传和时限](data.md#文件与目录)

| 出参字段 | Go 类型 | 含义 |
| --- | --- | --- |
| `Name` | `string` | 文件名 |
| `Path` | `string` | 实例内的完整路径 |
| `Type` | `*FileType` | 条目类型，可为 `nil` |
| `Metadata` | `map[string]string` | 文件属性，服务未提供时为 `nil` |

**调用示例**

```go
result, err := sb.Files.Write(ctx, file, bytes.NewReader([]byte{'G', 'o', 0, 255, '\r', '\n'}), nil)
if err != nil { return err }
fmt.Println(result.Name, result.Path)
```

**实际返回**　`Name="payload"`、`Path="/tmp/<test-dir>/payload"`、`*Type="file"`。

### `sb.Files.WriteFiles`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `files` | `[]WriteEntry` | 必填 | 按顺序上传的文件 |
| `files[].Path` | `string` | 必填 | 实例内的目标路径 |
| `files[].Data` | `any` | 必填 | 文本 `string`、二进制 `[]byte` 或 `io.Reader`。字符串是文件内容，本地文件可用 `os.Open` 打开后传入 |
| `opts` | `*WriteOptions` | 非必填 | 可传 `nil`。字段见 [Files.Write](#sbfileswrite) |

**出参**

`([]WriteInfo, error)`。默认 multipart 可在一次请求中上传多个文件。使用 octet-stream 时逐个上传，后续请求失败时可返回此前已成功项的 `WriteInfo`。[上传选项和返回字段](#sbfileswrite)

**调用示例**

```go
result, err := sb.Files.WriteFiles(ctx, []sandbox.WriteEntry{{Path: dir+"/a", Data: strings.NewReader("a")}, {Path: dir+"/b", Data: strings.NewReader("b")}}, nil)
if err != nil { return err }
for _, entry := range result { fmt.Println(entry.Name, entry.Path) }
```

**实际返回**　返回两个 `WriteInfo`。`Name` 依次为 `"a"`、`"b"`，`Path` 为 `dir+"/a"`、`dir+"/b"`，`*Type` 均为 `"file"`。

### `sb.Files.List`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*ListOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.Depth` | `Optional[uint32]` | 非必填 | 默认一层。`sandbox.Some(uint32(n))` 查询正数 `n` 层，`sandbox.Null[uint32]()` 查询全部层级 |

**出参**

`([]EntryInfo, error)`。每项是一个文件、目录或符号链接。

| 出参字段 | Go 类型 | 含义 |
| --- | --- | --- |
| `Name` | `string` | 文件名 |
| `Path` | `string` | 实例内的完整路径 |
| `Type` | `*FileType` | 条目类型，可为 `nil` |
| `Metadata` | `map[string]string` | 文件属性，服务未提供时为 `nil` |
| `Size` | `int64` | 字节数 |
| `Mode` | `uint32` | 文件模式 |
| `Permissions` | `string` | 文件权限 |
| `Owner` | `string` | 所属用户 |
| `Group` | `string` | 所属组 |
| `ModifiedTime` | `time.Time` | 上次修改时间 |
| `SymlinkTarget` | `*string` | 符号链接指向的路径，可为 `nil` |

**调用示例**

```go
result, err := sb.Files.List(ctx, dir, nil)
if err != nil { return err }
for _, entry := range result { fmt.Println(entry.Name, entry.Size) }
```

**实际返回**　本次三个 `EntryInfo` 的名称和字节数依次为 `("a", 1)`、`("b", 1)`、`("payload", 6)`。

### `sb.Files.Exists`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(bool, error)`。路径存在时为 `true, nil`，未找到时为 `false, nil`。

**调用示例**

```go
result, err := sb.Files.Exists(ctx, file, nil)
if err != nil { return err }
fmt.Println(result)
```

**实际返回**　`true, nil`

### `sb.Files.GetInfo`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(EntryInfo, error)`。字段同 [Files.List](#sbfileslist) 中的单个条目。

**调用示例**

```go
result, err := sb.Files.GetInfo(ctx, file, nil)
if err != nil { return err }
fmt.Println(result.Name, result.Size, result.Mode, result.Permissions)
```

**实际返回**　`Name="payload"`、`Size=6`、`Mode=420`（八进制 `0644`）、`Permissions="-rw-r--r--"`、`Owner="user"`、`Group="user"`、`ModifiedTime=2026-12-08T09:08:36.841652327Z`、`SymlinkTarget=nil`。

### `sb.Files.Remove`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`error`。删除成功时为 `nil`。

**调用示例**

```go
err := sb.Files.Remove(ctx, dir+"/moved", nil)
if err != nil { return err }
```

**实际返回**　`nil`。随后 `sb.Files.Exists(ctx, dir+"/moved", nil)` 返回 `false, nil`。

### `sb.Files.Rename`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `oldPath` | `string` | 必填 | 实例内的原路径 |
| `newPath` | `string` | 必填 | 实例内的新路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(EntryInfo, error)`。`Name` 和 `Path` 是移动后的值。[完整字段](#sbfileslist)

**调用示例**

```go
result, err := sb.Files.Rename(ctx, file, dir+"/moved", nil)
if err != nil { return err }
fmt.Println(result.Name, result.Path)
```

**实际返回**　`Name="moved"`、`Path="/tmp/<test-dir>/moved"`、`Size=6`。

### `sb.Files.MakeDir`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(bool, error)`。成功创建目录时为 `true`。服务报告目录已存在时为 `false`。envd 0.5.2 对已存在目录可能仍返回 `true`。

**调用示例**

```go
result, err := sb.Files.MakeDir(ctx, dir, nil)
if err != nil { return err }
fmt.Println(result)
```

**实际返回**　`true, nil`

### `sb.Files.WatchDir`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*WatchOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.Recursive` | `bool` | 非必填 | 是否同时监听子目录，启用时要求 envd 0.1.4 或更高 |
| `opts.IncludeEntry` | `bool` | 非必填 | 是否返回条目详情，启用时要求 envd 0.6.3 或更高 |
| `opts.AllowNetworkMounts` | `bool` | 非必填 | 是否监听网络挂载，启用时要求 envd 0.6.4 或更高 |
| `opts.OnEvent` | `func(FilesystemEvent) error` | 非必填 | 提供时接收事件推送，省略时调用 GetNewEvents 轮询 |
| `opts.OnExit` | `func(error)` | 非必填 | 收到 OnEvent 流的结束或错误 |
| `opts.Timeout` | `*time.Duration` | 非必填 | 事件推送流的生命周期 |
| `opts.RequestTimeout` | `*time.Duration` | 非必填 | 轮询监听的创建期限或等待推送流首个确认的期限 |

**出参**

`(*WatchHandle, error)`。用 `GetNewEvents(ctx)` 读取事件，用 `Stop(ctx)` 停止监听。[目录事件](#目录监听句柄)

**调用示例**

```go
opts := &sandbox.WatchOptions{OnEvent: func(e sandbox.FilesystemEvent) error {
    fmt.Println(e.Name, e.Type)
    return nil
}}
result, err := sb.Files.WatchDir(ctx, dir, opts)
if err != nil { return err }
defer result.Stop(ctx)
```

**实际返回**　提供 `opts.OnEvent` 后，回调收到相应文件的事件。`watch.Stop(ctx)` 结束监听。

**调用示例**

```go
w, err := sb.Files.WatchDir(ctx, dir, nil)
if err != nil { return err }
defer w.Stop(ctx)
```

**实际返回**　返回 `*sandbox.WatchHandle`。写文件后调用 `w.GetNewEvents(ctx)`，其中一项为 `Name="payload"`、`Type="write"`、`Entry=nil`。`w.Stop(ctx)` 返回 `nil`。

## 数据对象与本地辅助方法

### 命令句柄

`Commands.Run` 的后台结果字段 `Handle`、`Commands.Connect`、`PTY.Create`、`PTY.Connect` 返回 `*sandbox.CommandHandle`。

#### CommandHandle.Disconnect

**调用**　`err := h.Disconnect()`

**出参**　`error`，释放本地输出连接

**示例结果**　`nil`。随后还能通过 `sb.Commands.List(ctx)` 查到该 `sleep 60` 进程的 `h.PID`

#### CommandHandle.Wait

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制等待的取消和截止时间。 |
| `output` | `ProcessOutput` | 非必填 | 最多传一组输出目标。若在启动或连接命令时已指定输出目标，调用 `Wait` 时请省略。 |
| `output.Stdout`、`output.Stderr`、`output.PTY` | `io.Writer` | 非必填 | 分别接收标准输出、标准错误和终端输出。 |

**调用**　`result, err := h.Wait(ctx)`

**出参**　`(CommandResult, error)`，读取输出直到进程退出

**示例结果**　对上例的 `cat` 写入 `"go-stdin"` 并关闭标准输入后，`result.Stdout == "go-stdin"`、`result.ExitCode == 0`

#### CommandHandle.Kill

**调用**　`killed, err := h.Kill(ctx)`

**出参**　`(bool, error)`，终止该 PID 的进程

**示例结果**　对上一步断开输出的进程返回 `true, nil`

#### CommandHandle.SendStdin

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制请求的取消和截止时间。 |
| `data` | `string` 或 `[]byte` | 必填 | 写入该命令标准输入的文本或字节。 |

**调用**　`err := h.SendStdin(ctx, []byte("handle-input"))`

**出参**　`error`，向启用了标准输入的命令发送文本或字节

**示例结果**　`nil`

#### CommandHandle.CloseStdin

**调用**　`err := h.CloseStdin(ctx)`

**出参**　`error`，向命令发送 EOF

**示例结果**　`nil`。随后 `h.Wait(ctx)` 得到 `Stdout == "handle-input"`、`ExitCode == 0`

`h.PID` 是 `uint32`。向 PTY 发送字节请使用 `sb.PTY.SendStdin(ctx, h.PID, data)`。

`ConnectOptions` 的 `Timeout` 和 `RequestTimeout` 与 `CommandOptions` 含义相同。`Output` 的类型为 `sandbox.ProcessOutput`，`Output.Stdout`、`Output.Stderr` 和 `Output.PTY` 都接受 `io.Writer`。创建或连接时传入的 `ctx` 需要在整个输出连接期间保持有效，取消该 `ctx` 会停止接收输出，需要结束进程时调用 `Kill`。通过 `Config.HTTPClient` 自行设置 `Transport` 时，该传输也用于命令流。默认配置为长连接使用 HTTP/1.1，使输出打开时可同时发送输入或查询 PID。

### 目录监听句柄

`Files.WatchDir` 返回 `*sandbox.WatchHandle`，用于轮询目录事件。

#### WatchHandle.Stop

**调用**　`err := watch.Stop(ctx)`

**出参**　`error`。上例释放监听器后返回 `nil`。

#### WatchHandle.GetNewEvents

**调用**　`events, err := watch.GetNewEvents(ctx)`

**出参**　`([]FilesystemEvent, error)`。上例写文件后，读到一项 `Name="payload"`、`Type="write"`、`Entry=nil`。每项有 `Name string`、`Type string` 和 `Entry *EntryInfo`。事件类型为 `create`、`write`、`remove`、`rename`、`chmod`。

传入 `WatchOptions.OnEvent` 后，SDK 按到达次序把事件送入回调。`OnExit(error)` 收到结束状态或首个错误。`RequestTimeout` 控制首次确认，`Timeout` 控制流时长。调用 `Stop(ctx)` 结束监听。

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

### 文件读取流

#### io.ReadCloser.Close

`ReadResult.Stream` 的类型为 `io.ReadCloser`。对于 [Files.Read](#sbfilesread) 示例中的六字节文件，`data, err := io.ReadAll(r)` 得到 `47 6f 00 ff 0d 0a` 和 `nil`。读取完成后调用 `err = r.Close()` 释放连接，正常关闭返回 `nil`。`ctx` 的期限限制整个下载，`ReadOptions.StreamIdleTimeout` 限制等待响应头和每次读取的时间。

### 上传回执

#### sandbox.WriteInfoFromMap

**入参**　`payload`（必填，`map[string]any`）为文件上传回执。请提供字符串 `name`、`path`，可带 `type`（`"file"` 或 `"dir"`）和 `metadata`。

**出参**　`(WriteInfo, error)`。

`sandbox.WriteInfoFromMap` 将一份已有的上传响应解析为 `WriteInfo`。正常的 `Files.Write` 和 `WriteFiles` 已返回这些对象。

```go
row, err := sandbox.WriteInfoFromMap(map[string]any{"name": "a", "path": "/a", "type": "file"})
if err != nil { return err }
fmt.Println(row.Name, row.Path)
```

<a id="templatebuildconfig"></a>

### 模板构建配方

`sandbox.FromImage(image, auth...)` 从镜像开始编写本地构建配方，返回 `(TemplateBuildConfig, error)`。私有仓库传入一个 `CreateTemplateRegistryAuthConfig`，`UserName` 和 `Password` 应成对提供。两项空字符串也按原值传递。各方法在配置的副本上追加一步并返回 `(TemplateBuildConfig, error)`，不修改原配置。

#### sandbox.FromImage

**调用**　`cfg, err := sandbox.FromImage("registry.example.com/reports:1")`

**出参**　`cfg.Image == "registry.example.com/reports:1"`

#### TemplateBuildConfig.RunCmd

**调用**　`cfg, err = cfg.RunCmd("pip install pandas")`

**出参**　新步骤的 `Type` 为 `"RUN"`，`Args` 为 `[]string{"pip install pandas"}`

**调用**　`cfg, err = cfg.RunCmd([]string{"mkdir -p /work", "chmod 755 /work"})`

**出参**　新增一个 `"RUN"` 步骤，`Args` 为 `[]string{"mkdir -p /work && chmod 755 /work"}`

#### TemplateBuildConfig.SetUser

**调用**　`cfg, err = cfg.SetUser("user:user")`

**出参**　新增 `"USER"` 步骤，`Args` 为 `[]string{"user:user"}`

#### TemplateBuildConfig.SetWorkdir

**调用**　`cfg, err = cfg.SetWorkdir("/work")`

**出参**　新增 `"WORKDIR"` 步骤，`Args` 为 `[]string{"/work"}`

#### TemplateBuildConfig.SetEnvs

**调用**　`cfg, err = cfg.SetEnvs(map[string]string{"MODE": "report"})`

**出参**　新增 `"ENV"` 步骤，`Args` 为 `[]string{"MODE", "report"}`

#### TemplateBuildConfig.SetStartCmd

**调用**　`cfg, err = cfg.SetStartCmd("python -m http.server 8080", "curl -fsS localhost:8080")`

**出参**　`*cfg.StartCommand` 和 `*cfg.ReadyCommand` 分别为这两条命令

#### TemplateBuildConfig.SetReadyCmd

**调用**　`cfg, err = cfg.SetReadyCmd("curl -fsS localhost:8080/health")`

**出参**　`*cfg.ReadyCommand == "curl -fsS localhost:8080/health"`

`RunCmd` 可以再传一个用户名或 UID。最近追加的步骤是 `cfg.Steps[len(cfg.Steps)-1]`。`SetUser` 同时指定组时用 `name:name` 或 `uid:gid`。`SetEnvs` 接受环境变量名到值的映射，空映射保留已有步骤。命令内容、长度及执行条件由服务判断。将最终的 `cfg` 赋给 `sandbox.CreateTemplateRequest.BuildConfig`，创建模板时提交配方。

### 从本地路径或 Base64 取得内容

#### FileContent.FromPath

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | 本机文件路径。 |
| `encoding` | `string`、`encoding.Encoding` 或 `nil` | 非必填 | 文本编码名称或 Go 解码器。UTF-8 可传 `"utf-8"` 或 `"cp65001"`，UTF-7 可传 `"utf-7"`。 |

**出参**　`(any, error)`。省略编码或传 `nil` 时返回 `[]byte`，指定编码时返回 `string`。读取或解码失败时返回错误。

```go
content, err := sandbox.FileContent.FromPath(localPath)
if err != nil { return err }
fmt.Printf("%T\n", content)
```

#### FileContent.FromBase64

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `value` | `string` 或 `[]byte` | 必填 | 标准 Base64 内容，填充须正确。空白和换行会导致解码错误。 |
| `encoding` | `string`、`encoding.Encoding` 或 `nil` | 非必填 | Base64 解码后使用的文本编码名称或 Go 解码器。UTF-8 可传 `"utf-8"` 或 `"cp65001"`，UTF-7 可传 `"utf-7"`。 |

**出参**　`(any, error)`。省略编码或传 `nil` 时返回原始 `[]byte`，指定编码时返回解码后的 `string`。Base64 或文本解码失败时返回错误。

```go
content, err := sandbox.FileContent.FromBase64("aGVsbG8K")
if err != nil { return err }
fmt.Printf("%q\n", content)
_, err = sb.Files.Write(ctx, "/tmp/hello.txt", content, nil)
return err
```

解码得到的内容

```text
"hello\n"
```

#### FileContent.Open

**入参**　`path string` 是本机路径。

**出参**　`(*os.File, error)`。上传结束后用 `Close` 释放本地文件。

```go
f, err := sandbox.FileContent.Open(localPath)
if err != nil { return err }
defer f.Close()
_, err = sb.Files.Write(ctx, remotePath, f, nil)
return err
```

## MCP 网关、实例指标和本地辅助方法

### `sb.GetMCPURL`

**入参**

从已连接的实例直接调用，无需参数。

**出参**　返回 `(string, error)`。地址包含该实例的 HTTPS 业务域名、50005 端口路由和 `/mcp`。模板须运行兼容网关，受保护的端口还需实例的流量凭据。

```go
u, err := sb.GetMCPURL()
if err != nil { return err }
host, err := sb.GetHost(50005)
if err != nil { return err }
fmt.Println(u == "https://" + host + "/mcp")
```

实际输出为 `true`。

### `sb.GetMCPToken`

**入参**

传入本次调用的 `context.Context`。实例持有 envd 所需连接信息。

**出参**　返回 `(string, error)`。通过 envd 以 root 读取 `/etc/mcp-gateway/.token`，每次调用都会重新读取文件。缺少该文件时返回文件服务错误。

```go
token, err := sb.GetMCPToken(ctx)
if err != nil { return err }
fmt.Println(token != "")
```

在带令牌文件的实例上，实际输出为 `true`。杭州受保护实例上的测试网关使用此令牌完成了初始化、列出工具和调用工具。网关拒绝错误的 Bearer 令牌时返回 401，平台拒绝缺少流量令牌的请求时返回 403。

### `sb.GetMetrics`

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 取消及调用期限。 |
| `sandboxID` | `string` | 必填 | 按 ID 调用时填写。 `client.Sandbox.GetMetrics(ctx, sandboxID, options)` 指定目标。实例方法使用当前 ID。 |
| `options` | `*sandbox.GetMetricsOptions` | 非必填 | 传 nil 采用默认查询窗口。 |
| `Start`、`End` | `*time.Time` | 非必填 | 查询起止时间，发送 Unix 整秒。 |
| `APIKey`、`Domain`、`APIURL` | `*string` | 非必填 | 内嵌 APIParams 的 Team Key、地域域名及指标 API 地址。显式 URL 优先。 |
| `Headers`、`APIHeaders` | `http.Header` | 非必填 | 附加请求头，同名时 APIHeaders 优先。 |
| `RequestTimeout`、`Retries` | `*time.Duration`、`*int` | 非必填 | 零时限保留 context 取消。限流响应有有效 Retry-After 时可重试，显式 0 禁用。 |
| `Debug`、`ValidateAPIKey` | `*bool` | 非必填 | Debug 返回空列表。固定上游保留 ValidateAPIKey 选项并停用格式校验。 |
| `Proxy` | `*sandbox.ProxyConfig` | 非必填 | 用 `sandbox.ProxyURL(address)` 设置代理地址。需要代理认证或自定义代理头时可填写 `URL`、`Auth` 和 `Headers`。 |
| `SandboxURL` | `*string` | 非必填 | 实例数据地址。单实例指标从 Team 网关读取，不使用此地址。 |

使用标准公网 POP 地址时，SDK 可推导对应地域的实例指标入口。其他地址请在调用时指定指标 API 地址或设置 `E2B_API_URL`。以下调用从环境变量 `E2B_API_KEY` 读取对应地址和 Team 的有效 Key。也可在调用时传入 `APIParams: sandbox.APIParams{APIKey: &key}`。

**出参**　返回 `([]sandbox.SandboxMetrics, error)`。各项含 `Timestamp`、`CPUCount`、`CPUUsedPct`、`MemUsed`、`MemTotal`、`MemCache`、`DiskUsed`、`DiskTotal`。内存和磁盘以字节计，磁盘及页缓存的实际含义取决于地域服务。查询窗口内可能没有采样。

```go
end := time.Now()
start := end.Add(-20*time.Minute)
samples, err := sb.GetMetrics(ctx, &sandbox.GetMetricsOptions{Start: &start, End: &end})
if err != nil { return err }
fmt.Println(len(samples) > 0 && samples[0].CPUCount > 0 && samples[0].MemTotal > 0)
```

杭州已有采样的实例实际输出为 `true`。查询终止实例可使用 `client.Sandbox.GetMetrics(ctx, sandboxID, options)`。该操作使用目标地域的 Team API Key，不会自动查找 Key。两种调用都访问 Team 网关，无需实例在线，也不要求 envd 版本。

### 文件详情与就绪命令

`sandbox.EntryInfoFromMap(payload)` 从文件详情创建 `EntryInfo`。map 包括 `name`、`path`、`type`、`size`、`mode`、`permissions`、`owner`、`group`、`modified_time` 和可选的 `metadata`、`symlink_target`。时间可用 time.Time 或 RFC 3339 字符串，也接受 JSON 的 `modifiedTime`、`symlinkTarget`。上传回执使用 `sandbox.WriteInfoFromMap`。用 `ReadyCmd.GetCmd()` 取得模板就绪命令。

```go
entry, err := sandbox.EntryInfoFromMap(map[string]any{"name":"a", "path":"/a", "type":"file", "size":3, "mode":420,
    "permissions":"rw-r--r--", "owner":"user", "group":"user", "modified_time":"2026-12-11T12:00:00Z"})
if err != nil { return err }
fmt.Println(entry.Size, sandbox.ReadyCmd("test -f /a").GetCmd())
```

输出为 `3 test -f /a`。

### 生成模板就绪检查命令

这些函数在本地返回 `ReadyCmd`。创建模板时可将命令用于启动后的就绪检查。检查端口需要镜像提供 `ss`，检查进程需要 `pgrep`，检查 URL 需要 `curl` 和 `grep`。

用 `GetCmd()` 读取命令文本。配方方法也可直接接收 `ReadyCmd`。

```go
cfg, err := sandbox.FromImage(image)
if err != nil { return err }
build, err := cfg.SetStartCmd("python3 -m http.server 8080", sandbox.WaitForPort(8080))
if err != nil { return err }
```

| 就绪条件 | 调用 |
| --- | --- |
| 文件存在 | `sandbox.WaitForFile("/srv/ready")` |
| 监听指定端口 | `sandbox.WaitForPort(8080)` |
| 进程匹配名称 | `sandbox.WaitForProcess("worker")` |
| 等待一段时间 | `sandbox.WaitForTimeout(2500)`，毫秒向下取整到秒，最短一秒 |
| URL 返回指定 HTTP 状态 | `sandbox.WaitForURL("http://localhost:8080/health", sandbox.Ptr(204))`，传 `nil` 时为 200 |

### 为文件操作生成签名

`sandbox.GetSignature(path, operation, user, envdAccessToken, expirationInSeconds)` 在本地生成指定路径的读写签名。`operation` 可填 `"read"` 或 `"write"`，`user=nil` 使用空用户名。指定有效秒数时，`*result.Expiration` 是到期的 Unix 时间戳。下例用演示令牌生成 60 秒有效的签名，只打印是否取得签名和过期时间。请勿将真实令牌或签名写入日志。

```go
package main

import (
	"fmt"
	"log"

	sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func main() {
	result, err := sandbox.GetSignature("/tmp/report.txt", "read", nil, "example-token", sandbox.Ptr(int64(60)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Signature != "", result.Expiration != nil)
}
```

本地运行输出如下。

```text
true true
```

使用真实实例的 envd 令牌即可在本地签名。若只需文件 URL，请使用实例的[下载](#sbdownloadurl)或[上传](#sbuploadurl)方法。受保护实例可能还要求请求携带 `X-Access-Token`。
