# 创建、连接和释放沙箱

用就绪模板的 ID 创建沙箱后，保存返回的实例 ID，其他进程可以用它连接同一个沙箱。用完后调用实例的终止方法释放计算资源。[选择模板](template.md) · [暂停、恢复与终止状态](#sandbox-状态)

[配置凭据](configuration.md) · [创建超时后找回实例](#创建超时或断连后查找实例) · [读取请求 ID](control.md#读取请求-id-和公共响应信息)

**创建、重连、结束实例**　[`Create`](#sandboxcreate)、[`Connect`](#sandboxconnect)、[`Pause`](#sandboxpause)、[`Kill`](#sandboxkill)

**检索实例和更改配置**　[`List`](#sandboxlist)、[`GetInfo`](#sandboxgetinfo)、[`Update`](#sandboxupdate)、[`AppendMounts`](#sandboxappendmounts)、[`AllocateL4Endpoint`](#sandboxallocatel4endpoint)

**健康和访问地址**　[`IsRunning`](#isrunning)、[`GetHost`](#gethost)、[`UploadURL`](#uploadurl)、[`DownloadURL`](#downloadurl)

**MCP 与实例指标**　[`GetMCPURL`](#sbgetmcpurl)、[`GetMCPToken`](#sbgetmcptoken)、[`GetMetrics`](#sbgetmetrics)

## 创建实例、运行命令与清理

运行前，设置目标 Team 的 ID（`SANDBOX_TEAM_ID`）和该 Team 中已就绪的 Linux 模板 ID（`SANDBOX_TEMPLATE_ID`）。在 [Agent Sandbox 控制台](https://console.aliyun.com/sandbox)选择对应地域和 Team，复制 Team ID，也可以向管理员索取。已有这个 Team 的 API Key 时，通过运行环境设置 `SANDBOX_API_KEY`。

本例按模板 ID 启动并省略 CPU 和内存，不需要模板读取权限。仅配置 RAM 时，在 Team 中查找已有 Key 需要 `sandbox:ListApiKeys` 和 `sandbox:DescribeApiKey`。SDK 会尝试使用唯一有效且能读取完整值的 Key。找不到、找到多个或只能读到掩码时，请配置所选的 Key。[配置 Team API Key](configuration.md)

```go
teamID := os.Getenv("SANDBOX_TEAM_ID")
config := sandbox.Config{Endpoint: "sandbox.cn-hangzhou.aliyuncs.com"}
if key := os.Getenv("SANDBOX_API_KEY"); key != "" {
    config.APIKey = key
    config.APIKeyTeamID = teamID
}
client, err := sandbox.NewClient(config)
if err != nil { return err }
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, TemplateID: sandbox.Ptr(os.Getenv("SANDBOX_TEMPLATE_ID")),
    Timeout: sandbox.Ptr(int32(120)),
})
if err != nil { return err }
defer func() {
    cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    if _, err := sb.Kill(cleanup); err != nil {
        fmt.Fprintln(os.Stderr, "请核对实例是否已释放", sb.SandboxID, err)
    }
}()
result, err := sb.Commands.Run(ctx, "printf ready", nil)
if err != nil { return err }
fmt.Println(sb.SandboxID)
fmt.Print(result.Stdout)
```

程序打印实例 ID 和 `ready`，最后释放实例。使用标准地域地址时，`Create` 和 `Connect` 返回的实例可以直接执行命令、读写文件和使用终端。[命令、终端和文件](data.md)

支持完整暂停的实例可以用 `sb.Pause(ctx, nil)` 暂停，用 `client.Sandbox.Connect` 恢复。恢复后可以继续读取原来的文件。[Sandbox 状态](#sandbox-状态)

要用同一个镜像准备多个 CPU 和内存组合，可以在创建模板时设置默认规格，并在启动实例时选档。[创建多规格模板](template.md#用同一个模板启动不同规格的实例)

## Sandbox

### Sandbox.Create

**入参**

用 `TemplateID`、`TemplateName`、`SnapshotID`、`SnapshotName` 中的一项选择启动来源。省略规格时，传 `TemplateID` 按填写的 ID 直接启动；传 `TemplateName` 先按原名（`templateName`）提交给实例网关，网关返回 HTTP 404 时再按受管多规格模板名称查找默认档并启动。

`CPU` 和 `MemorySize` 用来选择已有的云模板。例如，指定 `CPU: sandbox.Ptr(0.5), MemorySize: sandbox.Ptr(int32(2048))` 时，SDK 会查找两项都匹配的模板，用该模板的真实 ID 启动实例。找不到匹配规格时不会创建实例。要设置新规格，请先[创建模板](template.md#templatecreate)。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Connection` | `*DataConnection` | 非必填 | 本次调用及返回的实例句柄使用的连接设置。省略时沿用客户端设置 |
| `Connection.URL` | `string` | 非必填 | 实例的 envd 地址，供命令、文件和健康检查等请求使用 |
| `Connection.DirectURL` | `string` | 非必填 | 生成文件上传和下载链接使用的直连地址，须能从使用链接的一端访问 |
| `Connection.Version` | `string` | 非必填 | 实例运行的 envd 版本。回执包含版本时，显式填写的版本应与回执一致 |
| `Connection.RequestTimeout` | `*time.Duration` | 非必填 | 本次控制请求及新句柄的请求超时。指向零值时关闭 SDK 超时，仍可通过 context 取消 |
| `Connection.APIHeaders` | `http.Header` | 非必填 | 控制请求的附加 HTTP 头。同名字段覆盖客户端设置，认证和签名头由 SDK 生成 |
| `Connection.Proxy` | `string` | 非必填 | 本次控制请求及新句柄的代理 URL，例如 `http://proxy.example:8080` |
| `Connection.Logger` | `*slog.Logger` | 非必填 | 记录本次控制请求及新句柄的请求日志 |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `*string` | 非必填 | 模板 ID。选规格需 sandbox:GetTemplate。用默认档 ID 启动默认档只查该 ID。需要查其他档时还需 sandbox:ListTemplates。省略规格也可传当前 Team 可用的模板别名 |
| `TemplateName` | `*string` | 非必填 | 模板名称、`名称:构建标签` 或服务支持的镜像名称，按 `templateName` 提交。省略规格时，网关返回 404 后才用 `sandbox:ListTemplates` 查找受管多规格默认档（带 `IdempotencyKey` 且配置 RAM 时前置单次查找）；选规格或列表缺少规格时分别需要 `sandbox:ListTemplates` 和 `sandbox:GetTemplate` |
| `SnapshotID` | `*string` | 非必填 | 快照 ID，按原值提交，由实例服务解析 |
| `SnapshotName` | `*string` | 非必填 | 快照限定名，使用 `TeamName/name[:tag]` |
| `IdempotencyKey` | `*string` | 非必填 | 本次创建的 `Idempotency-Key` 请求头。`nil` 不发送，显式空字符串会在发请求前被拒绝。见[幂等重试](#使用幂等键安全重试创建) |
| `Timeout` | `*int32` | 非必填 | 实例运行时限，单位秒。服务决定有效范围和省略时的行为 |
| `OnTimeout` | `*string` | 非必填 | 到期动作。`"kill"` 终止，`"pause"` 请求完整暂停，`"pause_filesystem"` 请求只保留文件系统。省略时由服务采用默认值 |
| `AutoPauseMemory` | `*bool` | 非必填 | 本次超时暂停是否保留内存。true、false 按原值提交，省略交由服务。`OnTimeout="pause_filesystem"` 自带 false，与显式 true 冲突 |
| `AutoResume` | `*bool` | 非必填 | 显式传值会作为网关的 `autoResume.enabled` 提交。杭州创建时设为 true 并省略 OnTimeout，或配合 OnTimeout="kill"，均收到带请求 ID 的 400。需要自动恢复时可搭配 OnTimeout="pause" |
| `Metadata` | `map[string]string` | 非必填 | 字符串键值对。仅当需要发送 JSON null 时，省略映射并设置 `NullFields.Metadata`。可传现网的 `fc.sandbox.storage.*` 挂载配置、`fc.sandbox.auth.role`、`layerTemplateMounts` 等值。选档不会向元数据添加字段。结构化参数和元数据写入同一键时，以结构化参数为准，例如 `SandboxID` 优先于 `Metadata["fc.sandbox.id"]`。其他键按原值提交 |
| `Secure` | `*bool` | 非必填 | 是否要求 envd 实例令牌。默认 true，业务端口的访问由网络策略控制 |
| `LayerTemplateMounts` | `[]LayerTemplateMount` | 非必填 | 要挂载的 Layer 模板。同时传入 `Metadata["layerTemplateMounts"]` 时，以该结构化配置为准 |
| `LayerTemplateMounts[].MountDir` | `string` | 必填 | 实例内的挂载目录 |
| `LayerTemplateMounts[].LayerTemplates` | `[]LayerTemplateRef` | 必填 | 挂载到该目录的 Layer 模板列表 |
| `LayerTemplateMounts[].LayerTemplates[].LayerTemplateID` | `string` | 必填 | Layer 模板的 ID |
| `MCP` | `map[string]any` | 非必填 | 发给实例创建接口的 MCP JSON 对象。保留嵌套键、值和显式空对象；配置服务的运行由所选模板承接 |
| `EnvVars` | `map[string]string` | 非必填 | 实例环境变量。仅当需要发送 JSON null 时，省略映射并设置 `NullFields.EnvVars` |
| `Network` | `*SandboxNetworkCreate` | 非必填 | 网络策略。仅当需要发送 JSON null 时，省略配置并设置 `NullFields.Network`。AllowPublicTraffic 设为 false 时，访问业务端口需要令牌 |
| `Network.AllowInternetAccess` | `*bool` | 非必填 | 默认是否允许实例访问互联网 |
| `Network.HTTPSPorts` | `[]int` | 非必填 | 提交到网关的 HTTPS 端口列表，空切片提交空数组。杭州创建时只传该网络字段返回 400，同时显式设置 AllowInternetAccess 和 AllowPublicTraffic 后返回 201。SDK 按传入值提交，该次网关到实例仍使用 HTTP |
| `Network.AllowPublicTraffic` | `*bool` | 非必填 | 是否允许匿名访问实例的公网业务端口 |
| `Network.AllowOut` | `[]string` | 非必填 | 允许出站访问的目标列表 |
| `Network.DenyOut` | `[]string` | 非必填 | 禁止出站访问的目标列表 |
| `Network.MaskRequestHost` | `*string` | 非必填 | 转发到实例时使用的 Host 模板 |
| `Network.Rules` | `map[string][]HTTPHeaderRule` | 非必填 | 以目标主机为键。同一主机的多条规则按输入顺序提交，也可提交空规则。服务身份规则可用 `@fc.sandbox.identity` |
| `Network.EgressProxy` | `Optional[SandboxEgressProxyConfig]` | 非必填 | 实例出站代理。用 `sandbox.Some(sandbox.SandboxEgressProxyConfig{})` 发送空对象，用 `sandbox.Null[sandbox.SandboxEgressProxyConfig]()` 发送 null。杭州对配置代理地址的请求返回 400 及请求 ID。 |
| `Network.EgressProxy.Address` | `*string` | 非必填 | 实例出站流量使用的 SOCKS5 代理地址 |
| `Network.EgressProxy.Username` | `*string` | 非必填 | 代理认证用户名 |
| `Network.EgressProxy.Password` | `*string` | 非必填 | 代理认证密码 |
| `Network.Rules[host][].Transform` | `*HTTPHeaderTransform` | 非必填 | 省略时不发送 transform，传 `&sandbox.HTTPHeaderTransform{}` 时发送空对象 |
| `Network.Rules[host][].Transform.TLSSkipVerify` | `*bool` | 非必填 | 是否跳过目标服务 TLS 证书验证。SDK 原样提交主机键，如 `example.com` 或 `example.com:443` |
| `Network.Rules[host][].Transform.Headers` | `map[string]string` | 非必填 | 请求头键值对，保留服务识别的原始键名 |
| `Network.Rules[host][].Transform.HeaderValueReplacements` | `[]HeaderValueReplacement` | 非必填 | 请求头值的替换规则 |
| `Network.Rules[host][].Transform.HeaderValueReplacements[].Placeholder` | `string` | 必填 | 要替换的占位文本 |
| `Network.Rules[host][].Transform.HeaderValueReplacements[].Value` | `string` | 必填 | 替换后的值 |
| `IAM` | `*SandboxIdentity` | 非必填 | 工作负载令牌定义和托管身份配置 |
| `IAM.Tokens` | `map[string]SandboxIAMToken` | 非必填 | 调用方命名的工作负载令牌定义。空映射发送空对象 |
| `IAM.Tokens[name].Audience` | `string` | 必填 | 令牌的目标受众，按填写值提交 |
| `IAM.Tokens[name].TokenType` | `string` | 必填 | 令牌类型，如 `JWT-SVID` |
| `IAM.ManagedIdentity` | `*ManagedIdentity` | 非必填 | 托管身份配置 |
| `IAM.ManagedIdentity.Name` | `string` | 必填 | 名称 |
| `IAM.ManagedIdentity.SessionPolicy` | `map[string]any` | 非必填 | 会话权限策略 |
| `IAM.ManagedIdentity.RoleDomains` | `[]string` | 非必填 | 允许使用的角色域名 |
| `IAM.ManagedIdentity.OAuth` | `*OAuthConfiguration` | 非必填 | 委托身份可指定 UserID 或 Jwt，授权可传 AuthorizationState、CallbackURL |
| `IAM.ManagedIdentity.OAuth.M2m` | `[]OAuthProvider` | 非必填 | 配置机器间授权。同一 OAuth 授权配置名只能出现一次 |
| `IAM.ManagedIdentity.OAuth.M2m[].Provider` | `string` | 必填 | 阿里云 Agent Identity 中的 OAuth 授权配置名 |
| `IAM.ManagedIdentity.OAuth.M2m[].Scopes` | `[]string` | 非必填 | 请求的授权范围 |
| `IAM.ManagedIdentity.OAuth.M2m[].CustomParameters` | `map[string]any` | 非必填 | 传给提供商的自定义参数 |
| `IAM.ManagedIdentity.OAuth.UserID` | `*string` | 非必填 | 委托用户的标识 |
| `IAM.ManagedIdentity.OAuth.Jwt` | `*string` | 非必填 | 用户身份令牌 |
| `IAM.ManagedIdentity.OAuth.AuthorizationState` | `*string` | 非必填 | 授权回调携带的状态值 |
| `IAM.ManagedIdentity.OAuth.CallbackURL` | `*string` | 非必填 | 接收授权回调的 URL |
| `IAM.ManagedIdentity.FailStrategy` | `*string` | 非必填 | 身份准备失败时的处理方式，可取 `block`、`allow` |
| `IngressVPCConfig` | `*VPCConfig` | 非必填 | 入站 VPC、交换机和安全组，须先开通入站 VPC |
| `IngressVPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `IngressVPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `IngressVPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `EgressVPCConfig` | `*VPCConfig` | 非必填 | 同地域的出口 VPC、交换机和安全组 |
| `EgressVPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `EgressVPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `EgressVPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `VolumeMounts` | `[]SandboxVolumeMount` | 非必填 | 从模板创建时按卷名和绝对路径挂载 |
| `VolumeMounts[].Name` | `string` | 必填 | 名称 |
| `VolumeMounts[].Path` | `string` | 必填 | 实例内的绝对路径。SDK 原样提交路径，由服务判断能否挂载到该位置 |
| `SandboxID` | `*string` | 非必填 | 使用获准的自定义实例 ID |
| `CPU` | `*float64` | 非必填 | 要匹配的 vCPU 核数，可含小数。与 `MemorySize` 同时指定或同时省略，只填一项返回错误 |
| `MemorySize` | `*int32` | 非必填 | 要匹配的内存容量（MB）。按快照创建时与 `CPU` 一起省略 |

用户委托的 OAuth 授权配置直接通过访问目标的 `Network.Rules` 请求头或 `HeaderValueReplacements` 的 `Value` 引用，例如 `${fc.sandbox.identity.oauth.userFederation:授权配置名}`。不再重复填写配置列表。UserID 与 Jwt 中选一项。授权回调同时填写 AuthorizationState、CallbackURL。

**出参**

返回 `*sandbox.Sandbox`。用 `sb.SandboxID` 读取实例 ID，`sb.TeamID` 读取 Team ID，`sb.Result` 读取本次调用的结果。连接就绪后，可使用 `sb.Commands`、`sb.Files` 和 `sb.PTY`。下表列出 `sb.Result` 的字段。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Sandbox` | `SandboxConnectionInfo` | 必返 | 实例及其连接信息 |
| `Sandbox.SandboxID` | `string` | 必返 | 实例 ID |
| `Sandbox.TeamID` | `*string` | 可缺 | Team ID |
| `Sandbox.State` | `*string` | 可缺 | 实例状态 |
| `Sandbox.PauseMode` | `*string` | 始终为 nil | 最近一次暂停保存的内容。 |
| `Sandbox.StartedAt` | `*string` | 可缺 | 启动时间 |
| `Sandbox.CreatedAt` | `*string` | 始终为 nil | 创建时间。 |
| `Sandbox.UpdatedAt` | `*string` | 始终为 nil | 最后更新时间。 |
| `Sandbox.Metadata` | `map[string]string` | 可缺 | 自定义元数据，键和值均为字符串 |
| `Sandbox.CPU` | `*float64` | 可缺 | 分配的 vCPU 核数，可含小数 |
| `Sandbox.MemorySize` | `*int32` | 可缺 | 内存容量，单位 MB |
| `Sandbox.DiskSize` | `*int32` | 可缺 | 磁盘容量，单位 MB |
| `Sandbox.Network` | `*SandboxNetworkInfo` | 可缺 | 实例网络设置 |
| `Sandbox.Network.EgressProxy` | `Optional[SandboxNetworkInfoEgressProxy]` | 可缺 | 网关返回的出站代理地址及用户名，密码不回显 |
| `Sandbox.Network.EgressProxy.Address` | `Optional[string]` | 可缺 | 代理地址 |
| `Sandbox.Network.EgressProxy.Username` | `Optional[string]` | 可缺 | 代理用户名 |
| `Sandbox.Network.HTTPSPorts` | `Optional[[]int]` | 可缺 | 网关报告的 HTTPS 端口列表 |
| `Sandbox.Network.AllowPublicTraffic` | `*bool` | 可缺 | 是否允许匿名访问实例的公网业务端口 |
| `Sandbox.Network.MaskRequestHost` | `*string` | 可缺 | 转发到实例时使用的 Host 模板 |
| `Sandbox.Network.AllowInternetAccess` | `Optional[bool]` | 可缺 | 用 `IsSet()` 判断有无该键、`IsNull()` 判断显式 null，用 `Get()` 读布尔值。 |
| `Sandbox.Network.AllowOut` | `[]string` | 可缺 | 允许出站访问的目标列表 |
| `Sandbox.Network.DenyOut` | `[]string` | 可缺 | 禁止出站访问的目标列表 |
| `Sandbox.Network.Rules` | `Optional[map[string][]map[string]any]` | 可缺 | 服务返回的目标主机及相应请求头规则。用 `Get()` 和 `IsNull()` 区分返回值、缺失和 null。 |
| `Sandbox.ResourceTags` | `Optional[[]ResourceTagInfo]` | 可缺、可为 null | 本次响应实际返回的云资源标签，用 `Get()` 读取数组。 |
| `Sandbox.ResourceTags[].TagKey` | `Optional[string]` | 可缺、可为 null | 标签键，用 `Get()` 读取。 |
| `Sandbox.ResourceTags[].TagValue` | `Optional[string]` | 可缺、可为 null | 标签值，用 `Get()` 读取。 |
| `Sandbox.TemplateID` | `*string` | 可缺 | 已核实多规格模板时返回默认档的真实 ID。其他情况取服务回执，可能为云模板名、空字符串或缺省 |
| `Sandbox.TemplateName` | `Optional[string]` | 可缺、可为 null | 模板名称，用 `IsSet()`、`IsNull()` 和 `Get()` 区分未返回、null 和字符串。 |
| `Sandbox.SnapshotID` | `*string` | 可缺 | 服务返回的源快照 ID。 |
| `Sandbox.EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Sandbox.Timeout` | `*int64` | 始终为 nil | 实例总超时时长，单位秒。 |
| `Sandbox.OnTimeout` | `*string` | 可缺 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `Sandbox.AutoResume` | `*bool` | 可缺 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `Sandbox.IdleTimeout` | `*int64` | 始终为 nil | 空闲超时，单位秒。 |
| `Sandbox.PausedRetention` | `*int64` | 始终为 nil | 暂停后的保留时长，单位秒。 |
| `Sandbox.Domain` | `*string` | 必返 | 实例端口的基础域名 |
| `Sandbox.AccessToken` | `*string` | 启用 envd 认证时必返 | 访问实例 envd 的令牌 |
| `Sandbox.TrafficAccessToken` | `*string` | 可缺 | 访问受保护业务端口的令牌 |
| `Sandbox.ExtraFields` | `map[string]any` | 可缺 | 可读取实例网关实际返回的额外字段，包括 cpuCount、memoryMB、diskSizeMB |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `sb.Result.ResponseMetadata.StatusCode`、`sb.Result.ResponseMetadata.RequestID`。

如果创建已返回 HTTP 201，但回包格式错误或数据连接绑定失败，可用 `errors.As` 取得 `*sandbox.ContractError`，读取 `RequestID`、`StatusCode` 和已确认的 `SandboxID`。服务提供的 `TemplateID` 可能是模板别名，也可能为空。先用 `client.Sandbox.GetInfo` 核对实例，再决定重连或调用 `client.Sandbox.Kill` 释放。没有 ID 时，先在对应 Team 列表中按创建时间和自定义元数据查找，避免重复创建。

**调用**

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, TemplateID: &templateID, Timeout: sandbox.Ptr(int32(1200)),
    Metadata: map[string]string{"go-sdk-test": marker},
    Network: &sandbox.SandboxNetworkCreate{AllowPublicTraffic: sandbox.Ptr(false)},
})
if err != nil { return err }
fmt.Println(sb.SandboxID)
fmt.Println(sb.Result.ResponseMetadata.StatusCode, sb.Result.ResponseMetadata.RequestID)
```

**实际输出**

```text
<实例 ID>
201 <请求 ID>
```

`sb` 已绑定 Team 和实例 ID。可以直接调用下列实例方法。用完自己创建的实例后，调用 `sb.Kill(ctx)` 释放资源。

| 在实例上调用 | 返回和字段用法 |
| --- | --- |
| `info, err := sb.GetInfo(ctx)` | `*sandbox.SandboxInfo`，从 `info.State` 读取当前状态。[查询实例](#sandboxgetinfo) |
| `info, err := sb.Update(ctx, sandbox.UpdateSandboxRequest{Timeout: sandbox.Ptr(1200)})` | `*sandbox.SandboxInfo`，空正文时通过 `info.ResponseMetadata.StatusCode` 读取 HTTP 状态码。[更新实例](#sandboxupdate) |
| `result, err := sb.Pause(ctx, nil)` | `*sandbox.OperationSuccessResult`，`nil` 使用服务默认暂停选项。[暂停实例](#sandboxpause) |
| `connected, err := sb.Connect(ctx, sandbox.ConnectSandboxRequest{})` | `*sandbox.Sandbox`，就地刷新同一个句柄，从 `connected.Result` 读取本次回执。在并发任务结束后刷新。[连接实例](#sandboxconnect) |
| `endpoint, err := sb.AllocateL4Endpoint(ctx, 8080, nil)` | `*sandbox.L4EndpointInfo`，从 `endpoint.Host` 和 `endpoint.Port` 读取私网地址。[分配 TCP 端点](#sandboxallocatel4endpoint) |
| `result, err := sb.Kill(ctx)` | `*sandbox.OperationSuccessResult`，从 `result.ResponseMetadata` 读取释放请求的响应信息。[释放实例](#sandboxkill) |

#### 创建超时或断连后查找实例

即使客户端没有收到完整响应，沙箱仍可能已经创建。极速版公开网关目前不支持按幂等键去重，重复提交可能新建并计费多台实例。[极速版兼容说明](https://help.aliyun.com/zh/agent-sandbox/e2b-compatibility-explanation)

沿用[快速开始](#创建实例运行命令与清理)中的客户端和资源 ID。为每次逻辑创建生成一个唯一任务标识，在发出请求前将它连同地域、Team、网关地址、模板 ID 和创建时间存入业务任务记录，并将同一标识写入 `Metadata`。示例中的 `rand.Text` 来自 `crypto/rand`。

```go
taskID := rand.Text()
// 将 taskID 和本次创建条件保存到任务记录后，再发送请求。
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID,
    TemplateID: sandbox.Ptr(templateID),
    Metadata: map[string]string{"task_id": taskID},
    Timeout: sandbox.Ptr(int32(600)),
})
if err != nil {
    var apiErr *sandbox.APIError
    var contractErr *sandbox.ContractError
    if errors.As(err, &apiErr) {
        fmt.Println(apiErr.RequestID, apiErr.SandboxID)
    } else if errors.As(err, &contractErr) {
        fmt.Println(contractErr.RequestID, contractErr.SandboxID)
    }
    return err
}
fmt.Println(sb.SandboxID)
```

创建成功后保存 `sb.SandboxID`。结果未确认时，优先保存错误中收到的请求 ID 和实例 ID。已知实例 ID 时，用 `client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{TeamID: teamID, SandboxID: sandboxID})` 核对实例。没有实例 ID 时，从任务记录取回原 `taskID`，用原地域和 Team 发出下面的查询。如果创建请求的 context 已超时或被取消，使用新的查询 context。

```go
page, err := client.Sandbox.List(ctx, sandbox.ListSandboxesRequest{
    TeamID: teamID,
    Metadata: map[string]string{"task_id": taskID},
})
for err == nil {
    for _, item := range page.Sandboxes {
        if item.SandboxID != nil && item.Metadata["task_id"] == taskID {
            fmt.Println(*item.SandboxID)
        }
    }
    page, err = page.NextPage(ctx)
}
if !errors.Is(err, io.EOF) {
    return err
}
```

读到 `io.EOF` 为止，包括返回空列表但仍有续页的情况。暂时找不到匹配时可稍后再查，仍无法确认时可凭创建时间、请求 ID 和任务标识联系支持。找到并核实实例后，用该 ID [重连](#sandboxconnect)或[释放](#sandboxkill)。

#### 使用幂等键安全重试创建

[安装 SDK](../README.md#从源码安装)后，`Sandbox.Create` 可用 `IdempotencyKey` 发送本次创建专用的请求头。使用以下流程前，先在目标地域和 Team 的隔离环境验证，对同一网关发送同键同参请求得到相同实例 ID。测试结束后释放创建的实例。

**首次创建前，准备并保存一次请求。** 用控制台提供的实际模板 ID 选择固定规格，省略 `CPU` 和 `MemorySize`。将 `creation` 连同首次发送时间、地域和网关地址保存到业务任务记录。请单独保存键，直接将 `CreateSandboxRequest` 序列化为 JSON 时不包含 `IdempotencyKey`。

```go
type creationRecord struct {
    TeamID, TemplateID, TaskID, Key string
    TimeoutSeconds int32
}
creation := creationRecord{
    TeamID: teamID,
    TemplateID: templateID,
    TaskID: rand.Text(),
    Key: strings.ToLower(rand.Text()),
    TimeoutSeconds: 600,
}
// 将 creation 保存到任务记录后，再发送请求。
```

**发送请求。** 首次发送和后续重试均从任务记录载入已保存的 `creation`，沿用原地域、Team 和网关。重试时只执行这一步。

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: creation.TeamID,
    TemplateID: sandbox.Ptr(creation.TemplateID),
    Metadata: map[string]string{"task_id": creation.TaskID},
    Timeout: sandbox.Ptr(creation.TimeoutSeconds),
    IdempotencyKey: sandbox.Ptr(creation.Key),
})
if err != nil {
    var apiErr *sandbox.APIError
    if errors.As(err, &apiErr) {
        retry, known := apiErr.ShouldRetry()
        fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.ErrorCode, apiErr.RequestID, apiErr.SandboxID, retry, known)
    }
    return err
}
fmt.Println(sb.SandboxID, sb.Result.ResponseMetadata.RequestID)
```

SDK 每次调用只提交一次创建请求。网关要求键含 1 到 255 个小写 ASCII 字母、数字或连字符。支持幂等的网关从首次认领开始保留键，通常为 24 小时。保存收到的实例 ID，任务结束后用 [`sb.Kill(ctx)`](#sandboxkill) 释放实例。应用应限制重试次数和总时长，在键有效期或业务期限结束前停止。客户端的请求超时控制每次 HTTP 等待，创建参数 `Timeout` 控制实例寿命。

| 收到的结果 | 如何处理 |
| --- | --- |
| 首次成功或重放返回 `201` | 保存实例 ID，停止重试。需要当前状态时按实例 ID 查询 |
| 断连或客户端超时，且未收到完整响应 | 在已验证的入口上，于键有效期内按原键和原参数退避重试。换键或去掉键可能新建实例 |
| `409 idempotency_in_progress`，且 `Should-Retry: true` | 等待后用原键和原参数重试。若有 `Retry-After`，按服务给出的时间等待 |
| `409 idempotency_request_mismatch` | 停止自动重试。核对首次请求的入口、路径、资源组和创建参数，并核对原实例 |
| `504` 且网关报告创建结果未确认，例如 `create_outcome_unknown` | 停止自动重试。保存请求 ID 和收到的实例 ID，先核对资源，即使网关未提供 `Should-Retry` |
| `422 idempotency_outcome_unknown`、携带 `Should-Retry: false` 的 `499` 或其他明确要求停止重试的响应 | 停止自动重试，核对原实例 |
| 临时错误且 `Should-Retry: true`，例如可重试的 `429` 或 `503` | 在有效期内按原键和原参数退避重试。通过 `apiErr.Headers.Get("Retry-After")` 读取服务提供的等待时间 |

`ShouldRetry()` 返回重试提示和提示是否明确。第二个返回值为 `false` 时，按上表判断当前状态，避免仅凭 `5xx` 自动重试。使用 Team Key 且未显式配置 RAM `Credential` 时，按名称且不选规格的带键请求直接把 `templateName` 交给网关。显式配置 [RAM 凭据](configuration.md#配置-ram-凭据)时，带键请求会前置单次查询受管多规格默认档，命中则发默认档真实 `templateID`，未命中则原样发 `templateName`，保证每次调用只发一次创建写请求。需要跨进程或凭据配置重试时，从首次调用起就使用同一个实际 `TemplateID`。

Go SDK 使用 `POST /sandboxes`。跨客户端重试时保持首次调用的 HTTP 路径、资源组、查询串和创建参数。对于 `Metadata`、`EnvVars` 和 `Network`，网关将省略及 JSON null 视为等价，显式空对象会改变匹配结果。Go 用 `nil` 省略，用空映射或空的网络配置传空对象。需要发送 JSON null 时，在对应字段为 `nil` 的同时将 `NullFields` 中对应的标记设为 `true`。

网关无法确认结果或键已到期时，按[查找实例](#创建超时或断连后查找实例)核对原资源，再决定是否发起新的逻辑创建。回执可能包含访问令牌，排查时只需记录请求 ID、实例 ID 和任务标识。

### Sandbox.List

**入参**

每次读取一页实例，空页也可能有非空的 `NextToken`。用 `page.NextPage(ctx)` 继续读取，直至返回 `io.EOF`。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记。查第一页时省略，显式空字符串按原值发送 |
| `TemplateID` | `*string` | 非必填 | 固定规格模板 ID 或多规格模板任一档 ID。汇总多规格模板时，缺少成员 ID 会返回 `*sandbox.TemplateOperationError` |
| `TemplateName` | `*string` | 非必填 | 云模板名称，保留大小写。单独按名称查询时也可用多规格模板的公开名。 |
| `MaxResults` | `*int` | 非必填 | 请求的每页条数。省略时使用服务默认值 |
| `ResourceTags` | `[]ResourceTag` | 非必填 | 全部标签应匹配。省略 `Metadata` 时，空切片 `[]sandbox.ResourceTag{}` 也会发送到区域 POP。 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键。在杭州查询时，省略键会收到服务端的 `InvalidParameter` |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值。省略时匹配该键下的所有值，`sandbox.Ptr("")` 只匹配空值 |
| `Metadata` | `map[string]string` | 非必填 | 按实例元数据键值筛选。非空时不能与模板条件或非空资源标签同传。翻页时沿用相同条件 |
| `Order` | `*string` | 非必填 | 按启动时间的排序请求，如 `asc`、`desc`。每页沿用 |
| `StartedAfter` | `*string` | 非必填 | ISO 8601 时间字符串，如 `2026-12-01T00:00:00+08:00`。可用 `t.Format(time.RFC3339Nano)` 设置 |
| `State` | `[]string` | 非必填 | 省略时使用服务默认范围，区域 POP 可能返回已终止的实例。查历史终态请显式传 `[]string{"terminated"}` |

`Order` 和 `StartedAfter` 随每页交给服务。杭州实测传入未来时间仍可返回较早实例，更换排序方向也可得到相同顺序。

例如，查询带有 `stage` 标签的已终止实例。若只查测试环境，在筛选项中再填 `TagValue: sandbox.Ptr("test")`。

```go
page, err := client.Sandbox.List(ctx, sandbox.ListSandboxesRequest{
    TeamID: teamID, State: []string{"terminated"},
    ResourceTags: []sandbox.ResourceTag{{TagKey: sandbox.Ptr("stage")}},
})
for err == nil {
    for _, item := range page.Sandboxes {
        if item.SandboxID != nil {
            fmt.Println(*item.SandboxID)
        }
    }
    page, err = page.NextPage(ctx)
}
if !errors.Is(err, io.EOF) {
    return err
}
```

按模板或资源标签查询时，SDK 用 RAM 签名访问区域 POP。省略 `Metadata` 且显式传入 `ResourceTags: []sandbox.ResourceTag{}` 也会向区域 POP 发送 `[]`。若只有 Team Key，且无需按模板或标签筛选，请将 `ResourceTags` 保留为 `nil`。区域 POP 列表可能不含实例元数据。[按筛选条件选择凭据](configuration.md#配置-team-api-key)

- 同时传 `TemplateID` 和 `TemplateName` 时，请使用云端的物理模板 ID 和名称。SDK 将两项原样提交给区域 POP，由服务决定筛选结果，无需读取模板或汇总其他规格。
- 只按非空 `TemplateID` 查询时，SDK 用 `GetTemplate` 识别多规格模板。普通模板以及详情返回 `404 TemplateNotFound` 的历史模板按原 ID 查询，保留服务返回的快照恢复记录。读取权限不足时返回服务错误。
- 只按非空 `TemplateName` 查询时，云模板名精确匹配优先，已删除的同名模板也可能命中。首页为空且没有后续游标时，SDK 再查找可见的同名多规格模板。如果这次补查模板列表收到 401 或 403，SDK 返回原来的空页。
- 汇总多规格模板时，SDK 按各档真实 ID 匹配当前页，返回默认档 ID 和公开名，排除快照恢复的实例。可通过 `item.ExtraFields["templateID"]` 读取实例对应的真实档位 ID。服务返回档位名称时，可通过 `item.ExtraFields["templateName"]` 读取。空页仍可能有下一页，完整遍历可能读取 Team 内所有符合其他条件的实例。见[分页续读](pagination.md)。

单独按 `Metadata` 查询时，使用 Team Key。实例网关与区域 POP 没有同时按元数据和模板或资源标签筛选的接口。非空 `Metadata` 与 `TemplateID`、`TemplateName` 或非空 `ResourceTags` 同传时，SDK 在发请求前返回 `*sandbox.UnsupportedError`。需要交集时，可用相同的 Team 和状态分别查完两组结果，按 `SandboxID` 取交集。两次查询之间实例状态可能变化。

**出参**

返回 `*sandbox.SandboxPage`。`page.Query` 保留调用者传入的参数，每页都有独立副本。可从 `page.Query.TemplateName`、`page.Query.MaxResults`、`page.Query.Order` 和 `page.Query.StartedAfter` 读取名称、请求页大小及排序和时间条件。按原生 POP 查询时，可从 `page.Code`、`page.Message`、`page.RequestID`、`page.MaxResults` 读取该次实收字段。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Sandboxes` | `[]SandboxInfo` | 必返 | 本页条目列表，可以为空 |
| `Sandboxes[].SandboxID` | `*string` | 必返 | 实例 ID |
| `Sandboxes[].TeamID` | `*string` | 可缺 | Team ID |
| `Sandboxes[].State` | `*string` | 可缺 | 实例网关返回状态，原生 POP 省略该字段时为 nil |
| `Sandboxes[].PauseMode` | `*string` | 可缺 | 原生 POP 返回时可读，表示最近一次暂停保存的内容 |
| `Sandboxes[].StartedAt` | `*string` | 可缺 | 启动时间 |
| `Sandboxes[].CreatedAt` | `*string` | 可缺 | 原生 POP 返回时可读，表示实例创建时间 |
| `Sandboxes[].UpdatedAt` | `*string` | 可缺 | 原生 POP 返回时可读，表示最后更新时间 |
| `Sandboxes[].Metadata` | `map[string]string` | 可缺 | 自定义元数据，键和值均为字符串 |
| `Sandboxes[].VolumeMounts` | `[]SandboxVolumeMountInfo` | 可缺 | 实例当前挂载的卷。服务省略时为 nil，返回空数组时长度为 0。 |
| `Sandboxes[].VolumeMounts[].Name` | `string` | 每项必返 | 卷名称。 |
| `Sandboxes[].VolumeMounts[].Path` | `string` | 每项必返 | 实例内的挂载目录。 |
| `Sandboxes[].CPU` | `*float64` | 可缺 | 分配的 vCPU 核数，可含小数 |
| `Sandboxes[].MemorySize` | `*int32` | 可缺 | 内存容量，单位 MB |
| `Sandboxes[].DiskSize` | `*int32` | 可缺 | 磁盘容量，单位 MB |
| `Sandboxes[].Network` | `*SandboxNetworkInfo` | 可缺 | 实例网络设置 |
| `Sandboxes[].Network.EgressProxy` | `Optional[SandboxNetworkInfoEgressProxy]` | 可缺 | 服务实际返回的出站代理资料 |
| `Sandboxes[].Network.EgressProxy.Address` | `Optional[string]` | 可缺 | 代理地址 |
| `Sandboxes[].Network.EgressProxy.Username` | `Optional[string]` | 可缺 | 代理用户名 |
| `Sandboxes[].Network.HTTPSPorts` | `Optional[[]int]` | 可缺 | 网关报告的 HTTPS 端口列表 |
| `Sandboxes[].SandboxDomain` | `Optional[string]` | 可缺 | 服务返回的实例域名 |
| `Sandboxes[].Network.AllowPublicTraffic` | `*bool` | 可缺 | 是否允许匿名访问实例的公网业务端口 |
| `Sandboxes[].Network.MaskRequestHost` | `*string` | 可缺 | 转发到实例时使用的 Host 模板 |
| `Sandboxes[].Network.AllowInternetAccess` | `Optional[bool]` | 可缺 | 用 `IsSet()` 判断有无该键、`IsNull()` 判断显式 null，用 `Get()` 读布尔值。 |
| `Sandboxes[].Network.AllowOut` | `[]string` | 可缺 | 允许出站访问的目标列表 |
| `Sandboxes[].Network.DenyOut` | `[]string` | 可缺 | 禁止出站访问的目标列表 |
| `Sandboxes[].Network.Rules` | `Optional[map[string][]map[string]any]` | 可缺 | 服务返回的目标主机及相应请求头规则。用 `Get()` 和 `IsNull()` 区分返回值、缺失和 null。 |
| `Sandboxes[].ResourceTags` | `Optional[[]ResourceTagInfo]` | 可缺、可为 null | 本次响应实际返回的资源标签，用 `Get()` 读取数组。 |
| `Sandboxes[].ResourceTags[].TagKey` | `Optional[string]` | 可缺、可为 null | 标签键，用 `Get()` 读取。 |
| `Sandboxes[].ResourceTags[].TagValue` | `Optional[string]` | 可缺、可为 null | 标签值，用 `Get()` 读取。 |
| `Sandboxes[].TemplateID` | `*string` | 可缺 | 服务返回的模板标识，实例网关有时只返回模板名称。汇总多规格模板时为默认档 ID。 |
| `Sandboxes[].TemplateName` | `Optional[string]` | 可缺、可为 null | 模板名称，用 `IsSet()`、`IsNull()` 和 `Get()` 区分未返回、null 和字符串。 |
| `Sandboxes[].SnapshotID` | `*string` | 可缺 | 服务返回的源快照 ID。 |
| `Sandboxes[].EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Sandboxes[].Timeout` | `*int64` | 可缺 | 原生 POP 返回时可读，表示实例总超时时长，单位为秒 |
| `Sandboxes[].OnTimeout` | `*string` | 可缺 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `Sandboxes[].AutoResume` | `*bool` | 可缺 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `Sandboxes[].IdleTimeout` | `*int64` | 可缺 | 原生 POP 返回时可读，表示空闲超时，单位为秒 |
| `Sandboxes[].PausedRetention` | `*int64` | 可缺 | 原生 POP 返回时可读，表示暂停后的保留时长，单位为秒 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标。`nil` 或指向空字符串表示已到末页 |
| `Sandboxes[].ExtraFields` | `map[string]any` | 可缺 | 生产 POP 实例项可含 teamName、resourceGroupID、autoPause，内存和磁盘以 MB 读取。实例网关可含 accountID、userID、sandboxIdleTimeoutInSeconds、secure、alias、clientID、envdVersion 和原始 cpuCount、memoryMB、diskSizeMB；其他扩展字段按服务返回读取 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.Sandbox.List(ctx, sandbox.ListSandboxesRequest{
    TeamID: teamID, State: []string{"running"}, MaxResults: sandbox.Ptr(100),
})
if err != nil { return err }
for _, item := range page.Sandboxes {
    if item.State != nil && item.CPU != nil {
        fmt.Println(*item.State, *item.CPU)
    }
}
```

**实际输出**

```text
running 2
running 2
```

### Sandbox.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 实例 ID |

**出参**

返回 `*sandbox.SandboxInfo`。例如，实例网关返回 `memoryMB=2048` 时，`*result.MemorySize` 为 `2048`。服务未返回容量时，对应字段为 `nil`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `SandboxID` | `*string` | 必返 | 实例 ID |
| `TeamID` | `*string` | 可缺 | Team ID |
| `State` | `*string` | 必返 | 实例状态。终止实例的详情查询返回 404。 |
| `PauseMode` | `*string` | 始终为 nil | 最近一次暂停保存的内容。 |
| `StartedAt` | `*string` | 可缺 | 启动时间 |
| `CreatedAt` | `*string` | 始终为 nil | 创建时间。 |
| `UpdatedAt` | `*string` | 始终为 nil | 最后更新时间。 |
| `Metadata` | `map[string]string` | 可缺 | 自定义元数据，键和值均为字符串 |
| `VolumeMounts` | `[]SandboxVolumeMountInfo` | 可缺 | 实例当前挂载的卷。服务省略时为 nil，返回空数组时长度为 0。 |
| `VolumeMounts[].Name` | `string` | 每项必返 | 卷名称。 |
| `VolumeMounts[].Path` | `string` | 每项必返 | 实例内的挂载目录。 |
| `CPU` | `*float64` | 可缺 | 分配的 vCPU 核数，可含小数 |
| `MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `DiskSize` | `*int32` | 可缺 | 磁盘容量，单位 MB |
| `Network` | `*SandboxNetworkInfo` | 可缺 | 实例网络设置 |
| `Network.EgressProxy` | `Optional[SandboxNetworkInfoEgressProxy]` | 可缺 | 服务实际返回的出站代理资料 |
| `Network.EgressProxy.Address` | `Optional[string]` | 可缺 | 代理地址 |
| `Network.EgressProxy.Username` | `Optional[string]` | 可缺 | 代理用户名 |
| `Network.HTTPSPorts` | `Optional[[]int]` | 可缺 | 网关报告的 HTTPS 端口列表 |
| `SandboxDomain` | `Optional[string]` | 可缺 | 服务返回的实例域名 |
| `Network.AllowPublicTraffic` | `*bool` | 可缺 | 是否允许匿名访问实例的公网业务端口 |
| `Network.MaskRequestHost` | `*string` | 可缺 | 转发到实例时使用的 Host 模板 |
| `Network.AllowInternetAccess` | `Optional[bool]` | 可缺 | 用 `IsSet()` 判断有无该键、`IsNull()` 判断显式 null，用 `Get()` 读布尔值。 |
| `Network.AllowOut` | `[]string` | 可缺 | 允许出站访问的目标列表 |
| `Network.DenyOut` | `[]string` | 可缺 | 禁止出站访问的目标列表 |
| `ResourceTags` | `Optional[[]ResourceTagInfo]` | 可缺、可为 null | 本次响应实际返回的云资源标签，用 `Get()` 读取数组。 |
| `ResourceTags[].TagKey` | `Optional[string]` | 可缺、可为 null | 标签键，用 `Get()` 读取。 |
| `ResourceTags[].TagValue` | `Optional[string]` | 可缺、可为 null | 标签值，用 `Get()` 读取。 |
| `TemplateID` | `*string` | 可缺 | 实例服务返回的模板标识，可能为云模板名或缺省 |
| `TemplateName` | `Optional[string]` | 可缺、可为 null | 模板名称，用 `IsSet()`、`IsNull()` 和 `Get()` 区分未返回、null 和字符串。 |
| `SnapshotID` | `*string` | 可缺 | 服务返回的源快照 ID。 |
| `EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Timeout` | `*int64` | 始终为 nil | 实例总超时时长，单位秒。 |
| `OnTimeout` | `*string` | 可缺 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `AutoResume` | `*bool` | 可缺 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `IdleTimeout` | `*int64` | 始终为 nil | 空闲超时，单位秒。 |
| `PausedRetention` | `*int64` | 始终为 nil | 暂停后的保留时长，单位秒。 |
| `ExtraFields` | `map[string]any` | 可缺 | 可读取实际返回的 accountID、userID、sandboxIdleTimeoutInSeconds、secure、alias、clientID、envdVersion、cpuCount、memoryMB、diskSizeMB 及其他扩展字段 |
| `ExtraFields["envdAccessToken"]` | `any` | 可缺 | 本次详情实际返回的实例令牌 |
| `Network.Rules` | `Optional[map[string][]map[string]any]` | 可缺 | 返回的目标主机和请求头规则 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
if err != nil { return err }
if result.State != nil && result.OnTimeout != nil && result.CPU != nil &&
    result.MemorySize != nil && result.DiskSize != nil {
    fmt.Println(*result.State, *result.OnTimeout, *result.CPU, *result.MemorySize, *result.DiskSize)
}
```

**实际输出**

```text
running kill 2 2048 15360
```

### Sandbox.Update

**入参**

Timeout 和 Network 每次只能修改一项。成功时返回的 SandboxInfo 可以没有实例字段。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 实例 ID |
| `Timeout` | `*int` | 非必填 | 实例运行时限，单位秒。服务决定有效范围 |
| `Network` | `*SandboxNetworkUpdate` | 非必填 | 完整的网络策略，包含本次要保留的所有规则 |
| `Network.AllowOut` | `[]string` | 非必填 | 允许出站访问的目标列表 |
| `Network.DenyOut` | `[]string` | 非必填 | 禁止出站访问的目标列表 |
| `Network.AllowInternetAccess` | `*bool` | 非必填 | 默认是否允许实例访问互联网 |
| `Network.HTTPSPorts` | `[]int` | 非必填 | 提交到网关的 HTTPS 端口列表，空切片提交空数组。杭州运行中显式更新端口返回 204，该次网关到实例的连接仍使用 HTTP |
| `Network.Rules` | `Optional[map[string][]HTTPHeaderRule]` | 非必填 | 以目标主机为键。同一主机的多条规则按输入顺序提交，也可提交空规则。服务身份规则可用 `@fc.sandbox.identity` |
| `Network.EgressProxy` | `Optional[SandboxEgressProxyConfig]` | 非必填 | 实例出站代理。用 `sandbox.Some(sandbox.SandboxEgressProxyConfig{})` 发送空对象，用 `sandbox.Null[sandbox.SandboxEgressProxyConfig]()` 发送 null。杭州对配置代理地址的请求返回 400 及请求 ID。 |
| `Network.EgressProxy.Address` | `*string` | 非必填 | 实例出站流量使用的 SOCKS5 代理地址 |
| `Network.EgressProxy.Username` | `*string` | 非必填 | 代理认证用户名 |
| `Network.EgressProxy.Password` | `*string` | 非必填 | 代理认证密码 |
| `Network.Rules[host][].Transform` | `*HTTPHeaderTransform` | 非必填 | 省略时不发送 transform，传 `&sandbox.HTTPHeaderTransform{}` 时发送空对象 |
| `Network.Rules[host][].Transform.TLSSkipVerify` | `*bool` | 非必填 | 是否跳过目标服务 TLS 证书验证。SDK 原样提交主机键，如 `example.com` 或 `example.com:443` |
| `Network.Rules[host][].Transform.Headers` | `map[string]string` | 非必填 | 请求头键值对，保留服务识别的原始键名 |
| `Network.Rules[host][].Transform.HeaderValueReplacements` | `[]HeaderValueReplacement` | 非必填 | 请求头值的替换规则 |
| `Network.Rules[host][].Transform.HeaderValueReplacements[].Placeholder` | `string` | 必填 | 要替换的占位文本 |
| `Network.Rules[host][].Transform.HeaderValueReplacements[].Value` | `string` | 必填 | 替换后的值 |

使用 `sandbox.Null[map[string][]sandbox.HTTPHeaderRule]()` 请求清空网络规则。给运行中的实例增加挂载使用 `sb.AppendMounts`。

暂停后刚重连时，更新网络可能收到 HTTP 409。请先查看这次请求的错误信息和实例状态，确认实例可用后按需重新提交完整策略。SDK 不自动重发更新。

**出参**

返回 `*sandbox.SandboxInfo`。

HTTP 204 表示更新成功，响应没有实例详情。请求 ID 和状态码在 `result.ResponseMetadata` 中。`result.Network` 为 `nil`，不能直接访问其子字段。读取当前网络设置时，另调 [Sandbox.GetInfo](#sandboxgetinfo)。

```go
detail, err := client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
if err != nil { return err }
if net := detail.Network; net != nil {
    if ports, ok := net.HTTPSPorts.Get(); ok { fmt.Println(ports) }
    if proxy, ok := net.EgressProxy.Get(); ok {
        if address, ok := proxy.Address.Get(); ok { fmt.Println(address) }
    }
}
```

以下字段描述更新回执。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `SandboxID` | `*string` | HTTP 204 时为 nil | 实例 ID |
| `TeamID` | `*string` | HTTP 204 时为 nil | Team ID |
| `State` | `*string` | HTTP 204 时为 nil | 实例状态。终止实例的详情查询返回 404。 |
| `PauseMode` | `*string` | HTTP 204 时为 nil | 最近一次暂停保存的内容。 |
| `CreatedAt` | `*string` | HTTP 204 时为 nil | 创建时间。 |
| `UpdatedAt` | `*string` | HTTP 204 时为 nil | 最后更新时间。 |
| `StartedAt` | `*string` | HTTP 204 时为 nil | 启动时间 |
| `Metadata` | `map[string]string` | HTTP 204 时为 nil | 自定义元数据，键和值均为字符串 |
| `CPU` | `*float64` | HTTP 204 时为 nil | vCPU 核数 |
| `MemorySize` | `*int32` | HTTP 204 时为 nil | 内存容量（MB） |
| `DiskSize` | `*int32` | HTTP 204 时为 nil | 磁盘容量，单位 MB |
| `Network` | `*SandboxNetworkInfo` | HTTP 204 时为 nil | 实例网络设置 |
| `Network.EgressProxy` | `Optional[SandboxNetworkInfoEgressProxy]` | 此入口不提供 | 服务实际返回的出站代理资料 |
| `Network.EgressProxy.Address` | `Optional[string]` | 此入口不提供 | 代理地址 |
| `Network.EgressProxy.Username` | `Optional[string]` | 此入口不提供 | 代理用户名 |
| `Network.HTTPSPorts` | `Optional[[]int]` | 此入口不提供 | 网关报告的 HTTPS 端口列表 |
| `SandboxDomain` | `Optional[string]` | 此入口不提供 | 服务返回的实例域名 |
| `ResourceTags` | `Optional[[]ResourceTagInfo]` | HTTP 204 时未返回 | 云资源标签。`IsSet()` 为 false。 |
| `TemplateID` | `*string` | HTTP 204 时为 nil | 实例服务返回的模板标识，可能为云模板名或缺省 |
| `TemplateName` | `Optional[string]` | HTTP 204 时未返回 | 模板名称。`IsSet()` 为 false。 |
| `SnapshotID` | `*string` | HTTP 204 时为 nil | 服务返回的源快照 ID。 |
| `EndAt` | `*string` | HTTP 204 时为 nil | 预计到期时间 |
| `Timeout` | `*int64` | HTTP 204 时为 nil | 实例总超时时长，单位秒。 |
| `OnTimeout` | `*string` | HTTP 204 时为 nil | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `AutoResume` | `*bool` | HTTP 204 时为 nil | 是否允许访问流量自动恢复已完整暂停的实例 |
| `IdleTimeout` | `*int64` | HTTP 204 时为 nil | 空闲超时，单位秒。 |
| `PausedRetention` | `*int64` | HTTP 204 时为 nil | 暂停后的保留时长，单位秒。 |
| `VolumeMounts` | `[]SandboxVolumeMountInfo` | HTTP 204 时为 nil | 此响应没有卷条目。查询 `Sandbox.GetInfo` 可读取卷名和实例内的路径。 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Sandbox.Update(ctx, sandbox.UpdateSandboxRequest{
    TeamID: teamID, SandboxID: sandboxID, Timeout: sandbox.Ptr(1200),
})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode, result.Timeout == nil)
```

**实际输出**

```text
204 true
```

### Sandbox.AppendMounts

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 实例所属 Team，使用已绑定的实例调用时自动提供 |
| `SandboxID` | `string` | 必填 | 运行中的实例，使用已绑定的实例调用时自动提供 |
| `NamedVolumeMounts` | `[]SandboxVolumeMount` | 非必填 | 新增的已注册卷，每项填写 Name 和实例内目录 Path |
| `NamedVolumeMounts[].Name` | `string` | 必填 | 已注册卷的名称 |
| `NamedVolumeMounts[].Path` | `string` | 必填 | 卷在实例内的绝对挂载路径 |
| `InlineVolumeMounts` | `*InlineVolumeMounts` | 非必填 | 新增的内联挂载，可传 OSS、AgenticFS、AgenticBucket、JuiceFS |
| `InlineVolumeMounts.OSS` | `*InlineOSSMounts` | 非必填 | 直接挂载 OSS 存储桶的配置 |
| `InlineVolumeMounts.OSS.MountPoints` | `[]InlineOSSPoint` | 非必填 | 本次新增的挂载点列表 |
| `InlineVolumeMounts.OSS.MountPoints[].BucketName` | `*string` | 非必填 | 存储桶名称 |
| `InlineVolumeMounts.OSS.MountPoints[].BucketPath` | `*string` | 非必填 | 存储桶内要挂载的路径 |
| `InlineVolumeMounts.OSS.MountPoints[].Endpoint` | `*string` | 非必填 | 存储桶所在地域的访问端点 |
| `InlineVolumeMounts.OSS.MountPoints[].MountDir` | `*string` | 非必填 | 实例内的挂载目录 |
| `InlineVolumeMounts.OSS.MountPoints[].ReadOnly` | `*bool` | 非必填 | 是否以只读方式挂载 |
| `InlineVolumeMounts.AgenticFS` | `*InlineAgenticFSMounts` | 非必填 | 直接挂载 AgenticFS 文件系统的配置 |
| `InlineVolumeMounts.AgenticFS.UserID` | `*int` | 非必填 | 访问文件系统使用的用户 ID |
| `InlineVolumeMounts.AgenticFS.GroupID` | `*int` | 非必填 | 访问文件系统使用的用户组 ID |
| `InlineVolumeMounts.AgenticFS.MountPoints` | `[]InlineAgenticFSPoint` | 非必填 | 本次新增的挂载点列表 |
| `InlineVolumeMounts.AgenticFS.MountPoints[].ServerAddr` | `*string` | 非必填 | 文件系统挂载地址 |
| `InlineVolumeMounts.AgenticFS.MountPoints[].MountDir` | `*string` | 非必填 | 实例内的挂载目录 |
| `InlineVolumeMounts.AgenticBucket` | `*InlineAgenticBucketMounts` | 非必填 | 直接挂载 AgenticBucket 的配置 |
| `InlineVolumeMounts.AgenticBucket.MountPoints` | `[]InlineAgenticBucketPoint` | 非必填 | 本次新增的挂载点列表 |
| `InlineVolumeMounts.AgenticBucket.MountPoints[].AgenticBucket` | `*string` | 非必填 | 关联的 Agentic Bucket 名称 |
| `InlineVolumeMounts.AgenticBucket.MountPoints[].BucketName` | `*string` | 非必填 | 存储桶名称 |
| `InlineVolumeMounts.AgenticBucket.MountPoints[].BucketPath` | `*string` | 非必填 | 存储桶内要挂载的路径 |
| `InlineVolumeMounts.AgenticBucket.MountPoints[].Endpoint` | `*string` | 非必填 | 存储桶所在地域的访问端点 |
| `InlineVolumeMounts.AgenticBucket.MountPoints[].MountDir` | `*string` | 非必填 | 实例内的挂载目录 |
| `InlineVolumeMounts.AgenticBucket.MountPoints[].ReadOnly` | `*bool` | 非必填 | 是否以只读方式挂载 |
| `InlineVolumeMounts.JuiceFS` | `*InlineJuiceFSMounts` | 非必填 | 直接挂载 JuiceFS 文件系统的配置 |
| `InlineVolumeMounts.JuiceFS.Envs` | `map[string]string` | 非必填 | JuiceFS 环境变量。保留 `BASE_URL` 等变量名的原始拼写 |
| `InlineVolumeMounts.JuiceFS.MountPoints` | `[]InlineJuiceFSPoint` | 非必填 | 本次新增的挂载点列表 |
| `InlineVolumeMounts.JuiceFS.MountPoints[].VolumeName` | `*string` | 非必填 | JuiceFS 卷名 |
| `InlineVolumeMounts.JuiceFS.MountPoints[].MountDir` | `*string` | 非必填 | 实例内的挂载目录 |
| `InlineVolumeMounts.JuiceFS.MountPoints[].RemoteDir` | `*string` | 非必填 | JuiceFS 卷内要挂载的目录 |
| `InlineVolumeMounts.JuiceFS.MountPoints[].Token` | `*string` | 非必填 | 访问 JuiceFS 卷的令牌 |
| `InlineVolumeMounts.JuiceFS.MountPoints[].Args` | `[]string` | 非必填 | 传给 JuiceFS 客户端的挂载参数列表 |

创建模板时将 `BuildConfig.InstallStorageClients` 设为 `sandbox.Ptr(true)`，安装存储客户端。给实例配置可访问目标 Bucket 的执行角色，启动实例后即可追加已注册的 OSS 卷。

用 `sb.AppendMounts` 时省略 `TeamID`、`SandboxID` 即可。显式传入与该句柄不符的 ID 会在发请求前返回错误。每次只提交新增的挂载。省略两类挂载时会发送 `{}`，由服务判断是否接受。重复提交同一个挂载时可收到服务错误。字段是否适用取决于后端和实例权限。[阿里云追加挂载说明](https://help.aliyun.com/zh/agent-sandbox/append-mount-volume)

**出参**

返回 `*sandbox.OperationSuccessResult`。成功的空正文响应可通过 `result.ResponseMetadata.StatusCode` 和 `result.ResponseMetadata.RequestID` 取得本次追加的状态和请求 ID。服务错误可通过 `*sandbox.APIError` 的 RequestID 和 Details 读取。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 服务说明 |
| `RequestID` | `*string` | 可缺 | 本次服务请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

**调用**

```go
result, err := sb.AppendMounts(ctx, sandbox.AppendSandboxMountsRequest{
    NamedVolumeMounts: []sandbox.SandboxVolumeMount{{Name: volumeName, Path: mountPath}},
})
if err != nil {
    var apiErr *sandbox.APIError
    if errors.As(err, &apiErr) { fmt.Println(apiErr.StatusCode, apiErr.Message) }
    return err
}
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

**实际输出**

```text
204 <请求 ID>
```

挂载成功后，可用实例的文件接口读取挂载目录中的对象。缺少 OSS 执行角色时，服务曾返回 HTTP 409。模板缺少存储客户端时，服务曾返回 HTTP 400。

实例暂停并重连后，即使详情已显示 `running` 且 envd 健康，追加挂载仍可能返回 HTTP 409 `sandbox must be running`。用 `errors.As` 取得 `*sandbox.APIError` 后，从 `apiErr.RequestID` 读取这次挂载请求的 ID。

### Sandbox.Pause

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 支持完整暂停的实例 ID |
| `Memory` | `*bool` | 非必填 | 显式布尔值按原值发送。省略时由服务决定暂停方式 |

**出参**

返回 `*sandbox.OperationSuccessResult`。

服务返回空正文时，`Code` 和 `Message` 为 nil。请求 ID 也可来自响应头。可通过 `result.ResponseMetadata.StatusCode` 读取 HTTP 状态码。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Sandbox.Pause(ctx, sandbox.PauseSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode, result.Code == nil)
```

**实际输出**

```text
204 true
```

### Sandbox.Connect

**入参**

按 SandboxID 连接原实例。返回实例服务给出的模板标识。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Connection` | `*DataConnection` | 非必填 | 本次调用及返回的实例句柄使用的连接设置。省略时沿用客户端设置 |
| `Connection.URL` | `string` | 非必填 | 实例的 envd 地址，供命令、文件和健康检查等请求使用 |
| `Connection.DirectURL` | `string` | 非必填 | 生成文件上传和下载链接使用的直连地址，须能从使用链接的一端访问 |
| `Connection.Version` | `string` | 非必填 | 实例运行的 envd 版本。回执包含版本时，显式填写的版本应与回执一致 |
| `Connection.RequestTimeout` | `*time.Duration` | 非必填 | 本次控制请求及新句柄的请求超时。指向零值时关闭 SDK 超时，仍可通过 context 取消 |
| `Connection.APIHeaders` | `http.Header` | 非必填 | 控制请求的附加 HTTP 头。同名字段覆盖客户端设置，认证和签名头由 SDK 生成 |
| `Connection.Proxy` | `string` | 非必填 | 本次控制请求及新句柄的代理 URL，例如 `http://proxy.example:8080` |
| `Connection.Logger` | `*slog.Logger` | 非必填 | 记录本次控制请求及新句柄的请求日志 |
| `Retries` | `*int` | 非必填 | 同一实例连接的 429 重试次数，要求有效 Retry-After 且在截止时间内。默认 0 |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 实例 ID。连接已暂停的实例会恢复运行 |
| `Timeout` | `*int` | 非必填 | 重新连接后的时限，单位秒。有效范围和默认值由网关决定 |
| `Memory` | `*bool` | 非必填 | 显式布尔值按原值发送。服务返回错误时可读取请求 ID |

**出参**

返回 `*sandbox.Sandbox`。用 `sb.SandboxID` 读取实例 ID，`sb.TeamID` 读取 Team ID，`sb.Result` 读取本次调用的结果。连接就绪后，可使用 `sb.Commands`、`sb.Files` 和 `sb.PTY`。下表列出 `sb.Result` 的字段。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Sandbox` | `SandboxConnectionInfo` | 必返 | 实例及其连接信息 |
| `Sandbox.SandboxID` | `string` | 必返 | 实例 ID |
| `Sandbox.TeamID` | `*string` | 可缺 | Team ID |
| `Sandbox.State` | `*string` | 可缺 | 实例状态 |
| `Sandbox.PauseMode` | `*string` | 始终为 nil | 最近一次暂停保存的内容。 |
| `Sandbox.StartedAt` | `*string` | 可缺 | 启动时间 |
| `Sandbox.CreatedAt` | `*string` | 始终为 nil | 创建时间。 |
| `Sandbox.UpdatedAt` | `*string` | 始终为 nil | 最后更新时间。 |
| `Sandbox.Metadata` | `map[string]string` | 可缺 | 自定义元数据，键和值均为字符串 |
| `Sandbox.CPU` | `*float64` | 可缺 | 分配的 vCPU 核数，可含小数 |
| `Sandbox.MemorySize` | `*int32` | 可缺 | 内存容量，单位 MB |
| `Sandbox.DiskSize` | `*int32` | 可缺 | 磁盘容量，单位 MB |
| `Sandbox.Network` | `*SandboxNetworkInfo` | 可缺 | 实例网络设置 |
| `Sandbox.Network.EgressProxy` | `Optional[SandboxNetworkInfoEgressProxy]` | 可缺 | 网关返回的出站代理地址及用户名，密码不回显 |
| `Sandbox.Network.EgressProxy.Address` | `Optional[string]` | 可缺 | 代理地址 |
| `Sandbox.Network.EgressProxy.Username` | `Optional[string]` | 可缺 | 代理用户名 |
| `Sandbox.Network.HTTPSPorts` | `Optional[[]int]` | 可缺 | 网关报告的 HTTPS 端口列表 |
| `Sandbox.Network.AllowPublicTraffic` | `*bool` | 可缺 | 是否允许匿名访问实例的公网业务端口 |
| `Sandbox.Network.MaskRequestHost` | `*string` | 可缺 | 转发到实例时使用的 Host 模板 |
| `Sandbox.Network.AllowInternetAccess` | `Optional[bool]` | 可缺 | 用 `IsSet()` 判断有无该键、`IsNull()` 判断显式 null，用 `Get()` 读布尔值。 |
| `Sandbox.Network.AllowOut` | `[]string` | 可缺 | 允许出站访问的目标列表 |
| `Sandbox.Network.DenyOut` | `[]string` | 可缺 | 禁止出站访问的目标列表 |
| `Sandbox.Network.Rules` | `Optional[map[string][]map[string]any]` | 可缺 | 服务返回的目标主机及相应请求头规则。用 `Get()` 和 `IsNull()` 区分返回值、缺失和 null。 |
| `Sandbox.ResourceTags` | `Optional[[]ResourceTagInfo]` | 可缺、可为 null | 本次响应实际返回的云资源标签，用 `Get()` 读取数组。 |
| `Sandbox.ResourceTags[].TagKey` | `Optional[string]` | 可缺、可为 null | 标签键，用 `Get()` 读取。 |
| `Sandbox.ResourceTags[].TagValue` | `Optional[string]` | 可缺、可为 null | 标签值，用 `Get()` 读取。 |
| `Sandbox.TemplateID` | `*string` | 可缺 | 实例服务返回的模板标识，可能为云模板名或缺省 |
| `Sandbox.TemplateName` | `Optional[string]` | 可缺、可为 null | 模板名称，用 `IsSet()`、`IsNull()` 和 `Get()` 区分未返回、null 和字符串。 |
| `Sandbox.SnapshotID` | `*string` | 可缺 | 服务返回的源快照 ID。 |
| `Sandbox.EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Sandbox.Timeout` | `*int64` | 始终为 nil | 实例总超时时长，单位秒。 |
| `Sandbox.OnTimeout` | `*string` | 可缺 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `Sandbox.AutoResume` | `*bool` | 可缺 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `Sandbox.IdleTimeout` | `*int64` | 始终为 nil | 空闲超时，单位秒。 |
| `Sandbox.PausedRetention` | `*int64` | 始终为 nil | 暂停后的保留时长，单位秒。 |
| `Sandbox.Domain` | `*string` | 必返 | 实例端口的基础域名 |
| `Sandbox.AccessToken` | `*string` | 启用 envd 认证时必返 | 访问实例 envd 的令牌 |
| `Sandbox.TrafficAccessToken` | `*string` | 可缺 | 访问受保护业务端口的令牌 |
| `Sandbox.ExtraFields` | `map[string]any` | 可缺 | 可读取实际返回的 accountID、userID、sandboxIdleTimeoutInSeconds、secure、alias、clientID、envdVersion、cpuCount、memoryMB、diskSizeMB 及其他扩展字段 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `sb.Result.ResponseMetadata.StatusCode`、`sb.Result.ResponseMetadata.RequestID`。

重连已知实例时，如果服务返回 HTTP 200 但 SDK 无法建立数据连接，可用 `errors.As` 取得 `*sandbox.ContractError`，从 `RequestID` 和 `Field` 读取请求 ID 和出错字段。用传给 `Connect` 的原实例 ID 调用 [Sandbox.GetInfo](#sandboxgetinfo) 查询状态。

**调用**

```go
sb, err := client.Sandbox.Connect(ctx, sandbox.ConnectSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
if err != nil { return err }
fmt.Println(sb.SandboxID == sandboxID, sb.Result.ResponseMetadata.StatusCode)
```

**实际输出**

```text
true 200
```

### Sandbox.Kill

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 实例 ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

服务返回空正文时，`Code` 和 `Message` 为 nil。请求 ID 也可来自响应头。可通过 `result.ResponseMetadata.StatusCode` 读取 HTTP 状态码。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Sandbox.Kill(ctx, sandbox.DeleteSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode, result.Message == nil)
```

**实际输出**

```text
204 true
```

### Sandbox.AllocateL4Endpoint

**入参**

团队需已开通入站 VPC，并在创建实例时配置入站网络。尚未开通的团队创建这类实例时，服务可返回 HTTP 400。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 实例所属 Team |
| `SandboxID` | `string` | 必填 | 已配置入站 VPC 的运行中实例 ID |
| `InternalPort` | `int32` | 必填 | 实例在 `0.0.0.0` 监听的 TCP 端口，范围 1 至 65535，49983 为保留端口 |
| `Protocol` | `*string` | 非必填 | 省略时不发送该字段，由服务选择默认协议（当前为 `tcp`）。显式值按原样发送 |

**出参**

返回 `*sandbox.L4EndpointInfo`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Host` | `string` | 必返 | 主机地址 |
| `Port` | `int32` | 必返 | 服务返回的对外端口 |
| `InternalPort` | `int32` | 必返 | 实例内的目标端口 |
| `Protocol` | `string` | 必返 | 服务返回的传输协议 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

成功时从 `endpoint.ResponseMetadata.StatusCode`、`endpoint.ResponseMetadata.RequestID` 读取本次 HTTP 状态码和请求 ID。服务报错时，从 `*sandbox.APIError` 的 `RequestID` 读取服务提供的请求 ID。

**调用**

```go
endpoint, err := client.Sandbox.AllocateL4Endpoint(ctx, sandbox.AllocateSandboxL4EndpointRequest{
    TeamID: teamID, SandboxID: sandboxID, InternalPort: 8080,
})
if err != nil {
    var apiErr *sandbox.APIError
    if errors.As(err, &apiErr) {
        fmt.Println(apiErr.StatusCode)
    }
    return err
}
fmt.Println(endpoint.Host, endpoint.Port)
```

**实例未配置入站 VPC 时的输出**

```text
503
```

## 配置实例身份

#### Secret.Fill / Secret.IAMToken

```go
token := sandbox.Secret.IAMToken("app/a", "JWT-SVID")
iam := &sandbox.SandboxIdentity{Tokens: map[string]sandbox.SandboxIAMToken{"database": token}}
placeholder, err := sandbox.Secret.Fill("development.reader")
```

将示例的 `iam` 交给 Sandbox 创建请求，即可递交受众和令牌类型。实例网关决定是否签发令牌。

示例里的 `placeholder` 为 `${e2b.secrets.development.reader}`。仅在应用运行时能够解析 E2B Secret 占位符时使用。本方法只生成字符串，极速版尚无原生 Secret 管理和运行时替换的验证。名称须非空，并且不能包含花括号或控制字符。

## Sandbox 数据方法

下列示例中的 `sb` 由 `client.Sandbox.Create` 或 `Connect` 返回，`ctx` 是 `context.Context`。使用标准地域端点时，SDK 从实例连接信息取得 envd 地址、版本和凭据。指针形参标为「非必填」时，调用方法仍需在该位置传入选项或 `nil`。示例中 `dir` 是实例内的临时目录，`file := dir + "/payload"`。`GetHost`、`DownloadURL`、`UploadURL` 返回 `(string, error)`。这里的 Linux 实例使用 envd 0.6.1，PID 和事件顺序随实例变化。

`path` 是实例里的路径。`Write` 和 `WriteEntry.Data` 接受文本 `string`、二进制 `[]byte`、已打开的 `io.Reader`。字符串按内容写入。上传本地文件时，通过 `os.Open` 打开文件，在上传完成后关闭它。Base64 数据先用 `sandbox.FileContent.FromBase64` 解码，再将返回的 `[]byte` 传给 `Write`。

### 参数和返回对象

需要指定实例内用户时传 `User: sandbox.Ptr("guest")`。在 envd 0.4.0 之前，省略用户时客户端使用默认用户名，显式传 `sandbox.Ptr("")` 会省略用户名。从 0.4.0 起，未指定用户由实例决定。

| 参数 | Go 类型与约定 |
| --- | --- |
| 路径、命令、工作目录 | 实例路径和命令使用 `string`。命令和 PTY 的 `Cwd *string` 可以区分省略与空字符串。 |
| 进程、端口、终端尺寸 | 进程用 `PID uint32`。端口用整数，终端用 `sandbox.PTYSize{Rows: 24, Cols: 80}`。 |
| 执行、事件和超时 | 前台读取 `RunResult` 的输出和退出码，后台保留 `Handle`。输出可传 `io.Writer`。命令或监听使用 `Timeout`、`RequestTimeout` 和调用的 `context.Context`。 |
| 文件内容 | 写入可用 `string`、`[]byte` 或 `io.Reader`。读取的 `ReadResult` 按格式提供 `Text`、`Bytes` 或须关闭的 `Stream`。 |
| 文件和目录信息 | 写入取得 `WriteInfo`。列目录或查询详情取得 `EntryInfo`，其中可读取名称、路径和类型。 |

<a id="健康检查端口和文件链接"></a>

### IsRunning

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |

**出参**

`(bool, error)`。实例内 envd 健康检查成功时为 `true, nil`，网关返回 502 时为 `false, nil`。认证失败或请求超时返回错误。

**调用**

```go
value, err := sb.IsRunning(ctx)
if err != nil { return err }
fmt.Println(value)
```

**实际输出**

```text
true
```

### DownloadURL

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileURLOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 访问文件的实例内用户 |
| `opts.SignatureExpirationSeconds` | `*int64` | 非必填 | 签名的有效时长，单位为秒。省略时不指定过期时间 |

**出参**

`(string, error)`。返回文件下载 URL。访问受保护实例时，外部程序须将实例令牌放入 `X-Access-Token` 请求头。

**调用**

```go
link, err := sb.DownloadURL(file, nil)
if err != nil { return err }
parsed, err := url.Parse(link)
if err != nil { return err }
fmt.Println(parsed.Path, parsed.Query().Get("signature") != "")
```

**示例输出（仅显示路径和是否含签名）**

```text
/files true
```

使用本例的签名链接和实例令牌下载，HTTP GET 返回 200，文件内容为 `47 6f 00 ff 0d 0a`。

### UploadURL

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileURLOptions` | 非必填 | 可传 `nil`。字段见 [DownloadURL](#downloadurl) |

**出参**

`(string, error)`。返回文件上传 URL。访问受保护实例时，外部程序须将实例令牌放入 `X-Access-Token` 请求头。

**调用**

```go
link, err := sb.UploadURL(dir+"/signed", nil)
if err != nil { return err }
parsed, err := url.Parse(link)
if err != nil { return err }
fmt.Println(parsed.Path, parsed.Query().Get("signature") != "")
```

**示例输出（仅显示路径和是否含签名）**

```text
/files true
```

使用本例的签名链接和实例令牌上传，HTTP POST 返回 200，从 `dir+"/signed"` 读回 `47 6f 00 ff 0d 0a`。

### GetHost

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `port` | `int` | 必填 | 实例中业务服务监听的端口 |

**出参**

`(string, error)`。返回业务端口主机名，需要已确认的实例端口域名。

**调用**

```go
host, err := sb.GetHost(8080)
if err != nil { return err }
fmt.Println(host)
```

**实际输出**

```text
8080-<实例 ID>.cn-hangzhou.e2b.fc.aliyuncs.com
```

<a id="实例连接信息"></a>

### 已有实例的连接信息

在标准地域端点上，`Create` 和 `Connect` 已经准备好实例句柄。通过自定义网关访问同一实例时，可以使用以下本地方法。示例中的 `receipt` 是已有的 `*sandbox.SandboxConnectionResult`，例如 `sb.Result`。`conn` 是服务提供方给出的 `sandbox.DataConnection{URL: envdURL, DirectURL: fileOrigin, Version: envdVersion}`。本例已有访问令牌、业务流量令牌及杭州实例域名。

| 调用（先检查返回的 `err`） | 结果 |
| --- | --- |
| `bound, err := client.Sandbox.FromConnection(receipt, conn)` | 返回 `*sandbox.Sandbox`。`bound.SandboxID == receipt.Sandbox.SandboxID` 为 `true` |
| `domain := bound.SandboxDomain()` | 读取控制回执中的域名，本例为 `cn-hangzhou.e2b.fc.aliyuncs.com` |
| `addr, err := bound.EnvdAPIURL()` | 返回用于文件和进程服务的地址。本例 `addr == conn.URL` 为 `true` |
| `direct, err := bound.EnvdDirectURL()` | 返回生成文件链接使用的地址。本例 `direct == conn.DirectURL` 为 `true` |
| `token := bound.TrafficAccessToken()` | 本例 `token != ""` 为 `true`。请求受保护的业务端口时，将其作为 `e2b-traffic-access-token` 请求头的值 |

创建或重连时，SDK 取得 envd 地址后会尝试绑定数据连接。若服务返回的版本无法解析，绑定会返回 `*sandbox.ContractError`。没有可用的 envd 地址时，仍可拿到实例句柄用于查询或释放。此时调用 `EnvdAPIURL()` 会返回 `sandbox.ErrDataUnavailable`。

`FromConnection` 需要 `Version`。发送数据请求需提供 `URL` 或客户端的默认地址。仅生成文件签名链接时，可单独提供 `DirectURL` 作为文件地址。手动绑定使用可信的实例地址。回执给出 envd 版本时需与其一致。回执缺少版本时，可以更正显式版本并取得新的句柄。缺少有效实例令牌时仍能读取已确认的地址，发送数据请求需要有效令牌。[手动指定实例地址](data.md#手动指定实例地址)

## 实例指标与 MCP 网关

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

**出参**　返回 `(string, error)`。每次调用都通过 envd 以 root 读取 `/etc/mcp-gateway/.token`，原样返回当前文件内容。文件不存在时返回文件服务错误。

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
| `sandboxID` | `string` | 必填 | 按 ID 调用时填写非空的实例 ID。 `client.Sandbox.GetMetrics(ctx, sandboxID, options)` 指定目标。实例方法使用当前 ID。 |
| `options` | `*sandbox.GetMetricsOptions` | 非必填 | 传 nil 采用默认查询窗口。 |
| `Start`、`End` | `*time.Time` | 非必填 | 查询起止时间，发送 Unix 整秒。 |
| `APIKey`、`Domain`、`APIURL` | `*string` | 非必填 | 内嵌 APIParams 的 Team Key、地域域名及指标 API 地址。显式 URL 优先。 |
| `Headers`、`APIHeaders` | `http.Header` | 非必填 | 附加请求头，同名时 APIHeaders 优先。 |
| `RequestTimeout`、`Retries` | `*time.Duration`、`*int` | 非必填 | 零时限保留 context 取消。限流响应有有效 Retry-After 时可重试，显式 0 禁用。 |
| `Debug`、`ValidateAPIKey` | `*bool` | 非必填 | Debug 返回空列表。固定上游保留 ValidateAPIKey 选项并停用格式校验。 |
| `Proxy` | `*sandbox.ProxyConfig` | 非必填 | 用 `sandbox.ProxyURL(address)` 设置代理地址。需要代理认证或自定义代理头时可填写 `URL`、`Auth` 和 `Headers`。 |
| `SandboxURL` | `*string` | 非必填 | 实例数据地址。查询指标使用 Team 服务，设置这个字段不会改变指标请求地址。 |

**出参**　返回 `([]sandbox.SandboxMetrics, error)`。查询窗口内可能没有采样。每个采样点包含以下字段，磁盘和页缓存的统计口径取决于地域服务。

| 出参字段 | Go 类型 | 含义 |
| --- | --- | --- |
| `Timestamp` | `time.Time` | 采样时间 |
| `CPUCount` | `float64` | vCPU 核数，保留服务返回的小数 |
| `CPUUsedPct` | `float64` | CPU 使用率，单位为百分比 |
| `MemUsed`、`MemTotal`、`MemCache` | `int64` | 已用内存、内存总量和页缓存，单位为字节 |
| `DiskUsed`、`DiskTotal` | `int64` | 已用磁盘空间和磁盘总量，单位为字节 |

```go
end := time.Now()
start := end.Add(-20*time.Minute)
samples, err := sb.GetMetrics(ctx, &sandbox.GetMetricsOptions{Start: &start, End: &end})
if err != nil { return err }
fmt.Println(len(samples) > 0 && samples[0].CPUCount > 0 && samples[0].MemTotal > 0)
```

杭州已有采样的实例实际输出为 `true`。查询已终止实例可用 `client.Sandbox.GetMetrics(ctx, sandboxID, options)`。此操作使用实例所在地域的 Team API Key，可以通过 `APIParams.APIKey` 提供。按 ID 查询时也可使用 `E2B_API_KEY`，此时 `E2B_API_URL` 或 `E2B_DOMAIN` 必须匹配已选网关。实例句柄可用创建、连接时指定的 Team ID 或已有回执中的 Team ID，通过 RAM 只读查询唯一有效且可读取的 Key，需 `sandbox:ListApiKeys` 和 `sandbox:DescribeApiKey`。单凭实例 ID 查询时需已有 Key。两种入口均从 Team 网关读取指标，无需连接 envd。

## Sandbox 状态

用 `sb.GetInfo(ctx)` 查询已连接实例的状态。只有实例 ID 时，调用 `client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{TeamID: teamID, SandboxID: sandboxID})`。

| 想知道什么 | 查询结果 |
| --- | --- |
| 实例是否在运行 | `running` 包括正在恢复的实例。恢复期间也可能暂时显示 `paused`。 |
| 实例是否已暂停 | `paused` 也可能表示正在暂停，或之前的暂停、恢复失败。 |
| 实例是否正在拍快照 | `snapshotting` 表示正在创建快照，`snapshot_failed` 表示这次操作失败。要使用某个快照，请另查该快照自身的状态。 |
| 实例是否已经终止 | 终止后的详情通常返回 404。列表仍可能返回状态为 `terminated` 的记录。 |

### 停止跟踪一个实例

此例使用已配置 Team API Key 的客户端（`APIKey` 和 `APIKeyTeamID`）。在该地域和 Team 中查询实例时，状态为 `terminated` 表示已终止，详情返回 404 表示当前无法查到该实例。下面的函数遇到这两种情况就停止轮询，其他错误会返回给调用方。

```go
func shouldStopPolling(ctx context.Context, client *sandbox.Client, teamID, sandboxID string) (bool, error) {
    info, err := client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
    if err != nil {
        var apiErr *sandbox.APIError
        if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
            return true, nil
        }
        return false, err
    }
    return info.State != nil && *info.State == "terminated", nil
}
```

### 列出终止记录

只查看运行中和已暂停的实例时，显式传 `State: []string{"running", "paused"}`。只查看已终止的实例时，传 `State: []string{"terminated"}` 并逐页读取。新删除的实例可能过一段时间才出现在列表里。实例到期时，服务会按照创建时的配置暂停或终止它。

```go
page, err := client.Sandbox.List(ctx, sandbox.ListSandboxesRequest{TeamID: teamID, State: []string{"terminated"}})
for ; err != io.EOF; page, err = page.NextPage(ctx) {
    if err != nil { return err }
    for _, item := range page.Sandboxes {
        if item.SandboxID != nil && item.State != nil {
            fmt.Println(*item.SandboxID, *item.State)
        }
    }
}
```

`NextPage(ctx)` 读取一页，读完返回 `io.EOF`。[查询的参数和返回示例](#sandboxlist)

### 检查实例是否可用

`sb.IsRunning(ctx)` 检查实例内的文件与命令服务。网关返回 502 时得到 `false`，认证失败或请求超时返回错误。如果要确认自己的 Web 服务已就绪，请访问该服务监听的端口。[命令、终端和文件](data.md)
