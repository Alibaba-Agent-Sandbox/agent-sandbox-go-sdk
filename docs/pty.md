# 打开和操作交互终端

程序需要终端、键盘输入或窗口尺寸时，先创建 PTY 并保存进程 ID，再通过该 ID 发送输入、调整终端大小或重连。[取得沙箱实例](sandbox.md) · [运行普通命令](commands.md)

**打开或重连终端**　[`Create`](#ptycreate)、[`Connect`](#ptyconnect)

**输入、调整大小和结束**　[`SendStdin`](#ptysendstdin)、[`Resize`](#ptyresize)、[`Kill`](#ptykill)

[等待终端退出和断开连接](commands.md#命令句柄)

以下示例中的 `ctx` 是当前调用的 `context.Context`，`sb` 是已连接的实例。

示例中的运行结果来自杭州 Linux 实例（envd 0.6.1）。进程 ID、临时目录名和事件顺序因每次运行而异。

## 终端方法

### PTY.Create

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
| `opts.Output` | `io.Writer` | 非必填 | 启动或连接后即可接收终端的原始字节，可能早于 `Wait(ctx)` |

**出参**

`(*CommandHandle, error)`。`term.PID` 是新终端的进程 ID。输入通过 `sb.PTY.SendStdin` 发送。[终端句柄](commands.md#commandhandle)

**调用**

```go
var terminalOutput bytes.Buffer
term, err := sb.PTY.Create(ctx, sandbox.PTYSize{Rows: 24, Cols: 80}, &sandbox.PTYOptions{Output: &terminalOutput})
if err != nil { return err }
fmt.Println(term.PID)
```

**实际输出**

```text
567
```

### PTY.Connect

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |
| `opts` | `*ConnectOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.Timeout` | `*time.Duration` | 非必填 | 输出连接的总时限，默认 60 秒。指向 0 时仅受调用方时限约束 |
| `opts.RequestTimeout` | `*time.Duration` | 非必填 | 等待服务确认启动或连接的时限，默认 60 秒。指向 0 时由 `ctx` 和 `Timeout` 限制 |
| `opts.Output` | `ProcessOutput` | 非必填 | 终端的输出目标 |
| `opts.Output.PTY` | `io.Writer` | 非必填 | 启动或连接后即可接收终端的原始字节，可能早于 `Wait(ctx)` |
| `opts.Output.Stdout` | `io.Writer` | 非必填 | 服务单独发出标准输出事件时，字节写入这里。 |
| `opts.Output.Stderr` | `io.Writer` | 非必填 | 服务单独发出标准错误事件时，字节写入这里。 |

**出参**

`(*CommandHandle, error)`。连接已有终端。[终端句柄](commands.md#commandhandle)

**调用**

```go
connected, err := sb.PTY.Connect(ctx, term.PID, nil)
if err != nil { return err }
defer connected.Disconnect()
fmt.Println(connected.PID)
```

**实际输出**

```text
567
```

### PTY.SendStdin

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |
| `data` | `[]byte` | 必填 | 写入终端的原始字节，可包含回车或终端控制字符 |

**出参**

`error`。写入成功时为 `nil`。

**调用**

终端退出后，`sb.Files.Read(ctx, dir+"/pty", nil)` 读到 `"terminal-result"`。

```go
err := sb.PTY.SendStdin(ctx, term.PID, []byte("printf '%s' terminal-result > " + dir + "/pty; exit\r"))
fmt.Println(err)
if err != nil { return err }
```

**实际输出**

```text
<nil>
```

### PTY.Resize

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |
| `size` | `PTYSize` | 必填 | `Rows` 和 `Cols` 的类型均为 `uint32`，单位为字符格。传 0 时由实例的 envd 决定是否接受 |

**出参**

`error`。调整尺寸成功时为 `nil`。

**调用**

```go
err := sb.PTY.Resize(ctx, term.PID, sandbox.PTYSize{Rows: 28, Cols: 90})
fmt.Println(err)
if err != nil { return err }
```

**实际输出**

```text
<nil>
```

<a id="交互终端"></a>

### PTY.Kill

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `pid` | `uint32` | 必填 | 实例中的进程 ID |

**出参**

`(bool, error)`。终止信号发送成功时为 `true, nil`。服务报告进程不存在时为 `false, nil`。

**调用**

这里的 `otherTerm` 是另一个正在运行的终端。

```go
killed, err := sb.PTY.Kill(ctx, otherTerm.PID)
if err != nil { return err }
fmt.Println(killed)
```

**实际输出**

```text
true
```
