# 0.0.1-preview 方法手册与返回示例

Go 模块 `0.0.1-preview` 的云资源方法通过 `client.Sandbox`、`client.Template` 等对象调用。传入 Go 结构体，先检查 `err`，再从返回对象读取字段。创建或连接实例后，用 `sb.Commands`、`sb.Files` 和 `sb.PTY` 操作该实例。示例输出中，尖括号代替资源标识等私有值。

## 按任务查找方法

### 管理云资源

| 任务 | 入口 | 方法 |
| --- | --- | --- |
| 创建、连接和释放实例 | `client.Sandbox` | [Create](#sandboxcreate)、[Connect](#sandboxconnect)、[Pause](#sandboxpause)、[Update](#sandboxupdate)、[AppendMounts](#sandboxappendmounts)、[Kill](#sandboxkill) |
| 查询实例状态、列举实例 | `client.Sandbox` | [GetInfo](#sandboxgetinfo)、[List](#sandboxlist) |
| 管理团队 | `client.Team` | [Create](#teamcreate)、[List](#teamlist)、[GetInfo](#teamgetinfo)、[Update](#teamupdate)、[Delete](#teamdelete) |
| 管理和轮换 Team API Key | `client.APIKey` | [Create](#apikeycreate)、[List](#apikeylist)、[GetInfo](#apikeygetinfo)、[Update](#apikeyupdate)、[Reset](#apikeyreset)、[Delete](#apikeydelete) |
| 查询、调整和删除团队配额 | `client.Quota` | [GetInfo](#quotagetinfo)、[List](#quotalist)、[Update](#quotaupdate)、[Delete](#quotadelete) |
| 管理存储卷 | `client.Volume` | [Create](#volumecreate)、[List](#volumelist)、[GetInfo](#volumegetinfo)、[Update](#volumeupdate)、[Delete](#volumedelete) |
| 保存和查询实例快照 | `client.Snapshot` | [Create](#snapshotcreate)、[List](#snapshotlist)、[GetInfo](#snapshotgetinfo)、[Delete](#snapshotdelete) |
| 创建、查询、更新和删除模板 | `client.Template` | [Create](#templatecreate)、[List](#templatelist)、[GetInfo](#templategetinfo)、[Update](#templateupdate)、[Delete](#templatedelete) |
| 提交构建、查看模板名称和状态、管理标签 | `client.Template` | [构建并等待](#templatebuild)、[后台构建](#templatebuildinbackground)、[检查名称](#templateexists)、[获取标签](#templategettags)、[读取构建状态](#templategetbuildstatus)、[分配标签](#templateassigntags)、[移除标签](#templateremovetags) |
| 用 Team Key 查看物理模板清单 | `client.Template` | [Template.ListAvailable](#templatelistavailable) |
| 用 Team Key 查看卷清单 | `client.Volume` | [Volume.ListAvailable](#volumelistavailable) |
| 从 VPC 访问沙箱内的 TCP 服务 | `client.Sandbox` | [AllocateL4Endpoint](#sandboxallocatel4endpoint) |

### 在实例中执行任务

| 任务 | 入口 | 方法 |
| --- | --- | --- |
| 检查 envd 是否运行 | `sb` | [IsRunning](#isrunning) |
| 获取业务端口主机名、文件传输 URL | `sb` | [GetHost](#gethost)、[UploadURL](#uploadurl)、[DownloadURL](#downloadurl) |
| 启动、连接、查看和结束进程 | `sb.Commands` | [Run](#commandsrun)、[Connect](#commandsconnect)、[List](#commandslist)、[Kill](#commandskill) |
| 向命令写入或关闭标准输入 | `sb.Commands` | [SendStdin](#commandssendstdin)、[CloseStdin](#commandsclosestdin) |
| 创建和操作交互终端 | `sb.PTY` | [Create](#ptycreate)、[Connect](#ptyconnect)、[SendStdin](#ptysendstdin)、[Resize](#ptyresize)、[Kill](#ptykill) |
| 读写文件、批量写入 | `sb.Files` | [Read](#filesread)、[Write](#fileswrite)、[WriteFiles](#fileswritefiles) |
| 查询路径和目录内容 | `sb.Files` | [Exists](#filesexists)、[GetInfo](#filesgetinfo)、[List](#fileslist) |
| 创建目录、重命名、删除和监听 | `sb.Files` | [MakeDir](#filesmakedir)、[Rename](#filesrename)、[Remove](#filesremove)、[WatchDir](#fileswatchdir) |

### 处理返回对象和本地输入

| 任务 | 入口或返回对象 | 方法 |
| --- | --- | --- |
| 读取请求 ID、状态码和响应头 | 控制结果、分页、实例或错误 | [公共响应信息](#读取请求-id-和公共响应信息) |
| 用已有连接信息构造实例句柄 | `client.Sandbox`、`sb` | [FromConnection 与连接信息](#已有实例的连接信息) |
| 等待或结束进程、断开输出连接 | 命令或 PTY 返回的进程句柄 | [Wait、Kill、Disconnect](#commandhandle) |
| 给命令句柄写入或关闭标准输入 | 命令句柄 | [SendStdin、CloseStdin](#commandhandle) |
| 读取目录事件、停止监听 | `WatchDir` 返回的句柄 | [GetNewEvents、Stop](#watchhandle) |
| 释放文件读取流 | `Read` 的 `result.Stream` `io.ReadCloser` | [Close](#filestreamreader) |
| 读取下一页云资源 | 资源 `List(ctx, req)` 返回的当前页 | [NextPage](#pager) |
| 从镜像开始编写本地模板配方 | `sandbox.FromImage` | [RunCmd、SetUser、SetWorkdir、SetEnvs、SetStartCmd、SetReadyCmd](#templatebuildconfig) |
| 读取本地文件或解码 Base64 | `os.Open`、`sandbox.FileContent.FromBase64` | 见[从本地路径或 Base64 取得内容](#从本地路径或-base64-取得内容) |
| 查询配置结构中的字段 | 资源请求、命令、文件和终端选项 | [嵌套输入字段](#嵌套输入字段) |

## 如何调用资源方法

示例以 `sandbox` 导入 Go 包 `github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk`。

```go
client, err := sandbox.NewClient(sandbox.Config{
    Endpoint: "sandbox.cn-hangzhou.aliyuncs.com",
})
if err != nil { return err }
```

管理模板、团队等资源需要有相应权限的 RAM 身份。管理 Sandbox 使用所属 Team 的 API Key，可以显式提供，也可以用 RAM 凭据查找该 Team 中唯一有效且能读取完整值的 Key。[配置凭据](configuration.md)

以下片段放在返回 `error` 的 Go 函数中，`ctx` 是调用者传入的 `context.Context`。资源 ID、名称、标签和镜像地址使用自己的值。自定义控制请求头可用 `client.WithAPIHeaders(headers)`。

可选标量用 `sandbox.Ptr(value)`。对于 `sandbox.Optional[T]`，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 显式传 JSON null。切片和映射的零值表示省略，空切片或空映射表示显式传空。

出参表中的「可缺」表示服务可以省略字段。指针、切片和映射缺省时为 `nil`。「始终为 nil」表示当前服务不返回该字段。对 `Optional[T]`，用 `IsSet()` 判断字段是否出现，用 `IsNull()` 判断是否为 JSON null。嵌套字段列在所属方法的表中，例如 `RuntimeConfig.CPU` 对应 `req.RuntimeConfig` 中的 CPU。嵌套项标为「必填」时，提供父对象才须填写。字段路径中的 `[]` 表示列表中的一项。

### 读取请求 ID 和公共响应信息

| 调用返回值 | 请求 ID | 同次响应的其他信息 |
| --- | --- | --- |
| `client.Team.GetInfo` 等方法的结果 `result` | `result.ResponseMetadata.RequestID` | `result.ResponseMetadata.StatusCode` 是 HTTP 状态码，`result.ResponseMetadata.Headers` 是 SDK 保留的响应头。业务字段在 `result.Team` 等具体对象上 |
| `client.Sandbox.Create`、`Connect` 返回的实例 `sb` | `sb.Result.ResponseMetadata.RequestID` | `sb.Result` 保存创建或连接的回执，`sb.SandboxID` 是实例 ID。后续 `sb.GetInfo(ctx)` 等调用各自返回本次结果 |
| `List`、`NextPage` 返回的页 `page` | `page.ResponseMetadata.RequestID` | `page.ResponseMetadata.StatusCode` 属于该页，条目在 `page.Teams`、`page.Templates` 等字段中 |
| 云服务错误 `apiErr`（`*sandbox.APIError`） | `apiErr.RequestID` | 可读 `apiErr.StatusCode`、`apiErr.Code`、`apiErr.Message` 和 `apiErr.Headers` |

服务返回的业务码可从 `apiErr.Code` 读取字符串形式。从 `apiErr.RawCode` 可区分 JSON 字符串（`string`）和数字（`json.Number`）。服务省略业务码时这两个字段分别为 `""` 和 `nil`。HTTP 状态码单独从 `apiErr.StatusCode` 读取。

`ResponseMetadata.RequestID` 是字符串。SDK 优先取正文中的 `requestId` 或 `RequestId`，也能从 `x-acs-request-id`、`x-request-id` 响应头读取。服务未给出时得到空字符串。出参表中另列有 `RequestID *string` 的结果，也可以直接读 `result.RequestID`，先判断指针是否为 `nil`。业务结果码 `Code`、说明 `Message` 可能缺省。空正文的成功响应仍携带 HTTP 状态码和服务提供的请求 ID。

```go
result, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{TeamID: teamID})
if err != nil {
    var apiErr *sandbox.APIError
    if errors.As(err, &apiErr) {
        fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.RequestID)
    }
    return err
}
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
if result.Team.Name != nil {
    fmt.Println(*result.Team.Name)
}
```

本例输出

```text
200 <请求 ID>
<Team 名称>
```

响应头类型为 `http.Header`，可用 `result.ResponseMetadata.Headers.Get("Content-Type")` 取值。`ResponseMetadata.EnvelopeFields` 保存额外的响应外层字段，例如部分服务列表的计数。`ExtraFields` 保存结果对象中额外的服务字段，例如连接回执 `sb.Result.Sandbox.ExtraFields["envdVersion"]`。各数据方法按各自的返回类型取值，例如 `sb.Commands.Run` 返回 `RunResult`，前台可直接读 `Stdout` 和 `ExitCode`，后台从 `Handle` 获取命令句柄。

### 读取多页结果

从 `client.WithAPIHeaders(headers)` 返回的客户端调用 `List`，设置的请求头适用于每一页。用 `page.NextPage(ctx, overrides)` 覆盖本页的同名请求头，其他请求头继续发送。再调用 `NextPage(ctx)` 时沿用该客户端的设置。

用 `List(ctx, req)` 读取首页，从该页调用 `NextPage(ctx)` 继续读取。读完后返回 `io.EOF`。空页也可能带下一页游标。Team 和 API Key 最多可查询 10000 页；如果最后一页仍有未读记录，返回该页和 `*sandbox.PaginationError`。

本例用同一前缀读完模板列表。第一列是每一页的 HTTP 状态码，第二列是该页匹配的模板数。

```go
page, err := client.Template.List(ctx, sandbox.ListTemplatesRequest{
    TeamID: teamID, Prefix: sandbox.Ptr("e2"), MaxResults: sandbox.Ptr(int32(1)),
})
for ; err != io.EOF; page, err = page.NextPage(ctx) {
    if err != nil { return err }
    fmt.Println(page.ResponseMetadata.StatusCode, len(page.Templates))
}
```

输出

```text
200 1
200 0
```

### 错误类型

调用失败时检查返回的 error，可用 `errors.As` 识别具体类型：

| 错误类型 | 含义 | 可读取的字段 |
| --- | --- | --- |
| `*sandbox.APIError` | 云服务返回的错误 | `StatusCode`、`Code`、`RawCode`、`Message`、`RequestID`、`Headers`、`Details`、`AccessDeniedDetail` |
| `*sandbox.UnsupportedError` | 当前 preview 无法执行所传选项 | `Action`、`Reason` |
| `*sandbox.ControlValidationError` | 请求参数或返回字段不符合方法约定 | `Operation`、`Direction`、`Field`。请求阶段报错时尚未产生云端请求 ID |
| `*sandbox.TemplateOperationError` | 多规格模板操作未完成 | 普通错误表示整次操作失败。需要核对云资源时读取 `TemplateID`（已知默认档）、`RemainingTemplateIDs`、`FailedTemplateID`、`MissingSizes`、`CreationMarker` 和 `RequestIDs`。可用 `errors.As` 检查 `Cause` 中保留的服务错误 |
| `*sandbox.TeamKeyError` | 无法为 Team 选取可用的 API Key | `Reason` |
| `*sandbox.ContractError` | 服务响应不符合约定 | `Action`、`Field`、`SandboxID`、`StatusCode`、`RequestID`。创建回执无法完整解码但已确认 `SandboxID` 时，可用该 ID 核对实例 |
| `*sandbox.PaginationError` | 分页契约错误 | `Action`、`Reason`、`RequestID`、`LastResult`（服务返回的该页）。原因包括缺少条目列表、游标不是字符串、游标重复、达到页数上限仍有未读记录 |
| `*sandbox.CommandExitError` | 命令以非零状态退出 | `Result`（同一份输出和退出码） |
| `*sandbox.EnvdVersionError` | 实例 envd 不支持所请求功能 | `Option`、`Required`、`Actual` |

未显式设置 `Retries` 时，多规格模板所需的模板详情、模板列表及按模板筛选实例的读请求遇到 429、502、503、504 或临时网络故障时，每个读请求最多尝试三次。显式设置后，仅在服务返回 429 且给出有效 `Retry-After` 时，按指定次数重试。权限或参数错误、证书错误和取消会直接返回。SDK 只提交一次模板写请求。写入结果未知时，先按资源 ID 核实，再决定是否重试。

从本次结果的 `ResponseMetadata.EnvelopeFields` 读取服务实际返回的 `success`、`httpStatusCode`，以及 API Key 回包顶层的 `ipWhitelist` 和 `ipBlacklist`。实际 HTTP 状态在 `ResponseMetadata.StatusCode`。

## Sandbox

### Sandbox.Create

**入参**

用 TemplateID、TemplateName、SnapshotID、SnapshotName 中的一项选择启动来源。CPU 和 MemorySize 须同时指定或同时省略。指定规格时，SDK 按模板 ID 或名称查询云上可用规格，启动匹配的一档。省略规格时，直接传物理 ID 会启动对应档位，传受管模板的公开名称会启动已核实的默认档。快照恢复时省略这两项。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Connection` | `*DataConnection` | 非必填 | 实例连接选项。URL、DirectURL、Version、RequestTimeout、APIHeaders、Proxy 和 Logger 均可单独指定 |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `*string` | 非必填 | 模板 ID。选规格需 sandbox:GetTemplate。用默认档 ID 启动默认档只查该 ID。需要查其他档时还需 sandbox:ListTemplates。省略规格也可传当前 Team 可用的模板别名 |
| `TemplateName` | `*string` | 非必填 | 模板名称或 `名称:构建标签`。按受管公开名称选规格时需要模板列表权限。列表缺少规格时还需读取详情 |
| `SnapshotID` | `*string` | 非必填 | 快照 UUID，由实例服务解析 |
| `SnapshotName` | `*string` | 非必填 | 快照限定名，使用 `TeamName/name[:tag]` |
| `Timeout` | `*int32` | 非必填 | 实例运行时限，0 至 604800 秒。显式的 0 和小于 60 的秒数均按原值提交 |
| `OnTimeout` | `*string` | 非必填 | 到期动作。`"kill"` 终止，`"pause"` 请求完整暂停，`"pause_filesystem"` 请求只保留文件系统。省略时由服务采用默认值 |
| `AutoPauseMemory` | `*bool` | 非必填 | 本次超时暂停是否保留内存。true、false 按原值提交，省略交由服务。`OnTimeout="pause_filesystem"` 自带 false，与显式 true 冲突 |
| `AutoResume` | `*bool` | 非必填 | 显式传值会作为网关的 `autoResume.enabled` 提交。杭州创建时设为 true 并省略 OnTimeout，或配合 OnTimeout="kill"，均收到带请求 ID 的 400。需要自动恢复时可搭配 OnTimeout="pause" |
| `Metadata` | `map[string]string` | 非必填 | 字符串键值对。可传现网的 `fc.sandbox.storage.*` 挂载配置、`fc.sandbox.auth.role`、`layerTemplateMounts` 和调用方的 `abx:profile-*` |
| `Secure` | `*bool` | 非必填 | 是否要求 envd 实例令牌。默认 true，业务端口的访问由网络策略控制 |
| `LayerTemplateMounts` | `[]LayerTemplateMount` | 非必填 | 每项的 MountDir 是实例目录，LayerTemplates 中的 LayerTemplateID 为 Layer 模板 ID |
| `MCP` | `map[string]any` | 非必填 | 发给实例创建接口的 MCP JSON 对象。保留嵌套键、值和显式空对象；配置服务的运行由所选模板承接 |
| `EnvVars` | `map[string]string` | 非必填 | 实例环境变量 |
| `Network` | `*SandboxNetworkCreate` | 非必填 | 网络策略。AllowPublicTraffic 设为 false 时，访问业务端口需要令牌 |
| `Network.AllowInternetAccess` | `*bool` | 非必填 | 默认是否允许实例访问互联网 |
| `Network.HTTPSPorts` | `[]int` | 非必填 | 提交到网关的 HTTPS 端口列表，空切片提交空数组。杭州创建时只传该网络字段返回 400，同时显式设置 AllowInternetAccess 和 AllowPublicTraffic 后返回 201。SDK 按传入值提交，该次网关到实例仍使用 HTTP |
| `Network.AllowPublicTraffic` | `*bool` | 非必填 | 是否允许匿名访问实例的公网业务端口 |
| `Network.AllowOut` | `[]string` | 非必填 | 允许出站访问的目标列表 |
| `Network.DenyOut` | `[]string` | 非必填 | 禁止出站访问的目标列表 |
| `Network.MaskRequestHost` | `*string` | 非必填 | 转发到实例时使用的 Host 模板 |
| `Network.Rules` | `map[string][]HTTPHeaderRule` | 非必填 | 以目标主机为键。同一主机的多条规则按输入顺序提交，也可提交空规则。服务身份规则可用 `@fc.sandbox.identity` |
| `Network.EgressProxy` | `Optional[SandboxEgressProxyConfig]` | 非必填 | 可填写指针字段 Address、Username、Password。用 `sandbox.Some(sandbox.SandboxEgressProxyConfig{})` 发送空对象，用 `sandbox.Null[sandbox.SandboxEgressProxyConfig]()` 发送 null。杭州对配置代理地址的请求返回 400 及请求 ID。 |
| `Network.Rules[host][].Transform` | `*HTTPHeaderTransform` | 非必填 | 省略时不发送 transform，传 `&sandbox.HTTPHeaderTransform{}` 时发送空对象 |
| `Network.Rules[host][].Transform.TLSSkipVerify` | `*bool` | 非必填 | 是否跳过目标服务 TLS 证书验证。设置此字段时，规则的主机键须带端口，如 `example.com:443` |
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
| `IAM.ManagedIdentity.OAuth` | `*OAuthConfiguration` | 非必填 | M2M 的每项接受 Provider、Scopes 和 CustomParameters。UserFederation 的每项只填 Provider，委托身份使用 UserID 或 Jwt；授权可传 AuthorizationState、CallbackURL |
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
| `VolumeMounts[].Path` | `string` | 必填 | 实例内的绝对路径。规范化后各挂载位置必须不同，不能取 `/`、`/bin`、`/opt`、`/var`、`/dev`，也不能含以点开头的目录名 |
| `SandboxID` | `*string` | 非必填 | 使用获准的自定义实例 ID |
| `CPU` | `*float32` | 非必填 | 正整核，与 MemorySize 同时指定或同时省略，只填一项返回错误 |
| `MemorySize` | `*int32` | 非必填 | 正整数，单位 MB，1 至 2147483647，与 CPU 同时指定 |

应用 OAuth 配置可在 M2m 中按提供商填写 Scopes 和 CustomParameters。用户委托的提供商通过访问目标的 Network.Rules 请求头引用，例如 `${fc.sandbox.identity.oauth.userFederation:提供商名}`。UserID 与 Jwt 中选一项。授权回调同时填写 AuthorizationState、CallbackURL。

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
| `Sandbox.CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Sandbox.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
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
| `Sandbox.ResourceTags` | `[]ResourceTagInfo` | 始终为 nil | 云资源标签。 |
| `Sandbox.TemplateID` | `*string` | 可缺 | 已核实多规格模板时返回默认档的真实 ID。其他情况取服务回执，可能为云模板名或缺省 |
| `Sandbox.TemplateName` | `*string` | 可缺 | 模板名称 |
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
| `Sandbox.ExtraFields` | `map[string]any` | 可缺 | 可读取实例网关实际返回的额外字段，原始 memoryMB、diskSizeMB 以 MiB 计 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `sb.Result.ResponseMetadata.StatusCode`、`sb.Result.ResponseMetadata.RequestID`。

创建回包格式错误时，可用 `errors.As` 取得 `*sandbox.ContractError`，读取已核实的 `SandboxID`、`TemplateID`、`RequestID` 和 `StatusCode`。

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

### Sandbox.List

**入参**

TemplateID 可筛选从固定模板或同一多规格模板直接启动的实例。每次筛选一页实例，空页也可有 NextToken。疑似匹配的实例来源无法核实时返回错误。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |
| `TemplateID` | `*string` | 非必填 | 固定模板的 ID，或多规格模板其中任一档的 ID |
| `TemplateName` | `*string` | 非必填 | 当前 Team 的完整模板名称，区分大小写。与 TemplateID 互斥 |
| `MaxResults` | `*int` | 非必填 | 服务默认 `20`，范围 1 至 100 |
| `ResourceTags` | `[]ResourceTag` | 非必填 | 全部标签应匹配，按原生 POP 查询 |
| `ResourceTags[].TagKey` | `string` | 必填 | 标签键 |
| `ResourceTags[].TagValue` | `string` | 必填 | 标签值 |
| `Metadata` | `map[string]string` | 非必填 | 按实例元数据键值筛选。翻页时沿用相同条件 |
| `Order` | `*string` | 非必填 | 按启动时间的排序请求，`asc` 或 `desc`。每页沿用 |
| `StartedAfter` | `*string` | 非必填 | ISO 8601 时间字符串，如 `2026-12-01T00:00:00+08:00`。可用 `t.Format(time.RFC3339Nano)` 设置 |
| `State` | `[]string` | 非必填 | 省略时按服务默认范围查询。可传显式状态，包括 `terminated` |

`Order` 和 `StartedAfter` 随每页交给网关。杭州实测传入未来时间仍可返回较早实例，更换排序方向也可得到相同顺序。

按普通模板名或资源标签查询时，SDK 使用 RAM 签名调用生产 POP 的 `ListSandboxes`。名称匹配实例记录的完整云模板名，历史模板也可以命中。普通物理名与多规格模板公开名相同时，优先返回原生名称匹配。首页为空且没有后续游标时，具备模板读取权限的调用者还可查询受管多规格模板的成员。普通名称没有匹配项时返回空页。省略状态时查询 running、paused。按已知物理 ID 查询保留已有的成员校验。

按历史物理 `TemplateID` 查询时，模板详情返回 `404 TemplateNotFound` 后，SDK 仍以该 ID 查询实例。仅用 ID、状态和资源标签筛选时，地域 POP 请求需要 `sandbox:ListSandboxes`，每页返回自己的请求 ID。模板读取被拒绝时会收到原服务错误。

`TemplateName` 与非空 `Metadata` 同传时，SDK 需要模板读取权限，在当前 Team 解析唯一模板 ID 后按实例元数据查询。`Metadata` 和资源标签各自支持筛选，同时提供非空元数据和非空标签会返回错误。空映射和空标签数组保留在 `page.Query` 中。

**出参**

返回 `*sandbox.SandboxPage`。`page.Query` 保留调用者传入的参数，每页都有独立副本。可从 `page.Query.TemplateName`、`page.Query.MaxResults`、`page.Query.Order` 和 `page.Query.StartedAfter` 读取名称、请求页大小及排序和时间条件。按原生 POP 查询时，可从 `page.Code`、`page.Message`、`page.RequestID`、`page.MaxResults` 读取该次实收字段。从实例网关按 ID 过滤时，`page.MaxResults` 表示 SDK 采用的页大小。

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
| `Sandboxes[].CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Sandboxes[].MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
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
| `Sandboxes[].ResourceTags` | `[]ResourceTagInfo` | 可缺 | 生产 POP 实例项实际返回的资源标签 |
| `Sandboxes[].ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Sandboxes[].ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Sandboxes[].TemplateID` | `*string` | 可缺 | 原生名称或标签匹配时为实例记录的模板 ID。按真实 ID 或多规格模板成员筛选时为固定模板或默认档的真实 ID |
| `Sandboxes[].TemplateName` | `*string` | 可缺 | 模板名称 |
| `Sandboxes[].SnapshotID` | `*string` | 可缺 | 服务返回的源快照 ID。 |
| `Sandboxes[].EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Sandboxes[].Timeout` | `*int64` | 可缺 | 原生 POP 返回时可读，表示实例总超时时长，单位为秒 |
| `Sandboxes[].OnTimeout` | `*string` | 可缺 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `Sandboxes[].AutoResume` | `*bool` | 可缺 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `Sandboxes[].IdleTimeout` | `*int64` | 可缺 | 原生 POP 返回时可读，表示空闲超时，单位为秒 |
| `Sandboxes[].PausedRetention` | `*int64` | 可缺 | 原生 POP 返回时可读，表示暂停后的保留时长，单位为秒 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `Sandboxes[].ExtraFields` | `map[string]any` | 可缺 | 生产 POP 实例项可含 teamName、resourceGroupID、autoPause，内存和磁盘以 MB 读取。实例网关可含 accountID、userID、sandboxIdleTimeoutInSeconds、secure、alias、clientID、envdVersion 和以 MiB 计的原始 memoryMB、diskSizeMB |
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

TemplateID 为实例服务返回的模板标识。CPU、MemorySize 为实例的实际规格。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 实例 ID |

**出参**

返回 `*sandbox.SandboxInfo`。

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
| `CPU` | `*float64` | 可缺 | vCPU 核数 |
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
| `ResourceTags` | `[]ResourceTagInfo` | 始终为 nil | 云资源标签。 |
| `TemplateID` | `*string` | 可缺 | 实例服务返回的模板标识，可能为云模板名或缺省 |
| `TemplateName` | `*string` | 可缺 | 模板名称 |
| `SnapshotID` | `*string` | 可缺 | 服务返回的源快照 ID。 |
| `EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Timeout` | `*int64` | 始终为 nil | 实例总超时时长，单位秒。 |
| `OnTimeout` | `*string` | 可缺 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `AutoResume` | `*bool` | 可缺 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `IdleTimeout` | `*int64` | 始终为 nil | 空闲超时，单位秒。 |
| `PausedRetention` | `*int64` | 始终为 nil | 暂停后的保留时长，单位秒。 |
| `ExtraFields` | `map[string]any` | 可缺 | 可读取实际返回的 accountID、userID、sandboxIdleTimeoutInSeconds、secure、alias、clientID、envdVersion、memoryMB、diskSizeMB。原始容量单位为 MiB |
| `ExtraFields["envdAccessToken"]` | `any` | 可缺 | 本次详情实际返回的实例令牌 |
| `Network.Rules` | `Optional[map[string][]map[string]any]` | 可缺 | 返回的目标主机和请求头规则 |
| `Network.EgressProxy` | `Optional[SandboxEgressProxyConfig]` | 非必填 | 可填写指针字段 Address、Username、Password。用 `sandbox.Some(sandbox.SandboxEgressProxyConfig{})` 发送空对象，用 `sandbox.Null[sandbox.SandboxEgressProxyConfig]()` 发送 null。杭州对配置代理地址的请求返回 400 及请求 ID。 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
if err != nil { return err }
if result.State != nil && result.OnTimeout != nil && result.CPU != nil {
    fmt.Println(*result.State, *result.OnTimeout, *result.CPU)
}
```

**实际输出**

```text
running kill 2
```

### Sandbox.Update

**入参**

Timeout 和 Network 每次只能修改一项。成功时返回的 SandboxInfo 可以没有实例字段。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 实例 ID |
| `Timeout` | `*int` | 非必填 | 实例运行时限，1 至 604740 秒，按原值提交 |
| `Network` | `*SandboxNetworkUpdate` | 非必填 | 完整的网络策略，包含本次要保留的所有规则 |
| `Network.AllowOut` | `[]string` | 非必填 | 允许出站访问的目标列表 |
| `Network.DenyOut` | `[]string` | 非必填 | 禁止出站访问的目标列表 |
| `Network.AllowInternetAccess` | `*bool` | 非必填 | 默认是否允许实例访问互联网 |
| `Network.HTTPSPorts` | `[]int` | 非必填 | 提交到网关的 HTTPS 端口列表，空切片提交空数组。杭州运行中显式更新端口返回 204，该次网关到实例的连接仍使用 HTTP |
| `Network.Rules` | `Optional[map[string][]HTTPHeaderRule]` | 非必填 | 以目标主机为键。同一主机的多条规则按输入顺序提交，也可提交空规则。服务身份规则可用 `@fc.sandbox.identity` |
| `Network.EgressProxy` | `Optional[SandboxEgressProxyConfig]` | 非必填 | 可填写指针字段 Address、Username、Password。用 `sandbox.Some(sandbox.SandboxEgressProxyConfig{})` 发送空对象，用 `sandbox.Null[sandbox.SandboxEgressProxyConfig]()` 发送 null。杭州对配置代理地址的请求返回 400 及请求 ID。 |
| `Network.Rules[host][].Transform` | `*HTTPHeaderTransform` | 非必填 | 省略时不发送 transform，传 `&sandbox.HTTPHeaderTransform{}` 时发送空对象 |
| `Network.Rules[host][].Transform.TLSSkipVerify` | `*bool` | 非必填 | 是否跳过目标服务 TLS 证书验证。设置此字段时，规则的主机键须带端口，如 `example.com:443` |
| `Network.Rules[host][].Transform.Headers` | `map[string]string` | 非必填 | 请求头键值对，保留服务识别的原始键名 |
| `Network.Rules[host][].Transform.HeaderValueReplacements` | `[]HeaderValueReplacement` | 非必填 | 请求头值的替换规则 |
| `Network.Rules[host][].Transform.HeaderValueReplacements[].Placeholder` | `string` | 必填 | 要替换的占位文本 |
| `Network.Rules[host][].Transform.HeaderValueReplacements[].Value` | `string` | 必填 | 替换后的值 |

使用 `sandbox.Null[map[string][]sandbox.HTTPHeaderRule]()` 请求清空网络规则。给运行中的实例增加挂载使用 `sb.AppendMounts`。

**出参**

返回 `*sandbox.SandboxInfo`。

按实例 ID 修改超时时间时，服务可返回 HTTP 204。实例字段可能为 `nil`。所有可读业务字段与 [Sandbox.GetInfo](#sandboxgetinfo) 相同，公共响应信息在 `result.ResponseMetadata`。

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
| `ResourceTags` | `[]ResourceTagInfo` | HTTP 204 时为 nil | 云资源标签。 |
| `TemplateID` | `*string` | HTTP 204 时为 nil | 实例服务返回的模板标识，可能为云模板名或缺省 |
| `TemplateName` | `*string` | HTTP 204 时为 nil | 模板名称 |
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
| `InlineVolumeMounts` | `*InlineVolumeMounts` | 非必填 | 新增的内联挂载，可传 OSS、AgenticFS、AgenticBucket、JuiceFS |

创建模板时将 `BuildConfig.InstallStorageClients` 设为 `sandbox.Ptr(true)`，安装存储客户端。给实例配置可访问目标 Bucket 的执行角色，启动实例后即可追加已注册的 OSS 卷。

用 `sb.AppendMounts` 时省略 `TeamID`、`SandboxID` 即可。显式传入与该句柄不符的 ID 会在发请求前返回错误。每次只提交新增的挂载。重复提交同一个挂载时可收到服务错误。OSS 的 MountPoints 项含 BucketName、BucketPath、Endpoint、MountDir、ReadOnly。AgenticFS 支持 UserID、GroupID，挂载点含 ServerAddr、MountDir。AgenticBucket 的挂载点还可传 AgenticBucket。JuiceFS 可传 Envs（保留 `BASE_URL` 等键的原始拼写），每个挂载点含 VolumeName、MountDir、RemoteDir、Token、Args。字段是否适用取决于后端和实例权限。[阿里云追加挂载说明](https://help.aliyun.com/zh/agent-sandbox/append-mount-volume)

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
| `Connection` | `*DataConnection` | 非必填 | 实例连接选项。URL、DirectURL、Version、RequestTimeout、APIHeaders、Proxy 和 Logger 均可单独指定 |
| `Retries` | `*int` | 非必填 | 同一实例连接的 429 重试次数，要求有效 Retry-After 且在截止时间内。默认 0 |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 实例 ID。连接已暂停的实例会恢复运行 |
| `Timeout` | `*int` | 非必填 | 重新连接后的时限，1 至 604740 秒，省略时由网关决定默认值 |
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
| `Sandbox.CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Sandbox.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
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
| `Sandbox.ResourceTags` | `[]ResourceTagInfo` | 始终为 nil | 云资源标签。 |
| `Sandbox.TemplateID` | `*string` | 可缺 | 实例服务返回的模板标识，可能为云模板名或缺省 |
| `Sandbox.TemplateName` | `*string` | 可缺 | 模板名称 |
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
| `Sandbox.ExtraFields` | `map[string]any` | 可缺 | 可读取实际返回的 accountID、userID、sandboxIdleTimeoutInSeconds、secure、alias、clientID、envdVersion、memoryMB、diskSizeMB。原始容量单位为 MiB |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `sb.Result.ResponseMetadata.StatusCode`、`sb.Result.ResponseMetadata.RequestID`。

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
| `Protocol` | `*string` | 非必填 | TCP，默认 `tcp` |

**出参**

返回 `*sandbox.L4EndpointInfo`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Host` | `string` | 必返 | 主机地址 |
| `Port` | `int32` | 必返 | 对外分配的端口（1–65535） |
| `InternalPort` | `int32` | 必返 | 实例内的目标端口 |
| `Protocol` | `string` | 必返 | 传输协议，值为 `tcp` |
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

## Template

### Template.ListAvailable

按页读取当前 Team 在该地域可见的物理模板。使用 RAM 模板列表可按公开名称前缀和资源标签筛选，或查看多规格模板。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 可设置取消和超时 |
| `TeamID` | `string` | 必填 | 当前 Key 绑定的 Team ID。使用 RAM 查找已有 Key 时用于限定 Team |
| `Limit` | `*int` | 非必填 | 可选整数。省略时由网关决定页大小，显式值按原值提交 |
| `NextToken` | `*string` | 非必填 | 使用上一页返回的游标 |

**出参**　`AvailableResourcePage`。

| 出参字段 | 类型 | 含义 |
| --- | --- | --- |
| `page.Items` | `[]map[string]any` | 网关返回的每条记录，保留原字段名及值 |
| `page.NextToken` | `*string` | 响应中的续页游标。缺省或空串表示已结束 |
| `page.ResponseMetadata` | `ResponseMetadata` | 本次 HTTP 状态、请求 ID 和公共响应头 |

每项的 `templateID` 可用于启动实例。杭州回包还提供了 `aliases`、`names`、`public`、`cpuCount`、`memoryMB`、`diskSizeMB`、`buildID`、`buildStatus`、`buildCount`、`spawnCount`、`envdVersion`、`createdAt`、`updatedAt`、`lastSpawnedAt`、`createdBy`、`accountID`、`userID`。请按字段是否存在读取。

通过 `page.ResponseMetadata.RequestID` 读取本次请求 ID。

**调用及输出**

```go
page, err := client.Template.ListAvailable(ctx, sandbox.ListAvailableTemplatesRequest{TeamID: teamID, Limit: sandbox.Ptr(1)})
if err != nil { return err }
fmt.Println(len(page.Items), page.NextToken != nil, page.ResponseMetadata.StatusCode)
```

在杭州运行该示例得到以下输出。

```text
1 true 200
```

### Template.Exists

查询地域模板别名是否存在。该别名路径返回 403 时按 E2B 约定返回 true，404 返回 false。获取 Team Key 失败或其他服务错误可从 `*sandbox.APIError` 读取状态及请求 ID。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制取消与调用期限 |
| `TeamID` | `string` | 必填 | 此地域的 Team Key 所属 Team |
| `Name` | `string` | 必填 | 模板名称或带命名空间的别名 |

**出参**

返回 `bool`。成功路径只返回布尔值。

**调用**

```go
v, err := client.Template.Exists(ctx, sandbox.TemplateExistsRequest{TeamID: teamID, Name: alias})
if err != nil { return err }
fmt.Println(v)
```

杭州对一个可见模板返回 `true`，查询不存在的名称返回 `false`。

### Template.AliasExists

查询地域模板别名是否存在。该别名路径返回 403 时按 E2B 约定返回 true，404 返回 false。获取 Team Key 失败或其他服务错误可从 `*sandbox.APIError` 读取状态及请求 ID。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制取消与调用期限 |
| `TeamID` | `string` | 必填 | 此地域的 Team Key 所属 Team |
| `Alias` | `string` | 必填 | 模板名称或带命名空间的别名 |

**出参**

返回 `bool`。成功路径只返回布尔值。

**调用**

```go
v, err := client.Template.AliasExists(ctx, sandbox.TemplateAliasExistsRequest{TeamID: teamID, Alias: alias})
if err != nil { return err }
fmt.Println(v)
```

杭州对一个可见模板返回 `true`，查询不存在的名称返回 `false`。

### Template.GetTags

按模板 ID 或名称查询已赋予各构建的标签。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制取消与调用期限 |
| `TeamID` | `string` | 必填 | 此地域的 Team Key 所属 Team |
| `TemplateID` | `string` | 必填 | 模板 ID 或带命名空间的名称 |

**出参**

| 出参字段 | 类型 | 含义 |
| --- | --- | --- |
| `Items` | `[]map[string]any` | 每项保留网关原字段 |
| `Items[i]["tag"]` | `string` | 构建标签 |
| `Items[i]["buildID"]` | `string` | 标签关联的构建 ID |
| `Items[i]["createdAt"]` | `string` | 服务返回的创建时间 |
| `ResponseMetadata.StatusCode` | `int` | 本次响应的 HTTP 状态 |
| `ResponseMetadata.RequestID` | `string` | 本次请求 ID；服务省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 本次响应可读的公共头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 本次外层公共信息 |

**调用**

```go
v, err := client.Template.GetTags(ctx, sandbox.GetTemplateTagsRequest{TeamID: teamID, TemplateID: templateID})
if err != nil { return err }
fmt.Println(v.ResponseMetadata.StatusCode, len(v.Items), v.ResponseMetadata.RequestID != "")
```

杭州一次实际输出为 `200 1 true`。

### Template.GetBuildStatus

按一个构建的真实 ID 查询状态及日志。可从物理模板列表取得 templateID 和 buildID。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制取消与调用期限 |
| `TeamID` | `string` | 必填 | 此地域的 Team Key 所属 Team |
| `TemplateID` | `string` | 必填 | 模板 ID 或名称 |
| `BuildID` | `string` | 必填 | 要查询的构建 ID |
| `LogsOffset` | `*int` | 非必填 | 日志起始偏移，省略时由服务决定 |

**出参**

| 出参字段 | 类型 | 含义 |
| --- | --- | --- |
| `TemplateID` | `string` | 模板 ID |
| `BuildID` | `string` | 构建 ID |
| `Status` | `string` | 构建状态 |
| `Logs` | `[]string` | 服务的文本日志 |
| `LogEntries` | `[]map[string]any` | 结构化日志，保留服务字段 |
| `Reason` | `Optional[map[string]any]` | 服务返回的原因对象或空值 |
| `ExtraFields` | `map[string]any` | 附加响应字段 |
| `ResponseMetadata.StatusCode` | `int` | 本次响应的 HTTP 状态 |
| `ResponseMetadata.RequestID` | `string` | 本次请求 ID；服务省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 本次响应可读的公共头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 本次外层公共信息 |

**调用**

```go
v, err := client.Template.GetBuildStatus(ctx, sandbox.GetTemplateBuildStatusRequest{TeamID: teamID, TemplateID: templateID, BuildID: buildID, LogsOffset: sandbox.Ptr(0)})
if err != nil { return err }
fmt.Println(v.Status, len(v.LogEntries), v.ResponseMetadata.StatusCode, v.ResponseMetadata.RequestID != "")
```

杭州一次实际输出为 `ready 3 200 true`。

### Template.AssignTags

在指定模板的构建上分配标签，一次提交整个列表。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制取消与调用期限 |
| `TeamID` | `string` | 必填 | 此地域的 Team Key 所属 Team |
| `TargetName` | `string` | 必填 | 如 templateName:sourceTag，指向目标构建 |
| `Tags` | `[]string` | 必填 | 一个或多个标签，元素保持传入的顺序 |

**出参**

| 出参字段 | 类型 | 含义 |
| --- | --- | --- |
| `BuildID` | `string` | 服务指定的构建 ID |
| `Tags` | `[]string` | 服务返回的标签 |
| `ExtraFields` | `map[string]any` | 附加响应字段 |
| `ResponseMetadata.StatusCode` | `int` | 本次响应的 HTTP 状态 |
| `ResponseMetadata.RequestID` | `string` | 本次请求 ID；服务省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 本次响应可读的公共头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 本次外层公共信息 |

**调用**

```go
v, err := client.Template.AssignTags(ctx, sandbox.AssignTemplateTagsRequest{TeamID: teamID, TargetName: source, Tags: []string{"release"}})
if err != nil { return err }
fmt.Println(v.ResponseMetadata.StatusCode, v.ResponseMetadata.RequestID != "")
```

杭州一次调用输出 `201 true`，回执含提交的标签，构建 ID 与来源相同。随后三次查询标签列表均未看见本次新增标签。

### Template.RemoveTags

从指定模板移除标签，一次提交整个列表。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制取消与调用期限 |
| `TeamID` | `string` | 必填 | 此地域的 Team Key 所属 Team |
| `Name` | `string` | 必填 | 模板名称 |
| `Tags` | `[]string` | 必填 | 要移除的标签 |

**出参**

| 出参字段 | 类型 | 含义 |
| --- | --- | --- |
| `RequestID` | `*string` | 正文或响应头中的请求 ID |
| `Code` | `*string` | 服务可返回的状态码 |
| `Message` | `*string` | 服务消息 |
| `ExtraFields` | `map[string]any` | 附加响应字段 |
| `ResponseMetadata.StatusCode` | `int` | 本次响应的 HTTP 状态 |
| `ResponseMetadata.RequestID` | `string` | 本次请求 ID；服务省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 本次响应可读的公共头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 本次外层公共信息 |

**调用**

```go
v, err := client.Template.RemoveTags(ctx, sandbox.RemoveTemplateTagsRequest{TeamID: teamID, Name: templateName, Tags: []string{"release"}})
if err != nil { return err }
fmt.Println(v.ResponseMetadata.StatusCode, v.ResponseMetadata.RequestID != "")
```

杭州一次调用输出 `204 true`，之后查询标签列表未见本次移除的标签。

### Template.Build

提交模板配方并等待构建完成。回调按顺序收到提交消息和服务构建日志。服务报告 ready 且剩余日志读取完毕时，方法返回。使用当前地域和 Team 的 API Key。已经分配两个 ID 后遇到错误时，可通过 `errors.As(err, &buildErr)` 取得 `*sandbox.TemplateBuildError`，读取 `TemplateID`、`BuildID`、申请时的 `RequestMetadata.RequestID` 和失败请求的 `ResponseMetadata.RequestID`。云端拒绝的原因可从其包装的 `*sandbox.APIError` 读取，构建以 error 结束时，`buildErr.Error()` 提供服务返回的原因，`APIError.Details` 保留服务返回的步骤、日志和附加字段。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 在调用方设定整体截止时间或取消 |
| `TeamID` | `string` | 必填 | 执行构建的 Team |
| `Template` | `TemplateBuildConfig` | 必填 | 用 FromImage、FromTemplate 或其他配方构造方法准备镜像、步骤和启动命令 |
| `Name` | `string` | 非必填 | 名称，可含 name:tag。与 Alias 至少填写一项 |
| `Alias` | `string` | 非必填 | 兼容名称；与 Name 同传时按 Name 提交 |
| `Tags` | `[]string` | 非必填 | 构建标签，nil 省略，显式空切片发送空数组 |
| `CPUCount` | `*int` | 非必填 | CPU 核数 |
| `MemoryMB` | `*int` | 非必填 | 内存，单位 MiB |
| `MinFreeDiskMB` | `*int` | 非必填 | 构建后请求的最小空闲空间，单位 MiB。传 sandbox.Ptr(0) 保留零值 |
| `SkipCache` | `bool` | 非必填 | 跳过构建缓存，默认 false |
| `OnBuildLogs` | `func(slog.Record)` | 非必填 | 回调读取 Time、Level、Message，也可传入 sandbox.DefaultBuildLogger(nil) |

通过客户端或单次请求设置 HTTP 请求头和超时。COPY 需要上传时使用服务签发的 URL 和头。上传缺省时限为一小时，显式请求时限优先。杭州一次 COPY 请求获得了缓存命中回执，随后服务拒绝了该模板的构建步骤，启动请求返回 400。

**出参**

返回 `*sandbox.TemplateBuildResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `TemplateID` | `string` | 必返 | 申请构建返回的模板 ID |
| `BuildID` | `string` | 必返 | 本次构建 ID |
| `Name` | `string` | 必返 | 本次提交的模板名称 |
| `Alias` | `string` | 必返 | 本次提交的名称，与 Name 相同 |
| `Tags` | `[]string` | 必返 | 申请构建回包中的标签 |
| `ExtraFields` | `map[string]any` | 必返 | 申请回包中的其他字段，包括服务实际返回的 names、aliases 和 public |
| `RequestMetadata` | `ResponseMetadata` | 必返 | 第一次申请构建的响应；通过 StatusCode、RequestID 和 Headers 读取 |
| `ResponseMetadata` | `ResponseMetadata` | 必返 | 第二次启动构建的响应 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 启动构建的 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 可缺 | 启动请求 ID，服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 本次响应的公共头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 外层响应的信息 |

**调用**

```go
recipe, err := sandbox.FromImage(image)
if err != nil { return err }
result, err := client.Template.Build(ctx, sandbox.BuildTemplateRequest{
    TeamID: teamID, Template: recipe, Name: name,
})
if err != nil { return err }
fmt.Println(result.RequestMetadata.StatusCode, result.ResponseMetadata.StatusCode,
    result.TemplateID != "", result.BuildID != "", result.ResponseMetadata.RequestID != "")
```

杭州的一次普通镜像配方调用输出如下。前台约 4.14 秒返回，按回执两个 ID 查询为 ready，有 6 条结构化日志。删除后按模板 ID 查询得到 404。

```text
202 202 true true true
```

### Template.BuildInBackground

提交模板配方。服务受理启动请求后返回模板 ID 和构建 ID，可以用这两个 ID 调用 `Template.GetBuildStatus`。回调在这个方法里接收提交消息。使用当前地域和 Team 的 API Key。已经分配两个 ID 后遇到错误时，可通过 `errors.As(err, &buildErr)` 取得 `*sandbox.TemplateBuildError`，读取 `TemplateID`、`BuildID`、申请时的 `RequestMetadata.RequestID` 和失败请求的 `ResponseMetadata.RequestID`。云端拒绝的原因可从其包装的 `*sandbox.APIError` 读取，构建以 error 结束时，`buildErr.Error()` 提供服务返回的原因，`APIError.Details` 保留服务返回的步骤、日志和附加字段。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 在调用方设定整体截止时间或取消 |
| `TeamID` | `string` | 必填 | 执行构建的 Team |
| `Template` | `TemplateBuildConfig` | 必填 | 用 FromImage、FromTemplate 或其他配方构造方法准备镜像、步骤和启动命令 |
| `Name` | `string` | 非必填 | 名称，可含 name:tag。与 Alias 至少填写一项 |
| `Alias` | `string` | 非必填 | 兼容名称；与 Name 同传时按 Name 提交 |
| `Tags` | `[]string` | 非必填 | 构建标签，nil 省略，显式空切片发送空数组 |
| `CPUCount` | `*int` | 非必填 | CPU 核数 |
| `MemoryMB` | `*int` | 非必填 | 内存，单位 MiB |
| `MinFreeDiskMB` | `*int` | 非必填 | 构建后请求的最小空闲空间，单位 MiB。传 sandbox.Ptr(0) 保留零值 |
| `SkipCache` | `bool` | 非必填 | 跳过构建缓存，默认 false |
| `OnBuildLogs` | `func(slog.Record)` | 非必填 | 回调读取 Time、Level、Message，也可传入 sandbox.DefaultBuildLogger(nil) |

通过客户端或单次请求设置 HTTP 请求头和超时。COPY 需要上传时使用服务签发的 URL 和头。上传缺省时限为一小时，显式请求时限优先。杭州一次 COPY 请求获得了缓存命中回执，随后服务拒绝了该模板的构建步骤，启动请求返回 400。

**出参**

返回 `*sandbox.TemplateBuildResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `TemplateID` | `string` | 必返 | 申请构建返回的模板 ID |
| `BuildID` | `string` | 必返 | 本次构建 ID |
| `Name` | `string` | 必返 | 本次提交的模板名称 |
| `Alias` | `string` | 必返 | 本次提交的名称，与 Name 相同 |
| `Tags` | `[]string` | 必返 | 申请构建回包中的标签 |
| `ExtraFields` | `map[string]any` | 必返 | 申请回包中的其他字段，包括服务实际返回的 names、aliases 和 public |
| `RequestMetadata` | `ResponseMetadata` | 必返 | 第一次申请构建的响应；通过 StatusCode、RequestID 和 Headers 读取 |
| `ResponseMetadata` | `ResponseMetadata` | 必返 | 第二次启动构建的响应 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 启动构建的 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 可缺 | 启动请求 ID，服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 本次响应的公共头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 外层响应的信息 |

**调用**

```go
recipe, err := sandbox.FromImage(image)
if err != nil { return err }
result, err := client.Template.BuildInBackground(ctx, sandbox.BuildTemplateRequest{
    TeamID: teamID, Template: recipe, Name: name,
})
if err != nil { return err }
fmt.Println(result.RequestMetadata.StatusCode, result.ResponseMetadata.StatusCode,
    result.TemplateID != "", result.BuildID != "", result.ResponseMetadata.RequestID != "")
```

杭州的一次普通镜像配方调用输出如下。后台约 0.30 秒返回，按两个 ID 立即查询为 building，之后查询为 ready。删除后按模板 ID 查询得到 404。

```text
202 202 true true true
```

### Template.Create

**入参**

普通模板同时填写 `RuntimeConfig.CPU` 和 `RuntimeConfig.MemorySize` 时，这组值就是默认规格。默认档先创建。去重后共 10 档时，默认档取得真实 ID 后，SDK 并发提交其余 9 档。SDK 不另设并发档数上限，每档分别占用云模板配额。

服务明确拒绝默认档创建时，调用返回原服务错误。默认档的写入结果未知或任一附加档创建失败时，整次调用返回 `*sandbox.TemplateOperationError`。多规格模板最多可加 18 个自定义标签。用环境变量 `AGENT_SANDBOX_TEMPLATE_PROFILES` 替换内置的其余规格，传 `[]` 只创建默认档。[自定义规格](template-profiles.md#自定义规格)

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 单次创建普通模板或 Layer 时，省略会使用账号的默认 Team。多规格模板必须指定 Team ID。创建需要 sandbox:CreateTemplate，多规格还需 sandbox:ListTemplates，清理已建档需 sandbox:DeleteTemplate |
| `Name` | `string` | 必填 | Team 内唯一的模板名 |
| `RuntimeConfig` | `Optional[TemplateRuntimeConfig]` | 非必填 | 普通模板的 CPU、内存与网络。Layer 可省略或传 null |
| `RuntimeConfig.CPU` | `*float64` | 非必填 | 单次创建接受原生 float 范围内的 vCPU 数值。普通模板同时填写 CPU 和内存时按多规格创建，CPU 须为能以 float32 精确表示的正整核 |
| `RuntimeConfig.MemorySize` | `*int32` | 非必填 | 内存容量，单位 MB，服务决定可用规格。多规格模板创建时必须为正数 |
| `RuntimeConfig.SandboxConfig.Generation` | `*int32` | 非必填 | 普通模板的实例代际，1 表示一代，2 表示二代。创建省略时 SDK 使用第二代。 |
| `RuntimeConfig.DiskSize` | `*int32` | 非必填 | 磁盘容量，单位 MB |
| `RuntimeConfig.AllowInternetAccess` | `*bool` | 非必填 | 默认是否允许实例访问互联网 |
| `RuntimeConfig.EgressVPCConfig` | `*CreateTemplateVPCConfig` | 非必填 | 实例的出站 VPC 配置 |
| `RuntimeConfig.EgressVPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `RuntimeConfig.EgressVPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `RuntimeConfig.EgressVPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `RuntimeConfig.EgressVPCConfig.Role` | `*string` | 非必填 | 用于配置出站网络的 RAM 角色 |
| `RuntimeConfig.AllowedVPCs` | `Optional[[]string]` | 非必填 | 允许的入站来源 VPC ID |
| `RuntimeConfig.LogConfig` | `*CreateTemplateLogConfig` | 非必填 | 日志投递位置 |
| `RuntimeConfig.LogConfig.Project` | `*string` | 非必填 | 日志服务 Project 名称 |
| `RuntimeConfig.LogConfig.Logstore` | `*string` | 非必填 | 日志服务 Logstore 名称 |
| `BuildConfig` | `TemplateBuildConfig` | 非必填 | 源镜像和构建动作。零值省略，`sandbox.EmptyTemplateBuildConfig()` 显式发送空构建对象。普通模板也接受 FromImage 构造的配方 |
| `BuildConfig.Image` | `string` | 非必填 | 源镜像地址。需要显式发送空字符串时可用 `sandbox.TemplateBuildConfig{}.WithImage("")` |
| `BuildConfig.RegistryType` | `*string` | 非必填 | 源镜像仓库类型，支持 `oci`、`acr`、`acree`。 |
| `BuildConfig.ACRInstanceID` | `*string` | 非必填 | 源 ACR 企业版实例 ID。创建时源类型为 `acree` 必填，字符串原值交由服务校验。 |
| `BuildConfig.Copy` | `*TemplateImageCopyConfig` | 非必填 | 目标镜像仓库的复制配置，凭据、TLS 和网络可与源镜像仓库分别设置。 |
| `BuildConfig.Copy.Enabled` | `bool` | 必填 | 是否启用镜像复制。传 `false` 明确关闭。 |
| `BuildConfig.EnvdInject.Enabled` | `bool` | 必填 | 仅在填写 EnvdInject 时必填。是否请求向镜像注入 envd，可显式指定 false |
| `BuildConfig.Copy.Image` | `*string` | 非必填 | 目标镜像地址。启用复制且省略地址时由服务派生目标标签。 |
| `BuildConfig.Copy.RegistryType` | `*string` | 非必填 | 目标仓库类型，可取 `oci`、`acr`、`acree`。 |
| `BuildConfig.Copy.ACRInstanceID` | `*string` | 非必填 | 目标 ACR 企业版实例 ID，请使用目标仓库的实例 ID。 |
| `BuildConfig.Copy.RegistryConfig` | `*TemplateCopyRegistryConfig` | 非必填 | 访问复制目标的仓库配置。 |
| `BuildConfig.Copy.RegistryConfig.AuthConfig` | `*CreateTemplateRegistryAuthConfig` | 非必填 | 目标仓库的认证配置。 |
| `BuildConfig.Copy.RegistryConfig.AuthConfig.UserName` | `*string` | 非必填 | 目标仓库用户名。 |
| `BuildConfig.Copy.RegistryConfig.AuthConfig.Password` | `*string` | 非必填 | 目标仓库密码。 |
| `BuildConfig.Copy.RegistryConfig.CertConfig` | `*CreateTemplateRegistryCertConfig` | 非必填 | 目标仓库的 TLS 配置。 |
| `BuildConfig.Copy.RegistryConfig.CertConfig.Insecure` | `*bool` | 非必填 | 是否允许不安全的目标仓库连接。 |
| `BuildConfig.Copy.RegistryConfig.NetworkConfig` | `*CreateTemplateBuildNetworkConfig` | 非必填 | 访问目标仓库的网络。 |
| `BuildConfig.Copy.RegistryConfig.NetworkConfig.VPCID` | `*string` | 非必填 | 目标网络 VPC ID。 |
| `BuildConfig.Copy.RegistryConfig.NetworkConfig.VSwitchID` | `*string` | 非必填 | 目标网络交换机 ID。 |
| `BuildConfig.Copy.RegistryConfig.NetworkConfig.SecurityGroupID` | `*string` | 非必填 | 目标网络安全组 ID。 |
| `BuildConfig.VPCConfig` | `*CreateTemplateBuildNetworkConfig` | 非必填 | 拉取源镜像时访问仓库的 VPC 配置 |
| `BuildConfig.VPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `BuildConfig.VPCConfig.VSwitchID` | `*string` | 非必填 | 交换机 ID |
| `BuildConfig.VPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `BuildConfig.RegistryConfig` | `*CreateTemplateRegistryConfig` | 非必填 | 镜像仓库的认证和证书设置 |
| `BuildConfig.RegistryConfig.AuthConfig` | `*CreateTemplateRegistryAuthConfig` | 非必填 | 镜像仓库凭据 |
| `BuildConfig.RegistryConfig.AuthConfig.UserName` | `*string` | 非必填 | 镜像仓库用户名 |
| `BuildConfig.RegistryConfig.AuthConfig.Password` | `*string` | 非必填 | 镜像仓库密码 |
| `BuildConfig.RegistryConfig.CertConfig` | `*CreateTemplateRegistryCertConfig` | 非必填 | 镜像仓库证书设置 |
| `BuildConfig.RegistryConfig.CertConfig.Insecure` | `*bool` | 非必填 | 是否允许不安全的镜像仓库连接 |
| `BuildConfig.OSType` | `*string` | 非必填 | 源镜像的操作系统和架构，服务判定构建步骤及存储客户端能否在该架构上执行 |
| `BuildConfig.StartCommand` | `*string` | 非必填 | 启动命令 |
| `BuildConfig.ReadyCommand` | `*string` | 非必填 | 就绪检查命令 |
| `BuildConfig.Steps` | `[]TemplateBuildStep` | 非必填 | 按执行顺序排列的构建步骤 |
| `BuildConfig.Steps[].Type` | `string` | 非必填 | `USER`、`WORKDIR`、`ENV` 或 `RUN` |
| `BuildConfig.Steps[].Args` | `[]string` | 非必填 | 本步骤的有序参数，nil 省略，空切片发送空数组。[构建配方示例](#templatebuildconfig) |
| `BuildConfig.InstallStorageClients` | `*bool` | 非必填 | 是否安装存储客户端 |
| `ResourceTags` | `[]CreateTemplateResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |
| `TemplateType` | `*string` | 非必填 | 默认 `"default"`，创建普通模板。传 `"layer"` 创建 Layer 模板，账号未开通 Layer 时返回 403 |

本版在发送创建请求前拒绝 `ClientToken`。

普通模板省略代际时，SDK 发送第二代。仅填写源镜像时，SDK 将其发送到 `runtimeConfig.sandboxConfig.image`，服务可采用默认构建行为。普通模板与 Layer 均可提交本表的构建字段。SDK 将 `Copy`、`EnvdInject` 和 `InstallStorageClients` 发送到原生 `buildConfig`，将 `Steps` 发送到 `runtimeConfig.sandboxConfig.steps`。构建参数和目标镜像、代际、系统的组合由地域服务判定，服务拒绝时可从 `*sandbox.APIError` 读取错误码和请求 ID。

**出参**

返回 `*sandbox.TemplateCreateResult`。多规格模板的 `result.Template.TemplateID` 是创建时所填默认规格的模板 ID。

默认档取得 ID 后，SDK 同时提交其余各档。全部取得 ID 后，创建成功。服务明确拒绝创建默认档时，返回原服务错误。默认档的创建结果无法确认，或其余任一档创建失败时，整次调用返回 `*sandbox.TemplateOperationError`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.TemplateWrites` | `[]TemplateWriteReceipt` | 多规格写入有回执时 | 每条含 Action、已取得的 TemplateID、服务返回的 RequestID 和 StatusCode。部分失败从 TemplateOperationError.TemplateWrites 读取 |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.TemplateID` | `string` | 必返 | 模板 ID |
| `Template.Name` | `*string` | 可缺 | 名称 |
| `Template.Profiles` | `[]TemplateProfile` | 多规格模板 | 本次成功创建的各档，默认档排第一 |
| `Template.Profiles[].CPU` | `float32` | 多规格模板 | CPU 核数 |
| `Template.Profiles[].MemorySize` | `int32` | 多规格模板 | 内存 MB |
| `Template.Profiles[].CloudName` | `string` | 多规格模板 | 控制台显示的云模板名 |
| `Template.Profiles[].TemplateID` | `string` | 多规格模板 | 创建该档返回的真实 ID |
| `Template.Profiles[].Status` | `*PublicTemplateStatusInfo` | 始终为 nil | 构建状态由 `Template.GetInfo` 返回 |
| `Template.TeamID` | `*string` | 写入回执未提供时为 nil | 所属 Team ID |
| `Template.TeamName` | `*string` | 写入回执未提供时为 nil | 所属 Team 名称 |
| `Template.ResourceGroupID` | `*string` | 写入回执未提供时为 nil | 资源组 ID |
| `Template.ResourceTags` | `[]TemplateInfoResourceTagsItem` | 写入回执未提供时为 nil | 资源标签 |
| `Template.RuntimeConfig` | `*PublicTemplateRuntimeConfigInfo` | 写入回执未提供时为 nil | 模板的资源与网络配置 |
| `Template.BuildConfig` | `*PublicTemplateBuildConfigInfo` | 写入回执未提供时为 nil | 镜像与构建配置 |
| `Template.CreatedTime` | `*string` | 写入回执未提供时为 nil | 创建时间 |
| `Template.Status` | `*PublicTemplateStatusInfo` | 写入回执未提供时为 nil | 构建状态与失败原因 |
| `Template.TemplateType` | `*string` | 写入回执未提供时为 nil | 模板类型 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

本例将 `AGENT_SANDBOX_TEMPLATE_PROFILES` 设为 `[{"cpu":4,"memory_size":12288},{"cpu":2,"memory_size":4096}]`。`templateName` 是新模板名称，`image` 是该地域可拉取的镜像。默认档为 2 核、4096 MB。

```go
result, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: sandbox.Ptr(teamID), Name: templateName, BuildConfig: sandbox.TemplateBuildConfig{Image: image},
    ResourceTags: []sandbox.CreateTemplateResourceTagsItem{{TagKey: &tagKey, TagValue: &tagValue}},
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{
        CPU: sandbox.Ptr(float64(2)), MemorySize: sandbox.Ptr(int32(4096)), AllowInternetAccess: sandbox.Ptr(true),
    }),
})
if err != nil { return err }
fmt.Println(result.Template.TemplateID)
for _, size := range result.Template.Profiles {
    fmt.Println(size.CPU, size.MemorySize, size.TemplateID)
}
```

**实际输出**

```text
<T1>
2 4096 <T1>
4 12288 <T2>
```

每档开始构建后可以查询状态。用完实例后按模板 ID 删除本次创建的模板。[多规格模板](template-profiles.md#创建模板)

### Template.List

**入参**

`Prefix` 匹配普通模板和多规格模板的公开名称。`ResourceTags` 筛选各档共有的标签。列表读到默认档时显示一次多规格模板。`MaxResults` 限制服务本页读取的物理模板数，筛选并合并后页中可能只剩少量条目或为空。例如设置 `MaxResults=10`，连续三页可能分别显示 10、5、8 个公开模板。有 `NextToken` 时请继续翻页，沿用原来的前缀和其他筛选条件。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 要查询普通模板和 Layer 的 Team ID。需要 `sandbox:ListTemplates` 权限 |
| `Prefix` | `*string` | 非必填 | 按模板公开名称前缀筛选，区分大小写。省略或传入空字符串时返回符合其他条件的全部模板。手动续页时保留相同前缀 |
| `MaxResults` | `*int32` | 非必填 | 每页读取的云模板数上限，取 1 至 100，省略时采用服务默认值 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记 |
| `ResourceTags` | `[]ListTemplatesResourceTagsItem` | 非必填 | 标签筛选。每一项中的 TagKey 和 TagValue 均非必填 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

**出参**

返回 `*sandbox.TemplatePage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `Templates` | `[]TemplateInfo` | 必返 | 本页条目列表，可以为空 |
| `Templates[].TemplateID` | `string` | 必返 | 模板 ID |
| `Templates[].Name` | `*string` | 可缺 | 名称 |
| `Templates[].TeamID` | `*string` | 必返 | Team ID |
| `Templates[].TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `Templates[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Templates[].RuntimeConfig` | `*PublicTemplateRuntimeConfigInfo` | 可缺 | CPU、内存与网络配置 |
| `Templates[].RuntimeConfig.CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Templates[].RuntimeConfig.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Templates[].RuntimeConfig.DiskSize` | `*int32` | 可缺 | 磁盘容量，单位 MB |
| `Templates[].RuntimeConfig.SandboxConfig.Generation` | `*int32` | 可缺 | 服务返回的实例代际 |
| `Templates[].RuntimeConfig.AllowInternetAccess` | `*bool` | 可缺 | 默认是否允许实例访问互联网 |
| `Templates[].RuntimeConfig.EgressVPCConfig` | `*PublicTemplateVPCConfigInfo` | 可缺 | 实例的出站 VPC 配置 |
| `Templates[].RuntimeConfig.EgressVPCConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Templates[].RuntimeConfig.EgressVPCConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Templates[].RuntimeConfig.EgressVPCConfig.VSwitchIDs` | `[]string` | 可缺 | 交换机 ID 列表 |
| `Templates[].RuntimeConfig.EgressVPCConfig.Role` | `*string` | 可缺 | 用于配置出站网络的 RAM 角色 |
| `Templates[].RuntimeConfig.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `Templates[].RuntimeConfig.LogConfig` | `*PublicTemplateLogConfigInfo` | 可缺 | 日志投递位置 |
| `Templates[].RuntimeConfig.LogConfig.Project` | `*string` | 可缺 | 日志服务 Project 名称 |
| `Templates[].RuntimeConfig.LogConfig.Logstore` | `*string` | 可缺 | 日志服务 Logstore 名称 |
| `Templates[].BuildConfig` | `*PublicTemplateBuildConfigInfo` | 可缺 | 镜像及构建配置 |
| `Templates[].BuildConfig.Image` | `*string` | 可缺 | 镜像地址 |
| `Templates[].BuildConfig.NetworkConfig` | `*PublicTemplateBuildNetworkConfigInfo` | 可缺 | 构建时使用的网络 |
| `Templates[].BuildConfig.NetworkConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Templates[].BuildConfig.NetworkConfig.VSwitchID` | `*string` | 可缺 | 交换机 ID |
| `Templates[].BuildConfig.NetworkConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Templates[].BuildConfig.OSType` | `*string` | 可缺 | 操作系统和架构 |
| `Templates[].BuildConfig.ACRInstanceID` | `*string` | 可缺 | 服务返回的源 ACR 企业版实例 ID。 |
| `Templates[].BuildConfig.EnvdInject` | `*TemplateEnvdInjectConfigInfo` | 可缺 | 读取此模板的 envd 注入配置。 |
| `Templates[].BuildConfig.EnvdInject.Enabled` | `*bool` | 可缺 | 是否启用 envd 注入 |
| `Templates[].BuildConfig.Copy` | `*TemplateImageCopyStatusInfo` | 可缺 | 读取镜像复制配置与目标镜像信息。 |
| `Templates[].BuildConfig.Copy.Enabled` | `*bool` | 可缺 | 是否启用镜像复制 |
| `Templates[].BuildConfig.Copy.Image` | `*string` | 可缺 | 目标镜像地址 |
| `Templates[].BuildConfig.Copy.RegistryType` | `*string` | 可缺 | 目标仓库类型 |
| `Templates[].BuildConfig.Copy.ACRInstanceID` | `*string` | 可缺 | 目标 ACR 企业版实例 ID |
| `Templates[].BuildConfig.StartCommand` | `*string` | 可缺 | 启动命令 |
| `Templates[].BuildConfig.ReadyCommand` | `*string` | 可缺 | 就绪检查命令 |
| `Templates[].BuildConfig.Steps` | `[]PublicTemplateStepInfo` | 可缺 | 按执行顺序排列的构建步骤 |
| `Templates[].BuildConfig.Steps[].Type` | `*string` | 可缺 | 类型 |
| `Templates[].BuildConfig.Steps[].Args` | `[]string` | 可缺 | 参数列表 |
| `Templates[].BuildConfig.InstallStorageClients` | `*bool` | 可缺 | 是否安装存储客户端 |
| `Templates[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Templates[].Status` | `*PublicTemplateStatusInfo` | 可缺 | 状态 |
| `Templates[].Status.State` | `*string` | 可缺 | 模板构建状态 |
| `Templates[].Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Templates[].Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Templates[].Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Templates[].Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Templates[].ResourceTags` | `[]TemplateInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Templates[].ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Templates[].ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `Templates[].TemplateType` | `*string` | 可缺 | 模板类型 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `MaxResults` | `*int32` | 可缺 | 服务返回的物理模板页上限，服务省略时为 `nil`。合并后的实际条数用 `len(page.Templates)` 读取。 |
| `Templates[].Profiles` | `[]TemplateProfile` | 此接口省略，为 nil | 各档 ID 与状态用 Template.GetInfo 读取 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

本例依次打印 HTTP 状态码、本页模板数、是否收到了请求 ID。把前缀从 `e2` 改为 `E2` 后没有匹配项。

```go
page, err := client.Template.List(ctx, sandbox.ListTemplatesRequest{
    TeamID: teamID, Prefix: sandbox.Ptr("e2"), MaxResults: sandbox.Ptr(int32(1)),
})
if err != nil { return err }
fmt.Println(page.ResponseMetadata.StatusCode, len(page.Templates), page.ResponseMetadata.RequestID != "")
```

**实际输出**

```text
200 1 true
```

重复游标引发 `*sandbox.PaginationError` 时，`RequestID` 来自发生错误的那一页。

### Template.GetInfo

默认详情使用创建时指定规格的真实模板 ID。每个 `Profiles[i].TemplateID` 属于该档，`Profiles[i].Status` 给出该档的构建状态。各档都为 `ready` 才表示全部构建就绪。

**入参**

单规格模板返回自己的详情。多规格模板可用任一档的真实 ID 查询。创建时声明的某一档暂时查不到时，整次查询返回 `*sandbox.TemplateOperationError`。各档均可查、其中一档构建失败时，该档的 `Status.State` 为 `error`。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 模板的真实 ID，需 sandbox:GetTemplate。两档及以上可传其中任一档的 ID，还需 sandbox:ListTemplates |

**出参**

返回 `*sandbox.TemplateGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.TemplateID` | `string` | 必返 | 模板 ID |
| `Template.Name` | `*string` | 可缺 | 名称 |
| `Template.TeamID` | `*string` | 必返 | Team ID |
| `Template.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `Template.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Template.RuntimeConfig` | `*PublicTemplateRuntimeConfigInfo` | 可缺 | CPU、内存与网络配置 |
| `Template.RuntimeConfig.CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Template.RuntimeConfig.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Template.RuntimeConfig.DiskSize` | `*int32` | 可缺 | 磁盘容量，单位 MB |
| `Template.RuntimeConfig.SandboxConfig.Generation` | `*int32` | 可缺 | 服务返回的实例代际 |
| `Template.RuntimeConfig.AllowInternetAccess` | `*bool` | 可缺 | 默认是否允许实例访问互联网 |
| `Template.RuntimeConfig.EgressVPCConfig` | `*PublicTemplateVPCConfigInfo` | 可缺 | 实例的出站 VPC 配置 |
| `Template.RuntimeConfig.EgressVPCConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Template.RuntimeConfig.EgressVPCConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Template.RuntimeConfig.EgressVPCConfig.VSwitchIDs` | `[]string` | 可缺 | 交换机 ID 列表 |
| `Template.RuntimeConfig.EgressVPCConfig.Role` | `*string` | 可缺 | 用于配置出站网络的 RAM 角色 |
| `Template.RuntimeConfig.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `Template.RuntimeConfig.LogConfig` | `*PublicTemplateLogConfigInfo` | 可缺 | 日志投递位置 |
| `Template.RuntimeConfig.LogConfig.Project` | `*string` | 可缺 | 日志服务 Project 名称 |
| `Template.RuntimeConfig.LogConfig.Logstore` | `*string` | 可缺 | 日志服务 Logstore 名称 |
| `Template.BuildConfig` | `*PublicTemplateBuildConfigInfo` | 可缺 | 镜像及构建配置 |
| `Template.BuildConfig.Image` | `*string` | 可缺 | 镜像地址 |
| `Template.BuildConfig.NetworkConfig` | `*PublicTemplateBuildNetworkConfigInfo` | 可缺 | 构建时使用的网络 |
| `Template.BuildConfig.NetworkConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Template.BuildConfig.NetworkConfig.VSwitchID` | `*string` | 可缺 | 交换机 ID |
| `Template.BuildConfig.NetworkConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Template.BuildConfig.OSType` | `*string` | 可缺 | 操作系统和架构 |
| `Template.BuildConfig.ACRInstanceID` | `*string` | 可缺 | 服务返回的源 ACR 企业版实例 ID。 |
| `Template.BuildConfig.EnvdInject` | `*TemplateEnvdInjectConfigInfo` | 可缺 | 读取此模板的 envd 注入配置。 |
| `Template.BuildConfig.EnvdInject.Enabled` | `*bool` | 可缺 | 是否启用 envd 注入 |
| `Template.BuildConfig.Copy` | `*TemplateImageCopyStatusInfo` | 可缺 | 读取镜像复制配置与目标镜像信息。 |
| `Template.BuildConfig.Copy.Enabled` | `*bool` | 可缺 | 是否启用镜像复制 |
| `Template.BuildConfig.Copy.Image` | `*string` | 可缺 | 目标镜像地址 |
| `Template.BuildConfig.Copy.RegistryType` | `*string` | 可缺 | 目标仓库类型 |
| `Template.BuildConfig.Copy.ACRInstanceID` | `*string` | 可缺 | 目标 ACR 企业版实例 ID |
| `Template.BuildConfig.StartCommand` | `*string` | 可缺 | 启动命令 |
| `Template.BuildConfig.ReadyCommand` | `*string` | 可缺 | 就绪检查命令 |
| `Template.BuildConfig.Steps` | `[]PublicTemplateStepInfo` | 可缺 | 按执行顺序排列的构建步骤 |
| `Template.BuildConfig.Steps[].Type` | `*string` | 可缺 | 类型 |
| `Template.BuildConfig.Steps[].Args` | `[]string` | 可缺 | 参数列表 |
| `Template.BuildConfig.InstallStorageClients` | `*bool` | 可缺 | 是否安装存储客户端 |
| `Template.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Template.Status` | `*PublicTemplateStatusInfo` | 可缺 | 状态 |
| `Template.Status.State` | `*string` | 可缺 | 模板构建状态 |
| `Template.Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Template.Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Template.Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Template.Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Template.ResourceTags` | `[]TemplateInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Template.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Template.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `Template.TemplateType` | `*string` | 可缺 | 模板类型 |
| `Template.Profiles` | `[]TemplateProfile` | 多规格模板 | 第一项为默认档 |
| `Template.Profiles[].CloudName` | `string` | 多规格模板 | 该档在控制台显示的名称 |
| `Template.Profiles[].CPU` | `float32` | 多规格模板 | vCPU 核数 |
| `Template.Profiles[].MemorySize` | `int32` | 多规格模板 | 内存 MB |
| `Template.Profiles[].TemplateID` | `string` | 多规格模板 | 该档自己的真实 ID |
| `Template.Profiles[].Status` | `*PublicTemplateStatusInfo` | 多规格模板 | 云端本次可见的构建状态，可为空 |
| `Template.Profiles[].Status.State` | `*string` | 可缺 | 如 building、ready、error |
| `Template.Profiles[].Status.FinishedAt` | `*string` | 多规格模板 | 服务返回的完成时间，可能缺省 |
| `Template.Profiles[].Status.Reason.Step` | `*string` | 多规格模板 | 服务返回的构建步骤，Reason 可能为空 |
| `Template.Profiles[].Status.Reason.Message` | `*string` | 多规格模板 | 服务返回的原因，可能缺省 |
| `Template.Profiles[].Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 该档构建错误的步骤与说明 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

本例用上面 4 核、12288 MB 档的 ID（`<T2>`）查询已就绪的模板。返回的主 ID 是默认档 ID（`<T1>`）。

```go
result, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{TeamID: teamID, TemplateID: templateID})
if err != nil { return err }
fmt.Println(result.Template.TemplateID)
for _, size := range result.Template.Profiles {
    if size.Status != nil && size.Status.State != nil {
        fmt.Println(size.TemplateID, size.CPU, size.MemorySize, *size.Status.State)
    }
}
```

**实际输出**

```text
<T1>
<T1> 2 4096 ready
<T2> 4 12288 ready
```

### Template.Update

**入参**

多规格模板会更新各档的共同配置。使用 `[]` 只创建默认档时，CPU 和内存同样保留创建时的值。任一档更新失败，整次更新返回 `*sandbox.TemplateOperationError`，SDK 停止提交后续档。对 Layer 调用更新时，服务返回本次写入结果或错误。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 普通模板的真实 ID，需 sandbox:GetTemplate 和 sandbox:UpdateTemplate。两档及以上可传其中任一档的 ID，还需 sandbox:ListTemplates |
| `PhysicalOnly` | `bool` | 非必填 | 默认 false，按多规格模板处理。传 true 直接对指定云模板 ID 执行一次 sandbox:UpdateTemplate，只需该写权限 |
| `RuntimeConfig` | `Optional[TemplateRuntimeUpdateConfig]` | 非必填 | 只设置本次修改的字段。空 AllowedVPCs 列表清除绑定，`sandbox.Null[[]string]()` 保留原有绑定 |
| `RuntimeConfig.CPU` | `Optional[float64]` | 非必填 | 普通模板可提交原生 float 范围内的 vCPU 数值，服务决定可用规格。受管多规格模板的 CPU 不能改 |
| `RuntimeConfig.MemorySize` | `Optional[int32]` | 非必填 | 内存容量，单位 MB，服务决定可用规格。受管多规格模板的内存不能改 |
| `RuntimeConfig.SandboxConfig.Generation` | `*int32` | 非必填 | 普通模板的实例代际，1 表示一代，2 表示二代。省略时保持原有代际。 |
| `RuntimeConfig.DiskSize` | `Optional[int32]` | 非必填 | 磁盘容量，单位 MB |
| `RuntimeConfig.AllowInternetAccess` | `Optional[bool]` | 非必填 | 默认是否允许实例访问互联网 |
| `RuntimeConfig.EgressVPCConfig` | `Optional[PublicUpdateTemplateVPCConfig]` | 非必填 | 实例的出站 VPC 配置 |
| `RuntimeConfig.EgressVPCConfig.VPCID` | `Optional[string]` | 非必填 | VPC ID |
| `RuntimeConfig.EgressVPCConfig.SecurityGroupID` | `Optional[string]` | 非必填 | 安全组 ID |
| `RuntimeConfig.EgressVPCConfig.VSwitchIDs` | `Optional[[]string]` | 非必填 | 交换机 ID 列表 |
| `RuntimeConfig.EgressVPCConfig.Role` | `Optional[string]` | 非必填 | 用于配置出站网络的 RAM 角色 |
| `RuntimeConfig.AllowedVPCs` | `Optional[[]string]` | 非必填 | 可传 VPC ID 列表。空列表清除绑定，`sandbox.Null[[]string]()` 或省略时保留原有绑定 |
| `RuntimeConfig.LogConfig` | `Optional[PublicUpdateTemplateLogConfig]` | 非必填 | 日志投递位置 |
| `RuntimeConfig.LogConfig.Project` | `Optional[string]` | 非必填 | 日志服务 Project 名称 |
| `RuntimeConfig.LogConfig.Logstore` | `Optional[string]` | 非必填 | 日志服务 Logstore 名称 |
| `BuildConfig` | `Optional[TemplateBuildUpdateConfig]` | 非必填 | 只设置本次修改的构建字段，不能传 null |
| `BuildConfig.Image` | `Optional[string]` | 非必填 | 镜像地址 |
| `BuildConfig.RegistryType` | `*string` | 非必填 | 源镜像仓库类型，支持 `oci`、`acr`、`acree`。 |
| `BuildConfig.ACRInstanceID` | `*string` | 非必填 | 源 ACR 企业版实例 ID。创建时源类型为 `acree` 必填，字符串原值交由服务校验。 |
| `BuildConfig.OSType` | `*string` | 非必填 | 更新模板的操作系统类型，例如 `linux-amd64`。 |
| `BuildConfig.Copy` | `*TemplateImageCopyUpdateConfig` | 非必填 | 按需填写复制字段。省略时不提交此动作，传入 `&sandbox.TemplateImageCopyUpdateConfig{}` 会提交空对象。 |
| `BuildConfig.Copy.Enabled` | `*bool` | 非必填 | 是否启用镜像复制。传 `false` 明确关闭。 |
| `BuildConfig.EnvdInject.Enabled` | `*bool` | 非必填 | 是否请求向镜像注入 envd，可显式指定 false |
| `BuildConfig.Copy.Image` | `*string` | 非必填 | 要更新的目标镜像地址。 |
| `BuildConfig.Copy.RegistryType` | `*string` | 非必填 | 目标仓库类型，可取 `oci`、`acr`、`acree`。 |
| `BuildConfig.Copy.ACRInstanceID` | `*string` | 非必填 | 目标 ACR 企业版实例 ID，请使用目标仓库的实例 ID。 |
| `BuildConfig.Copy.RegistryConfig` | `*TemplateCopyRegistryConfig` | 非必填 | 访问复制目标的仓库配置。 |
| `BuildConfig.Copy.RegistryConfig.AuthConfig` | `*CreateTemplateRegistryAuthConfig` | 非必填 | 目标仓库的认证配置。 |
| `BuildConfig.Copy.RegistryConfig.AuthConfig.UserName` | `*string` | 非必填 | 目标仓库用户名。 |
| `BuildConfig.Copy.RegistryConfig.AuthConfig.Password` | `*string` | 非必填 | 目标仓库密码。 |
| `BuildConfig.Copy.RegistryConfig.CertConfig` | `*CreateTemplateRegistryCertConfig` | 非必填 | 目标仓库的 TLS 配置。 |
| `BuildConfig.Copy.RegistryConfig.CertConfig.Insecure` | `*bool` | 非必填 | 是否允许不安全的目标仓库连接。 |
| `BuildConfig.Copy.RegistryConfig.NetworkConfig` | `*CreateTemplateBuildNetworkConfig` | 非必填 | 访问目标仓库的网络。 |
| `BuildConfig.Copy.RegistryConfig.NetworkConfig.VPCID` | `*string` | 非必填 | 目标网络 VPC ID。 |
| `BuildConfig.Copy.RegistryConfig.NetworkConfig.VSwitchID` | `*string` | 非必填 | 目标网络交换机 ID。 |
| `BuildConfig.Copy.RegistryConfig.NetworkConfig.SecurityGroupID` | `*string` | 非必填 | 目标网络安全组 ID。 |
| `BuildConfig.NetworkConfig` | `Optional[PublicUpdateTemplateBuildNetworkConfig]` | 非必填 | 构建时使用的网络 |
| `BuildConfig.NetworkConfig.VPCID` | `Optional[string]` | 非必填 | VPC ID |
| `BuildConfig.NetworkConfig.VSwitchID` | `Optional[string]` | 非必填 | 交换机 ID |
| `BuildConfig.NetworkConfig.SecurityGroupID` | `Optional[string]` | 非必填 | 安全组 ID |
| `BuildConfig.RegistryConfig` | `Optional[PublicUpdateTemplateRegistryConfig]` | 非必填 | 镜像仓库的认证和证书设置 |
| `BuildConfig.RegistryConfig.AuthConfig` | `Optional[PublicUpdateTemplateRegistryAuthConfig]` | 非必填 | 镜像仓库凭据 |
| `BuildConfig.RegistryConfig.AuthConfig.UserName` | `Optional[string]` | 非必填 | 镜像仓库用户名 |
| `BuildConfig.RegistryConfig.AuthConfig.Password` | `Optional[string]` | 非必填 | 镜像仓库密码 |
| `BuildConfig.RegistryConfig.CertConfig` | `Optional[PublicUpdateTemplateRegistryCertConfig]` | 非必填 | 镜像仓库证书设置 |
| `BuildConfig.RegistryConfig.CertConfig.Insecure` | `Optional[bool]` | 非必填 | 是否允许不安全的镜像仓库连接 |
| `BuildConfig.StartCommand` | `Optional[string]` | 非必填 | 启动命令 |
| `BuildConfig.ReadyCommand` | `Optional[string]` | 非必填 | 就绪检查命令 |
| `BuildConfig.Steps` | `Optional[[]TemplateBuildStep]` | 非必填 | 按执行顺序排列的构建步骤 |
| `BuildConfig.Steps[].Type` | `string` | 非必填 | `USER`、`WORKDIR`、`ENV` 或 `RUN` |
| `BuildConfig.Steps[].Args` | `[]string` | 非必填 | 本步骤的有序参数，nil 省略，空切片发送空数组。[构建配方示例](#templatebuildconfig) |
| `BuildConfig.InstallStorageClients` | `Optional[bool]` | 非必填 | 是否安装存储客户端 |
| `QoS` | `*string` | 非必填 | 模板订阅计划，可填 `eco`、`std`、`pro`。 |

更新保留未填写的构建字段。`sandbox.Some(sandbox.TemplateBuildUpdateConfig{})` 提交空构建对象；仅指定源镜像时更新源设置。传入空的 `Steps` 切片会提交空数组；`buildConfig: null` 没有对应的清空操作。服务拒绝构建时可读取返回的错误码和请求 ID。

**出参**

返回 `*sandbox.TemplateUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.TemplateWrites` | `[]TemplateWriteReceipt` | 多规格写入有回执时 | 每条含 Action、已取得的 TemplateID、服务返回的 RequestID 和 StatusCode。部分失败从 TemplateOperationError.TemplateWrites 读取 |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.TemplateID` | `string` | 必返 | 模板 ID |
| `Template.Name` | `*string` | 可缺 | 名称 |
| `Template.TeamID` | `*string` | 写入回执未提供时为 nil | 所属 Team ID |
| `Template.TeamName` | `*string` | 写入回执未提供时为 nil | 所属 Team 名称 |
| `Template.ResourceGroupID` | `*string` | 写入回执未提供时为 nil | 资源组 ID |
| `Template.ResourceTags` | `[]TemplateInfoResourceTagsItem` | 写入回执未提供时为 nil | 资源标签 |
| `Template.RuntimeConfig` | `*PublicTemplateRuntimeConfigInfo` | 写入回执未提供时为 nil | 模板的资源与网络配置 |
| `Template.BuildConfig` | `*PublicTemplateBuildConfigInfo` | 写入回执未提供时为 nil | 镜像与构建配置 |
| `Template.CreatedTime` | `*string` | 写入回执未提供时为 nil | 创建时间 |
| `Template.Status` | `*PublicTemplateStatusInfo` | 写入回执未提供时为 nil | 构建状态与失败原因 |
| `Template.TemplateType` | `*string` | 写入回执未提供时为 nil | 模板类型 |
| `Template.Profiles` | `[]TemplateProfile` | 写入回执未提供时为 nil | 多规格模板的档位信息 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

本例将单规格模板的内存改为 3072 MB。

```go
result, err := client.Template.Update(ctx, sandbox.UpdateTemplateRequest{
    TeamID: teamID, TemplateID: templateID,
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeUpdateConfig{MemorySize: sandbox.Some(int32(3072))}),
})
if err != nil { return err }
fmt.Println(result.Template.TemplateID, result.ResponseMetadata.StatusCode)
```

**实际输出**

```text
<模板 ID> 200
```

**修改镜像复制配置时的服务错误**

要同时指定源镜像和源仓库类型，填写 `BuildConfig.Image` 和 `BuildConfig.RegistryType`。`BuildConfig.Copy.Image` 填写复制目标。以下 Go 调用只传 `OSType` 和 `Copy.Enabled=false`，杭州服务对这组输入返回了错误。

```go
_, updateErr := client.Template.Update(ctx, sandbox.UpdateTemplateRequest{
    TeamID: teamID, TemplateID: templateID,
    BuildConfig: sandbox.Some(sandbox.TemplateBuildUpdateConfig{
        OSType: sandbox.Ptr("linux-amd64"),
        Copy: &sandbox.TemplateImageCopyUpdateConfig{Enabled: sandbox.Ptr(false)},
    }),
})
var apiErr *sandbox.APIError
if errors.As(updateErr, &apiErr) { fmt.Println(apiErr.StatusCode, apiErr.Code) }
```

**实际输出**

```text
400 InvalidParameter
```

只操作已知的单个云模板 ID 时可调用 `client.Template.Update(ctx, sandbox.UpdateTemplateRequest{TeamID: teamID, TemplateID: templateID, QoS: sandbox.Ptr("std"), PhysicalOnly: true})`。

### Template.Delete

**入参**

单规格只删除传入的 ID。多规格删除同一次创建的各档，默认档最后删。默认模式在读取 ID 失败时返回查询错误。只要有一档缺少删除确认，整次删除返回 `*sandbox.TemplateOperationError`。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 要删除的模板 ID。多规格可传其中任一档的 ID。需要 sandbox:GetTemplate 和 sandbox:DeleteTemplate，两档及以上还需 sandbox:ListTemplates |
| `PhysicalOnly` | `bool` | 非必填 | 默认 false，按多规格模板处理。传 true 直接对指定云模板 ID 执行一次 sandbox:DeleteTemplate，只需该写权限 |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.TemplateWrites` | `[]TemplateWriteReceipt` | 多规格写入有回执时 | 每条含 Action、已取得的 TemplateID、服务返回的 RequestID 和 StatusCode。部分失败从 TemplateOperationError.TemplateWrites 读取 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

服务若在正文返回 `success`、`httpStatusCode`，可从 `result.ExtraFields["success"]`、`result.ExtraFields["httpStatusCode"]` 读取。实际 HTTP 状态在 `result.ResponseMetadata.StatusCode`。

**调用**

```go
result, err := client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{TeamID: teamID, TemplateID: templateID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**实际输出**

```text
200 success
```

只操作已知的单个云模板 ID 时可调用 `client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{TeamID: teamID, TemplateID: templateID, PhysicalOnly: true})`。

## Team

### Team.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `Description` | `*string` | 非必填 | 说明 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 团队订阅计划，可填 `eco`、`std`、`pro`、`ent`。 |

**出参**

返回 `*sandbox.TeamCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Team` | `TeamInfo` | 必返 | 团队信息 |
| `Team.TeamID` | `*string` | 必返 | Team ID |
| `Team.Name` | `*string` | 可缺 | 名称 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 团队套餐，服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Team.Create(ctx, sandbox.CreateTeamRequest{Name: &teamName, Description: &description})
if err != nil { return err }
if result.Team.TeamID != nil && result.Team.Status != nil {
    fmt.Println(*result.Team.TeamID, *result.Team.Status)
}
```

**实际输出**

```text
<Team ID> active
```

### Team.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 1 至 100，缺省由服务决定，当前为 10 |
| `PageNumber` | `*int32` | 非必填 | 服务页码，1 至 10000，与 `NextToken` 择一填写。 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页返回的续页标记，或 1 至 10000 的十进制页码字符串，如 `sandbox.Some("2")`。查第一页时可省略 |
| `QoS` | `*string` | 非必填 | 团队订阅计划，可填 `eco`、`std`、`pro`、`ent`。连续翻页沿用相同值。 |

**出参**

返回 `*sandbox.TeamPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `Teams` | `[]TeamInfo` | 必返 | 本页条目列表，可以为空 |
| `Teams[].TeamID` | `*string` | 可缺 | Team ID |
| `Teams[].Name` | `*string` | 可缺 | 名称 |
| `Teams[].LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `Teams[].UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Teams[].Description` | `*string` | 可缺 | 说明 |
| `Teams[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Teams[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Teams[].AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Teams[].Status` | `*string` | 可缺 | 状态 |
| `Teams[].QoS` | `*string` | 可缺 | 团队套餐，服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `Teams[].ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `MaxResults` | `*int32` | 必返 | 服务返回的每页条数 |
| `NextToken` | `*string` | 可缺 | 还有下一页时返回下一页的十进制页码，如 `"2"`。末页为 nil |
| `Total` | `*int32` | 必返 | 匹配查询的团队总数 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{MaxResults: sandbox.Ptr(int32(1))})
if err != nil { return err }
for _, team := range page.Teams {
    if team.Name != nil && team.Status != nil {
        fmt.Println(*team.Name, *team.Status)
    }
}
fmt.Println(page.NextToken != nil && *page.NextToken != "")
```

**实际输出**

```text
<Team 名称> active
true
```

用已有 Team 的套餐筛选，读取返回的第一个团队和本页的请求 ID。

```go
info, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{TeamID: teamID})
if err != nil { return err }
if info.Team.QoS == nil { return errors.New("team did not return a QoS value") }
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{
    QoS: info.Team.QoS, MaxResults: sandbox.Ptr(int32(1)),
})
if err != nil { return err }
match := len(page.Teams) == 1 && page.Teams[0].QoS != nil && *page.Teams[0].QoS == *info.Team.QoS
fmt.Println(page.ResponseMetadata.StatusCode, len(page.Teams), match, page.ResponseMetadata.RequestID != "")
```

```text
200 1 true true
```

### Team.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

**出参**

返回 `*sandbox.TeamGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Team` | `TeamInfo` | 必返 | 团队信息 |
| `Team.TeamID` | `*string` | 必返 | Team ID |
| `Team.Name` | `*string` | 可缺 | 名称 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 团队套餐，服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{TeamID: teamID})
if err != nil { return err }
if result.Team.Name != nil && result.Team.ReadOnly != nil {
    fmt.Println(*result.Team.Name, *result.Team.ReadOnly)
}
```

**实际输出**

```text
<Team 名称> false
```

### Team.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Description` | `*string` | 非必填 | 说明 |
| `Name` | `*string` | 非必填 | 新的团队名称，仅允许改名的团队可修改 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 团队订阅计划，可填 `eco`、`std`、`pro`、`ent`。 |

**出参**

返回 `*sandbox.TeamUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Team` | `TeamInfo` | 必返 | 团队信息 |
| `Team.TeamID` | `*string` | 必返 | Team ID |
| `Team.Name` | `*string` | 可缺 | 名称 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 团队套餐，服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Team.Update(ctx, sandbox.UpdateTeamRequest{TeamID: teamID, Description: &description})
if err != nil { return err }
if result.Team.Description != nil {
    fmt.Println(*result.Team.Description)
}
```

**实际输出**

```text
<Team 说明>
```

### Team.Delete

**入参**

团队仍有资源时，删除可能返回冲突错误。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 要删除的 Team ID，请先清理 Team 下的资源 |

**出参**

返回 `*sandbox.OperationSuccessResult`。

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
result, err := client.Team.Delete(ctx, sandbox.DeleteTeamRequest{TeamID: teamID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**实际输出**

```text
200 success
```

## APIKey

### APIKey.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 省略时使用账号默认 Team。 |
| `Name` | `*string` | 非必填 | 名称 |
| `ExpireTime` | `*string` | 非必填 | 过期时间，UTC RFC 3339 |
| `IPWhitelist` | `[]IPConfig` | 非必填 | 与 IPBlacklist 最多填写一个非空列表 |
| `IPWhitelist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPWhitelist[].Description` | `*string` | 非必填 | 说明 |
| `IPBlacklist` | `[]IPConfig` | 非必填 | 与 IPWhitelist 最多填写一个非空列表 |
| `IPBlacklist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPBlacklist[].Description` | `*string` | 非必填 | 说明 |
| `AllowedVPCs` | `Optional[[]string]` | 非必填 | 允许使用此 Key 的来源 VPC ID。省略、`null` 或 `[]` 均表示不限来源 VPC |

**出参**

返回 `*sandbox.APIKeyCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key 信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | 服务返回的 Key 所属 Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
expires := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
result, err := client.APIKey.Create(ctx, sandbox.CreateAPIKeyRequest{
    TeamID: &teamID, Name: &keyName, ExpireTime: &expires,
})
if err != nil { return err }
key := result.APIKey
if key.Status != nil {
    hasValue := key.APIKeyValue != nil && *key.APIKeyValue != ""
    fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID, *key.Status, hasValue)
}
```

**实际输出**

```text
200 <请求 ID> active true
```

### APIKey.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 省略时查询当前身份有权访问的资源。 |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 状态 |
| `MaxResults` | `*int32` | 非必填 | 每页 1 至 100 个 Key，缺省由服务决定，当前为 10 |
| `PageNumber` | `*int32` | 非必填 | 服务页码，1 至 10000，与 `NextToken` 择一填写。 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页返回的续页标记，或 1 至 10000 的十进制页码字符串，如 `sandbox.Some("2")`。查第一页时可省略 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `UserID` | `*string` | 非必填 | 用户 ID |

**出参**

返回 `*sandbox.APIKeyPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `APIKeys` | `[]APIKeyInfo` | 必返 | 本页条目列表，可以为空 |
| `APIKeys[].APIKeyID` | `*string` | 可缺 | API Key ID |
| `APIKeys[].APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKeys[].APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKeys[].Name` | `*string` | 可缺 | 名称 |
| `APIKeys[].LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `APIKeys[].UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKeys[].Username` | `*string` | 可缺 | 用户名 |
| `APIKeys[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKeys[].ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKeys[].LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKeys[].TeamID` | `*string` | 可缺 | Team ID |
| `APIKeys[].TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKeys[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKeys[].Status` | `*string` | 可缺 | 状态 |
| `APIKeys[].TeamQoS` | `*string` | 可缺 | 所属团队的套餐。服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `APIKeys[].Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKeys[].IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKeys[].IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKeys[].IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKeys[].IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKeys[].IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKeys[].IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKeys[].AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `MaxResults` | `*int32` | 必返 | 服务返回的每页条数 |
| `NextToken` | `*string` | 可缺 | 还有下一页时返回下一页的十进制页码，如 `"2"`。末页为 nil |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.APIKey.List(ctx, sandbox.ListAPIKeysRequest{TeamID: sandbox.Ptr(teamID), MaxResults: sandbox.Ptr(int32(1))})
if err != nil { return err }
for _, key := range page.APIKeys {
    if key.Status != nil {
        fmt.Println(*key.Status, len(key.IPWhitelist), len(key.IPBlacklist))
    }
}
```

**实际输出**

```text
active 0 0
```

### APIKey.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 提供时核对 Team 归属。省略时直接使用 Key ID。 |
| `APIKeyID` | `string` | 必填 | API Key ID |

**出参**

返回 `*sandbox.APIKeyGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key 信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | 服务返回的 Key 所属 Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.APIKey.GetInfo(ctx, sandbox.DescribeAPIKeyRequest{TeamID: sandbox.Ptr(teamID), APIKeyID: apiKeyID})
if err != nil { return err }
if result.APIKey.Status != nil {
    fmt.Println(*result.APIKey.Status, result.APIKey.APIKeyValue != nil)
}
```

**实际输出**

```text
active true
```

### APIKey.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 提供时核对 Team 归属。省略时直接使用 Key ID。 |
| `APIKeyID` | `string` | 必填 | API Key ID |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | `active` 或 `inactive` |
| `ExpireTime` | `*string` | 非必填 | 过期时间，UTC RFC 3339 |
| `IPWhitelist` | `Optional[[]IPConfig]` | 非必填 | 白名单与黑名单最多一个非空。传列表时，省略或传 null 的黑名单会被清除 |
| `IPWhitelist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPWhitelist[].Description` | `*string` | 非必填 | 说明 |
| `IPBlacklist` | `Optional[[]IPConfig]` | 非必填 | 白名单与黑名单最多一个非空。传列表时，省略或传 null 的白名单会被清除 |
| `IPBlacklist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPBlacklist[].Description` | `*string` | 非必填 | 说明 |
| `AllowedVPCs` | `Optional[[]string]` | 非必填 | 来源 VPC ID 列表。省略或 `null` 保留原设置，`[]` 移除 VPC 限制 |
| `EmptyBody` | `bool` | 非必填 | 设为 true 并省略更新字段，显式提交空对象。此操作会同时移除 IP 和 VPC 限制 |

**出参**

返回 `*sandbox.APIKeyUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key 信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | 服务返回的 Key 所属 Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.APIKey.Update(ctx, sandbox.UpdateAPIKeyRequest{
    TeamID: &teamID, APIKeyID: apiKeyID, Status: sandbox.Ptr("inactive"),
})
if err != nil { return err }
if result.APIKey.Status != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID, *result.APIKey.Status)
}
```

**实际输出**

```text
200 <请求 ID> inactive
```

### APIKey.Reset

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 提供时核对 Team 归属。省略时直接使用 Key ID。 |
| `APIKeyID` | `string` | 必填 | API Key ID |

**出参**

返回 `*sandbox.APIKeyResetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key 信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | 服务返回的 Key 所属 Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.APIKey.Reset(ctx, sandbox.ResetAPIKeyRequest{TeamID: &teamID, APIKeyID: apiKeyID})
if err != nil { return err }
key := result.APIKey
if key.APIKeyID != nil {
    hasValue := key.APIKeyValue != nil && *key.APIKeyValue != ""
    fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID, *key.APIKeyID == apiKeyID, hasValue)
}
```

**实际输出**

```text
200 <请求 ID> true true
```

### APIKey.Delete

**入参**

删除前须将状态设为 inactive。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 提供时核对 Team 归属。省略时直接使用 Key ID。 |
| `APIKeyID` | `string` | 必填 | 待删除的 Key ID，Key 必须已设为 `inactive` |

**出参**

返回 `*sandbox.OperationSuccessResult`。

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
result, err := client.APIKey.Delete(ctx, sandbox.DeleteAPIKeyRequest{TeamID: &teamID, APIKeyID: apiKeyID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID, *result.Message)
}
```

**实际输出**

```text
200 <请求 ID> success
```

## Quota

### Quota.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `MaxResults` | `*int32` | 非必填 | 每页条数，省略时使用服务默认页长 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |

**出参**

返回 `*sandbox.QuotaPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quotas` | `[]QuotaInfo` | 必返 | 本页条目列表，可以为空 |
| `Quotas[].TagValue` | `*string` | 可缺 | 标签值 |
| `Quotas[].CPU` | `*int32` | 可缺 | vCPU 核数 |
| `Quotas[].MemorySize` | `*int64` | 可缺 | 内存容量（MB） |
| `Quotas[].InstanceCount` | `*int32` | 可缺 | 实例数配额 |
| `Quotas[].ScalingCPUPerMinute` | `*int64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Quotas[].CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Quotas[].PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Quotas[].ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Quotas[].CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.Quota.List(ctx, sandbox.ListQuotaRequest{MaxResults: sandbox.Ptr(int32(100))})
if err != nil { return err }
fmt.Println(len(page.Quotas))
```

**实际输出**

```text
0
```

### Quota.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

**出参**

返回 `*sandbox.QuotaGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quota` | `QuotaInfo` | 必返 | 团队配额信息 |
| `Quota.TagValue` | `*string` | 可缺 | 标签值 |
| `Quota.CPU` | `*int32` | 可缺 | vCPU 核数 |
| `Quota.MemorySize` | `*int64` | 可缺 | 内存容量（MB） |
| `Quota.InstanceCount` | `*int32` | 可缺 | 实例数配额 |
| `Quota.ScalingCPUPerMinute` | `*int64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Quota.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Quota.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Quota.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Quota.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `Usage` | `QuotaUsageInfo` | 必返 | 当前已占用的额度 |
| `Usage.CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Usage.MemorySize` | `*float64` | 可缺 | 内存容量（MB） |
| `Usage.InstanceCount` | `*int64` | 可缺 | 实例数配额 |
| `Usage.ScalingCPUPerMinute` | `*float64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Usage.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Usage.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Usage.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Usage.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Quota.GetInfo(ctx, sandbox.GetTeamQuotaRequest{TeamID: teamID})
if err != nil { return err }
if result.Quota.InstanceCount != nil && result.Usage.InstanceCount != nil {
    fmt.Println(*result.Quota.InstanceCount, *result.Usage.InstanceCount)
}
```

**实际输出**

```text
1 0
```

### Quota.Update

**入参**

至少填写一项配额。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `CPU` | `*int32` | 非必填 | vCPU 核数，整数。取消限额时与 `MemorySize` 一起传 `-1` |
| `MemorySize` | `*int64` | 非必填 | MB，正数必须为 1024 的整数倍。取消限额时与 `CPU` 一起传 `-1` |
| `InstanceCount` | `*int32` | 非必填 | 实例数量配额，取值须在 32 位整数范围内 |
| `ScalingCPUPerMinute` | `Optional[int64]` | 非必填 | 每分钟允许扩充的 vCPU 核数，最小值为 `-1` |
| `CreateSnapshotConcurrency` | `Optional[int32]` | 非必填 | 创建快照并发数 |
| `PauseConcurrency` | `Optional[int32]` | 非必填 | 暂停并发数 |
| `ResumeConcurrency` | `Optional[int32]` | 非必填 | 恢复并发数 |
| `CreateSandboxConcurrency` | `Optional[int32]` | 非必填 | 从快照创建实例的并发数 |

**出参**

返回 `*sandbox.QuotaUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quota` | `QuotaInfo` | 必返 | 团队配额信息 |
| `Quota.TagValue` | `*string` | 可缺 | 标签值 |
| `Quota.CPU` | `*int32` | 可缺 | vCPU 核数 |
| `Quota.MemorySize` | `*int64` | 可缺 | 内存容量（MB） |
| `Quota.InstanceCount` | `*int32` | 可缺 | 实例数配额 |
| `Quota.ScalingCPUPerMinute` | `*int64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Quota.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Quota.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Quota.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Quota.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `Usage` | `*QuotaUsageInfo` | 可缺 | 当前已占用的额度 |
| `Usage.CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Usage.MemorySize` | `*float64` | 可缺 | 内存容量（MB） |
| `Usage.InstanceCount` | `*int64` | 可缺 | 实例数配额 |
| `Usage.ScalingCPUPerMinute` | `*float64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Usage.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Usage.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Usage.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Usage.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Quota.Update(ctx, sandbox.UpdateTeamQuotaRequest{TeamID: teamID, InstanceCount: sandbox.Ptr(int32(1))})
if err != nil { return err }
if result.Quota.InstanceCount != nil {
    fmt.Println(*result.Quota.InstanceCount)
}
```

**实际输出**

```text
1
```

### Quota.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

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
result, err := client.Quota.Delete(ctx, sandbox.DeleteTeamQuotaRequest{TeamID: teamID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**实际输出**

```text
200 success
```

## Volume

在杭州按真实卷 ID 查询，Team 网关返回卷名和 ID，没有返回 E2B 独立文件服务所需的卷令牌。需要读写卷内文件时，可把命名卷挂到实例，再通过实例的文件方法访问挂载目录。

### Volume.ListAvailable

读取当前 Team 在该地域的卷清单。卷类型、挂载配置和资源标签可用 RAM 卷列表查询。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 可设置取消和超时 |
| `TeamID` | `string` | 必填 | 当前 Key 绑定的 Team ID。使用 RAM 查找已有 Key 时用于限定 Team |

**出参**　`AvailableResourcePage`。

| 出参字段 | 类型 | 含义 |
| --- | --- | --- |
| `page.Items` | `[]map[string]any` | 网关返回的每条记录，保留原字段名及值 |
| `page.NextToken` | `*string` | 响应中的续页游标。缺省或空串表示已结束 |
| `page.ResponseMetadata` | `ResponseMetadata` | 本次 HTTP 状态、请求 ID 和公共响应头 |

卷条目包含 `volumeID`、`name`。空的 `items` 表示这次查询没有返回卷。

通过 `page.ResponseMetadata.RequestID` 读取本次请求 ID。

**调用及输出**

```go
page, err := client.Volume.ListAvailable(ctx, sandbox.ListAvailableVolumesRequest{TeamID: teamID})
if err != nil { return err }
fmt.Println(len(page.Items), page.ResponseMetadata.StatusCode)
```

在杭州运行该示例得到以下输出。

```text
0 200
```

### Volume.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Name` | `string` | 必填 | 最多字符 `128`，正则 `^[a-zA-Z0-9_-]+$` |
| `OSSVolumeConfig` | `*OSSVolumeConfig` | 非必填 | OSS 卷配置。各存储类型只选一种 |
| `OSSVolumeConfig.BucketName` | `*string` | 非必填 | 存放数据的 OSS Bucket 名称 |
| `OSSVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `OSSVolumeConfig.Endpoint` | `*string` | 非必填 | Bucket 的访问地址 |
| `OSSVolumeConfig.ReadOnly` | `*bool` | 非必填 | 是否以只读方式挂载卷 |
| `Role` | `*string` | 非必填 | 挂载卷使用的角色 |
| `VPCConfig` | `*CreateVolumeVPCConfig` | 非必填 | 挂载卷使用的网络 |
| `VPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `VPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `VPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfig` | 非必填 | Agentic Bucket 卷配置 |
| `AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 非必填 | 关联的 Agentic Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketName` | `*string` | 非必填 | 存放数据的 OSS Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `AgenticBucketVolumeConfig.Endpoint` | `*string` | 非必填 | Bucket 的访问地址 |
| `AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 非必填 | 是否以只读方式挂载卷 |
| `JuiceFSVolumeConfig` | `*JuiceFSVolumeConfig` | 非必填 | JuiceFS 卷配置。仅发送已填字段，`&sandbox.JuiceFSVolumeConfig{}` 发送空对象 |
| `JuiceFSVolumeConfig.Name` | `*string` | 非必填 | 名称 |
| `JuiceFSVolumeConfig.BaseURL` | `*string` | 非必填 | 服务地址 |
| `JuiceFSVolumeConfig.RemoteDir` | `*string` | 非必填 | 卷对应的远端目录 |
| `JuiceFSVolumeConfig.Token` | `*string` | 非必填 | 访问存储服务的令牌 |
| `JuiceFSVolumeConfig.Args` | `[]string` | 非必填 | 参数列表 |
| `AgenticFSVolumeConfig` | `*CreateVolumeAgenticFSVolumeConfig` | 非必填 | Agentic FS 卷配置 |
| `AgenticFSVolumeConfig.ServerAddr` | `*string` | 非必填 | 文件系统挂载地址 |
| `AgenticFSVolumeConfig.UserID` | `*int32` | 非必填 | 文件访问使用的 POSIX 用户 ID |
| `AgenticFSVolumeConfig.GroupID` | `*int32` | 非必填 | 文件访问使用的 POSIX 组 ID |

**出参**

返回 `*sandbox.VolumeCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Volume` | `VolumeInfo` | 必返 | 存储卷信息 |
| `Volume.VolumeID` | `*string` | 必返 | 存储卷 ID |
| `Volume.Token` | `Optional[string]` | 可缺 | 服务返回的卷内容凭据 |
| `Volume.Domain` | `Optional[string]` | 可缺 | 服务返回的卷内容域名 |
| `Volume.UserID` | `*string` | 可缺 | 卷所属用户的 ID。 |
| `Volume.Name` | `*string` | 可缺 | 名称 |
| `Volume.TeamID` | `*string` | 可缺 | Team ID |
| `Volume.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Volume.StorageClass` | `*string` | 可缺 | 存储类型 |
| `Volume.Status` | `*string` | 可缺 | 状态 |
| `Volume.StatusReason` | `*string` | 可缺 | 卷处于当前状态的原因 |
| `Volume.CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Volume.UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Volume.OSSVolumeConfig` | `*OSSVolumeConfigInfo` | 可缺 | OSS 存储配置 |
| `Volume.OSSVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volume.AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volume.AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 文件访问使用的 POSIX 用户 ID |
| `Volume.AgenticFSVolumeConfig.GroupID` | `*int32` | 可缺 | 文件访问使用的 POSIX 组 ID |
| `Volume.AgenticFSVolumeConfig.AgenticSpaceID` | `*string` | 可缺 | 关联的 Agentic Space ID |
| `Volume.AgenticFSVolumeConfig.AccessPointID` | `*string` | 可缺 | 接入点 ID |
| `Volume.AgenticFSVolumeConfig.FileSystemID` | `*string` | 可缺 | 文件系统 ID |
| `Volume.Role` | `*string` | 可缺 | 用于配置出站网络的 RAM 角色 |
| `Volume.VPCConfig` | `*VolumeInfoVPCConfig` | 可缺 | 挂载卷时连接存储服务的 VPC 配置 |
| `Volume.VPCConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Volume.VPCConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Volume.VPCConfig.VSwitchIDs` | `[]string` | 可缺 | 交换机 ID 列表 |
| `Volume.AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfigInfo` | 可缺 | Agentic Bucket 配置 |
| `Volume.AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 可缺 | 关联的 Agentic Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.AgenticBucketVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.Token` | `*string` | 可缺 | 仅在服务回包提供时可读。 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

本例把已有 OSS Bucket 下的目录挂载为只读卷。

```go
result, err := client.Volume.Create(ctx, sandbox.CreateVolumeRequest{
    TeamID: teamID, Name: volumeName,
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{
        BucketName: sandbox.Ptr(bucketName), Endpoint: sandbox.Ptr(ossEndpoint),
        BucketPath: sandbox.Ptr("/" + marker + "/input/"), ReadOnly: sandbox.Ptr(true),
    },
})
if err != nil { return err }
v := result.Volume
if v.VolumeID != nil && v.StorageClass != nil && v.Status != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *v.VolumeID, *v.StorageClass, *v.Status)
}
```

**实际输出**

```text
201 <卷 ID> OSS AVAILABLE
```

### Volume.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 省略时查询当前身份有权访问的资源。 |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 状态 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `UserID` | `*string` | 非必填 | 用户 ID |
| `MaxResults` | `*int32` | 非必填 | 1 至 100，省略时使用服务默认页长 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |
| `StorageClass` | `*string` | 非必填 | 存储类型 |

**出参**

返回 `*sandbox.VolumePage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `Volumes` | `[]VolumeInfo` | 必返 | 本页条目列表，可以为空 |
| `Volumes[].VolumeID` | `*string` | 可缺 | 存储卷 ID |
| `Volumes[].Token` | `Optional[string]` | 可缺 | 服务返回的卷内容凭据 |
| `Volumes[].Domain` | `Optional[string]` | 可缺 | 服务返回的卷内容域名 |
| `Volumes[].UserID` | `*string` | 可缺 | 卷所属用户的 ID。 |
| `Volumes[].Name` | `*string` | 可缺 | 名称 |
| `Volumes[].TeamID` | `*string` | 可缺 | Team ID |
| `Volumes[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Volumes[].StorageClass` | `*string` | 可缺 | 存储类型 |
| `Volumes[].Status` | `*string` | 可缺 | 状态 |
| `Volumes[].StatusReason` | `*string` | 可缺 | 卷处于当前状态的原因 |
| `Volumes[].CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Volumes[].UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Volumes[].OSSVolumeConfig` | `*OSSVolumeConfigInfo` | 可缺 | OSS 存储配置 |
| `Volumes[].OSSVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volumes[].OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volumes[].OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volumes[].OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volumes[].AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volumes[].AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volumes[].AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 文件访问使用的 POSIX 用户 ID |
| `Volumes[].AgenticFSVolumeConfig.GroupID` | `*int32` | 可缺 | 文件访问使用的 POSIX 组 ID |
| `Volumes[].AgenticFSVolumeConfig.AgenticSpaceID` | `*string` | 可缺 | 关联的 Agentic Space ID |
| `Volumes[].AgenticFSVolumeConfig.AccessPointID` | `*string` | 可缺 | 接入点 ID |
| `Volumes[].AgenticFSVolumeConfig.FileSystemID` | `*string` | 可缺 | 文件系统 ID |
| `Volumes[].Role` | `*string` | 可缺 | 用于配置出站网络的 RAM 角色 |
| `Volumes[].VPCConfig` | `*VolumeInfoVPCConfig` | 可缺 | 挂载卷时连接存储服务的 VPC 配置 |
| `Volumes[].VPCConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Volumes[].VPCConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Volumes[].VPCConfig.VSwitchIDs` | `[]string` | 可缺 | 交换机 ID 列表 |
| `Volumes[].AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfigInfo` | 可缺 | Agentic Bucket 配置 |
| `Volumes[].AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 可缺 | 关联的 Agentic Bucket 名称 |
| `Volumes[].AgenticBucketVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volumes[].AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volumes[].AgenticBucketVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volumes[].AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volumes[].JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volumes[].JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volumes[].JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volumes[].JuiceFSVolumeConfig.Token` | `*string` | 可缺 | 仅在服务回包提供时可读。 |
| `Volumes[].JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volumes[].JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.Volume.List(ctx, sandbox.ListVolumesRequest{TeamID: sandbox.Ptr(teamID), Name: &volumeName})
if err != nil { return err }
for _, v := range page.Volumes {
    if v.Name != nil && v.StorageClass != nil && v.Status != nil {
        fmt.Println(*v.Name, *v.StorageClass, *v.Status)
    }
}
```

**实际输出**

```text
<卷名称> OSS AVAILABLE
```

### Volume.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `VolumeID` | `string` | 必填 | 卷 ID |

**出参**

返回 `*sandbox.VolumeGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Volume` | `VolumeInfo` | 必返 | 存储卷信息 |
| `Volume.VolumeID` | `*string` | 必返 | 存储卷 ID |
| `Volume.Token` | `Optional[string]` | 可缺 | 服务返回的卷内容凭据 |
| `Volume.Domain` | `Optional[string]` | 可缺 | 服务返回的卷内容域名 |
| `Volume.UserID` | `*string` | 可缺 | 卷所属用户的 ID。 |
| `Volume.Name` | `*string` | 可缺 | 名称 |
| `Volume.TeamID` | `*string` | 可缺 | Team ID |
| `Volume.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Volume.StorageClass` | `*string` | 可缺 | 存储类型 |
| `Volume.Status` | `*string` | 可缺 | 状态 |
| `Volume.StatusReason` | `*string` | 可缺 | 卷处于当前状态的原因 |
| `Volume.CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Volume.UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Volume.OSSVolumeConfig` | `*OSSVolumeConfigInfo` | 可缺 | OSS 存储配置 |
| `Volume.OSSVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volume.AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volume.AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 文件访问使用的 POSIX 用户 ID |
| `Volume.AgenticFSVolumeConfig.GroupID` | `*int32` | 可缺 | 文件访问使用的 POSIX 组 ID |
| `Volume.AgenticFSVolumeConfig.AgenticSpaceID` | `*string` | 可缺 | 关联的 Agentic Space ID |
| `Volume.AgenticFSVolumeConfig.AccessPointID` | `*string` | 可缺 | 接入点 ID |
| `Volume.AgenticFSVolumeConfig.FileSystemID` | `*string` | 可缺 | 文件系统 ID |
| `Volume.Role` | `*string` | 可缺 | 用于配置出站网络的 RAM 角色 |
| `Volume.VPCConfig` | `*VolumeInfoVPCConfig` | 可缺 | 挂载卷时连接存储服务的 VPC 配置 |
| `Volume.VPCConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Volume.VPCConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Volume.VPCConfig.VSwitchIDs` | `[]string` | 可缺 | 交换机 ID 列表 |
| `Volume.AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfigInfo` | 可缺 | Agentic Bucket 配置 |
| `Volume.AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 可缺 | 关联的 Agentic Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.AgenticBucketVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.Token` | `*string` | 可缺 | 仅在服务回包提供时可读。 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Volume.GetInfo(ctx, sandbox.GetVolumeRequest{TeamID: teamID, VolumeID: volumeID})
if err != nil { return err }
v := result.Volume
if v.Status != nil && v.OSSVolumeConfig != nil && v.OSSVolumeConfig.ReadOnly != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *v.Status, *v.OSSVolumeConfig.ReadOnly)
}
```

**实际输出**

```text
200 AVAILABLE true
```

### Volume.Update

**入参**

至少填写一项修改。四种存储配置最多选一项。修改挂载设置时，`Role` 和 `VPCConfig` 必须同时提供。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `VolumeID` | `string` | 必填 | 卷 ID |
| `OSSVolumeConfig` | `*OSSVolumeConfig` | 非必填 | OSS 卷配置 |
| `OSSVolumeConfig.BucketName` | `*string` | 非必填 | 存放数据的 OSS Bucket 名称 |
| `OSSVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `OSSVolumeConfig.Endpoint` | `*string` | 非必填 | Bucket 的访问地址 |
| `OSSVolumeConfig.ReadOnly` | `*bool` | 非必填 | 是否以只读方式挂载卷 |
| `Role` | `Optional[string]` | 非必填 | 挂载卷使用的角色 |
| `VPCConfig` | `Optional[UpdateVolumeVPCConfig]` | 非必填 | 挂载卷使用的网络 |
| `VPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `VPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `VPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfig` | 非必填 | Agentic Bucket 卷配置 |
| `AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 非必填 | 关联的 Agentic Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketName` | `*string` | 非必填 | 存放数据的 OSS Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `AgenticBucketVolumeConfig.Endpoint` | `*string` | 非必填 | Bucket 的访问地址 |
| `AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 非必填 | 是否以只读方式挂载卷 |
| `JuiceFSVolumeConfig` | `*JuiceFSVolumeConfig` | 非必填 | JuiceFS 卷配置。仅发送已填字段，`&sandbox.JuiceFSVolumeConfig{}` 发送空对象 |
| `JuiceFSVolumeConfig.Name` | `*string` | 非必填 | 名称 |
| `JuiceFSVolumeConfig.BaseURL` | `*string` | 非必填 | 服务地址 |
| `JuiceFSVolumeConfig.RemoteDir` | `*string` | 非必填 | 卷对应的远端目录 |
| `JuiceFSVolumeConfig.Token` | `*string` | 非必填 | 访问存储服务的令牌 |
| `JuiceFSVolumeConfig.Args` | `[]string` | 非必填 | 参数列表 |
| `AgenticFSVolumeConfig` | `*UpdateVolumeAgenticFSVolumeConfig` | 非必填 | Agentic FS 卷配置 |
| `AgenticFSVolumeConfig.ServerAddr` | `*string` | 非必填 | 文件系统挂载地址 |
| `AgenticFSVolumeConfig.UserID` | `*int32` | 非必填 | 文件访问使用的 POSIX 用户 ID |
| `AgenticFSVolumeConfig.GroupID` | `*int32` | 非必填 | 文件访问使用的 POSIX 组 ID |

**出参**

返回 `*sandbox.VolumeUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Volume` | `VolumeInfo` | 必返 | 存储卷信息 |
| `Volume.VolumeID` | `*string` | 必返 | 存储卷 ID |
| `Volume.Token` | `Optional[string]` | 可缺 | 服务返回的卷内容凭据 |
| `Volume.Domain` | `Optional[string]` | 可缺 | 服务返回的卷内容域名 |
| `Volume.UserID` | `*string` | 可缺 | 卷所属用户的 ID。 |
| `Volume.Name` | `*string` | 可缺 | 名称 |
| `Volume.TeamID` | `*string` | 可缺 | Team ID |
| `Volume.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Volume.StorageClass` | `*string` | 可缺 | 存储类型 |
| `Volume.Status` | `*string` | 可缺 | 状态 |
| `Volume.StatusReason` | `*string` | 可缺 | 卷处于当前状态的原因 |
| `Volume.CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Volume.UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Volume.OSSVolumeConfig` | `*OSSVolumeConfigInfo` | 可缺 | OSS 存储配置 |
| `Volume.OSSVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volume.AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volume.AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 文件访问使用的 POSIX 用户 ID |
| `Volume.AgenticFSVolumeConfig.GroupID` | `*int32` | 可缺 | 文件访问使用的 POSIX 组 ID |
| `Volume.AgenticFSVolumeConfig.AgenticSpaceID` | `*string` | 可缺 | 关联的 Agentic Space ID |
| `Volume.AgenticFSVolumeConfig.AccessPointID` | `*string` | 可缺 | 接入点 ID |
| `Volume.AgenticFSVolumeConfig.FileSystemID` | `*string` | 可缺 | 文件系统 ID |
| `Volume.Role` | `*string` | 可缺 | 用于配置出站网络的 RAM 角色 |
| `Volume.VPCConfig` | `*VolumeInfoVPCConfig` | 可缺 | 挂载卷时连接存储服务的 VPC 配置 |
| `Volume.VPCConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Volume.VPCConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Volume.VPCConfig.VSwitchIDs` | `[]string` | 可缺 | 交换机 ID 列表 |
| `Volume.AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfigInfo` | 可缺 | Agentic Bucket 配置 |
| `Volume.AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 可缺 | 关联的 Agentic Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.AgenticBucketVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.Token` | `*string` | 可缺 | 仅在服务回包提供时可读。 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Volume.Update(ctx, sandbox.UpdateVolumeRequest{
    TeamID: teamID, VolumeID: volumeID,
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{
        BucketName: sandbox.Ptr(bucketName), Endpoint: sandbox.Ptr(ossEndpoint),
        BucketPath: sandbox.Ptr("/" + marker + "/output/"), ReadOnly: sandbox.Ptr(true),
    },
})
if err != nil { return err }
mount := result.Volume.OSSVolumeConfig
if mount != nil && mount.BucketPath != nil && mount.ReadOnly != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *mount.BucketPath, *mount.ReadOnly)
}
```

**实际输出**

```text
200 /<目录名>/output/ true
```

### Volume.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `VolumeID` | `string` | 必填 | 卷 ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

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
result, err := client.Volume.Delete(ctx, sandbox.DeleteVolumeRequest{TeamID: teamID, VolumeID: volumeID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**实际输出**

```text
200 success
```

## Snapshot

### Snapshot.Create

使用已有 Team API Key 时，填写 `SandboxID`、`TeamID`，可附 `Name`。从 `result.Snapshot.SnapshotID` 和 `result.Snapshot.Names` 读取网关回执。要在创建时加资源标签，请用 RAM 身份。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 支持快照的 MicroSandbox 实例 ID |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceTags` | `[]CreateSnapshotResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

本版在提交请求前拒绝 `ClientToken`、`SnapshotRetention`。

**出参**

返回 `*sandbox.SnapshotCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Snapshot` | `SnapshotInfo` | 必返 | 快照信息 |
| `Snapshot.SnapshotID` | `string` | 必返 | 快照 ID |
| `Snapshot.Names` | `Optional[[]string]` | 可缺 | 服务本次返回的全部完整名称，保留顺序、空列表及显式 null |
| `Snapshot.Name` | `*string` | 可缺 | 名称 |
| `Snapshot.Tag` | `*string` | 可缺 | 快照的版本标签 |
| `Snapshot.TeamID` | `*string` | 可缺 | Team ID |
| `Snapshot.TeamName` | `*string` | 可缺 | 快照所属的 Team 名称 |
| `Snapshot.UserID` | `*string` | 可缺 | 快照所属用户 ID |
| `Snapshot.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Snapshot.Status` | `*string` | 可缺 | 状态 |
| `Snapshot.CPUCount` | `*float64` | 可缺 | 创建快照时的 vCPU 核数 |
| `Snapshot.MemoryMB` | `*int32` | 可缺 | 内存容量（MB） |
| `Snapshot.SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshot.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshot.ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshot.ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshot.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshot.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

若服务正文带有 `success`（`bool`）或 `httpStatusCode`（`json.Number`），可用 `result.ResponseMetadata.EnvelopeFields` 按原键读取。实际 HTTP 状态在 `result.ResponseMetadata.StatusCode`。

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Snapshot.Create(ctx, sandbox.CreateSnapshotRequest{TeamID: teamID, SandboxID: sandboxID, Name: &snapshotName})
if err != nil { return err }
if result.Snapshot.Status != nil {
    fmt.Println(result.Snapshot.SnapshotID, *result.Snapshot.Status)
}
```

**实际输出**

```text
<快照 ID> Available
```

### Snapshot.List

使用已有 Team API Key 时，可传 `SandboxID`、`Name`、`MaxResults`、`NextToken`。Team 默认为该 Key 绑定的 Team。返回每项的 `SnapshotID` 和 `Names`。资源组或标签筛选需要 RAM 身份。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 省略时查询当前身份有权访问的资源。 按资源组筛选时须提供 Team。 |
| `SandboxID` | `*string` | 非必填 | 实例 ID |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 每页条数，省略时使用服务默认页长，最多 100 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |
| `ResourceTags` | `[]ListSnapshotsResourceTagsItem` | 非必填 | 按资源标签筛选 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

**出参**

返回 `*sandbox.SnapshotPage`。每页可从 `page.Query.Name`、`page.Query.SandboxID`、`page.Query.MaxResults` 读取最初传入的参数，即使本页为空也能读取。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Snapshots` | `[]SnapshotInfo` | 必返 | 本页条目列表，可以为空 |
| `Snapshots[].SnapshotID` | `string` | 必返 | 快照 ID |
| `Snapshots[].Names` | `Optional[[]string]` | 可缺 | 服务本次返回的全部完整名称，保留顺序、空列表及显式 null |
| `Snapshots[].Name` | `*string` | 可缺 | 名称 |
| `Snapshots[].Tag` | `*string` | 可缺 | 快照的版本标签 |
| `Snapshots[].TeamID` | `*string` | 可缺 | Team ID |
| `Snapshots[].TeamName` | `*string` | 可缺 | 快照所属的 Team 名称 |
| `Snapshots[].UserID` | `*string` | 可缺 | 快照所属用户 ID |
| `Snapshots[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Snapshots[].Status` | `*string` | 可缺 | 状态 |
| `Snapshots[].CPUCount` | `*float64` | 可缺 | 创建快照时的 vCPU 核数 |
| `Snapshots[].MemoryMB` | `*int32` | 可缺 | 内存容量（MB） |
| `Snapshots[].SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshots[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshots[].ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshots[].ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshots[].ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshots[].ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `TotalCount` | `*int64` | 可缺 | 本页响应给出的总数。nil 表示省略，显式返回 0 时指针有值。 |
| `Code` | `*string` | 可缺 | 本页响应正文中的业务码。服务省略时为 `nil`。 |
| `Message` | `*string` | 可缺 | 本页响应正文中的说明。服务省略时为 `nil`。 |
| `RequestID` | `*string` | 可缺 | 本页请求 ID，正文省略时取响应头。 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.Snapshot.List(ctx, sandbox.ListSnapshotsRequest{TeamID: sandbox.Ptr(teamID), SandboxID: &sandboxID, Name: &snapshotName})
if err != nil { return err }
for _, item := range page.Snapshots {
    if item.Status != nil {
        fmt.Println(item.SnapshotID, *item.Status)
    }
}
```

**实际输出**

```text
<快照 ID> Available
```

**读取这次列表响应的计数和请求 ID**

```go
page, err := client.Snapshot.List(ctx, sandbox.ListSnapshotsRequest{
    TeamID: sandbox.Ptr(teamID), MaxResults: sandbox.Ptr(int32(1)),
})
if err != nil { return err }
fmt.Println(page.ResponseMetadata.StatusCode, len(page.Snapshots),
    page.TotalCount != nil, page.RequestID != nil && *page.RequestID != "")
```

**实际输出**

```text
200 0 true true
```

### Snapshot.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SnapshotID` | `string` | 必填 | 快照 ID |

**出参**

返回 `*sandbox.SnapshotGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Snapshot` | `SnapshotInfo` | 必返 | 快照信息 |
| `Snapshot.SnapshotID` | `string` | 必返 | 快照 ID |
| `Snapshot.Names` | `Optional[[]string]` | 可缺 | 服务本次返回的全部完整名称，保留顺序、空列表及显式 null |
| `Snapshot.Name` | `*string` | 可缺 | 名称 |
| `Snapshot.Tag` | `*string` | 可缺 | 快照的版本标签 |
| `Snapshot.TeamID` | `*string` | 可缺 | Team ID |
| `Snapshot.TeamName` | `*string` | 可缺 | 快照所属的 Team 名称 |
| `Snapshot.UserID` | `*string` | 可缺 | 快照所属用户 ID |
| `Snapshot.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Snapshot.Status` | `*string` | 可缺 | 状态 |
| `Snapshot.CPUCount` | `*float64` | 可缺 | 创建快照时的 vCPU 核数 |
| `Snapshot.MemoryMB` | `*int32` | 可缺 | 内存容量（MB） |
| `Snapshot.SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshot.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshot.ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshot.ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshot.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshot.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

若服务正文带有 `success`（`bool`）或 `httpStatusCode`（`json.Number`），可用 `result.ResponseMetadata.EnvelopeFields` 按原键读取。实际 HTTP 状态在 `result.ResponseMetadata.StatusCode`。

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Snapshot.GetInfo(ctx, sandbox.GetSnapshotRequest{TeamID: teamID, SnapshotID: snapshotID})
if err != nil { return err }
if result.Snapshot.CPUCount != nil && result.Snapshot.MemoryMB != nil {
    fmt.Println(result.Snapshot.SnapshotID, *result.Snapshot.CPUCount, *result.Snapshot.MemoryMB)
}
```

**实际输出**

```text
<快照 ID> 2 2048
```

### Snapshot.Delete

使用已有 Team API Key 时，请传创建或列表返回的快照 ID。SDK 将这个 ID 直接提交给网关。该地址也能删除普通模板，传入普通模板 ID 会删除对应模板。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SnapshotID` | `string` | 必填 | 快照 ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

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
result, err := client.Snapshot.Delete(ctx, sandbox.DeleteSnapshotRequest{TeamID: teamID, SnapshotID: snapshotID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**实际输出**

```text
200 success
```

## CustomDomain

这些操作使用配置地域的 Sandbox/2026-08-20 接口。服务以 PEM 文本接收域名证书及私钥，权限取决于客户端配置的 RAM 身份。

以下 Go 示例使用新加坡地域端点 `https://sandbox.ap-southeast-1.aliyuncs.com`。示例以 `*.sandbox.example.com` 代替实际提交的通配符域名，描述也已脱敏。在这次调用中，服务返回 `api.sandbox.example.com`。各段中的 `domainName` 均为创建时提交的通配符域名，输出中的 `true` 表示本次响应带有请求 ID。

### CustomDomain.Create

**入参**

以 `sandbox.example.com` 为基础域名时，在 DNS 服务中添加两条 CNAME 记录。

| DNS 记录名 | CNAME 目标 |
| --- | --- |
| `api.sandbox.example.com` | 平台为本地域分配的控制链路 CNAME |
| `*.sandbox.example.com` | 平台为本账号、本地域分配的数据链路 CNAME |

创建时填写非空证书名，提供覆盖通配符域名的 PEM 证书链和匹配的未加密 RSA 私钥。下例省略 `TLSConfig`，使用服务默认配置。[阿里云自定义域名说明](https://help.aliyun.com/zh/agent-sandbox/custom-domain-name)

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `DomainName` | `*string` | 非必填 | 自定义域名 |
| `Description` | `*string` | 非必填 | 自定义域名的描述信息 |
| `CertConfig` | `*RegionalCertConfig` | 非必填 | 域名使用的 HTTPS 证书配置 |
| `CertConfig.CertName` | `*string` | 非必填 | 证书名称，用于在控制台标识该证书 |
| `CertConfig.Certificate` | `*string` | 非必填 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CertConfig.PrivateKey` | `*string` | 非必填 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `TLSConfig` | `*RegionalTLSConfig` | 非必填 | 域名使用的 TLS 协议配置 |
| `TLSConfig.MaxVersion` | `*string` | 非必填 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.MinVersion` | `*string` | 非必填 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.CipherSuites` | `[]string` | 非必填 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |

**出参**

返回 `*sandbox.CustomDomainCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `DomainName` | `*string` | 可缺 | 自定义域名 |
| `Description` | `*string` | 可缺 | 自定义域名的描述 |
| `CreatedAt` | `*int64` | 可缺 | 域名的创建时间，Unix 时间戳，单位为毫秒 |
| `UpdatedAt` | `*int64` | 可缺 | 域名的最后更新时间，Unix 时间戳，单位为毫秒 |
| `CertConfig` | `*RegionalCertConfigInfo` | 可缺 | 域名使用的 HTTPS 证书配置 |
| `CertConfig.CertName` | `*string` | 可缺 | 证书名称，用于在控制台标识该证书 |
| `CertConfig.Certificate` | `*string` | 可缺 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CertConfig.PrivateKey` | `*string` | 可缺 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `TLSConfig` | `*RegionalTLSConfigInfo` | 可缺 | 域名使用的 TLS 协议配置 |
| `TLSConfig.MaxVersion` | `*string` | 可缺 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.MinVersion` | `*string` | 可缺 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.CipherSuites` | `[]string` | 可缺 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
domainName := "*.sandbox.example.com" // 替换为自己的通配符域名
certificatePEM, err := os.ReadFile("fullchain.pem")
if err != nil { return err }
privateKeyPEM, err := os.ReadFile("privkey.pem")
if err != nil { return err }

result, err := client.CustomDomain.Create(ctx, sandbox.CreateCustomDomainRequest{
    DomainName:  sandbox.Ptr(domainName),
    Description: sandbox.Ptr("示例域名"),
    CertConfig: &sandbox.RegionalCertConfig{
        CertName:    sandbox.Ptr("sdk-domain-acceptance"),
        Certificate: sandbox.Ptr(string(certificatePEM)),
        PrivateKey:  sandbox.Ptr(string(privateKeyPEM)),
    },
})
if err != nil { return err }
if result.DomainName != nil && result.Description != nil {
    fmt.Println(*result.DomainName, *result.Description)
}
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID != "")
```

**实际输出**

```text
api.sandbox.example.com 示例域名
200 true
```

### CustomDomain.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `MaxResults` | `*int32` | 非必填 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 非必填 | 下一页分页标记，供后续查询使用 |
| `PageNumber` | `*int` | 非必填 | 数字分页的页号，从 1 开始 |
| `PageSize` | `*int` | 非必填 | 数字分页的每页条数 |

**出参**

返回 `*sandbox.CustomDomainPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `CustomDomains` | `[]RegionalCustomDomainRespInfo` | 必返 | 自定义域名 |
| `CustomDomains[].DomainName` | `*string` | 可缺 | 自定义域名 |
| `CustomDomains[].Description` | `*string` | 可缺 | 自定义域名的描述 |
| `CustomDomains[].CreatedAt` | `*int64` | 可缺 | 域名的创建时间，Unix 时间戳，单位为毫秒 |
| `CustomDomains[].UpdatedAt` | `*int64` | 可缺 | 域名的最后更新时间，Unix 时间戳，单位为毫秒 |
| `CustomDomains[].CertConfig` | `*RegionalCertConfigInfo` | 可缺 | 域名使用的 HTTPS 证书配置 |
| `CustomDomains[].CertConfig.CertName` | `*string` | 可缺 | 证书名称，用于在控制台标识该证书 |
| `CustomDomains[].CertConfig.Certificate` | `*string` | 可缺 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CustomDomains[].CertConfig.PrivateKey` | `*string` | 可缺 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `CustomDomains[].TLSConfig` | `*RegionalTLSConfigInfo` | 可缺 | 域名使用的 TLS 协议配置 |
| `CustomDomains[].TLSConfig.MaxVersion` | `*string` | 可缺 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `CustomDomains[].TLSConfig.MinVersion` | `*string` | 可缺 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `CustomDomains[].TLSConfig.CipherSuites` | `[]string` | 可缺 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |
| `Total` | `*int64` | 可缺 | 匹配查询的域名总数 |
| `HasMore` | `*bool` | 可缺 | 是否有下一页 |
| `NextOffset` | `*int32` | 可缺 | 下一页偏移量 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `PageNumber` | `*int` | 可缺 | 本次返回的数字页号 |
| `PageSize` | `*int` | 可缺 | 本次返回的数字页长 |
| `Success` | `*bool` | 可缺 | 服务返回的操作结果 |
| `HTTPStatusCode` | `*int` | 可缺 | 服务正文记录的 HTTP 状态码 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.CustomDomain.List(ctx, sandbox.ListCustomDomainsRequest{
    PageNumber: sandbox.Ptr(1),
    PageSize:   sandbox.Ptr(50),
})
if err != nil { return err }

name := "api." + strings.TrimPrefix(domainName, "*.")
for _, item := range page.CustomDomains {
    if item.DomainName != nil && *item.DomainName == name && item.Description != nil {
        fmt.Println(*item.DomainName, *item.Description)
    }
}
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID != "")
```

本操作的业务成功码为字符串 `"200"`。服务在 HTTP 200 正文中返回其他非空字符串业务码时，会返回 `*sandbox.APIError`，可读取 `StatusCode`、`Code` 和 `RequestID`。

**实际输出**

```text
api.sandbox.example.com 示例域名
200 true
```

本次创建后首次查询列表尚未找到该域名，随后用相同条件在第 1 页读到了它。要继续读取，请使用 `page.NextPage(ctx)`。杭州另一次按每页 1 条读取第 1 页时得到 HTTP 200，列表为空，请求 ID 有值。

### CustomDomain.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `DomainName` | `string` | 必填 | 自定义域名 |

**出参**

返回 `*sandbox.CustomDomainGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `DomainName` | `*string` | 可缺 | 自定义域名 |
| `Description` | `*string` | 可缺 | 自定义域名的描述 |
| `CreatedAt` | `*int64` | 可缺 | 域名的创建时间，Unix 时间戳，单位为毫秒 |
| `UpdatedAt` | `*int64` | 可缺 | 域名的最后更新时间，Unix 时间戳，单位为毫秒 |
| `CertConfig` | `*RegionalCertConfigInfo` | 可缺 | 域名使用的 HTTPS 证书配置 |
| `CertConfig.CertName` | `*string` | 可缺 | 证书名称，用于在控制台标识该证书 |
| `CertConfig.Certificate` | `*string` | 可缺 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CertConfig.PrivateKey` | `*string` | 可缺 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `TLSConfig` | `*RegionalTLSConfigInfo` | 可缺 | 域名使用的 TLS 协议配置 |
| `TLSConfig.MaxVersion` | `*string` | 可缺 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.MinVersion` | `*string` | 可缺 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.CipherSuites` | `[]string` | 可缺 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.CustomDomain.GetInfo(ctx, sandbox.GetCustomDomainRequest{
    DomainName: domainName,
})
if err != nil { return err }
if result.DomainName != nil && result.Description != nil {
    fmt.Println(*result.DomainName, *result.Description)
}
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID != "")
```

**实际输出**

```text
api.sandbox.example.com 示例域名
200 true
```

杭州查询一个未注册的域名时返回 HTTP 404，错误类型为 `*sandbox.APIError`，`Code` 为 `NotFound`，`RequestID` 有值。

### CustomDomain.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `DomainName` | `string` | 必填 | 域名 |
| `Description` | `*string` | 非必填 | 自定义域名的新描述信息 |
| `CertConfig` | `*RegionalCertConfig` | 非必填 | 域名使用的新 HTTPS 证书配置。传入后整体覆盖原有配置 |
| `CertConfig.CertName` | `*string` | 非必填 | 证书名称，用于在控制台标识该证书 |
| `CertConfig.Certificate` | `*string` | 非必填 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CertConfig.PrivateKey` | `*string` | 非必填 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `TLSConfig` | `*RegionalTLSConfig` | 非必填 | 域名使用的新 TLS 协议配置。传入后整体覆盖原有配置 |
| `TLSConfig.MaxVersion` | `*string` | 非必填 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.MinVersion` | `*string` | 非必填 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.CipherSuites` | `[]string` | 非必填 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |

**出参**

返回 `*sandbox.CustomDomainUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `DomainName` | `*string` | 可缺 | 自定义域名 |
| `Description` | `*string` | 可缺 | 自定义域名的描述 |
| `CreatedAt` | `*int64` | 可缺 | 域名的创建时间，Unix 时间戳，单位为毫秒 |
| `UpdatedAt` | `*int64` | 可缺 | 域名的最后更新时间，Unix 时间戳，单位为毫秒 |
| `CertConfig` | `*RegionalCertConfigInfo` | 可缺 | 域名使用的 HTTPS 证书配置 |
| `CertConfig.CertName` | `*string` | 可缺 | 证书名称，用于在控制台标识该证书 |
| `CertConfig.Certificate` | `*string` | 可缺 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CertConfig.PrivateKey` | `*string` | 可缺 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `TLSConfig` | `*RegionalTLSConfigInfo` | 可缺 | 域名使用的 TLS 协议配置 |
| `TLSConfig.MaxVersion` | `*string` | 可缺 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.MinVersion` | `*string` | 可缺 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.CipherSuites` | `[]string` | 可缺 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.CustomDomain.Update(ctx, sandbox.UpdateCustomDomainRequest{
    DomainName:  domainName,
    Description: sandbox.Ptr("更新后的示例域名"),
})
if err != nil { return err }
if result.DomainName != nil && result.Description != nil {
    fmt.Println(*result.DomainName, *result.Description)
}
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID != "")
```

**实际输出**

```text
api.sandbox.example.com 更新后的示例域名
200 true
```

用创建时的通配符域名再次调用 `GetInfo`，读到了更新后的描述。

### CustomDomain.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `DomainName` | `string` | 必填 | 要删除的域名 |

**出参**

返回 `*sandbox.CustomDomainDeleteResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Message` | `*string` | 可缺 | 结果说明 |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.CustomDomain.Delete(ctx, sandbox.DeleteCustomDomainRequest{
    DomainName: domainName,
})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID != "")
```

本操作的业务成功码为字符串 `"200"`。服务在 HTTP 200 正文中返回其他非空字符串业务码时，会返回 `*sandbox.APIError`，可读取 `StatusCode`、`Code` 和 `RequestID`。

**实际输出**

```text
200 true
```

删除后再次查询该域名得到 HTTP 404 和 `NotFound`，随后查列表也找不到该域名。DNS 记录仍由域名持有者管理。

## ResourceGroup

### ResourceGroup.Change

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ResourceType` | `string` | 必填 | 资源类型 |
| `ResourceID` | `string` | 必填 | 资源 ID |
| `NewResourceGroupID` | `string` | 必填 | 新资源组Id |

**出参**

返回 `*sandbox.ResourceGroupChangeResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.ResourceGroup.Change(ctx, sandbox.ChangeResourceGroupRequest{
    ResourceType: "Team",
    ResourceID: teamID,
    NewResourceGroupID: resourceGroupID,
})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID != "")
```

同一次杭州 Go 调用的输出如下。随后调用 `client.Team.GetInfo`，读回的 `Team.ResourceGroupID` 与提交的 `NewResourceGroupID` 相同。

```text
200 true
```

## Metrics

### Metrics.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 按 Team 查询时填写。省略时查询当前账号。账号配额和 Team 配额须分别查询 |
| `TemplateID` | `*string` | 非必填 | 要查询的模板 ID。请同时填写模板所属的 teamID |
| `QoS` | `*string` | 非必填 | 按沙箱版本查询沙箱数量。仅适用于 sandboxCount，可选 eco、std、pro、ent |
| `SandboxPlan` | `*string` | 非必填 | 与 QoS 同义。两项均填写时取值须一致。 |
| `GroupBy` | `[]string` | 非必填 | 例如，按 teamID 分组可分别查看各 Team 的指标。可组合最多 4 个不同的分组键，可用键因指标而异。不填时返回查询范围的整体结果 |
| `MetricNames` | `[]string` | 必填 | 每次请求指定 1～16 个不同的指标名称。可选指标及适用范围见监控指标目录 |
| `SandboxID` | `*string` | 非必填 | 要查询的沙箱 ID。请同时填写所属的 teamID 和 templateID，并选择支持按沙箱查询的指标 |
| `Period` | `int32` | 必填 | 单点和时序查询均须填写。时序查询中表示相邻数据点的间隔，单位为秒。可选值为 60、300、900、1800、3600、86400 |
| `Time` | `*string` | 非必填 | 单点查询的时刻，填写当前或过去的 UTC 时间，精确到秒。省略 time、startTime 和 endTime 时，查询当前时刻 |
| `StartTime` | `*string` | 非必填 | 时序查询的开始时间，包含此时刻。请按示例填写 UTC 时间，精确到秒，并同时填写 endTime |
| `EndTime` | `*string` | 非必填 | 时序查询的结束时间，区间不含此时刻。使用 UTC 整秒时间，须晚于 startTime。一次最多查询 7 天。区间须包含至少一个按 period 对齐的时间点，且这些时间点不能晚于当前时间 |

**出参**

返回 `*sandbox.MetricsGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `MetricData` | `*RegionalMetricDataInfo` | 可缺 | 各指标的查询结果。以 QuotaRatio 结尾的指标返回 0～100 的百分数（Percent），例如 25 表示 25% |
| `MetricData.Period` | `int32` | 必返 | 本次查询使用的数据点间隔，单位为秒 |
| `MetricData.Time` | `*string` | 可缺 | 查询的时刻。仅单点查询返回 |
| `MetricData.StartTime` | `*string` | 可缺 | 时序查询的开始时间，包含此时刻 |
| `MetricData.EndTime` | `*string` | 可缺 | 时序查询的结束时间，区间不含此时刻 |
| `MetricData.GroupBy` | `[]string` | 必返 | 本次查询使用的分组键。不分组时为空数组 |
| `MetricData.Results` | `[]RegionalMetricDataInfoResultsItem` | 必返 | 每个请求指标对应一条结果 |
| `MetricData.Results[].MetricName` | `string` | 必返 | 对应请求中的指标名称 |
| `MetricData.Results[].Unit` | `string` | 必返 | 指标值的单位，例如 Core 表示 CPU 核 |
| `MetricData.Results[].Series` | `[]RegionalMetricDataInfoResultsItemSeriesItem` | 必返 | 该指标的各条时间序列。没有数据点时返回空数组 |
| `MetricData.Results[].Series[].Dimensions` | `map[string]string` | 必返 | 这条序列对应的 Team、模板或其他分组值 |
| `MetricData.Results[].Series[].Points` | `[]RegionalMetricDataInfoResultsItemSeriesItemPointsItem` | 必返 | 按时间先后排列的数据点，只列出有指标值的时刻 |
| `MetricData.Results[].Series[].Points[].Timestamp` | `string` | 必返 | 指标值对应的时间，使用 UTC 整秒时间 |
| `MetricData.Results[].Series[].Points[].Value` | `float64` | 必返 | 替换后的值 |
| `Success` | `*bool` | 可缺 | 服务返回的操作结果 |
| `HTTPStatusCode` | `*int` | 可缺 | 服务正文记录的 HTTP 状态码 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Metrics.GetInfo(ctx, sandbox.GetMetricDataRequest{
    TeamID: sandbox.Ptr(teamID),
    MetricNames: []string{"cpuUsedCores"},
    Period: int32(60),
})
if err != nil { return err }
if result.MetricData != nil { fmt.Println(len(result.MetricData.Results)) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```


本操作的业务成功码为字符串 `"200"`。服务在 HTTP 200 正文中返回其他非空字符串业务码时，会返回 `*sandbox.APIError`，可读取 `StatusCode`、`Code` 和 `RequestID`。

**实际输出**

在杭州按一个 Team 查询 `cpuUsedCores`、设置 60 秒周期时，调用返回 HTTP 200，包含 1 个指标结果，请求 ID 有值。

## ResourceUsage

### ResourceUsage.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 按 Team 查询时填写。省略时查询当前账号 |
| `TemplateID` | `*string` | 非必填 | 要查询的模板 ID。请同时填写模板所属的 teamID |
| `SnapshotID` | `*string` | 非必填 | 指定要查询历史用量的快照 ID |
| `QoS` | `*string` | 非必填 | 要查询的沙箱版本，可选 eco、std、pro、ent |
| `SandboxPlan` | `*string` | 非必填 | 与 QoS 同义。两项均填写时取值须一致。 |
| `GroupBy` | `[]string` | 非必填 | 可按 teamID、templateID、snapshotID、sandboxPlan 的任意组合分组，各键只填一次。不填时按整个查询范围汇总。按 snapshotID 分组时，仅返回关联到快照的用量 |
| `UsageNames` | `[]string` | 必填 | 每次请求指定 1～8 个不同的用量项名称。可选用量项见资源用量指标目录 |
| `StartTime` | `string` | 必填 | 查询的开始时间，包含此时刻。请填写 UTC 整点，例如 00:00 UTC |
| `EndTime` | `string` | 必填 | 查询的结束时间，区间不含此时刻。请填写 UTC 整点，最晚可填当前小时的起点。一次可查询最多 7 天，结束时间须晚于开始时间 |
| `Granularity` | `string` | 必填 | 选 All 可查看整个查询区间的累计用量。选 Hour 按小时查看。选 Day 从 startTime 起每 24 小时汇总，最后一段可不足 24 小时 |

**出参**

返回 `*sandbox.ResourceUsageGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `ResourceUsage` | `*RegionalResourceUsageInfo` | 可缺 | 查询区间及各组的用量结果 |
| `ResourceUsage.StartTime` | `string` | 必返 | 请求区间的起点，包含该时刻 |
| `ResourceUsage.EndTime` | `string` | 必返 | 请求区间的终点，不包含该时刻 |
| `ResourceUsage.Granularity` | `string` | 必返 | 本次查询使用的汇总粒度，取值为 All、Hour 或 Day |
| `ResourceUsage.GroupBy` | `[]string` | 必返 | 本次查询使用的分组键。不分组时为空数组 |
| `ResourceUsage.Groups` | `[]RegionalResourceUsageInfoGroupsItem` | 必返 | 各分组的用量。不分组时汇总整个查询范围。没有匹配分组时返回空数组 |
| `ResourceUsage.Groups[].Dimensions` | `map[string]string` | 必返 | 本组用量对应的 Team、模板、快照或沙箱版本 |
| `ResourceUsage.Groups[].Items` | `[]RegionalResourceUsageInfoGroupsItemItemsItem` | 必返 | 每个请求用量项在本组中的查询结果 |
| `ResourceUsage.Groups[].Items[].UsageName` | `string` | 必返 | 请求中指定的用量项名称 |
| `ResourceUsage.Groups[].Items[].Unit` | `string` | 必返 | 用量单位。CPU 为 CoreSecond（核秒），内存和磁盘为 GiBSecond（GiB 秒） |
| `ResourceUsage.Groups[].Items[].Total` | `*float64` | 可缺 | 整个查询区间的累计用量，可省略。零表示累计用量为零 |
| `ResourceUsage.Groups[].Items[].Buckets` | `[]RegionalResourceUsageInfoGroupsItemItemsItemBucketsItem` | 可缺 | 按时间顺序返回有用量数据的小时或日分段。无可用分段时返回空数组。granularity 为 All 时省略 |
| `ResourceUsage.Groups[].Items[].Buckets[].StartTime` | `string` | 必返 | 这段用量统计的开始时间，包含此时刻 |
| `ResourceUsage.Groups[].Items[].Buckets[].EndTime` | `string` | 必返 | 这段用量统计的结束时间，区间不含此时刻 |
| `ResourceUsage.Groups[].Items[].Buckets[].Quantity` | `float64` | 必返 | 这段时间内的累计用量，单位见 unit |
| `Success` | `*bool` | 可缺 | 服务返回的操作结果 |
| `HTTPStatusCode` | `*int` | 可缺 | 服务正文记录的 HTTP 状态码 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.ResourceUsage.GetInfo(ctx, sandbox.GetResourceUsageRequest{
    TeamID: sandbox.Ptr(teamID),
    UsageNames: []string{"activeVCPU"},
    StartTime: startTime,
    EndTime: endTime,
    Granularity: "Hour",
})
if err != nil { return err }
if result.ResourceUsage != nil { fmt.Println(len(result.ResourceUsage.Groups)) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```


本操作的业务成功码为字符串 `"200"`。服务在 HTTP 200 正文中返回其他非空字符串业务码时，会返回 `*sandbox.APIError`，可读取 `StatusCode`、`Code` 和 `RequestID`。

**实际输出**

在杭州按一个 Team 查询最近两个已结束的 UTC 整点小时，指定 `activeVCPU` 和 `Hour` 时，调用返回 HTTP 200。该时段有 0 个用量分组，请求 ID 有值。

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

`(RunResult, error)`。取得 PID 后立即返回。`h.PID` 是进程 ID，`h.Wait(ctx)` 等待进程结束并读取结果。[命令句柄](#commandhandle)

**调用**

```go
run, err := sb.Commands.Run(ctx, "cat", &sandbox.CommandOptions{Background: true, Stdin: sandbox.Ptr(true)})
h := run.Handle
if err != nil { return err }
fmt.Println(h.PID)
```

**示例输出**

```text
559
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

`(*CommandHandle, error)`。`term.PID` 是新终端的进程 ID。输入通过 `sb.PTY.SendStdin` 发送。[终端句柄](#commandhandle)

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

**出参**

`(*CommandHandle, error)`。连接已有终端。[终端句柄](#commandhandle)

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

<a id="文件"></a>

### Files.Read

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

**调用**

```go
value, err := sb.Files.Read(ctx, dir+"/a", nil)
if err != nil { return err }
fmt.Println(value.Text)
```

**示例输出**

```text
a
```

#### 读取字节

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*ReadOptions` | 非必填 | 可传 `nil`。字段见 [Files.Read](#filesread) |

**出参**

`(ReadResult, error)`。成功时返回完整文件内容。

**调用**

```go
value, err := sb.Files.Read(ctx, file, &sandbox.ReadOptions{Format: sandbox.ReadBinary})
if err != nil { return err }
fmt.Printf("% x\n", value.Bytes)
```

**示例输出**

```text
47 6f 00 ff 0d 0a
```

#### 流式读取

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*ReadOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.Gzip` | `bool` | 非必填 | 接受 gzip 下载，服务也可能返回未压缩内容 |
| `opts.StreamIdleTimeout` | `*time.Duration` | 非必填 | 等待响应头和每次读取的时限，默认 60 秒，指向 0 时关闭。`ctx` 的期限作用于整个下载 |

**出参**

`(ReadResult, error)`。读取完毕或提前结束时调用 `Close()`。

**调用**

```go
result, err := sb.Files.Read(ctx, file, &sandbox.ReadOptions{Format: sandbox.ReadStreaming, Gzip: true})
if err != nil { return err }
r := result.Stream
defer r.Close()
data, err := io.ReadAll(r)
if err != nil { return err }
fmt.Printf("% x\n", data)
```

**示例输出**

```text
47 6f 00 ff 0d 0a
```

### Files.Write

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

**调用**

```go
entry, err := sb.Files.Write(ctx, file, bytes.NewReader([]byte{'G', 'o', 0, 255, '\r', '\n'}), nil)
if err != nil { return err }
if entry.Type != nil { fmt.Println(entry.Name, entry.Path, *entry.Type) }
```

**实际输出**

```text
payload /tmp/<目录名>/payload file
```

### Files.WriteFiles

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `files` | `[]WriteEntry` | 必填 | 按顺序上传的文件 |
| `files[].Path` | `string` | 必填 | 实例内的目标路径 |
| `files[].Data` | `any` | 必填 | 文本 `string`、二进制 `[]byte` 或 `io.Reader`。字符串是文件内容，本地文件可用 `os.Open` 打开后传入 |
| `opts` | `*WriteOptions` | 非必填 | 可传 `nil`。字段见 [Files.Write](#fileswrite) |

**出参**

`([]WriteInfo, error)`。默认 multipart 可在一次请求中上传整批。使用 octet-stream 或一批 multipart 的路径含回车、换行时，按输入顺序逐文件请求，通过路径参数传递真实文件名。逐文件上传遇到错误时，同时返回此前已成功项的 `WriteInfo`。含 `io.Reader` 的请求由 `ctx` 或 `HTTPClient.Timeout` 控制。[上传选项和返回字段](#fileswrite)

**调用**

```go
entries, err := sb.Files.WriteFiles(ctx, []sandbox.WriteEntry{{Path: dir+"/a", Data: strings.NewReader("a")}, {Path: dir+"/b", Data: strings.NewReader("b")}}, nil)
if err != nil { return err }
for _, entry := range entries {
    if entry.Type != nil { fmt.Println(entry.Name, entry.Path, *entry.Type) }
}
```

**实际输出**

```text
a /tmp/<目录名>/a file
b /tmp/<目录名>/b file
```

批量路径包含回车或换行时，仍可用原路径读取文件。下面是在杭州同一台实例上的返回值。

```go
files := []sandbox.WriteEntry{
    {Path: "/tmp/sdk-cr\rname", Data: "first"},
    {Path: "/tmp/sdk-lf\nname", Data: []byte("second")},
}
rows, err := sb.Files.WriteFiles(ctx, files, &sandbox.WriteOptions{OctetStream: sandbox.Ptr(false)})
if err != nil { return err }
first, err := sb.Files.Read(ctx, files[0].Path, &sandbox.ReadOptions{Format: sandbox.ReadBinary})
if err != nil { return err }
second, err := sb.Files.Read(ctx, files[1].Path, &sandbox.ReadOptions{Format: sandbox.ReadBinary})
if err != nil { return err }
fmt.Println(len(rows), string(first.Bytes), string(second.Bytes))
```

```text
2 first second
```

### Files.List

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

**调用**

```go
entries, err := sb.Files.List(ctx, dir, nil)
if err != nil { return err }
for _, entry := range entries { fmt.Println(entry.Name, entry.Size) }
```

**实际输出**

```text
a 1
b 1
payload 6
```

### Files.Exists

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(bool, error)`。路径存在时为 `true, nil`，未找到时为 `false, nil`。

**调用**

```go
value, err := sb.Files.Exists(ctx, file, nil)
if err != nil { return err }
fmt.Println(value)
```

**实际输出**

```text
true
```

### Files.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(EntryInfo, error)`。字段同 [Files.List](#fileslist) 中的单个条目。

**调用**

```go
entry, err := sb.Files.GetInfo(ctx, file, nil)
if err != nil { return err }
fmt.Printf("%s %d %04o %s\n", entry.Name, entry.Size, entry.Mode, entry.Permissions)
```

**实际输出**

```text
payload 6 0644 -rw-r--r--
```

### Files.Remove

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`error`。删除成功时为 `nil`。

**调用**

随后 `sb.Files.Exists(ctx, dir+"/moved", nil)` 返回 `false, nil`。

```go
err := sb.Files.Remove(ctx, dir+"/moved", nil)
fmt.Println(err)
if err != nil { return err }
```

**实际输出**

```text
<nil>
```

### Files.Rename

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `oldPath` | `string` | 必填 | 实例内的原路径 |
| `newPath` | `string` | 必填 | 实例内的新路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(EntryInfo, error)`。`Name` 和 `Path` 是移动后的值。[完整字段](#fileslist)

**调用**

```go
entry, err := sb.Files.Rename(ctx, file, dir+"/moved", nil)
if err != nil { return err }
fmt.Println(entry.Name, entry.Path, entry.Size)
```

**实际输出**

```text
moved /tmp/<目录名>/moved 6
```

### Files.MakeDir

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(bool, error)`。成功创建目录时为 `true`。服务报告目录已存在时为 `false`。envd 0.5.2 对已存在目录可能仍返回 `true`。

**调用**

```go
value, err := sb.Files.MakeDir(ctx, dir, nil)
if err != nil { return err }
fmt.Println(value)
```

**实际输出**

```text
true
```

### Files.WatchDir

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

`(*WatchHandle, error)`。用 `GetNewEvents(ctx)` 读取事件，用 `Stop(ctx)` 停止监听。[目录事件](#watchhandle)

**调用**

写入文件后，通过 `w.GetNewEvents(ctx)` 读取新事件。

```go
w, err := sb.Files.WatchDir(ctx, dir, nil)
if err != nil { return err }
defer w.Stop(ctx)
fmt.Printf("%T\n", w)
```

**实际输出**

```text
*sandbox.WatchHandle
```

## 数据对象、分页与本地辅助方法

### 已有实例的连接信息

在标准地域端点上，`Create` 和 `Connect` 已经准备好实例句柄。通过自定义网关访问同一实例时，可以使用以下本地方法。示例中的 `receipt` 是已有的 `*sandbox.SandboxConnectionResult`，例如 `sb.Result`。`conn` 是服务提供方给出的 `sandbox.DataConnection{URL: envdURL, DirectURL: fileOrigin, Version: envdVersion}`。本例已有访问令牌、业务流量令牌及杭州实例域名。

| 调用（先检查返回的 `err`） | 结果 |
| --- | --- |
| `handle, err := client.Sandbox.FromConnection(receipt, conn)` | 返回 `*sandbox.Sandbox`。`handle.SandboxID == receipt.Sandbox.SandboxID` 为 `true` |
| `domain := bound.SandboxDomain()` | 读取控制回执中的域名，本例为 `cn-hangzhou.e2b.fc.aliyuncs.com` |
| `addr, err := bound.EnvdAPIURL()` | 返回用于文件和进程服务的地址。本例 `addr == conn.URL` 为 `true` |
| `direct, err := bound.EnvdDirectURL()` | 返回生成文件链接使用的地址。本例 `direct == conn.DirectURL` 为 `true` |
| `token := bound.TrafficAccessToken()` | 本例 `token != ""` 为 `true`。请求受保护的业务端口时，将其作为 `e2b-traffic-access-token` 请求头的值 |

`URL` 与 `Version` 必填。`DirectURL` 可选。手动绑定使用可信的实例地址。回执给出 envd 版本时需与其一致。回执缺少版本时，可以更正显式版本并取得新的句柄。缺少有效实例令牌时仍能读取已确认的地址，发送数据请求需要有效令牌。[手动指定实例地址](data.md#手动指定实例地址)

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

**调用**　`result, err := h.Wait(ctx)`

**出参**　`(CommandResult, error)`，读取输出直到进程退出

**示例结果**　对上例的 `cat` 写入 `"go-stdin"` 并关闭标准输入后，`result.Stdout == "go-stdin"`、`result.ExitCode == 0`

#### CommandHandle.Kill

**调用**　`killed, err := h.Kill(ctx)`

**出参**　`(bool, error)`，终止该 PID 的进程

**示例结果**　对上一步断开输出的进程返回 `true, nil`

#### CommandHandle.SendStdin

**调用**　`err := h.SendStdin(ctx, []byte("handle-input"))`

**出参**　`error`，向启用了标准输入的命令发送文本或字节

**示例结果**　`nil`

#### CommandHandle.CloseStdin

**调用**　`err := h.CloseStdin(ctx)`

**出参**　`error`，向命令发送 EOF

**示例结果**　`nil`。随后 `h.Wait(ctx)` 得到 `Stdout == "handle-input"`、`ExitCode == 0`

`h.PID` 是 `uint32`。向 PTY 发送字节请使用 `sb.PTY.SendStdin(ctx, h.PID, data)`。

`ConnectOptions` 的 `Timeout` 和 `RequestTimeout` 与 `CommandOptions` 含义相同。`Output` 的类型为 `sandbox.ProcessOutput`，`Output.Stdout`、`Output.Stderr` 和 `Output.PTY` 都接受 `io.Writer`。创建或连接时传入的 `ctx` 需要在整个输出连接期间保持有效，取消该 `ctx` 会停止接收输出，需要结束进程时调用 `Kill`。通过 `Config.HTTPClient` 自行设置 `Transport` 时，该传输也用于命令流。默认配置为长连接使用 HTTP/1.1，使输出打开时可同时发送输入或查询 PID。

<a id="watchhandle"></a>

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

<a id="filestreamreader"></a>

### 文件读取流

#### io.ReadCloser.Close

`ReadResult.Stream` 的类型为 `io.ReadCloser`。对于 [Files.Read](#filesread) 示例中的六字节文件，`data, err := io.ReadAll(r)` 得到 `47 6f 00 ff 0d 0a` 和 `nil`。读取完成后调用 `err = r.Close()` 释放连接，正常关闭返回 `nil`。`ctx` 的期限限制整个下载，`ReadOptions.StreamIdleTimeout` 限制等待响应头和每次读取的时间。

### 上传回执

#### sandbox.WriteInfoFromMap

`sandbox.WriteInfoFromMap` 将已有上传响应解析成 `WriteInfo`。正常的单个、批量文件写入均已返回类型化结果。

```go
row, err := sandbox.WriteInfoFromMap(map[string]any{"name": "a", "path": "/a", "type": "file"})
if err != nil { return err }
fmt.Println(row.Name, row.Path)
```

<a id="pager"></a>

### 分页续读

#### page.NextPage

资源的 `List(ctx, req)` 返回对应的类型化首页。后续页沿用最初的筛选条件，每一页保留自己的响应信息。

| 方法 | 返回值 |
| --- | --- |
| `page.NextPage(ctx, headers...)` | `(*T, error)`。读完最后一页后返回 `io.EOF`。可用 context 设置单页期限，可选的 `http.Header` 只影响该次读取。传输失败保留游标。分页契约错误返回该页和 `*sandbox.PaginationError`（`Action`、`Reason`、`RequestID`、`LastResult`）。 |

空页也可能带下一页游标，不能把空页当成全部为空。Team 和 API Key 最多可查询 10000 页；达到上限仍有未读记录时返回 `*sandbox.PaginationError`。

<a id="templatebuildconfig"></a>

### 模板构建配方

就绪检查在模板的实例中运行。可以把下面任意一个 `sandbox.ReadyCmd` 直接传给 `cfg.SetReadyCmd(...)` 或 `cfg.SetStartCmd(start, ...)`。

| 就绪条件 | 调用 |
| --- | --- |
| 文件存在 | `sandbox.WaitForFile("/srv/ready")` |
| 监听指定端口 | `sandbox.WaitForPort(8080)` |
| 进程匹配名称 | `sandbox.WaitForProcess("worker")` |
| 等待一段时间 | `sandbox.WaitForTimeout(2500)`，毫秒向下取整到秒，最短一秒 |
| URL 返回指定 HTTP 状态 | `sandbox.WaitForURL("http://localhost:8080/health", sandbox.Ptr(204))`，传 `nil` 时为 200 |

可用 `cmd.GetCmd()` 查看命令。端口、进程、URL 检查分别需要镜像中提供 `ss`、`pgrep`、`curl` 和 `grep`。

`sandbox.FromImage(image, auth...)` 从镜像开始编写本地构建配方，返回 `(TemplateBuildConfig, error)`。私有仓库传入一个 `CreateTemplateRegistryAuthConfig`，`UserName` 和 `Password` 都须非空，原样传递。`RunCmd`、`SetUser`、`SetWorkdir` 和 `SetEnvs` 在当前配方变量上追加步骤，并返回更新后的配置。`SetStartCmd` 和 `SetReadyCmd` 返回可提交的最终配方。如要继续追加步骤，请使用调用这两个方法前的配方变量。

#### 镜像、构建步骤与配方导出

地域构建通过 `client.Template.Build` 或 `BuildInBackground` 接收配方。需要准备本机文件时，先用 `builder := sandbox.NewTemplateRecipe(&sandbox.RecipeOptions{FileContextPath: ".", FileIgnorePatterns: []string{"**/*.tmp"}})` 指定上下文。传 `nil` 时使用工作目录。省略忽略规则时仍会读取上下文的 `.dockerignore`。

| 地域构建配方方法 | 输入与作用 |
| --- | --- |
| `builder.FromTemplate(template)` | 从已有模板 ID 或别名开始。生成的 JSON 保留 `fromTemplate`，该来源无法导出为 Dockerfile。 |
| `builder.FromDockerfile(contentOrPath)` | 读取本机 Dockerfile 路径或解析直接传入的文本，支持单一构建阶段。 |
| `builder.FromAWSRegistry(image, accessKeyID, secretAccessKey, region)` | 使用指定镜像与 AWS ECR 的区域和身份。 |
| `builder.FromGCPRegistry(image, serviceAccountJSON)` | 接受服务账号对象或本机 JSON 文件路径。镜像仓库凭据会出现在导出 JSON 中。 |
| `builder.SkipCache()`、`cfg.SkipCache()` | 在选择来源前调用会同时跳过基础层缓存。在步骤之间调用只影响其后的步骤。 |
| `cfg.CopyFiles(src, dest, options...)` | `src` 接受上下文中的相对路径、通配符或 `[]string`，`dest` 是模板内路径。`RecipeCopyOptions` 含 `ForceUpload`、`User`、`Mode`、`ResolveSymlinks`、`Gzip`。缺省保留符号链接并压缩上传。 |
| `cfg.CopyItems(items)` | 按顺序追加 `[]sandbox.RecipeCopyItem`。每项含 `Src`、`Dest`，可设置嵌入的 `RecipeCopyOptions`。 |
| `cfg.AddMCPServer(servers)` | 在 `FromTemplate("mcp-gateway")` 的配方中添加一个或多个服务器名。 |
| `cfg.BetaDevContainerPrebuild(directory)`、`cfg.BetaSetDevContainerStart(directory)` | 在 `FromTemplate("devcontainer")` 的配方中预构建目录，或设置启动和就绪命令。 |

复制符号链接时，`ResolveSymlinks: sandbox.Ptr(true)` 会读取目标内容，包括当前用户有权限读取的上下文外文件。省略或传 `sandbox.Ptr(false)` 会保留链接本身。选中指向目录的链接时，两种设置都会将目录子项加入归档。悬空链接可保留，要求读取其目标时会在准备上传归档时报文件不存在。

`cfg.ToJSON()` 会为 COPY 读取本机文件并计算哈希。提交构建时 SDK 查询缓存，需要上传时使用地域服务提供的目标地址。杭州一次 COPY 查询返回缓存已存在，随后服务拒绝了构建步骤并返回 400。已启用的构建步骤和可用基础模板由地域服务决定。

以下方法在本机生成配方。传入镜像标签可以使用镜像仓库提供的其他版本，构建时由构建服务拉取镜像、执行步骤。

| 方法 | 入参和默认值 | 生成结果 |
| --- | --- | --- |
| `sandbox.FromDebianImage(variant...)` | 可选字符串，默认 `stable` | `debian:<variant>` |
| `sandbox.FromUbuntuImage(variant...)` | 可选字符串，默认 `latest` | `ubuntu:<variant>` |
| `sandbox.FromFedoraImage(variant...)` | 可选字符串，默认 `44` | `fedora:<variant>` |
| `sandbox.FromAlpineImage(variant...)` | 可选字符串，默认 `3.24` | `alpine:<variant>` |
| `sandbox.FromArchImage(variant...)` | 可选字符串，默认 `latest` | `archlinux:<variant>` |
| `sandbox.FromPythonImage(version...)` | 可选字符串，默认 `3` | `python:<version>` |
| `sandbox.FromNodeImage(variant...)` | 可选字符串，默认 `lts` | `node:<variant>` |
| `sandbox.FromBunImage(variant...)` | 可选字符串，默认 `latest` | `oven/bun:<variant>` |
| `sandbox.FromBaseImage()` | 无 | E2B 源镜像 `e2bdev/base` |

先获取 `cfg` 再追加步骤。路径和包名列表可用 `string` 或 `[]string` 表示。每个方法最多接受一个可选配置对象。布尔选项默认 `false`，下表单独注明例外。

| 方法 | 入参和默认值 | 生成结果 |
| --- | --- | --- |
| `cfg.Remove(path, opts...)` | `RecipeRemoveOptions{Force, Recursive, User}` | 在镜像内用 `rm` 删除给定路径。 |
| `cfg.Rename(src, dest, opts...)` | 源和目标路径，`RecipeForceOptions{Force, User}` | 用 `mv` 移动文件或目录。 |
| `cfg.MakeDir(path, opts...)` | `RecipeDirectoryOptions{Mode, User}`，可传 `0o750` | 用 `mkdir -p` 建目录，可设置 Unix 权限。 |
| `cfg.MakeSymlink(src, dest, opts...)` | 源和链接路径，`RecipeForceOptions{Force, User}` | 用 `ln -s` 建符号链接。 |
| `cfg.PipInstall(opts...)` | `PipInstallOptions{Packages, Global}`，省略包使用当前目录，`Global` 默认 true | 全局安装以 root 运行，`Global: sandbox.Ptr(false)` 使用 `pip install --user`。 |
| `cfg.NPMInstall(opts...)` | `PackageInstallOptions{Packages, Global, Dev}` | 使用 `npm install`。全局安装以 root 运行，开发依赖使用 `--save-dev`。 |
| `cfg.BunInstall(opts...)` | `PackageInstallOptions{Packages, Global, Dev}` | 使用 `bun install`。开发依赖使用 `--dev`。 |
| `cfg.APTInstall(packages, opts...)` | 包名必填，`APTInstallOptions{NoInstallRecommends, FixMissing}` | 以 root 更新 apt 索引并安装指定软件包。 |
| `cfg.GitClone(url, opts...)` | `RecipeGitCloneOptions{Path, Branch, Depth, User}` | 从指定地址克隆，可选择目标目录、单一分支及历史深度。 |
| `cfg.ToDockerfile()` | 无 | 返回 `(string, error)`，包含 FROM、构建指令和已设置的 ENTRYPOINT。此文本不携带就绪命令、每条 RUN 的用户或镜像仓库凭据。 |
| `cfg.ToJSON()` | 无 | 返回 `(string, error)`，含镜像、步骤、启动和就绪命令。若提供了镜像仓库密码，此 JSON 会包含明文，请保存在受保护的位置。 |

```go
cfg, err := sandbox.FromPythonImage("3.12-slim")
if err != nil { return err }
if _, err = cfg.MakeDir("/app", sandbox.RecipeDirectoryOptions{Mode: 0o750}); err != nil { return err }
if _, err = cfg.PipInstall(sandbox.PipInstallOptions{Packages: "httpx"}); err != nil { return err }
text, err := cfg.ToDockerfile()
if err != nil { return err }
fmt.Print(text)
```

这段本地调用的输出如下。

```dockerfile
FROM python:3.12-slim
RUN mkdir -p -m 0750 /app
RUN pip install httpx
```

使用 POP 创建模板时，可以将只含适用镜像和步骤的配方赋给 `sandbox.CreateTemplateRequest{TeamID: &teamID, Name: "my-python", BuildConfig: cfg}`，再调用 `client.Template.Create(ctx, req)`。服务返回的模板 ID 用于查询构建状态。指定模板来源、云仓库身份、跳过缓存或本地文件复制时，使用地域 `Template.Build` 或 `BuildInBackground`。POP 的其他原生构建配置可直接填入 `BuildConfig`。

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

`RunCmd` 可以再传一个用户名或 UID。最近追加的步骤是 `cfg.Steps[len(cfg.Steps)-1]`。`SetUser` 同时指定组时用 `name:name` 或 `uid:gid`。`SetEnvs` 接受环境变量名到值的映射，按键名字典序生成参数，空映射保留已有步骤。若需保留特定的 ENV 参数顺序，可按该顺序填写 `TemplateBuildStep.Args` 中的键值对。命令和文本须非空且不含 NUL，启动和就绪命令不超过 16 KiB。将最终的 `cfg` 赋给 `sandbox.CreateTemplateRequest.BuildConfig`，创建模板时提交配方。

#### Secret.Fill / Secret.IAMToken

```go
token := sandbox.Secret.IAMToken("app/a", "JWT-SVID")
iam := &sandbox.SandboxIdentity{Tokens: map[string]sandbox.SandboxIAMToken{"database": token}}
placeholder, err := sandbox.Secret.Fill("development.reader")
```

将示例的 `iam` 交给 Sandbox 创建请求，即可递交受众和令牌类型。实例网关决定是否签发令牌。

示例里的 `placeholder` 为 `${e2b.secrets.development.reader}`。仅在应用运行时能够解析 E2B Secret 占位符时使用。本方法只生成字符串，极速版尚无原生 Secret 管理和运行时替换的验证。名称须非空，并且不能包含花括号或控制字符。

### 从本地路径或 Base64 取得内容

#### FileContent.FromPath

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | 本机文件路径。 |
| `encoding` | `string`、`encoding.Encoding` 或 `nil` | 非必填 | 文本编码名称或 Go 解码器。UTF-8 可传 `"utf-8"` 或 `"cp65001"`，UTF-7 可传 `"utf-7"`。 |

**出参**　`(any, error)`。省略编码或传 `nil` 时返回 `[]byte`，指定编码时返回 `string`。读取或解码失败时返回错误。

**调用**　示例的本地文件包含 UTF-8 编码的“你好”，末尾没有换行。

```go
raw, err := sandbox.FileContent.FromPath(localPath)
if err != nil { return err }
text, err := sandbox.FileContent.FromPath(localPath, "cp65001")
if err != nil { return err }
fmt.Printf("% x\n%s\n", raw, text)
```

**实际输出**

```text
e4 bd a0 e5 a5 bd
你好
```

#### FileContent.FromBase64

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `value` | `string` 或 `[]byte` | 必填 | 标准 Base64 内容，填充须正确。空白和换行会导致解码错误。 |
| `encoding` | `string`、`encoding.Encoding` 或 `nil` | 非必填 | Base64 解码后使用的文本编码名称或 Go 解码器。UTF-8 可传 `"utf-8"` 或 `"cp65001"`，UTF-7 可传 `"utf-7"`。 |

**出参**　`(any, error)`。省略编码或传 `nil` 时返回原始 `[]byte`，指定编码时返回解码后的 `string`。Base64 或文本解码失败时返回错误。

**调用**

```go
raw, err := sandbox.FileContent.FromBase64("5L2g5aW9")
if err != nil { return err }
text, err := sandbox.FileContent.FromBase64([]byte("5L2g5aW9"), "cp65001")
if err != nil { return err }
fmt.Printf("% x\n%s\n", raw, text)
```

**实际输出**

```text
e4 bd a0 e5 a5 bd
你好
```

将返回的字节或文本传给 `sb.Files.Write(ctx, remotePath, content, nil)` 可上传到实例。直接传给 `Files.Write` 的字符串会作为文件正文写入。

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

## 嵌套输入字段

| 需要配置的内容 | 所属方法的入参表 |
| --- | --- |
| 实例的网络、身份、VPC 和卷挂载 | [Sandbox.Create](#sandboxcreate)、[Sandbox.Update](#sandboxupdate) |
| 模板的 CPU、内存、镜像、镜像仓库凭据和构建步骤 | [Template.Create](#templatecreate)、[Template.Update](#templateupdate) |
| API Key 的 IP 白名单、黑名单与来源 VPC | [APIKey.Create](#apikeycreate)、[APIKey.Update](#apikeyupdate) |
| OSS、Agentic Bucket、JuiceFS、Agentic FS 与挂载网络 | [Volume.Create](#volumecreate)、[Volume.Update](#volumeupdate) |
| 模板和快照的资源标签 | [Template.Create](#templatecreate)、[Template.List](#templatelist)、[Snapshot.Create](#snapshotcreate)、[Snapshot.List](#snapshotlist) |
| 命令和终端的输入、输出、超时和窗口大小 | [Commands.Run](#commandsrun)、[Commands.Connect](#commandsconnect)、[PTY.Create](#ptycreate)、[PTY.Connect](#ptyconnect) |
| 文件内容、流式下载、目录监听和签名链接 | [Files.Write](#fileswrite)、[Files.WriteFiles](#fileswritefiles)、[Files.Read](#filesread)、[Files.WatchDir](#fileswatchdir)、[DownloadURL](#downloadurl) |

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

**出参**　返回 `(string, error)`。通过 envd 以 root 读取 `/etc/mcp-gateway/.token`，缓存非空值。缺少该文件时返回文件服务错误。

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
| `SandboxURL` | `*string` | 非必填 | 实例数据路由。 |

**出参**　返回 `([]sandbox.SandboxMetrics, error)`。各项含 `Timestamp`、`CPUCount`、`CPUUsedPct`、`MemUsed`、`MemTotal`、`MemCache`、`DiskUsed`、`DiskTotal`。内存和磁盘以字节计，磁盘及页缓存的实际含义取决于地域服务。查询窗口内可能没有采样。

```go
end := time.Now()
start := end.Add(-20*time.Minute)
samples, err := sb.GetMetrics(ctx, &sandbox.GetMetricsOptions{Start: &start, End: &end})
if err != nil { return err }
fmt.Println(len(samples) > 0 && samples[0].CPUCount > 0 && samples[0].MemTotal > 0)
```

杭州已有采样的实例实际输出为 `true`。查询终止实例可使用 `client.Sandbox.GetMetrics(ctx, sandboxID, options)`。该操作使用目标地域的 Team API Key，可通过 APIParams.APIKey 或 `E2B_API_KEY` 提供。实例入口要求已确认 envd 0.1.5 或更高版本。

### 文件详情与就绪命令

`sandbox.EntryInfoFromMap(payload)` 从文件详情创建 `EntryInfo`。map 包括 `name`、`path`、`type`、`size`、`mode`、`permissions`、`owner`、`group`、`modified_time` 和可选的 `metadata`、`symlink_target`。时间可用 time.Time 或 RFC 3339 字符串，也接受 JSON 的 `modifiedTime`、`symlinkTarget`。上传回执使用 `sandbox.WriteInfoFromMap`。用 `ReadyCmd.GetCmd()` 取得模板就绪命令。

```go
entry, err := sandbox.EntryInfoFromMap(map[string]any{"name":"a", "path":"/a", "type":"file", "size":3, "mode":420,
    "permissions":"rw-r--r--", "owner":"user", "group":"user", "modified_time":"2026-12-11T12:00:00Z"})
if err != nil { return err }
fmt.Println(entry.Size, sandbox.ReadyCmd("test -f /a").GetCmd())
```

输出为 `3 test -f /a`。
