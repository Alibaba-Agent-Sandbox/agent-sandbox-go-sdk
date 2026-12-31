# 配置连接和 HTTP 客户端

## 设置客户端默认值和单次覆盖

为整个客户端设置默认值时，传入 `sandbox.Config`。需要临时更改时，用 `client.WithOptions` 取得独立客户端，再调用同样的方法。多个 goroutine 可以共用原客户端和派生客户端。下例用 `teamID` 指定 Team，查询模板需要 `sandbox:ListTemplates` 权限。列表及后续各页使用同一个跟踪头和 8 秒超时，原客户端继续使用 20 秒。

```go
client, err := sandbox.NewClient(sandbox.Config{
    APIURL: "https://sandbox.cn-hangzhou.aliyuncs.com",
    RequestTimeout: sandbox.Ptr(20*time.Second),
    Retries: sandbox.Ptr(2),
})
if err != nil { return err }
query, err := client.WithOptions(sandbox.CallOptions{
    APIHeaders: http.Header{"X-Trace-Id": {"my-list"}},
    RequestTimeout: sandbox.Ptr(8*time.Second),
})
if err != nil { return err }
page, err := query.Template.List(ctx, sandbox.ListTemplatesRequest{TeamID: teamID, MaxResults: sandbox.Ptr(int32(10))})
for err == nil {
    fmt.Println(page.ResponseMetadata.RequestID, len(page.Templates))
    page, err = page.NextPage(ctx)
}
if !errors.Is(err, io.EOF) { return err }
```

方法已有的单次选项优先于派生客户端，派生客户端优先于构造配置。已有实例可用 `scoped, err := sb.WithOptions(sandbox.CallOptions{Debug: sandbox.Ptr(true)})`，再调用 `scoped.GetInfo(ctx)` 或 `scoped.Files`。公开的请求 ID 可通过返回值的 `ResponseMetadata.RequestID` 读取。

