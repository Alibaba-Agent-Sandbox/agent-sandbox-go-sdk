# 运行命令和管理后台进程

运行短命令可以直接读取输出和退出码。后台任务会返回进程句柄，可继续写标准输入、等待进程结束或主动终止。以下示例使用已连接的沙箱。[取得沙箱实例](sandbox.md) · [交互终端](pty.md)

**运行、连接和管理进程**　[`Run`](#commandsrun)、[`Connect`](#commandsconnect)、[`List`](#commandslist)、[`Kill`](#commandskill)

**向进程写入输入**　[`SendStdin`](#commandssendstdin)、[`CloseStdin`](#commandsclosestdin)

[等待命令和读取后台输出](#命令句柄)

以下示例中的 `ctx` 是当前调用的 `context.Context`，`sb` 是已连接的实例。

示例中的运行结果来自杭州 Linux 实例（envd 0.6.1）。进程 ID、临时目录名和事件顺序因每次运行而异。

## 命令方法

### Commands.Run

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
| `Handle` | `*CommandHandle` | 后台启动成功后返回命令句柄。前台执行时为 `nil` |

**调用**

```go
result, err := sb.Commands.Run(ctx, "printf go-stdout; printf go-stderr >&2; exit 7", nil)
var exitErr *sandbox.CommandExitError
if err != nil && !errors.As(err, &exitErr) { return err }
fmt.Println(result.ExitCode, result.Stdout, result.Stderr)
if result.Error != nil { fmt.Println(*result.Error) }
```

**示例输出**

```text
7 go-stdout go-stderr
exit status 7
```

#### 后台运行

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `cmd` | `string` | 必填 | 在实例中运行的 shell 命令 |
| `opts` | `*CommandOptions` | 非必填 | 可传 `nil`。字段见 [Commands.Run](#commandsrun) |

**出参**

`(RunResult, error)`。收到含 PID 的启动确认后返回。`RequestTimeout` 限制等待启动确认的时间。命令可以稍后才有输出，客户端超时后进程可能仍在运行。

从 `run.Handle` 取得句柄。`h.PID` 是进程 ID，`h.Wait(ctx)` 等待进程结束并读取结果。设置 `Stdout` 或 `Stderr` 的 `io.Writer` 后，可在调用 `Wait` 前收到输出。[命令句柄](#commandhandle)

**调用**

```go
run, err := sb.Commands.Run(ctx, "cat", &sandbox.CommandOptions{Background: true, Stdin: sandbox.Ptr(true)})
if err != nil { return err }
h := run.Handle
fmt.Println(h.PID)
```

**示例输出**

```text
559
```

<a id="命令"></a>

### Commands.List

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

**调用**

这里的 `h` 是上一步启动的 `cat` 进程。

```go
items, err := sb.Commands.List(ctx)
if err != nil { return err }
for _, item := range items {
    if item.PID == h.PID { fmt.Println(item.PID, item.Cmd, item.Args) }
}
```

**实际输出**

```text
559 /bin/bash [-l -c cat]
```

### Commands.Connect

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |
| `opts` | `*ConnectOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.Timeout` | `*time.Duration` | 非必填 | 输出连接的总时限，默认 60 秒。指向 0 时仅受调用方时限约束 |
| `opts.RequestTimeout` | `*time.Duration` | 非必填 | 等待服务确认启动或连接的时限，默认 60 秒。指向 0 时由 `ctx` 和 `Timeout` 限制 |
| `opts.Output` | `ProcessOutput` | 非必填 | 命令的输出目标 |
| `opts.Output.Stdout` | `io.Writer` | 非必填 | 启动或连接后即可接收标准输出，可能早于 `Wait(ctx)` |
| `opts.Output.Stderr` | `io.Writer` | 非必填 | 启动或连接后即可接收标准错误输出，可能早于 `Wait(ctx)` |
| `opts.Output.PTY` | `io.Writer` | 非必填 | 接收服务发出的终端字节事件。普通命令通常使用上面的标准输出和标准错误通道。 |

**出参**

`(*CommandHandle, error)`。连接到该 PID 的输出，用 `Wait(ctx)` 读取。[命令句柄](#commandhandle)

**调用**

```go
connected, err := sb.Commands.Connect(ctx, h.PID, nil)
if err != nil { return err }
defer connected.Disconnect()
fmt.Println(connected.PID)
```

**实际输出**

```text
559
```

### Commands.SendStdin

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |
| `data` | `any` | 必填 | 写入已启用标准输入的进程，接受 `string` 或 `[]byte` |

**出参**

`error`。写入成功时为 `nil`。

**调用**

```go
err := sb.Commands.SendStdin(ctx, h.PID, []byte("go-stdin"))
fmt.Println(err)
if err != nil { return err }
```

**实际输出**

```text
<nil>
```

### Commands.CloseStdin

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |

**出参**

`error`。成功后进程可读到 EOF。要求 envd 0.5.2 或更高。

**调用**

调用后 `h.Wait(ctx)` 得到 `Stdout == "go-stdin"`、`ExitCode == 0`。

```go
err := sb.Commands.CloseStdin(ctx, h.PID)
fmt.Println(err)
if err != nil { return err }
```

**实际输出**

```text
<nil>
```

### Commands.Kill

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |

**出参**

`(bool, error)`。终止信号发送成功时为 `true, nil`。服务报告进程不存在时为 `false, nil`。

**调用**

这里的 `process` 是另一个正在运行的 `sleep 60` 命令。

```go
killed, err := sb.Commands.Kill(ctx, process.PID)
if err != nil { return err }
fmt.Println(killed)
```

**实际输出**

```text
true
```

<a id="句柄和本地方法"></a>

<a id="commandhandle"></a>

### 命令句柄

`Commands.Run` 的后台结果字段 `Handle`、`Commands.Connect`、`PTY.Create`、`PTY.Connect` 返回 `*sandbox.CommandHandle`。

#### CommandHandle.Progress

**调用**　`progress := h.Progress()`

**出参**　`sandbox.CommandProgress`。用 `progress.Stdout`、`progress.Stderr` 读已接收的文本。envd 发来退出事件后可读 `*progress.ExitCode`，有进程错误说明时可读 `*progress.Error`。两个指针在进程运行期间均为 `nil`。

需要在 `Wait` 前观察进度时，启动后台命令可用 `CommandOptions{Background: true, Stdout: io.Discard}`。SDK 收取输出，`Progress()` 随时读取本地累计值。断开输出后，进程可能仍在运行。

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
