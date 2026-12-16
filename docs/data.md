# 在 Sandbox 中运行命令、使用终端和传文件

在已经创建或连接的实例上，运行命令用 `sb.Commands`，读写文件用 `sb.Files`，交互终端用 `sb.PTY`。使用标准地域地址时，SDK 会从实例回执取得连接信息。第一次使用时，可先按入门示例启动一个实例。[创建第一个沙箱](sandbox.md#创建实例运行命令与清理) · [命令方法](commands.md) · [文件方法](files.md) · [终端方法](pty.md)

## 在已有实例中执行命令

```go
sb, err := client.Sandbox.Connect(ctx, sandbox.ConnectSandboxRequest{
    TeamID: teamID, SandboxID: sandboxID,
})
if err != nil { return err }
result, err := sb.Commands.Run(ctx, "pwd", nil)
if err != nil { return err }
fmt.Print(result.Stdout)
```

重连可能恢复已暂停的实例或延长其运行时间。其他进程也可以用自己的授权凭据连接同一个实例，按实例内的路径共享文件。由实例创建方在所有进程用完后调用 `sb.Kill(ctx)`。[可运行示例](../examples/README.md)


`Commands.Run` 返回 `RunResult`。前台读取 `Stdout`、`Stderr` 和 `ExitCode`，后台设置 `CommandOptions.Background: true` 并读取 `Handle`。`Handle.Wait(ctx, sandbox.ProcessOutput{Stdout: writer})` 可在等待时接收输出。

`Files.Read` 返回 `ReadResult`。省略 `ReadOptions.Format` 或选择 `sandbox.ReadText` 取 `Text`，选择 `sandbox.ReadBinary` 取 `Bytes`，选择 `sandbox.ReadStreaming` 取 `Stream`。

`Config.RequestTimeout` 设置控制请求和实例数据请求的默认时限。`ctx, err := sandbox.WithRequestTimeout(ctx, limit)` 可覆盖本次请求，传 0 可关闭 SDK 设置的时限。创建或连接时指定 `Connection.RequestTimeout` 会成为新句柄的默认值。在已有句柄上调用 `sb.Connect`，超时仅用于本次重连请求。可通过 `Proxy` 和 `Logger` 设置代理和日志。实例 HTTP 请求采用 `APIHeaders` 里的 `User-Agent`，RPC 使用协议客户端的标识。[客户端配置与单次覆盖](client-options.md)

## 命令与终端

需要指定实例内用户时传 `User: sandbox.Ptr("guest")`。在 envd 0.4.0 之前，省略用户时客户端使用默认用户名，显式传 `sandbox.Ptr("")` 会省略用户名。从 0.4.0 起，未指定用户由实例决定。

下面的命令和交互终端都从实例内的 `/tmp` 启动。

```go
result, err := sb.Commands.Run(ctx, "pwd", &sandbox.CommandOptions{Cwd: sandbox.Ptr("/tmp")})
if err != nil { return err }
fmt.Print(result.Stdout)
term, err := sb.PTY.Create(ctx, sandbox.PTYSize{Rows: 24, Cols: 80}, &sandbox.PTYOptions{Cwd: sandbox.Ptr("/tmp")})
if err != nil { return err }
defer term.Disconnect()
if err := sb.PTY.SendStdin(ctx, term.PID, []byte("exit\r")); err != nil { return err }
_, err = term.Wait(ctx)
return err
```

`GetHost`、`UploadURL` 和 `DownloadURL` 返回 `(string, error)`。命令、文件和终端操作都接受 `ctx`。

| Go 调用 | 用途和结果 |
| --- | --- |
| `sb.IsRunning(ctx)` | 检查实例内的命令与文件服务是否可访问。网关返回 502 时得到 `false, nil`，认证失败或请求超时返回错误。 |
| `sb.GetHost(port)` | 返回指定端口的主机名。访问受保护的 Web 服务时，在请求头 `e2b-traffic-access-token` 中传 `sb.TrafficAccessToken()`。 |
| `sb.Commands.Run(ctx, cmd, opts)` | 前台从 `RunResult` 读取进程结果，可读取 `Stdout`、`Stderr`、`ExitCode`。非零退出返回 `*sandbox.CommandExitError`。`opts.Stdin` 开启输入，支持 `Envs`、`Cwd`、`User` 和输出 `io.Writer`。 |
| `sb.Commands.List(ctx)` | 返回 `[]ProcessInfo`，包含进程 ID、命令、参数和可用的工作目录等。 |
| `sb.Commands.Connect(ctx, pid, opts)` | 连接已有进程的输出并返回命令句柄。 |
| `sb.Commands.SendStdin(ctx, pid, data)`、`sb.Commands.CloseStdin(ctx, pid)` | 写入文本或字节，随后可关闭标准输入发送 EOF。关闭标准输入要求 envd 至少为 0.5.2。 |
| `sb.Commands.Kill(ctx, pid)` | 终止指定进程。找不到进程时返回 `false, nil`。 |
| `sb.PTY.Create(ctx, size, opts)`、`sb.PTY.Connect(ctx, pid, opts)` | 创建或连接交互终端并返回句柄。尺寸使用 `sandbox.PTYSize{Rows: 24, Cols: 80}`。创建时用 `PTYOptions.Output` 接收终端字节，重新连接时用 `ConnectOptions.Output.PTY`。 |
| `sb.PTY.Resize(ctx, pid, size)`、`sb.PTY.SendStdin(ctx, pid, data)`、`sb.PTY.Kill(ctx, pid)` | 调整终端尺寸、向终端发送字节或关闭进程。 |

实例内的工作目录。传 `nil` 省略，`sandbox.Ptr("")` 提交空字符串，`sandbox.Ptr("/tmp")` 指定目录。该选项适用于 `Commands.Run` 和 `PTY.Create`。

后台命令和终端都返回句柄。`handle.Wait(ctx)` 等待进程结束，`handle.Disconnect()` 断开输出，`handle.Kill(ctx)` 结束进程。断开输出后，进程可以继续运行。

| 操作 | 后台命令 | 交互终端 |
| --- | --- | --- |
| 发送输入 | `handle.SendStdin(ctx, data)`，结束输入用 `handle.CloseStdin(ctx)` | `sb.PTY.SendStdin(ctx, pid, data)`，传入字节。在终端句柄上调用前一列的两个方法会返回错误。 |
| 接收输出 | 启动时用 `CommandOptions.Stdout` 和 `CommandOptions.Stderr`，重新连接时用 `ConnectOptions.Output.Stdout` 和 `ConnectOptions.Output.Stderr`。预设 writer 会在后台开始接收输出，可在调用 `Wait(ctx)` 前写入。 | 创建时用 `PTYOptions.Output`，重新连接时用 `ConnectOptions.Output.PTY`。预设 writer 会在后台接收原始字节。 |

如需在 `Wait` 时才开始处理输出，创建或连接时省略 writer，将它传给 `handle.Wait(ctx, output)`。预设 writer 可能与调用方并发执行，共享缓冲区应在 `Wait` 返回后读取或由调用方同步访问。

命令和终端的 `Timeout` 控制输出连接的总时长，默认 60 秒。启动或重连时，`RequestTimeout` 限制从发出请求到服务确认进程 ID 的等待时间。即使进程一直没有输出，只要按时收到启动确认，后续仍可在 `Timeout` 内读取输出。创建或连接时传入的 `ctx` 需要在整个输出连接期间保持有效，取消它会停止接收输出。

后台命令仍在运行时，可以用同一个 `sb` 调用 `sb.Commands.List(ctx)`，按 `handle.PID` 找到该进程，也可以继续读写实例里的文件。

## 文件与目录

文件的 HTTP 上传、下载或健康查询失败时，用 `errors.As(err, &envdErr)` 取得 `*sandbox.EnvdHTTPError`。从 `StatusCode` 读取 HTTP 状态，从 `Message` 读取响应中的 JSON 字符串 `message` 或正文。空正文得到空字符串。健康查询 `IsRunning` 收到 502 时返回 `false, nil`。

```go
_, err := sb.Files.Read(ctx, "/tmp/report.txt", nil)
if err != nil {
    var envdErr *sandbox.EnvdHTTPError
    if errors.As(err, &envdErr) { fmt.Println(envdErr.StatusCode, envdErr.Message) }
    return err
}
```

`Files.Write` 和 `Files.WriteFiles` 都接受 `WriteOptions.Metadata` 字符串映射。提供非空映射需要 envd 0.6.2 或更高版本，批量写入时同一组元数据用于每个文件。阿里云极速版目前不支持写入文件自定义元数据，使用该服务时可省略此项。[阿里云 E2B 兼容说明](https://help.aliyun.com/zh/agent-sandbox/e2b-compatibility-explanation)

| Go 调用 | 用途和结果 |
| --- | --- |
| `sb.Files.Read(ctx, path, opts)` | 由 `ReadOptions.Format` 选择返回对象的 `Text`、`Bytes`、`Stream` 字段。流读取完成后调用 `Close()` 释放。 |
| `sb.Files.Write(ctx, path, data, opts)` | 向实例内的 `path` 写入文本、字节或已打开的 `io.Reader`，返回 `WriteInfo`。普通字符串会原样写入文件。 |
| `sb.Files.WriteFiles(ctx, files, opts)` | 接受每项有 `Path`、`Data` 的 `[]WriteEntry`，返回 `[]WriteInfo`。multipart 通常整批提交。路径含回车或换行时，整批逐文件上传。逐文件上传时，SDK 依次发送，遇错返回此前成功的回执和这次错误。[分批和错误处理](files.md#fileswritefiles) |
| `sb.Files.List(ctx, path, opts)`、`sb.Files.GetInfo(ctx, path, opts)` | 返回目录条目的 `[]EntryInfo`，或指定路径的单个 `EntryInfo`。深度默认为 1。`Depth: sandbox.Some(uint32(0))` 和 `Depth: sandbox.Null[uint32]()` 均使用协议默认值 0，目录遍历行为由 envd 决定。 |
| `sb.Files.Exists(ctx, path, opts)`、`sb.Files.MakeDir(ctx, path, opts)` | `Exists` 查询路径是否存在。`MakeDir` 递归创建目录。在杭州的 envd 0.6.1 实例上，首次创建返回 `true`、重复创建同一目录返回 `false`。envd 0.5.2 对已有目录也可能返回 `true`。 |
| `sb.Files.Rename(ctx, old, new, opts)`、`sb.Files.Remove(ctx, path, opts)` | 重命名或移动路径，删除文件或目录。 |
| `sb.Files.WatchDir(ctx, path, opts)` | 返回 `*sandbox.WatchHandle`，用 `GetNewEvents(ctx)` 读取事件、`Stop(ctx)` 停止监听。提供 `OnEvent` 时，SDK 按顺序推送事件，`OnExit` 可接收回调错误或正常结束。 |
| `sb.UploadURL(path, opts)`、`sb.DownloadURL(path, opts)` | 返回文件传输 URL。`opts.SignatureExpirationSeconds` 是签名有效秒数。访问受保护实例时，外部程序还要在请求头 `X-Access-Token` 中传实例令牌。使用 `sb.Files` 时 SDK 会自动填写。 |

等待文件时，先注册监听再触发写入，并为等待设置期限。若未及时收到事件，可按目标路径读取文件，确认写入是否已经完成。

对 `Format: sandbox.ReadStreaming` 的下载，`ctx` 的期限限制整次传输，`ReadOptions.StreamIdleTimeout` 限制等待响应头或下一块数据的时间，每收到一块重新计时，指向 0 时关闭此空闲超时。

上传普通文本、字节或本地文件时，可直接调用 `Files.Write`。envd 0.5.7 起支持 `octet-stream` 和 gzip 上传。打开的 `io.Reader` 默认优先使用 `octet-stream`，较早版本会使用未压缩的 `multipart`。下载时 `Gzip=true` 表示接受 gzip 响应，服务仍可能返回未压缩内容。`Gzip=false` 请求未压缩的内容（`identity`）。

上传总时长可通过 `context.WithTimeout` 设置。已配置的 `HTTPClient.Timeout` 也对每个 HTTP 请求生效。`sandbox.WithRequestTimeout` 作用于缓冲文本和字节上传。流式上传遵循调用方 context 的截止时间和 HTTP 客户端时限。

| 上传内容 | 超时如何计算 |
| --- | --- |
| 只传 `string` 或 `[]byte` | 使用 `ctx` 的截止时间。未设置时，每个请求默认 60 秒。 |
| 以 `octet-stream` 批量上传 | 每个文件单独请求。对 `io.Reader` 使用调用方的时限，其他条目按上一行计时。 |
| 以 `multipart` 批量上传 | 同一请求中有一个 `io.Reader` 时，整个请求使用调用方的时限。分笔上传时逐项计算。 |

目录监听支持的选项取决于实例中的 envd 版本。

| `WatchOptions` 字段 | 用途 | 最低 envd 版本 |
| --- | --- | --- |
| `Recursive` | 同时监听子目录 | 0.1.4 |
| `IncludeEntry` | 在事件中返回文件或目录详情 | 0.6.3 |
| `AllowNetworkMounts` | 允许监听网络挂载点 | 0.6.4 |

在 envd 0.6.1 上，后两项会返回 `*sandbox.EnvdVersionError`。更高版本还需地域服务支持相应功能。[阿里云极速版兼容说明](https://help.aliyun.com/zh/agent-sandbox/e2b-compatibility-explanation)

### 将本地二进制文件上传并读回

要把本地文件写入已有实例，用 `os.Open` 打开文件并把流传给 `sb.Files.Write`，上传结束后关闭。下面读取同一个远端文件，最后释放本例创建的文件。`localPath` 是本机文件，内容为字节 `{'G', 'o', 0, 255, '\r', '\n'}`；`remote` 是实例内可写路径。

```go
source, err := os.Open(localPath)
if err != nil { return err }
_, err = sb.Files.Write(ctx, remote, source, nil)
source.Close()
if err != nil { return err }
data, err := sb.Files.Read(ctx, remote, &sandbox.ReadOptions{Format: sandbox.ReadBinary})
if err != nil { return err }
fmt.Printf("%x\n", data.Bytes)
if exists, err := sb.Files.Exists(ctx, remote, nil); err == nil && exists {
    _ = sb.Files.Remove(ctx, remote, nil)
}
```

**读回的字节（十六进制）**

```text
476f00ff0d0a
```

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

访问真实实例时，使用该实例的非空 envd 令牌。若只需生成可供外部请求的文件 URL，可直接调用实例的下载或上传 URL 方法。访问受保护实例的文件时，请求还需携带该实例的 `X-Access-Token`。[sb.DownloadURL](sandbox.md#downloadurl) · [sb.UploadURL](sandbox.md#uploadurl)

## 手动指定实例地址

选择私网实例网关时，业务端口和 MCP 只使用已确认的私网域名。设置 `DataConnection.URL`、`DataConnection.DirectURL` 或 `SandboxURL` 只影响对应的命令和文件地址。即使回执中有公网域名，`GetHost` 和 `GetMCPURL` 也不会据此生成公网地址。自定义控制地址可带端口，例如 `https://api.example.com:8443`。控制端口不决定实例数据地址。若回执无法确定实例路由，请显式填写数据地址。

创建或重连时，若只需生成上传或下载链接，可以单独指定实例专属的 `DataConnection.DirectURL`。SDK 用回执里的 envd 版本及相应凭据在本地签名，无需连接实例。运行命令和直接读写文件仍需 envd 请求地址。共享网关 `https://sandbox.<地域>.e2b.fc.aliyuncs.com` 依赖请求头定位实例，生成链接时请另填实例专属地址。

已有 `sb.Result` 时，可以用回执和实例的 `Version` 在本地构造句柄。只需签名时，传入外部程序能访问的实例专属地址即可。

```go
signer, err := client.Sandbox.FromConnection(sb.Result, sandbox.DataConnection{
    Version: envdVersion, DirectURL: fileOrigin,
})
if err != nil { return err }
link, err := signer.DownloadURL("/work/report.csv", nil)
if err != nil { return err }
fmt.Println("已生成下载链接", link != "")
```

如果使用自定义网关，请向服务提供方获取该实例的 envd 地址和版本。回执含实例 ID 和访问令牌时，即使没有 `Domain`，也可以用 `URL` 检查健康状态、运行命令、操作终端和读写文件。若未配置任何实例地址，句柄仍可读取回执，调用需要地址的方法时会返回 `sandbox.ErrDataUnavailable`。

```go
data, err := client.Sandbox.FromConnection(sb.Result, sandbox.DataConnection{
    URL: envdURL, Version: envdVersion, DirectURL: fileOrigin,
})
if err != nil { return err }
result, err := data.Commands.Run(ctx, "pwd", nil)
if err != nil { return err }
fmt.Print(result.Stdout)
```

手动构造句柄时，`GetHost(port)` 需要已确认的实例域名。用 HTTPS 实例地址核对回执时，省略端口和显式写 `:443` 等价。其他端口须两边一致。例如回执的 `Domain` 为 `customer.test:8443`，实例地址为 `https://49983-<实例ID>.customer.test:8443`，则 `GetHost(8080)` 返回 `8080-<实例ID>.customer.test:8443`。若只有一边写了 `:8443`，仍可使用指定地址发送 envd 请求或生成文件链接，但无法据此推导业务端口和 MCP 地址。

`Version` 必填。从回执手动构造的句柄只使用其中已确认的 Team ID。回执含实例凭据，请在可信环境内传递。手动连接只使用已有的实例，需释放自己创建的实例时，调用 `sb.Kill(ctx)`。


`sandbox.FileContent.FromPath(path)` 和 `FromBase64(value)` 省略第二个参数或传 `nil` 时返回 `[]byte`。指定文本编码（如 `"utf-8"`、`"utf-7"` 或 `"cp1252"`）或传入实现 `golang.org/x/text/encoding.Encoding` 的解码器时返回 `string`，保留换行。`sandbox.FileContent.Open(path)` 返回由调用方关闭的文件流。

<a id="打印模板构建日志"></a>模板构建过程中的镜像拉取和构建步骤可在[模板构建日志](template.md#打印模板构建日志)中查看。
