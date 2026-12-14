# 配置连接和 HTTP 客户端

## 设置客户端默认值和单次覆盖

`client.WithOptions` 返回独立客户端。以下查询的所有分页使用 8 秒超时和追踪头，原客户端保持 20 秒。需要只改一页时，可通过 `NextPage` 的 context 限制期限，或传入该页的请求头。

```go
client, err := sandbox.NewClient(sandbox.Config{
    Endpoint: os.Getenv("SANDBOX_ENDPOINT"), RequestTimeout: sandbox.Ptr(20*time.Second),
})
if err != nil { return err }
query, err := client.WithOptions(sandbox.CallOptions{
    RequestTimeout: sandbox.Ptr(8*time.Second), Retries: sandbox.Ptr(0),
    APIHeaders: http.Header{"X-Trace-Id": {"my-list"}},
})
if err != nil { return err }
page, err := query.Team.List(ctx, sandbox.ListTeamsRequest{MaxResults: sandbox.Ptr(int32(10))})
for err == nil {
    fmt.Println(page.ResponseMetadata.RequestID, len(page.Teams))
    page, err = page.NextPage(ctx)
}
if !errors.Is(err, io.EOF) { return err }
```

`CallOptions` 支持 `APIURL`、`Credential`、`RequestTimeout`、`APIHeaders`、`Proxy`、`Retries`、`Debug`、`Logger` 和 `SandboxURL`。方法上的参数优先于派生客户端，派生客户端优先于原客户端。请求头按名称合并。要绕过系统代理可传 `Proxy: sandbox.Ptr("")`。修改代理需要 SDK 默认传输或可配置的 `*http.Transport`。

已有实例可用 `view, err := sb.WithOptions(sandbox.CallOptions{Debug: sandbox.Ptr(true)})` 取得同一实例的句柄。检查 `err` 后即可访问 `view.GetInfo(ctx)` 或 `view.Files`。实例数据请求默认使用创建或重连时的配置。传 `SandboxURL: sandbox.Ptr("")` 清除自定义数据地址时，SDK 将按原回执重新选择可确认的实例地址。原句柄不受影响。

更换 POP 地址时，在 `client.WithOptions` 中同时提供 `APIURL` 和新地址的 `Credential`。更换地址或身份后请重新指定需要的请求头和自定义数据地址。对已连接的实例更换 RAM 凭据，只影响后续管理请求。实例地址和实例令牌仍来自原连接。如需更换地域或刷新令牌，请在对应客户端按 ID 连接。