| 需要调整的设置 | 在 `CallOptions` 中填写 |
| --- | --- |
| POP 地址 | `APIURL` 为地域 POP 地址。切换地域时提供目标的 `Credential`，或仅提供新地域的 `APIKey` 和 `APIKeyTeamID` 以使用对应的实例网关。标准公网 POP 可确定默认网关。仅在同一官方地域切换 POP 公私网地址时，保留已选的实例网关。 |
| Sandbox 网关 | `SandboxEndpoint` 为完整网关地址，或用 `Domain` 指定基础域名。显式切换网关时提供目标网关的 `APIKey` 和 `APIKeyTeamID`。切换同地域官方网关时，也可用该地域的 RAM 凭据读取 Team 已有的 Key。 |
| 认证 | `Credential` 使用 RAM 签名，Team Key 通过 `APIKey` 和 `APIKeyTeamID` 提供。只向派生客户端提供 Key 和 Team 时，该客户端只使用这把 Key。若还需调用原生 POP，请同时提供 `Credential`，或另取使用 RAM 的客户端。Team Key 适用的操作见[凭据配置](configuration.md#配置-team-api-key)。更换端点或身份时重新填写所需的自定义请求头。已有实例切换地域或 Team 时，使用新客户端按实例 ID 重新连接。 |
| 超时和附加请求头 | `RequestTimeout` 使用 `*time.Duration`，指向 0 可关闭 SDK 超时，调用的 context 仍可取消。`APIHeaders` 按头名覆盖，认证、签名等专用头由 SDK 设置。一次创建的键可通过 `CreateSandboxRequest.IdempotencyKey` 设置。 |
| 代理 | `Proxy: sandbox.Ptr("http://proxy.example:8080")` 设置 HTTP 代理，也支持 HTTPS、SOCKS5、SOCKS5H。传 `sandbox.Ptr("")` 可跳过已配置的代理和环境代理。注入同源 `APIClient` 后，创建或连接时提供的 `Connection.Proxy` 也用于本次控制请求。要在 Go 传输层调整代理，使用 SDK 内置传输或可配置的 `*http.Transport`。 |
| 日志 | `Debug: sandbox.Ptr(true)` 记录 POP、实例网关和 envd 的方法、主机名、状态码，`Logger` 可指定日志器。传 `sandbox.Ptr(false)` 关闭强制诊断。指标方法自己的 `GetMetricsOptions.Debug` 保留 E2B 行为，值为 true 时直接返回空样本。 |
| 重试 | `Retries: sandbox.Ptr(2)` 允许一次原始 GET 或实例 Connect，加上最多两次限流重试。服务需返回 429 和非负整数秒的 `Retry-After`，等待不得超过本次期限。指向 0 关闭此类重试。创建、更新、删除，以及 envd 命令和上传等写操作只提交一次。 |

`Config.Retries` 省略时沿用各方法的默认策略。用 `sandbox.Config{Retries: sandbox.Ptr(0)}` 关闭重试，单次覆盖用 `CallOptions.Retries`。已有程序把 `Retries: 2` 改写为 `Retries: sandbox.Ptr(2)`。

`Config.SandboxURL` 可以为多个实例设置共用的 envd 请求和直连地址。向注入的 `APIClient` 显式配置 `APIParams.SandboxURL` 时，根客户端也可继承它。`client.WithOptions(sandbox.CallOptions{SandboxURL: &origin})` 为派生客户端换址（指向空字符串恢复自动路由）。单个实例可在创建或连接时用 `DataConnection.URL` 覆盖请求地址，用 `DirectURL` 单独覆盖文件直连地址。切换控制地址、Team Key 或 RAM 身份后，派生客户端按新实例回执选取路由。要在新身份下使用自定义数据地址，请在同次 `WithOptions` 中显式设置 `SandboxURL`。已经连接的实例可用 `view, err := sb.WithOptions(sandbox.CallOptions{SandboxURL: sandbox.Ptr(url)})` 直接从新地址访问同一个实例。传 `sandbox.Ptr("")` 会在新视图上同时清除请求地址和直连地址。无法从实例回包确定可信地址时，数据连接不可用。原实例的配置保持不变。

## 自定义 HTTP 客户端

用 `ConnectionConfig` 计算 E2B 连接参数，用 `APIClient` 给一个控制端点设置 HTTP 客户端。将它传给 `NewClient` 后，同源 POP 请求使用 SDK 配置的 RAM 凭据签名。实例内的命令、文件、终端使用该实例自己的连接与令牌。

```go
endpoint := "https://sandbox.cn-hangzhou.aliyuncs.com"
cfg, err := sandbox.NewConnectionConfig(sandbox.ConnectionConfigOptions{
    APIParams: sandbox.APIParams{APIURL: &endpoint},
})
if err != nil { return err }
api, err := sandbox.NewAPIClient(cfg, sandbox.APIClientOptions{
    Headers: http.Header{"X-Trace-Id": {"example-1"}},
    Cookies: map[string]string{"language": "zh"},
    Timeout: &sandbox.HTTPTimeout{Connect: sandbox.Ptr(5*time.Second), Read: sandbox.Ptr(20*time.Second)},
})
if err != nil { return err }
client, err := sandbox.NewClient(sandbox.Config{Endpoint: endpoint, APIClient: api})
if err != nil { return err }
page, err := client.Template.List(ctx, sandbox.ListTemplatesRequest{TeamID: teamID})
if err != nil { return err }
for _, template := range page.Templates {
    if template.Name != nil { fmt.Println(*template.Name) }
}
```

`NewAPIClient(cfg, opts...)` 接受一个连接配置和一份可选的 `APIClientOptions`，其中可设置 `Transport`、`Headers`、`Cookies`、`Timeout`、`FollowRedirects`。自定义 TLS 使用 `http.Transport` 的 TLS 配置。直接使用 HTTP 客户端时可以启用同源重定向。SDK 的签名请求保留服务的原始 HTTP 状态。绑定时 APIURL 的协议、主机和端口须匹配选定的控制端点。

用 `NewAPIClient` 的 `Headers` 设置 `Content-Type` 后，直接使用 `GetHTTPClient()` 发请求时会带上它，单个 HTTP 请求可另行设置。调用 SDK 的 POP 方法时，SDK 按请求体设置内容类型并签名。

| 方法 | 输入和结果 |
| --- | --- |
| `api.GetHTTPClient()` | 返回底层 `*http.Client`，可供多个 goroutine 并发使用。 |
| `api.SetHTTPClient(client)` | 接受 `*http.Client` 并返回 `api`。同步及并发控制请求均可使用它。应用负责清理由自己提供的连接池。 |
| `api.WithHeaders(headers)` | 接受 `http.Header`，返回 `(*APIClient, error)`。派生配置覆盖同名业务头，认证和签名头由 SDK 填写。 |
| `api.WithCookies(cookies)` | 接受 `map[string]string`，返回附加这些 Cookie 的独立连接配置和错误。使用 SDK 管理的 Cookie 时，派生配置保留派生当时的值。若用 `SetHTTPClient` 注入带自定义 CookieJar 的客户端，派生配置继续从这个 Jar 读取匹配请求地址的 Cookie。 |
| `api.WithTimeout(timeout)` | 接受 `HTTPTimeout`，返回新配置和错误。`Connect`、`Read`、`Write`、`Pool` 各自使用 `*time.Duration`，省略的阶段不设时限。调用上的 `WithRequestTimeout` 优先。 |

标准 HTTP 传输提供连接池等待、拨号、写请求与读取响应的阶段通知。自定义 `RoundTripper` 自行管理连接时，分阶段超时取决于该传输上报的 `net/http/httptrace` 事件和对 context 取消的支持。

### 实例指标

同源的 `client.Sandbox.GetMetrics` 与实例的 `GetMetrics` 使用此 HTTP 客户端的请求头、Cookie 和超时。按次传入的 `RequestTimeout` 可覆盖超时。显式 `Proxy` 使用指定代理。查询另一个端点时请传入该端点的 Team API Key，原端点的客户端和 Cookie 仅用于原端点。

已有实例可以直接调用 `sb.GetMetrics(ctx, nil)`。同一地域网关下，若未配置可用的 Team Key，SDK 可以用 RAM 凭据读取这个实例所属 Team 可读取明文的现有有效 Key，需有 `sandbox:ListApiKeys` 和 `sandbox:DescribeApiKey` 权限。未查到可用 Key 时返回错误。仅按实例 ID 查询时，请显式提供指标端点对应的 Key。沿用 `E2B_API_KEY` 时，`E2B_API_URL` 或 `E2B_DOMAIN` 必须对应已选网关。

### 配置代理

在 `NewAPIClient` 使用的 `APIParams` 中设置 `Proxy: sandbox.ProxyURL("")` 可忽略环境代理并直连，仍使用配置的证书验证服务端。省略代理设置时沿用默认网络配置。

`APIParams.Proxy` 和 `VolumeAPIParams.Proxy` 使用 `*ProxyConfig`。普通地址可以写成 `sandbox.ProxyURL("http://proxy.example:8080")`。需要独立认证和请求头时可同时指定 `URL`、`Auth` 和 `Headers`。将 `Proxy` 填入 `GetMetricsOptions.APIParams` 可以为一次查询选择代理。

```go
proxy := &sandbox.ProxyConfig{
    URL: "http://proxy.example:8080",
    Auth: url.UserPassword(os.Getenv("PROXY_USER"), os.Getenv("PROXY_PASSWORD")),
    Headers: http.Header{"X-Proxy-Route": {"metrics"}},
}
config, err := sandbox.NewConnectionConfig(sandbox.ConnectionConfigOptions{
    APIParams: sandbox.APIParams{Proxy: proxy},
})
```

对于 HTTPS 目标，HTTP 代理在 CONNECT 握手收到代理认证和请求头，业务端在隧道内收到自己的请求头。对于明文 HTTP，合规的转发代理会移除代理专属头。源请求与代理配置有同名普通头时，源请求的值会送达业务端。这也适用于指标查询，修正了 E2B 2.51.0 指标传输可能用代理值覆盖源值的行为。SOCKS5/SOCKS5H 使用协议自身的用户名密码认证，握手没有 HTTP 请求头。构造 `APIClient` 时，显式传入的 `Transport` 使用自身的路由和代理配置；省略它时由 SDK 按 `Proxy` 建立连接池。单次 `GetMetrics` 明确传入 `Proxy` 时，可以改用该代理，并复用可配置的 `*http.Transport` 的源站 TLS 设置。可以使用 `api.GetHTTPClient().CloseIdleConnections()` 回收 SDK 创建的代理池中的空闲连接。借入连接池的派生视图由原所有者回收连接。

## 读取实例的连接配置

用 `cfg, err := sb.ConnectionConfig()` 读取当前 envd 连接。用 `cfg.GetSandboxURL(sb.SandboxID, sb.SandboxDomain())` 取命令和文件请求地址，用 `cfg.GetSandboxDirectURL(sb.SandboxID, sb.SandboxDomain())` 取文件直连地址。直连地址缺失时返回空字符串。用 `cfg.GetRequestTimeout(nil)` 取请求时限。保护实例的 `cfg.SandboxHeaders()` 含该实例的 envd 令牌，仅用于该实例的 envd 地址。每次读取得到独立快照，重新连接后再次读取即可看到新配置。实例尚缺少数据连接时返回 `ErrDataUnavailable`。

## E2B 配置方法

| 方法 | 输入和结果 |
| --- | --- |
| `cfg.GetAPIParams(opts)` | `APIParams` 可覆盖 `RequestTimeout`、`Retries`、`Headers`、`APIHeaders`、`APIKey`、`ValidateAPIKey`、`Domain`、`APIURL`、`Debug`、`Proxy`、`SandboxURL`。返回 `ResolvedAPIParams`，其中 `Headers` 合并两组头，同名时优先 `APIHeaders`，另含构造时传入的 `Logger`。`ValidateAPIKey` 保留上游的空操作语义。 |
| `cfg.GetRequestTimeout(override)` | 返回 `*time.Duration`。传 `nil` 沿用配置，初始默认 60 秒，显式传零返回 `nil`。 |
| `cfg.GetHost(sandboxID, sandboxDomain, port)` | 返回实例端口主机名。调试模式返回 `localhost:port`。 |
| `cfg.GetSandboxURL(sandboxID, sandboxDomain)` | 返回 envd 请求地址。显式 `SandboxURL` 优先。极速版默认按实例 ID 和域名生成直连地址。 |
| `cfg.GetSandboxDirectURL(sandboxID, sandboxDomain)` | 返回直连 envd 地址。`ConnectionConfigOptions.EnvdPort` 指定生成地址的端口，默认 49983。普通模式生成 `https://<端口>-<实例ID>.<域名>`，调试模式生成 `http://localhost:<端口>`。显式 `SandboxURL` 优先。 |
| `sandbox.SetIntegration(integration)` | 接受 `*string`，设置自动生成的 `User-Agent` 的集成名，传 `nil` 清除。 |
| `volume.GetAPIParams(opts)` | 用 `NewVolumeConnectionConfig(VolumeAPIParams{...})` 构造。返回 `ResolvedVolumeAPIParams`，含 `Domain`、`Debug`、`Token`、`APIURL`、`RequestTimeout`、`Headers`、`Proxy`、`Logger`，八项均可单次覆盖。 |
| `volume.GetRequestTimeout(override)` | 返回卷连接的 `*time.Duration`，传零返回 `nil`。 |

普通连接的 `ConnectionConfigOptions` 还可设置 `ExtraSandboxHeaders` 和 `Logger`。省略地址、域名或调试设置时沿用 E2B 的环境变量和默认值，在极速版使用时请明确选择地域。卷连接辅助方法可单独用于计算本地配置。极速版通过 POP 管理卷，在沙箱内通过挂载点读取文件。