`Config.Debug` 可启用客户端 HTTP 诊断。给指标接口传入 `GetMetricsOptions.APIParams.Debug: sandbox.Ptr(true)` 时，直接返回空样本。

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
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{})
if err != nil { return err }
for _, team := range page.Teams {
    if team.Name != nil { fmt.Println(*team.Name) }
}
```

`NewAPIClient(cfg, opts...)` 接受一个连接配置和一份可选的 `APIClientOptions`，其中可设置 `Transport`、`Headers`、`Cookies`、`Timeout`、`FollowRedirects`。自定义 TLS 使用 `http.Transport` 的 TLS 配置。直接使用 HTTP 客户端时可以启用同源重定向。SDK 的签名请求保留服务的原始 HTTP 状态。绑定时 `APIURL` 的协议、主机和端口须匹配 POP 地址或 SDK 根据标准公网 POP 地址推导的实例指标入口。

| 方法 | 输入和结果 |
| --- | --- |
| `api.GetHTTPClient()` | 返回底层 `*http.Client`，可供多个 goroutine 并发使用。 |
| `api.SetHTTPClient(client)` | 接受 `*http.Client` 并返回 `api`。同步及并发控制请求均可使用它。应用负责清理由自己提供的连接池。 |
| `api.WithHeaders(headers)` | 接受 `http.Header`，返回 `(*APIClient, error)`。派生配置覆盖同名业务头，认证和签名头由 SDK 填写。 |
| `api.WithCookies(cookies)` | 接受 `map[string]string`，返回附加这些 Cookie 的独立连接配置和错误。 |
| `api.WithTimeout(timeout)` | 接受 `HTTPTimeout`，返回新配置和错误。`Connect`、`Read`、`Write`、`Pool` 各自使用 `*time.Duration`，省略的阶段不设时限。调用上的 `WithRequestTimeout` 优先。 |

标准 HTTP 传输提供连接池等待、拨号、写请求与读取响应的阶段通知。自定义 `RoundTripper` 自行管理连接时，分阶段超时取决于该传输上报的 `net/http/httptrace` 事件和对 context 取消的支持。

同源的 `client.Sandbox.GetMetrics` 与实例的 `GetMetrics` 使用此 HTTP 客户端的请求头、Cookie 和超时。按次传入的 `RequestTimeout` 可覆盖超时。显式 `Proxy` 使用指定代理。查询另一个端点时请传入该端点的 Team API Key，原端点的客户端和 Cookie 仅用于原端点。

### 配置代理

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

对于 HTTPS 目标，HTTP 代理在 CONNECT 握手收到代理认证和请求头，业务端在隧道内收到自己的请求头。对于明文 HTTP，合规的转发代理会移除代理专属头。源请求与代理配置有同名普通头时，源请求的值会送达业务端。这也适用于指标查询。SOCKS5/SOCKS5H 使用协议自身的用户名密码认证，握手没有 HTTP 请求头。构造 `APIClient` 时，显式传入的 `Transport` 使用自身的路由和代理配置；省略它时由 SDK 按 `Proxy` 建立连接池。单次 `GetMetrics` 明确传入 `Proxy` 时，可以改用该代理，并复用可配置的 `*http.Transport` 的源站 TLS 设置。可以使用 `api.GetHTTPClient().CloseIdleConnections()` 回收 SDK 创建的代理池中的空闲连接。借入连接池的派生视图由原所有者回收连接。

## 读取实例的连接配置

用 `cfg, err := sb.ConnectionConfig()` 读取当前 envd 连接。用 `cfg.GetSandboxURL(sb.SandboxID, sb.SandboxDomain())` 取命令和文件请求地址，用 `cfg.GetSandboxDirectURL(sb.SandboxID, sb.SandboxDomain())` 取文件直连地址。直连地址缺失时返回空字符串。用 `cfg.GetRequestTimeout(nil)` 取请求时限。保护实例的 `cfg.SandboxHeaders()` 含该实例的 envd 令牌，仅用于该实例的 envd 地址。每次读取得到独立快照，重新连接后再次读取即可看到新配置。实例尚缺少数据连接时返回 `ErrDataUnavailable`。

## E2B 配置方法

| 方法 | 输入和结果 |
| --- | --- |
| `cfg.GetAPIParams(opts)` | `APIParams` 可覆盖 `RequestTimeout`、`Retries`、`Headers`、`APIHeaders`、`APIKey`、`ValidateAPIKey`、`Domain`、`APIURL`、`Debug`、`Proxy`、`SandboxURL`。返回 `ResolvedAPIParams`，其中 `Headers` 合并两组头，同名时优先 `APIHeaders`，另含构造时传入的 `Logger`。`ValidateAPIKey` 保留上游的空操作语义。 |
| `cfg.GetRequestTimeout(override)` | 返回 `*time.Duration`。传 `nil` 沿用配置，初始默认 60 秒，显式传零返回 `nil`。 |
| `cfg.GetHost(sandboxID, sandboxDomain, port)` | 返回实例端口主机名。调试模式返回 `localhost:port`。 |
| `cfg.GetSandboxURL(sandboxID, sandboxDomain)` | 返回 envd 请求地址，显式 `SandboxURL` 优先。 |
| `cfg.GetSandboxDirectURL(sandboxID, sandboxDomain)` | 独立配置优先使用显式 `SandboxURL`。未指定时，用 `ConnectionConfigOptions.EnvdPort`（默认 49983）生成 `https://<端口>-<实例ID>.<域名>`，调试模式下为 `http://localhost:<端口>`。实例绑定的配置返回实际文件直连地址，仅有共享网关时可为空。 |
| `sandbox.SetIntegration(integration)` | 接受 `*string`，设置自动生成的 `User-Agent` 的集成名，传 `nil` 清除。 |
| `volume.GetAPIParams(opts)` | 用 `NewVolumeConnectionConfig(VolumeAPIParams{...})` 构造。返回 `ResolvedVolumeAPIParams`，含 `Domain`、`Debug`、`Token`、`APIURL`、`RequestTimeout`、`Headers`、`Proxy`、`Logger`，八项均可单次覆盖。 |
| `volume.GetRequestTimeout(override)` | 返回卷连接的 `*time.Duration`，传零返回 `nil`。 |

普通连接的 `ConnectionConfigOptions` 还可设置 `ExtraSandboxHeaders` 和 `Logger`。省略地址、域名或调试设置时沿用 E2B 的环境变量和默认值，在极速版使用时请明确选择地域。卷连接辅助方法可单独用于计算本地配置。极速版通过 POP 管理卷，在沙箱内通过挂载点读取文件。
