# 0.0.1-preview 方法手册与返回示例

Go 模块 `0.0.1-preview` 的云资源方法通过 `client.Sandbox`、`client.Template` 等对象调用。传入 Go 结构体，先检查 `err`，再从返回对象读取字段。创建或连接实例后，用 `sb.Commands`、`sb.Files` 和 `sb.PTY` 操作该实例。示例输出中，尖括号代替资源标识等私有值。

## 按任务查找方法

### 管理云资源

| 任务 | 入口 | 方法 |
| --- | --- | --- |
| 创建、连接和释放实例 | `client.Sandbox` | [Create](#sandboxcreate)、[Connect](#sandboxconnect)、[Pause](#sandboxpause)、[Update](#sandboxupdate)、[Kill](#sandboxkill) |
| 查询实例状态、列举实例 | `client.Sandbox` | [GetInfo](#sandboxgetinfo)、[List](#sandboxlist) |
| 管理团队 | `client.Team` | [Create](#teamcreate)、[List](#teamlist)、[GetInfo](#teamgetinfo)、[Update](#teamupdate)、[Delete](#teamdelete) |
| 管理和轮换 Team API Key | `client.APIKey` | [Create](#apikeycreate)、[List](#apikeylist)、[GetInfo](#apikeygetinfo)、[Update](#apikeyupdate)、[Reset](#apikeyreset)、[Delete](#apikeydelete) |
| 查询、调整和删除团队配额 | `client.Quota` | [GetInfo](#quotagetinfo)、[List](#quotalist)、[Update](#quotaupdate)、[Delete](#quotadelete) |
| 管理存储卷 | `client.Volume` | [Create](#volumecreate)、[List](#volumelist)、[GetInfo](#volumegetinfo)、[Update](#volumeupdate)、[Delete](#volumedelete) |
| 保存和查询实例快照 | `client.Snapshot` | [Create](#snapshotcreate)、[List](#snapshotlist)、[GetInfo](#snapshotgetinfo)、[Delete](#snapshotdelete) |
| 创建、查询、更新和删除模板 | `client.Template` | [Create](#templatecreate)、[List](#templatelist)、[GetInfo](#templategetinfo)、[Update](#templateupdate)、[Delete](#templatedelete) |
| 从 VPC 访问沙箱内的 TCP 服务 | `client.Sandbox` | [AllocateL4Endpoint](#sandboxallocatel4endpoint) |

### 在实例中执行任务

| 任务 | 入口 | 方法 |
| --- | --- | --- |
| 检查 envd 是否运行 | `sb` | [IsRunning](#isrunning) |
| 获取业务端口主机名、文件传输 URL | `sb` | [GetHost](#gethost)、[UploadURL](#uploadurl)、[DownloadURL](#downloadurl) |
| 启动、连接、查看和结束进程 | `sb.Commands` | [Run](#commandsrun)、[Start](#commandsstart)、[Connect](#commandsconnect)、[List](#commandslist)、[Kill](#commandskill) |
| 向命令写入或关闭标准输入 | `sb.Commands` | [SendStdin](#commandssendstdin)、[CloseStdin](#commandsclosestdin) |
| 创建和操作交互终端 | `sb.PTY` | [Create](#ptycreate)、[Connect](#ptyconnect)、[SendStdin](#ptysendstdin)、[Resize](#ptyresize)、[Kill](#ptykill) |
| 读写文件、批量写入 | `sb.Files` | [Read](#filesread)、[ReadBytes](#filesreadbytes)、[ReadStream](#filesreadstream)、[Write](#fileswrite)、[WriteFiles](#fileswritefiles) |
| 查询路径和目录内容 | `sb.Files` | [Exists](#filesexists)、[GetInfo](#filesgetinfo)、[List](#fileslist) |
| 创建目录、重命名、删除和监听 | `sb.Files` | [MakeDir](#filesmakedir)、[Rename](#filesrename)、[Remove](#filesremove)、[WatchDir](#fileswatchdir)、[WatchDirStream](#fileswatchdirstream) |

### 处理返回对象和本地输入

| 任务 | 入口或返回对象 | 方法 |
| --- | --- | --- |
| 读取请求 ID、状态码和响应头 | 控制结果、分页、实例或错误 | [公共响应信息](#读取请求-id-和公共响应信息) |
| 用已有连接信息构造实例句柄 | `client.Sandbox`、`sb` | [FromConnection、BindData 与连接信息](#已有实例的连接信息) |
| 等待或结束进程、断开输出连接 | 命令或 PTY 返回的进程句柄 | [Wait、Kill、Disconnect](#commandhandle) |
| 给命令句柄写入或关闭标准输入 | 命令句柄 | [SendStdin、CloseStdin](#commandhandle) |
| 读取目录事件、停止监听 | `WatchDir` 返回的句柄、`WatchDirStream` 返回的流 | [GetNewEvents、Stop](#watchhandle)；流式用 [Next、Close](#watchstream) |
| 释放文件读取流 | `ReadStream` 返回的 `io.ReadCloser` | [Close](#filestreamreader) |
| 读取下一页云资源 | 资源 `Pages(req)` 返回的分页器 | [NextPage](#pager) |
| 从镜像开始编写本地模板配方 | `sandbox.FromImage` | [RunCmd、RunCmds、SetUser、SetWorkdir、SetEnvs、SetStartCmd、SetReadyCmd](#templatebuildconfig) |
| 读取本地文件或解码 Base64 | `os.Open`、`sandbox.DecodeBase64` | 见[从本地路径或 Base64 取得内容](#从本地路径或-base64-取得内容) |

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

可选标量用 `sandbox.Ptr(value)`。字段类型为 `sandbox.Optional[T]` 时，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。切片和映射的零值表示省略，空切片或空映射表示显式传空。出参表中的「可缺」表示服务可以省略字段。指针和切片缺省时为 `nil`。对 `Optional[T]`，用 `IsSet()` 判断服务是否返回该字段，用 `IsNull()` 判断是否返回了 JSON null。表中的嵌套字段以父对象有值为前提，`[]` 表示列表中的一项。

### 读取请求 ID 和公共响应信息

| 调用返回值 | 请求 ID | 同次响应的其他信息 |
| --- | --- | --- |
| `client.Team.GetInfo` 等方法的结果 `result` | `result.ResponseMetadata.RequestID` | `result.ResponseMetadata.StatusCode` 是 HTTP 状态码，`result.ResponseMetadata.Headers` 是 SDK 保留的响应头。业务字段在 `result.Team` 等具体对象上 |
| `client.Sandbox.Create`、`Connect` 返回的实例 `sb` | `sb.Result.ResponseMetadata.RequestID` | `sb.Result` 保存创建或连接的回执，`sb.SandboxID` 是实例 ID。后续 `sb.GetInfo(ctx)` 等调用各自返回本次结果 |
| `List`、`NextPage` 返回的页 `page` | `page.ResponseMetadata.RequestID` | `page.ResponseMetadata.StatusCode` 属于该页，条目在 `page.Teams`、`page.Templates` 等字段中 |
| 云服务错误 `apiErr`（`*sandbox.APIError`） | `apiErr.RequestID` | 可读 `apiErr.StatusCode`、`apiErr.Code`、`apiErr.Message` 和 `apiErr.Headers` |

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

响应头类型为 `http.Header`，可用 `result.ResponseMetadata.Headers.Get("Content-Type")` 取值。`ResponseMetadata.EnvelopeFields` 保存额外的响应外层字段，例如部分服务列表的计数。`ExtraFields` 保存结果对象中额外的服务字段，例如连接回执 `sb.Result.Sandbox.ExtraFields["envdVersion"]`。各数据方法按各自的返回类型取值，例如 `sb.Commands.Run` 返回 `CommandResult`，可直接读 `Stdout` 和 `ExitCode`。

### 读取多页结果

查询一页用 `List(ctx, req)`。连续翻页用 `Pages(req)` 和 `NextPage(ctx)`，读完后返回 `io.EOF`。空页也可能带下一页游标。Team 和 API Key 最多可查询 10000 页；如果最后一页仍有未读记录，返回该页和 `*sandbox.PaginationError`。

本例用同一前缀读完模板列表。第一列是每一页的 HTTP 状态码，第二列是该页匹配的模板数。

```go
pages, err := client.Template.Pages(sandbox.ListTemplatesRequest{
    TeamID: teamID, Prefix: sandbox.Ptr("e2"), MaxResults: sandbox.Ptr(int32(1)),
})
if err != nil { return err }
for {
    page, err := pages.NextPage(ctx)
    if err == io.EOF { break }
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
| `*sandbox.APIError` | 云服务返回的错误 | `StatusCode`、`Code`、`Message`、`RequestID`、`Headers`、`Details`、`AccessDeniedDetail` |
| `*sandbox.UnsupportedError` | 当前 preview 不支持所传选项 | `Action`、`Reason` |
| `*sandbox.ControlValidationError` | 请求参数或返回字段不符合方法约定 | `Operation`、`Direction`、`Field`。请求阶段报错时尚未产生云端请求 ID |
| `*sandbox.TemplateOperationError` | 多规格模板操作未完成 | 普通错误表示整次操作失败。需要核对云资源时读取 `TemplateID`（已知默认档）、`RemainingTemplateIDs`、`FailedTemplateID`、`MissingSizes`、`CreationMarker` 和 `RequestIDs`。可用 `errors.As` 检查 `Cause` 中保留的服务错误 |
| `*sandbox.TeamKeyError` | 无法为 Team 选取可用的 API Key | `Reason` |
| `*sandbox.ContractError` | 服务响应不符合约定 | `Action`、`Field`、`SandboxID`。创建回执无法完整解码但已确认 `SandboxID` 时，可用该 ID 核对实例 |
| `*sandbox.PaginationError` | 分页契约错误 | `Action`、`Reason`、`LastResult`（服务返回的该页）。原因包括缺少条目列表、游标不是字符串、游标重复、达到页数上限仍有未读记录 |
| `*sandbox.CommandExitError` | 命令以非零状态退出 | `Result`（同一份输出和退出码） |
| `*sandbox.EnvdVersionError` | 实例 envd 不支持所请求功能 | `Option`、`Required`、`Actual` |

多规格模板操作所需的详情、列表和按模板筛选实例的读请求遇到 429、502、503、504 或临时网络故障时，每个读请求最多尝试三次。写请求只提交一次。权限、参数、证书错误和取消不重试。写入结果未知时，先用资源身份核对，再决定是否重试。

## Sandbox

### Sandbox.Create

**入参**

TemplateID、TemplateName、SnapshotName 必须选一项。模板 ID 不能是 UUID。CPU 和 MemorySize 须同时指定或同时省略。指定规格时，SDK 按模板 ID 或名称查询云上可用规格，启动匹配的一档。省略规格且能读取多规格模板时使用默认档。仅有 Team Key 时，可省略规格按真实模板 ID 启动该档。快照恢复时省略这两项。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `*string` | 非必填 | 模板 ID。选规格需 sandbox:GetTemplate。用默认档 ID 启动默认档只查该 ID。需要查其他档时还需 sandbox:ListTemplates。省略规格也可传当前 Team 可用的模板别名 |
| `TemplateName` | `*string` | 非必填 | 当前 Team 内唯一的普通模板名，需 sandbox:ListTemplates。列表缺少所选规格的字段时还需 sandbox:GetTemplate |
| `SnapshotName` | `*string` | 非必填 | 使用 `TeamName/name[:tag]`。无法覆盖源实例的环境变量、挂载卷、VPC 或身份配置 |
| `Timeout` | `*int32` | 非必填 | 实例运行时限，0 至 604800 秒。传 0 使用服务默认值，1 至 59 秒按 60 秒计算 |
| `OnTimeout` | `*string` | 非必填 | 到期动作。默认 `"kill"`，终止实例。`"pause"` 保存内存和文件系统，要求模板支持完整暂停。当前 preview 不支持 `"pause_filesystem"`，传入返回 `*sandbox.UnsupportedError` |
| `AutoResume` | `*bool` | 非必填 | 默认 false。设为 true 时，OnTimeout 必须为 "pause" |
| `Metadata` | `map[string]string` | 非必填 | 自定义键值对。键不能以 `fc.sandbox.` 开头，也不能使用 `layerTemplateMounts`。按模板创建时还保留 `abx:profile-default`、`abx:profile-physical` |
| `EnvVars` | `map[string]string` | 非必填 | 实例环境变量 |
| `Network` | `*SandboxNetworkCreate` | 非必填 | 网络策略。AllowPublicTraffic 设为 false 时，访问业务端口需要令牌 |
| `Network.AllowInternetAccess` | `*bool` | 非必填 | 默认是否允许实例访问互联网 |
| `Network.AllowPublicTraffic` | `*bool` | 非必填 | 是否允许匿名访问实例的公网业务端口 |
| `Network.AllowOut` | `[]string` | 非必填 | 允许出站访问的目标列表 |
| `Network.DenyOut` | `[]string` | 非必填 | 禁止出站访问的目标列表 |
| `Network.MaskRequestHost` | `*string` | 非必填 | 转发到实例时使用的 Host 模板 |
| `Network.Rules` | `map[string][]HTTPHeaderRule` | 非必填 | 以目标主机为键的规则列表 |
| `Network.Rules[host][].Transform` | `HTTPHeaderTransform` | 必填 | 请求头转换设置 |
| `Network.Rules[host][].Transform.TLSSkipVerify` | `*bool` | 非必填 | 是否跳过目标服务 TLS 证书验证 |
| `Network.Rules[host][].Transform.Headers` | `map[string]string` | 非必填 | 请求头键值对 |
| `Network.Rules[host][].Transform.HeaderValueReplacements` | `[]HeaderValueReplacement` | 非必填 | 请求头值的替换规则 |
| `Network.Rules[host][].Transform.HeaderValueReplacements[].Placeholder` | `string` | 必填 | 要替换的占位文本 |
| `Network.Rules[host][].Transform.HeaderValueReplacements[].Value` | `string` | 必填 | 替换后的值 |
| `IAM` | `*SandboxIdentity` | 非必填 | 托管身份。可设置名称、会话策略、角色域名和失败策略 |
| `IAM.ManagedIdentity` | `*ManagedIdentity` | 非必填 | 托管身份配置 |
| `IAM.ManagedIdentity.Name` | `string` | 必填 | 名称 |
| `IAM.ManagedIdentity.SessionPolicy` | `map[string]any` | 非必填 | 会话权限策略 |
| `IAM.ManagedIdentity.RoleDomains` | `[]string` | 非必填 | 允许使用的角色域名 |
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
| `VolumeMounts[].Path` | `string` | 必填 | 挂载位置的绝对路径 |
| `SandboxID` | `*string` | 非必填 | 使用获准的自定义实例 ID |
| `CPU` | `*float32` | 非必填 | 正整核，与 MemorySize 同时指定或同时省略，只填一项返回错误 |
| `MemorySize` | `*int32` | 非必填 | 正整数，单位 MB，1 至 2147483647，与 CPU 同时指定 |


本版在提交请求前拒绝 `ClientToken`、`SnapshotID`、`IdleTimeout`、`PausedRetention`、`ResourceTags`、`IAM.ManagedIdentity.OAuth`、`LayerTemplateMounts`。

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
| `Sandbox.Network.AllowPublicTraffic` | `*bool` | 可缺 | 是否允许匿名访问实例的公网业务端口 |
| `Sandbox.Network.MaskRequestHost` | `*string` | 可缺 | 转发到实例时使用的 Host 模板 |
| `Sandbox.Network.AllowInternetAccess` | `*bool` | 可缺 | 默认是否允许实例访问互联网 |
| `Sandbox.Network.AllowOut` | `[]string` | 可缺 | 允许出站访问的目标列表 |
| `Sandbox.Network.DenyOut` | `[]string` | 可缺 | 禁止出站访问的目标列表 |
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
| `Sandbox.AccessToken` | `*string` | 必返 | 访问实例 envd 的令牌 |
| `Sandbox.TrafficAccessToken` | `*string` | 可缺 | 访问受保护业务端口的令牌 |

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

**输出**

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
| `MaxResults` | `*int` | 非必填 | 服务默认 `20`，范围 1 至 100 |
| `State` | `[]string` | 非必填 | 省略时返回可见状态。可选 `running`、`paused`、`snapshotting`、`snapshot_failed`、`terminated` |


本版在提交请求前拒绝 `ResourceTags`。

**出参**

返回 `*sandbox.SandboxPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Sandboxes` | `[]SandboxInfo` | 必返 | 本页条目列表，可以为空 |
| `Sandboxes[].SandboxID` | `*string` | 必返 | 实例 ID |
| `Sandboxes[].TeamID` | `*string` | 可缺 | Team ID |
| `Sandboxes[].State` | `*string` | 必返 | 实例状态 |
| `Sandboxes[].PauseMode` | `*string` | 始终为 nil | 最近一次暂停保存的内容。 |
| `Sandboxes[].StartedAt` | `*string` | 可缺 | 启动时间 |
| `Sandboxes[].CreatedAt` | `*string` | 始终为 nil | 创建时间。 |
| `Sandboxes[].UpdatedAt` | `*string` | 始终为 nil | 最后更新时间。 |
| `Sandboxes[].Metadata` | `map[string]string` | 可缺 | 自定义元数据，键和值均为字符串 |
| `Sandboxes[].VolumeMounts` | `[]SandboxVolumeMountInfo` | 可缺 | 实例当前挂载的卷。服务省略时为 nil，返回空数组时长度为 0。 |
| `Sandboxes[].VolumeMounts[].Name` | `string` | 每项必返 | 卷名称。 |
| `Sandboxes[].VolumeMounts[].Path` | `string` | 每项必返 | 实例内的挂载目录。 |
| `Sandboxes[].CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Sandboxes[].MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Sandboxes[].DiskSize` | `*int32` | 可缺 | 磁盘容量，单位 MB |
| `Sandboxes[].Network` | `*SandboxNetworkInfo` | 可缺 | 实例网络设置 |
| `Sandboxes[].Network.AllowPublicTraffic` | `*bool` | 可缺 | 是否允许匿名访问实例的公网业务端口 |
| `Sandboxes[].Network.MaskRequestHost` | `*string` | 可缺 | 转发到实例时使用的 Host 模板 |
| `Sandboxes[].Network.AllowInternetAccess` | `*bool` | 可缺 | 默认是否允许实例访问互联网 |
| `Sandboxes[].Network.AllowOut` | `[]string` | 可缺 | 允许出站访问的目标列表 |
| `Sandboxes[].Network.DenyOut` | `[]string` | 可缺 | 禁止出站访问的目标列表 |
| `Sandboxes[].ResourceTags` | `[]ResourceTagInfo` | 始终为 nil | 云资源标签。 |
| `Sandboxes[].TemplateID` | `*string` | 可缺 | 按模板筛选时为固定模板或默认档的真实 ID。未按模板筛选时取服务返回的模板标识 |
| `Sandboxes[].TemplateName` | `*string` | 可缺 | 模板名称 |
| `Sandboxes[].SnapshotID` | `*string` | 可缺 | 服务返回的源快照 ID。 |
| `Sandboxes[].EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Sandboxes[].Timeout` | `*int64` | 始终为 nil | 实例总超时时长，单位秒。 |
| `Sandboxes[].OnTimeout` | `*string` | 可缺 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `Sandboxes[].AutoResume` | `*bool` | 可缺 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `Sandboxes[].IdleTimeout` | `*int64` | 始终为 nil | 空闲超时，单位秒。 |
| `Sandboxes[].PausedRetention` | `*int64` | 始终为 nil | 暂停后的保留时长，单位秒。 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |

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

**输出**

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
| `Network.AllowPublicTraffic` | `*bool` | 可缺 | 是否允许匿名访问实例的公网业务端口 |
| `Network.MaskRequestHost` | `*string` | 可缺 | 转发到实例时使用的 Host 模板 |
| `Network.AllowInternetAccess` | `*bool` | 可缺 | 默认是否允许实例访问互联网 |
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

**调用**

```go
result, err := client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
if err != nil { return err }
if result.State != nil && result.OnTimeout != nil && result.CPU != nil {
    fmt.Println(*result.State, *result.OnTimeout, *result.CPU)
}
```

**输出**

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
| `Timeout` | `*int` | 非必填 | 实例运行时限，1 至 604740 秒。1 至 59 秒按 60 秒计算 |
| `Network` | `*SandboxNetworkUpdate` | 非必填 | 完整的网络策略，包含本次要保留的所有规则 |
| `Network.AllowOut` | `[]string` | 非必填 | 允许出站访问的目标列表 |
| `Network.DenyOut` | `[]string` | 非必填 | 禁止出站访问的目标列表 |
| `Network.AllowInternetAccess` | `*bool` | 非必填 | 默认是否允许实例访问互联网 |
| `Network.Rules` | `map[string][]HTTPHeaderRule` | 非必填 | 以目标主机为键的规则列表 |
| `Network.Rules[host][].Transform` | `HTTPHeaderTransform` | 必填 | 请求头转换设置 |
| `Network.Rules[host][].Transform.TLSSkipVerify` | `*bool` | 非必填 | 是否跳过目标服务 TLS 证书验证 |
| `Network.Rules[host][].Transform.Headers` | `map[string]string` | 非必填 | 请求头键值对 |
| `Network.Rules[host][].Transform.HeaderValueReplacements` | `[]HeaderValueReplacement` | 非必填 | 请求头值的替换规则 |
| `Network.Rules[host][].Transform.HeaderValueReplacements[].Placeholder` | `string` | 必填 | 要替换的占位文本 |
| `Network.Rules[host][].Transform.HeaderValueReplacements[].Value` | `string` | 必填 | 替换后的值 |


传入 `IdleTimeout` 或 `VolumeMounts` 时，SDK 在发送请求前返回 `*sandbox.UnsupportedError`。要给运行中的实例追加已有卷，可使用同 Team 的 Key 调用服务的追加接口，只提交本次新增的卷名称和目录。[阿里云追加挂载 Volume 指南](https://help.aliyun.com/zh/agent-sandbox/append-mount-volume)

**出参**

返回 `*sandbox.SandboxInfo`。

按实例 ID 修改超时时间时，服务可返回 HTTP 204。实例字段可能为 `nil`。所有可读业务字段与 [Sandbox.GetInfo](#sandboxgetinfo) 相同，公共响应信息在 `result.ResponseMetadata`。

**调用**

```go
result, err := client.Sandbox.Update(ctx, sandbox.UpdateSandboxRequest{
    TeamID: teamID, SandboxID: sandboxID, Timeout: sandbox.Ptr(1200),
})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode, result.Timeout == nil)
```

**输出**

```text
204 true
```

### Sandbox.Pause

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 支持完整暂停的实例 ID |
| `Memory` | `*bool` | 非必填 | 默认 true，保留内存和文件系统。暂不接受 false |

**出参**

返回 `*sandbox.OperationSuccessResult`。

服务返回空正文时，`Code` 和 `Message` 为 nil。请求 ID 也可来自响应头。可通过 `result.ResponseMetadata.StatusCode` 读取 HTTP 状态码。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |

**调用**

```go
result, err := client.Sandbox.Pause(ctx, sandbox.PauseSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode, result.Code == nil)
```

**输出**

```text
204 true
```

### Sandbox.Connect

**入参**

按 SandboxID 连接原实例。返回实例服务给出的模板标识。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 实例 ID。连接已暂停的实例会恢复运行 |
| `Timeout` | `*int` | 非必填 | 服务默认 `300`，1 至 604740 秒。1 至 59 秒按 60 秒计算 |
| `Memory` | `*bool` | 非必填 | 默认 true。连接已暂停的实例会恢复其内存和文件系统，暂不接受 false |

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
| `Sandbox.Network.AllowPublicTraffic` | `*bool` | 可缺 | 是否允许匿名访问实例的公网业务端口 |
| `Sandbox.Network.MaskRequestHost` | `*string` | 可缺 | 转发到实例时使用的 Host 模板 |
| `Sandbox.Network.AllowInternetAccess` | `*bool` | 可缺 | 默认是否允许实例访问互联网 |
| `Sandbox.Network.AllowOut` | `[]string` | 可缺 | 允许出站访问的目标列表 |
| `Sandbox.Network.DenyOut` | `[]string` | 可缺 | 禁止出站访问的目标列表 |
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
| `Sandbox.AccessToken` | `*string` | 必返 | 访问实例 envd 的令牌 |
| `Sandbox.TrafficAccessToken` | `*string` | 可缺 | 访问受保护业务端口的令牌 |

**调用**

```go
sb, err := client.Sandbox.Connect(ctx, sandbox.ConnectSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
if err != nil { return err }
fmt.Println(sb.SandboxID == sandboxID, sb.Result.ResponseMetadata.StatusCode)
```

**输出**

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

**调用**

```go
result, err := client.Sandbox.Kill(ctx, sandbox.DeleteSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode, result.Message == nil)
```

**输出**

```text
204 true
```

### Sandbox.AllocateL4Endpoint

**入参**

需要已开通入站 VPC 的团队和已设置入站网络的实例。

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

### Template.Create

**入参**

普通模板在 RuntimeConfig 中同时指定 CPU 和 MemorySize 时，该组合作为默认档。result.Template.TemplateID 是默认档 ID，不是最小规格档的 ID。默认档先创建，其余各档同时提交，SDK 不设置额外并发档数上限。只要有一档失败，整次创建返回 `*sandbox.TemplateOperationError`。去重后共 10 档时，默认档取得 ID 后，SDK 提交其余 9 档。每档分别占用云模板配额。最多可添加 18 个自定义标签。可用环境变量 `AGENT_SANDBOX_TEMPLATE_PROFILES` 替换内置的三个可选规格，传 `[]` 只创建默认档。[自定义规格清单](template-profiles.md#自定义规格清单)

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team ID。固定模板需 sandbox:CreateTemplate。多规格创建还需 sandbox:ListTemplates，部分失败后的清理需 sandbox:DeleteTemplate |
| `Name` | `string` | 必填 | Team 内唯一的模板名 |
| `RuntimeConfig` | `Optional[TemplateRuntimeConfig]` | 非必填 | 普通模板的 CPU、内存与网络。Layer 可省略或传 null |
| `RuntimeConfig.CPU` | `*float32` | 非必填 | vCPU 核数，至少 1 核，须为整核 |
| `RuntimeConfig.MemorySize` | `*int32` | 非必填 | 内存容量，1 至 2,147,483,647 MB，实际可用规格取决于地域和模板 |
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
| `BuildConfig` | `TemplateBuildConfig` | 必填 | Image 为本地域能拉取的镜像。普通模板也接受 FromImage 构造的配方 |
| `BuildConfig.Image` | `string` | 必填 | 镜像地址 |
| `BuildConfig.RegistryType` | `*string` | 非必填 | 普通模板的源镜像仓库类型，支持 `oci`、`acr`、`acree`。 |
| `BuildConfig.ACRInstanceID` | `*string` | 非必填 | 普通模板的源 ACR 企业版实例 ID。创建时源类型为 `acree` 必填。 |
| `BuildConfig.Copy` | `*TemplateImageCopyConfig` | 非必填 | 普通模板可复制到目标镜像仓库。省略时沿用服务默认行为。 |
| `BuildConfig.Copy.Enabled` | `bool` | 必填 | 是否启用镜像复制。传 `false` 明确关闭。 |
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
| `BuildConfig.OSType` | `*string` | 非必填 | 操作系统和架构 |
| `BuildConfig.StartCommand` | `*string` | 非必填 | 启动命令 |
| `BuildConfig.ReadyCommand` | `*string` | 非必填 | 就绪检查命令 |
| `BuildConfig.Steps` | `[]TemplateBuildStep` | 非必填 | 按执行顺序排列的构建步骤 |
| `BuildConfig.Steps[].Type` | `string` | 必填 | 类型 |
| `BuildConfig.Steps[].Args` | `[]string` | 必填 | 参数列表 |
| `BuildConfig.InstallStorageClients` | `*bool` | 非必填 | 是否安装存储客户端 |
| `ResourceTags` | `[]CreateTemplateResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |
| `TemplateType` | `*string` | 非必填 | 默认 `"default"`，创建普通模板。传 `"layer"` 创建 Layer 模板，账号未开通 Layer 时返回 403 |
| `QoS` | `Optional[string]` | 非必填 | 普通模板省略此字段。创建 Layer 时还可显式传 `sandbox.Null[string]()` |

本版在发送创建请求前拒绝 `ClientToken`。

**出参**

返回 `*sandbox.TemplateCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.TemplateID` | `string` | 必返 | 模板 ID |
| `Template.Name` | `*string` | 可缺 | 名称 |
| `Template.QoS` | `*string` | 始终为 nil | 模板的套餐 |
| `Template.Profiles` | `[]TemplateProfile` | 多规格模板 | 本次成功创建的各档，默认档排第一 |
| `Template.Profiles[].CPU` | `float32` | 多规格模板 | CPU 核数 |
| `Template.Profiles[].MemorySize` | `int32` | 多规格模板 | 内存 MB |
| `Template.Profiles[].CloudName` | `string` | 多规格模板 | 控制台显示的云模板名 |
| `Template.Profiles[].TemplateID` | `string` | 多规格模板 | 创建该档返回的真实 ID |
| `Template.Profiles[].Status` | `*PublicTemplateStatusInfo` | 始终为 nil | 构建状态由 `Template.GetInfo` 返回 |

**调用**

本例将 `AGENT_SANDBOX_TEMPLATE_PROFILES` 设为 `[{"cpu":4,"memory_size":12288},{"cpu":2,"memory_size":4096}]`。`templateName` 是新模板名称，`image` 是该地域可拉取的镜像。默认档为 2 核、4096 MB。

```go
result, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: teamID, Name: templateName, BuildConfig: sandbox.TemplateBuildConfig{Image: image},
    ResourceTags: []sandbox.CreateTemplateResourceTagsItem{{TagKey: &tagKey, TagValue: &tagValue}},
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{
        CPU: sandbox.Ptr(float32(2)), MemorySize: sandbox.Ptr(int32(4096)), AllowInternetAccess: sandbox.Ptr(true),
    }),
})
if err != nil { return err }
fmt.Println(result.Template.TemplateID)
for _, size := range result.Template.Profiles {
    fmt.Println(size.CPU, size.MemorySize, size.TemplateID)
}
```

**输出**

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
| `MaxResults` | `*int32` | 非必填 | 每页读取的云模板数上限，取 1 至 100，默认 20 |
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
| `Templates[].RuntimeConfig.CPU` | `*float32` | 可缺 | vCPU 核数 |
| `Templates[].RuntimeConfig.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Templates[].RuntimeConfig.DiskSize` | `*int32` | 可缺 | 磁盘容量，单位 MB |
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
| `Templates[].BuildConfig.StartCommand` | `*string` | 可缺 | 启动命令 |
| `Templates[].BuildConfig.ReadyCommand` | `*string` | 可缺 | 就绪检查命令 |
| `Templates[].BuildConfig.Steps` | `[]PublicTemplateStepInfo` | 可缺 | 按执行顺序排列的构建步骤 |
| `Templates[].BuildConfig.Steps[].Type` | `*string` | 可缺 | 类型 |
| `Templates[].BuildConfig.Steps[].Args` | `[]string` | 可缺 | 参数列表 |
| `Templates[].BuildConfig.InstallStorageClients` | `*bool` | 可缺 | 是否安装存储客户端 |
| `Templates[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Templates[].Status` | `*PublicTemplateStatusInfo` | 可缺 | 状态 |
| `Templates[].Status.State` | `string` | 必返 | 模板构建状态 |
| `Templates[].Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Templates[].Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Templates[].Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Templates[].Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Templates[].ResourceTags` | `[]TemplateInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Templates[].ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Templates[].ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Templates[].TemplateType` | `*string` | 必返 | 模板类型 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `MaxResults` | `*int32` | 必返 | 服务返回的本页上限。服务省略时，使用发起查询时的每页上限；合并后的实际条数由模板列表长度给出。 |

**调用**

本例依次打印 HTTP 状态码、本页模板数、是否收到了请求 ID。把前缀从 `e2` 改为 `E2` 后没有匹配项。

```go
page, err := client.Template.List(ctx, sandbox.ListTemplatesRequest{
    TeamID: teamID, Prefix: sandbox.Ptr("e2"), MaxResults: sandbox.Ptr(int32(1)),
})
if err != nil { return err }
fmt.Println(page.ResponseMetadata.StatusCode, len(page.Templates), page.ResponseMetadata.RequestID != "")
```

**输出**

```text
200 1 true
```

### Template.GetInfo

默认详情使用创建时指定规格的真实模板 ID。每个 `Profiles[i].TemplateID` 属于该档，`Profiles[i].Status` 给出该档的构建状态。各档都为 `ready` 才表示全部构建就绪。

**入参**

单规格模板返回自己的详情。多规格可传其中任一档的 ID，返回默认档详情和各档自己的 ID、规格、构建状态。默认档是创建时填写的规格，不是最小规格。创建时声明的某一档当前查不到时返回 `*sandbox.TemplateOperationError`；某档构建状态为 error 是返回数据，不会让查询本身失败。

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
| `Template.RuntimeConfig.CPU` | `*float32` | 可缺 | vCPU 核数 |
| `Template.RuntimeConfig.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Template.RuntimeConfig.DiskSize` | `*int32` | 可缺 | 磁盘容量，单位 MB |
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
| `Template.BuildConfig.StartCommand` | `*string` | 可缺 | 启动命令 |
| `Template.BuildConfig.ReadyCommand` | `*string` | 可缺 | 就绪检查命令 |
| `Template.BuildConfig.Steps` | `[]PublicTemplateStepInfo` | 可缺 | 按执行顺序排列的构建步骤 |
| `Template.BuildConfig.Steps[].Type` | `*string` | 可缺 | 类型 |
| `Template.BuildConfig.Steps[].Args` | `[]string` | 可缺 | 参数列表 |
| `Template.BuildConfig.InstallStorageClients` | `*bool` | 可缺 | 是否安装存储客户端 |
| `Template.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Template.Status` | `*PublicTemplateStatusInfo` | 可缺 | 状态 |
| `Template.Status.State` | `string` | 必返 | 模板构建状态 |
| `Template.Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Template.Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Template.Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Template.Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Template.ResourceTags` | `[]TemplateInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Template.ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Template.ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Template.TemplateType` | `*string` | 必返 | 模板类型 |
| `Template.Profiles` | `[]TemplateProfile` | 多规格模板 | 第一项为默认档 |
| `Template.Profiles[].CloudName` | `string` | 多规格模板 | 该档在控制台显示的名称 |
| `Template.Profiles[].CPU` | `float32` | 多规格模板 | vCPU 核数 |
| `Template.Profiles[].MemorySize` | `int32` | 多规格模板 | 内存 MB |
| `Template.Profiles[].TemplateID` | `string` | 多规格模板 | 该档自己的真实 ID |
| `Template.Profiles[].Status` | `*PublicTemplateStatusInfo` | 多规格模板 | 云端本次可见的构建状态，可为空 |
| `Template.Profiles[].Status.State` | `string` | 多规格模板 | 如 building、ready、error |
| `Template.Profiles[].Status.FinishedAt` | `*string` | 多规格模板 | 服务返回的完成时间，可能缺省 |
| `Template.Profiles[].Status.Reason.Step` | `*string` | 多规格模板 | 服务返回的构建步骤，Reason 可能为空 |
| `Template.Profiles[].Status.Reason.Message` | `*string` | 多规格模板 | 服务返回的原因，可能缺省 |

**调用**

本例用上面 4 核、12288 MB 档的 ID（`<T2>`）查询已就绪的模板。返回的主 ID 是默认档 ID（`<T1>`）。

```go
result, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{TeamID: teamID, TemplateID: templateID})
if err != nil { return err }
fmt.Println(result.Template.TemplateID)
for _, size := range result.Template.Profiles {
    if size.Status != nil {
        fmt.Println(size.TemplateID, size.CPU, size.MemorySize, size.Status.State)
    }
}
```

**输出**

```text
<T1>
<T1> 2 4096 ready
<T2> 4 12288 ready
```

### Template.Update

**入参**

多规格模板会更新各档的共同配置。`[]` 创建的模板也会保留创建时的 CPU 和内存。只要有一档失败，整次更新返回 `*sandbox.TemplateOperationError`，并停止提交后续档。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 普通模板的真实 ID，需 sandbox:GetTemplate 和 sandbox:UpdateTemplate。两档及以上可传其中任一档的 ID，还需 sandbox:ListTemplates |
| `RuntimeConfig` | `Optional[TemplateRuntimeUpdateConfig]` | 非必填 | 只设置本次修改的字段。传空 AllowedVPCs 列表可清除入站 VPC 列表，不能传 null |
| `RuntimeConfig.CPU` | `Optional[float32]` | 非必填 | vCPU 核数，至少 1 核，须为整核。仅未使用规格清单创建的普通模板可修改 |
| `RuntimeConfig.MemorySize` | `Optional[int32]` | 非必填 | 内存容量，1 至 2,147,483,647 MB，实际可用规格取决于地域和模板。仅未使用规格清单创建的普通模板可修改 |
| `RuntimeConfig.DiskSize` | `Optional[int32]` | 非必填 | 磁盘容量，单位 MB |
| `RuntimeConfig.AllowInternetAccess` | `Optional[bool]` | 非必填 | 默认是否允许实例访问互联网 |
| `RuntimeConfig.EgressVPCConfig` | `Optional[PublicUpdateTemplateVPCConfig]` | 非必填 | 实例的出站 VPC 配置 |
| `RuntimeConfig.EgressVPCConfig.VPCID` | `Optional[string]` | 非必填 | VPC ID |
| `RuntimeConfig.EgressVPCConfig.SecurityGroupID` | `Optional[string]` | 非必填 | 安全组 ID |
| `RuntimeConfig.EgressVPCConfig.VSwitchIDs` | `Optional[[]string]` | 非必填 | 交换机 ID 列表 |
| `RuntimeConfig.EgressVPCConfig.Role` | `Optional[string]` | 非必填 | 用于配置出站网络的 RAM 角色 |
| `RuntimeConfig.AllowedVPCs` | `Optional[[]string]` | 非必填 | 传空列表可清除入站 VPC 列表，不能传 null |
| `RuntimeConfig.LogConfig` | `Optional[PublicUpdateTemplateLogConfig]` | 非必填 | 日志投递位置 |
| `RuntimeConfig.LogConfig.Project` | `Optional[string]` | 非必填 | 日志服务 Project 名称 |
| `RuntimeConfig.LogConfig.Logstore` | `Optional[string]` | 非必填 | 日志服务 Logstore 名称 |
| `BuildConfig` | `Optional[TemplateBuildUpdateConfig]` | 非必填 | 只设置本次修改的构建字段，不能传 null |
| `BuildConfig.Image` | `Optional[string]` | 非必填 | 镜像地址 |
| `BuildConfig.RegistryType` | `*string` | 非必填 | 普通模板的源镜像仓库类型，支持 `oci`、`acr`、`acree`。 |
| `BuildConfig.ACRInstanceID` | `*string` | 非必填 | 普通模板的源 ACR 企业版实例 ID。创建时源类型为 `acree` 必填。 |
| `BuildConfig.OSType` | `*string` | 非必填 | 更新普通模板的操作系统类型，例如 `linux-amd64`。 |
| `BuildConfig.Copy` | `*TemplateImageCopyUpdateConfig` | 非必填 | 只填写要更新的复制字段。省略整个 Copy 时保留现有配置。 |
| `BuildConfig.Copy.Enabled` | `*bool` | 非必填 | 是否启用镜像复制。传 `false` 明确关闭。 |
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
| `BuildConfig.Steps[].Type` | `string` | 必填 | 类型 |
| `BuildConfig.Steps[].Args` | `[]string` | 必填 | 参数列表 |
| `BuildConfig.InstallStorageClients` | `Optional[bool]` | 非必填 | 是否安装存储客户端 |
| `Plan` | `*string` | 非必填 | 模板订阅计划，可填 `eco`、`std`、`pro`。 |


本版在提交请求前拒绝 `QoS`。

**出参**

返回 `*sandbox.TemplateUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.TemplateID` | `string` | 必返 | 模板 ID |
| `Template.Name` | `*string` | 可缺 | 名称 |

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

**输出**

```text
<模板 ID> 200
```

### Template.Delete

**入参**

单规格只删除传入的 ID。多规格删除同一次创建的各档，默认档最后删。ID 不存在或无权读取时返回查询错误。只要有一档缺少删除确认，整次删除返回 `*sandbox.TemplateOperationError`。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 要删除的模板 ID。多规格可传其中任一档的 ID。需要 sandbox:GetTemplate 和 sandbox:DeleteTemplate，两档及以上还需 sandbox:ListTemplates |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |

**调用**

```go
result, err := client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{TeamID: teamID, TemplateID: templateID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**输出**

```text
200 success
```

## Team

### Team.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `Description` | `*string` | 非必填 | 说明 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `Plan` | `*string` | 非必填 | 团队订阅计划，可填 `eco`、`std`、`pro`、`ent`。 |


本版在提交请求前拒绝 `QoS`。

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
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 服务套餐 |
| `Team.Plan` | `*string` | 可缺 | 服务返回的原始套餐，可取 `eco`、`std`、`pro`、`ent`。 |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |

**调用**

```go
result, err := client.Team.Create(ctx, sandbox.CreateTeamRequest{Name: &teamName, Description: &description})
if err != nil { return err }
if result.Team.TeamID != nil && result.Team.Status != nil {
    fmt.Println(*result.Team.TeamID, *result.Team.Status)
}
```

**输出**

```text
<Team ID> active
```

### Team.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 1 至 100，默认 20 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |
| `Plan` | `*string` | 非必填 | 团队订阅计划，可填 `eco`、`std`、`pro`、`ent`。 连续翻页沿用相同值。 |


本版在提交请求前拒绝 `QoS`。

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
| `Teams[].UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Teams[].Description` | `*string` | 可缺 | 说明 |
| `Teams[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Teams[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Teams[].AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Teams[].Status` | `*string` | 可缺 | 状态 |
| `Teams[].QoS` | `*string` | 可缺 | 服务套餐 |
| `Teams[].Plan` | `*string` | 可缺 | 服务返回的原始套餐，可取 `eco`、`std`、`pro`、`ent`。 |
| `Teams[].ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `Total` | `*int32` | 可缺 | 匹配查询的团队总数 |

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

**输出**

```text
<Team 名称> active
true
```

用已有 Team 的套餐筛选，读取返回的第一个团队和本页的请求 ID。

```go
info, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{TeamID: teamID})
if err != nil { return err }
if info.Team.Plan == nil { return errors.New("team did not return a plan") }
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{
    Plan: info.Team.Plan, MaxResults: sandbox.Ptr(int32(1)),
})
if err != nil { return err }
match := len(page.Teams) == 1 && page.Teams[0].Plan != nil && *page.Teams[0].Plan == *info.Team.Plan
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
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 服务套餐 |
| `Team.Plan` | `*string` | 可缺 | 服务返回的原始套餐，可取 `eco`、`std`、`pro`、`ent`。 |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |

**调用**

```go
result, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{TeamID: teamID})
if err != nil { return err }
if result.Team.Name != nil && result.Team.ReadOnly != nil {
    fmt.Println(*result.Team.Name, *result.Team.ReadOnly)
}
```

**输出**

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
| `Plan` | `*string` | 非必填 | 团队订阅计划，可填 `eco`、`std`、`pro`、`ent`。 |


本版在提交请求前拒绝 `QoS`。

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
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 服务套餐 |
| `Team.Plan` | `*string` | 可缺 | 服务返回的原始套餐，可取 `eco`、`std`、`pro`、`ent`。 |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |

**调用**

```go
result, err := client.Team.Update(ctx, sandbox.UpdateTeamRequest{TeamID: teamID, Description: &description})
if err != nil { return err }
if result.Team.Description != nil {
    fmt.Println(*result.Team.Description)
}
```

**输出**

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

**调用**

```go
result, err := client.Team.Delete(ctx, sandbox.DeleteTeamRequest{TeamID: teamID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**输出**

```text
200 success
```

## APIKey

### APIKey.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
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
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 必返 | Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
| `APIKey.TeamPlan` | `*string` | 可缺 | Key 所属团队的订阅计划，保留服务原值。 |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |

**调用**

```go
result, err := client.APIKey.Create(ctx, sandbox.CreateAPIKeyRequest{TeamID: teamID, Name: &keyName})
if err != nil { return err }
if result.APIKey.APIKeyID != nil {
    fmt.Println(*result.APIKey.APIKeyID)
}
```

**省略 Team ID 时的实际输出（SDK 在发送请求前校验）**

```go
_, validationErr := client.APIKey.Create(ctx, sandbox.CreateAPIKeyRequest{Name: sandbox.Ptr("reports")})
fmt.Println(validationErr)
```

```text
CreateApiKey: request does not match the contract at $.path.teamId
```

### APIKey.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 状态 |
| `MaxResults` | `*int32` | 非必填 | 每页 1 至 100 个 Key，默认 20 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |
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
| `APIKeys[].UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKeys[].Username` | `*string` | 可缺 | 用户名 |
| `APIKeys[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKeys[].ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKeys[].LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKeys[].TeamID` | `*string` | 可缺 | Team ID |
| `APIKeys[].TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKeys[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKeys[].Status` | `*string` | 可缺 | 状态 |
| `APIKeys[].TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
| `APIKeys[].TeamPlan` | `*string` | 可缺 | Key 所属团队的订阅计划，保留服务原值。 |
| `APIKeys[].Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKeys[].IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKeys[].IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKeys[].IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKeys[].IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKeys[].IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKeys[].IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKeys[].AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |

**调用**

```go
page, err := client.APIKey.List(ctx, sandbox.ListAPIKeysRequest{TeamID: teamID, MaxResults: sandbox.Ptr(int32(1))})
if err != nil { return err }
for _, key := range page.APIKeys {
    if key.Status != nil {
        fmt.Println(*key.Status, len(key.IPWhitelist), len(key.IPBlacklist))
    }
}
```

**输出**

```text
active 0 0
```

### APIKey.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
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
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 必返 | Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
| `APIKey.TeamPlan` | `*string` | 可缺 | Key 所属团队的订阅计划，保留服务原值。 |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |

**调用**

```go
result, err := client.APIKey.GetInfo(ctx, sandbox.DescribeAPIKeyRequest{TeamID: teamID, APIKeyID: apiKeyID})
if err != nil { return err }
if result.APIKey.Status != nil {
    fmt.Println(*result.APIKey.Status, result.APIKey.APIKeyValue != nil)
}
```

**输出**

```text
active true
```

### APIKey.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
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
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 必返 | Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
| `APIKey.TeamPlan` | `*string` | 可缺 | Key 所属团队的订阅计划，保留服务原值。 |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |

**调用**

```go
result, err := client.APIKey.Update(ctx, sandbox.UpdateAPIKeyRequest{TeamID: teamID, APIKeyID: apiKeyID, Status: sandbox.Ptr("inactive")})
if err != nil { return err }
if result.APIKey.Status != nil {
    fmt.Println(*result.APIKey.Status)
}
```

**省略 Key ID 时的实际输出（SDK 在发送请求前校验）**

```go
_, validationErr := client.APIKey.Update(ctx, sandbox.UpdateAPIKeyRequest{TeamID: teamID, Status: sandbox.Ptr("inactive")})
fmt.Println(validationErr)
```

```text
UpdateApiKey: request does not match the contract at $.path.apiKeyId
```

### APIKey.Reset

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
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
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 必返 | Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
| `APIKey.TeamPlan` | `*string` | 可缺 | Key 所属团队的订阅计划，保留服务原值。 |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |

**调用**

```go
result, err := client.APIKey.Reset(ctx, sandbox.ResetAPIKeyRequest{TeamID: teamID, APIKeyID: apiKeyID})
if err != nil { return err }
if result.APIKey.APIKeyID != nil {
    fmt.Println(*result.APIKey.APIKeyID, result.APIKey.APIKeyValue != nil)
}
```

**省略 Key ID 时的实际输出（SDK 在发送请求前校验）**

```go
_, validationErr := client.APIKey.Reset(ctx, sandbox.ResetAPIKeyRequest{TeamID: teamID})
fmt.Println(validationErr)
```

```text
ResetApiKey: request does not match the contract at $.path.apiKeyId
```

### APIKey.Delete

**入参**

删除前须将状态设为 inactive。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `APIKeyID` | `string` | 必填 | 待删除的 Key ID，Key 必须已设为 `inactive` |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |

**调用**

```go
result, err := client.APIKey.Delete(ctx, sandbox.DeleteAPIKeyRequest{TeamID: teamID, APIKeyID: apiKeyID})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode)
```

**省略 Key ID 时的实际输出（SDK 在发送请求前校验）**

```go
_, validationErr := client.APIKey.Delete(ctx, sandbox.DeleteAPIKeyRequest{TeamID: teamID})
fmt.Println(validationErr)
```

```text
DeleteApiKey: request does not match the contract at $.path.apiKeyId
```

## Quota

### Quota.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `MaxResults` | `*int32` | 非必填 | 每页条数，默认 20 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |

**出参**

返回 `*sandbox.QuotaPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quotas` | `[]QuotaInfo` | 必返 | 本页条目列表，可以为空 |
| `Quotas[].TagValue` | `*string` | 可缺 | 标签值 |
| `Quotas[].CPU` | `*float32` | 可缺 | vCPU 核数 |
| `Quotas[].MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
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

**调用**

```go
page, err := client.Quota.List(ctx, sandbox.ListQuotaRequest{MaxResults: sandbox.Ptr(int32(100))})
if err != nil { return err }
fmt.Println(len(page.Quotas))
```

**输出**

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
| `Quota.CPU` | `*float32` | 可缺 | vCPU 核数 |
| `Quota.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Quota.InstanceCount` | `*int32` | 可缺 | 实例数配额 |
| `Quota.ScalingCPUPerMinute` | `*int64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Quota.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Quota.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Quota.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Quota.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `Usage` | `QuotaUsageInfo` | 必返 | 当前已占用的额度 |
| `Usage.CPU` | `*float32` | 可缺 | vCPU 核数 |
| `Usage.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Usage.InstanceCount` | `*int64` | 可缺 | 实例数配额 |
| `Usage.ScalingCPUPerMinute` | `*float64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Usage.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Usage.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Usage.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Usage.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |

**调用**

```go
result, err := client.Quota.GetInfo(ctx, sandbox.GetTeamQuotaRequest{TeamID: teamID})
if err != nil { return err }
if result.Quota.InstanceCount != nil && result.Usage.InstanceCount != nil {
    fmt.Println(*result.Quota.InstanceCount, *result.Usage.InstanceCount)
}
```

**输出**

```text
1 0
```

### Quota.Update

**入参**

至少填写一项配额。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `CPU` | `*float32` | 非必填 | vCPU 核数，整数。取消限额时与 `MemorySize` 一起传 `-1` |
| `MemorySize` | `*int32` | 非必填 | MB，正数必须为 1024 的整数倍。取消限额时与 `cpu` 一起传 `-1` |
| `InstanceCount` | `*int32` | 非必填 | 实例数量配额，取值须在 32 位整数范围内 |
| `ScalingCPUPerMinute` | `Optional[int64]` | 非必填 | 每分钟允许扩充的 vCPU 核数，最小值为 `-1` |
| `CreateSnapshotConcurrency` | `*int32` | 非必填 | 创建快照并发数 |
| `PauseConcurrency` | `*int32` | 非必填 | 暂停并发数 |
| `ResumeConcurrency` | `*int32` | 非必填 | 恢复并发数 |
| `CreateSandboxConcurrency` | `*int32` | 非必填 | 从快照创建实例的并发数 |

**出参**

返回 `*sandbox.QuotaUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quota` | `QuotaInfo` | 必返 | 团队配额信息 |
| `Quota.TagValue` | `*string` | 可缺 | 标签值 |
| `Quota.CPU` | `*float32` | 可缺 | vCPU 核数 |
| `Quota.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Quota.InstanceCount` | `*int32` | 可缺 | 实例数配额 |
| `Quota.ScalingCPUPerMinute` | `*int64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Quota.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Quota.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Quota.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Quota.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `Usage` | `*QuotaUsageInfo` | 可缺 | 当前已占用的额度 |
| `Usage.CPU` | `*float32` | 可缺 | vCPU 核数 |
| `Usage.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Usage.InstanceCount` | `*int64` | 可缺 | 实例数配额 |
| `Usage.ScalingCPUPerMinute` | `*float64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Usage.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Usage.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Usage.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Usage.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |

**调用**

```go
result, err := client.Quota.Update(ctx, sandbox.UpdateTeamQuotaRequest{TeamID: teamID, InstanceCount: sandbox.Ptr(int32(1))})
if err != nil { return err }
if result.Quota.InstanceCount != nil {
    fmt.Println(*result.Quota.InstanceCount)
}
```

**输出**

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

**调用**

```go
result, err := client.Quota.Delete(ctx, sandbox.DeleteTeamQuotaRequest{TeamID: teamID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**输出**

```text
200 success
```

## Volume

### Volume.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Name` | `string` | 必填 | 最多字符 `128`，正则 `^[a-zA-Z0-9_-]+$` |
| `OSSVolumeConfig` | `*OSSVolumeConfig` | 非必填 | OSS 卷配置。各存储类型只选一种 |
| `OSSVolumeConfig.BucketName` | `string` | 必填 | 存放数据的 OSS Bucket 名称 |
| `OSSVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `OSSVolumeConfig.Endpoint` | `string` | 必填 | Bucket 的访问地址 |
| `OSSVolumeConfig.ReadOnly` | `*bool` | 非必填 | 团队是否只读 |
| `Role` | `*string` | 非必填 | 挂载卷使用的角色 |
| `VPCConfig` | `*CreateVolumeVPCConfig` | 非必填 | 挂载卷使用的网络 |
| `VPCConfig.VPCID` | `string` | 必填 | VPC ID |
| `VPCConfig.SecurityGroupID` | `string` | 必填 | 安全组 ID |
| `VPCConfig.VSwitchIDs` | `[]string` | 必填 | 交换机 ID 列表 |
| `AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfig` | 非必填 | Agentic Bucket 卷配置 |
| `AgenticBucketVolumeConfig.AgenticBucket` | `string` | 必填 | 关联的 Agentic Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketName` | `string` | 必填 | 存放数据的 OSS Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `AgenticBucketVolumeConfig.Endpoint` | `string` | 必填 | Bucket 的访问地址 |
| `AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 非必填 | 团队是否只读 |
| `JuiceFSVolumeConfig` | `*JuiceFSVolumeConfig` | 非必填 | JuiceFS 卷配置 |
| `JuiceFSVolumeConfig.Name` | `string` | 必填 | 名称 |
| `JuiceFSVolumeConfig.BaseURL` | `string` | 必填 | 服务地址 |
| `JuiceFSVolumeConfig.RemoteDir` | `*string` | 非必填 | 卷对应的远端目录 |
| `JuiceFSVolumeConfig.Token` | `string` | 必填 | 访问存储服务的令牌 |
| `JuiceFSVolumeConfig.Args` | `[]string` | 非必填 | 参数列表 |
| `AgenticFSVolumeConfig` | `*CreateVolumeAgenticFSVolumeConfig` | 非必填 | Agentic FS 卷配置 |
| `AgenticFSVolumeConfig.ServerAddr` | `string` | 必填 | 文件系统挂载地址 |
| `AgenticFSVolumeConfig.UserID` | `*int32` | 非必填 | 团队所属用户 ID |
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
| `Volume.OSSVolumeConfig.BucketName` | `string` | 必返 | 存放数据的 OSS Bucket 名称 |
| `Volume.OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volume.AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volume.AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volume.AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 团队所属用户 ID |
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
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |

**调用**

本例把已有 OSS Bucket 下的目录挂载为只读卷。

```go
result, err := client.Volume.Create(ctx, sandbox.CreateVolumeRequest{
    TeamID: teamID, Name: volumeName,
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{
        BucketName: bucketName, Endpoint: ossEndpoint,
        BucketPath: sandbox.Ptr("/" + marker + "/input/"), ReadOnly: sandbox.Ptr(true),
    },
})
if err != nil { return err }
v := result.Volume
if v.VolumeID != nil && v.StorageClass != nil && v.Status != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *v.VolumeID, *v.StorageClass, *v.Status)
}
```

**输出**

```text
201 <卷 ID> OSS AVAILABLE
```

### Volume.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 状态 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `UserID` | `*string` | 非必填 | 用户 ID |
| `MaxResults` | `*int32` | 非必填 | 1 至 100，默认 20 |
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
| `Volumes[].OSSVolumeConfig.BucketName` | `string` | 必返 | 存放数据的 OSS Bucket 名称 |
| `Volumes[].OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volumes[].OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volumes[].OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volumes[].AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volumes[].AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volumes[].AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 团队所属用户 ID |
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
| `Volumes[].AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volumes[].JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volumes[].JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volumes[].JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volumes[].JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volumes[].JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |

**调用**

```go
page, err := client.Volume.List(ctx, sandbox.ListVolumesRequest{TeamID: teamID, Name: &volumeName})
if err != nil { return err }
for _, v := range page.Volumes {
    if v.Name != nil && v.StorageClass != nil && v.Status != nil {
        fmt.Println(*v.Name, *v.StorageClass, *v.Status)
    }
}
```

**输出**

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
| `Volume.OSSVolumeConfig.BucketName` | `string` | 必返 | 存放数据的 OSS Bucket 名称 |
| `Volume.OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volume.AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volume.AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volume.AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 团队所属用户 ID |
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
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |

**调用**

```go
result, err := client.Volume.GetInfo(ctx, sandbox.GetVolumeRequest{TeamID: teamID, VolumeID: volumeID})
if err != nil { return err }
v := result.Volume
if v.Status != nil && v.OSSVolumeConfig != nil && v.OSSVolumeConfig.ReadOnly != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *v.Status, *v.OSSVolumeConfig.ReadOnly)
}
```

**输出**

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
| `OSSVolumeConfig.BucketName` | `string` | 必填 | 存放数据的 OSS Bucket 名称 |
| `OSSVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `OSSVolumeConfig.Endpoint` | `string` | 必填 | Bucket 的访问地址 |
| `OSSVolumeConfig.ReadOnly` | `*bool` | 非必填 | 团队是否只读 |
| `Role` | `Optional[string]` | 非必填 | 挂载卷使用的角色 |
| `VPCConfig` | `Optional[UpdateVolumeVPCConfig]` | 非必填 | 挂载卷使用的网络 |
| `VPCConfig.VPCID` | `string` | 必填 | VPC ID |
| `VPCConfig.SecurityGroupID` | `string` | 必填 | 安全组 ID |
| `VPCConfig.VSwitchIDs` | `[]string` | 必填 | 交换机 ID 列表 |
| `AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfig` | 非必填 | Agentic Bucket 卷配置 |
| `AgenticBucketVolumeConfig.AgenticBucket` | `string` | 必填 | 关联的 Agentic Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketName` | `string` | 必填 | 存放数据的 OSS Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `AgenticBucketVolumeConfig.Endpoint` | `string` | 必填 | Bucket 的访问地址 |
| `AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 非必填 | 团队是否只读 |
| `JuiceFSVolumeConfig` | `*JuiceFSVolumeConfig` | 非必填 | JuiceFS 卷配置 |
| `JuiceFSVolumeConfig.Name` | `string` | 必填 | 名称 |
| `JuiceFSVolumeConfig.BaseURL` | `string` | 必填 | 服务地址 |
| `JuiceFSVolumeConfig.RemoteDir` | `*string` | 非必填 | 卷对应的远端目录 |
| `JuiceFSVolumeConfig.Token` | `string` | 必填 | 访问存储服务的令牌 |
| `JuiceFSVolumeConfig.Args` | `[]string` | 非必填 | 参数列表 |
| `AgenticFSVolumeConfig` | `*UpdateVolumeAgenticFSVolumeConfig` | 非必填 | Agentic FS 卷配置 |
| `AgenticFSVolumeConfig.ServerAddr` | `string` | 必填 | 文件系统挂载地址 |
| `AgenticFSVolumeConfig.UserID` | `*int32` | 非必填 | 团队所属用户 ID |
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
| `Volume.OSSVolumeConfig.BucketName` | `string` | 必返 | 存放数据的 OSS Bucket 名称 |
| `Volume.OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volume.AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volume.AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volume.AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 团队所属用户 ID |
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
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |

**调用**

```go
result, err := client.Volume.Update(ctx, sandbox.UpdateVolumeRequest{
    TeamID: teamID, VolumeID: volumeID,
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{
        BucketName: bucketName, Endpoint: ossEndpoint,
        BucketPath: sandbox.Ptr("/" + marker + "/output/"), ReadOnly: sandbox.Ptr(true),
    },
})
if err != nil { return err }
mount := result.Volume.OSSVolumeConfig
if mount != nil && mount.BucketPath != nil && mount.ReadOnly != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *mount.BucketPath, *mount.ReadOnly)
}
```

**输出**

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

**调用**

```go
result, err := client.Volume.Delete(ctx, sandbox.DeleteVolumeRequest{TeamID: teamID, VolumeID: volumeID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**输出**

```text
200 success
```

## Snapshot

### Snapshot.Create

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
| `Snapshot.Name` | `*string` | 可缺 | 名称 |
| `Snapshot.Tag` | `*string` | 可缺 | 快照的版本标签 |
| `Snapshot.TeamID` | `*string` | 可缺 | Team ID |
| `Snapshot.TeamName` | `*string` | 可缺 | 快照所属的 Team 名称 |
| `Snapshot.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Snapshot.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Snapshot.Status` | `*string` | 可缺 | 状态 |
| `Snapshot.CPUCount` | `*float32` | 可缺 | 创建快照时的 vCPU 核数 |
| `Snapshot.MemoryMB` | `*int32` | 可缺 | 内存容量（MB） |
| `Snapshot.SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshot.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshot.ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshot.ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshot.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshot.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |

若服务正文带有 `success`（`bool`）或 `httpStatusCode`（`json.Number`），可用 `result.ResponseMetadata.EnvelopeFields` 按原键读取。实际 HTTP 状态在 `result.ResponseMetadata.StatusCode`。

**调用**

```go
result, err := client.Snapshot.Create(ctx, sandbox.CreateSnapshotRequest{TeamID: teamID, SandboxID: sandboxID, Name: &snapshotName})
if err != nil { return err }
if result.Snapshot.Status != nil {
    fmt.Println(result.Snapshot.SnapshotID, *result.Snapshot.Status)
}
```

**输出**

```text
<快照 ID> Available
```

### Snapshot.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `*string` | 非必填 | 实例 ID |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 每页条数，默认 20，最多 100 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |
| `ResourceTags` | `[]ListSnapshotsResourceTagsItem` | 非必填 | 按资源标签筛选 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

**出参**

返回 `*sandbox.SnapshotPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Snapshots` | `[]SnapshotInfo` | 必返 | 本页条目列表，可以为空 |
| `Snapshots[].SnapshotID` | `string` | 必返 | 快照 ID |
| `Snapshots[].Name` | `*string` | 可缺 | 名称 |
| `Snapshots[].Tag` | `*string` | 可缺 | 快照的版本标签 |
| `Snapshots[].TeamID` | `*string` | 可缺 | Team ID |
| `Snapshots[].TeamName` | `*string` | 可缺 | 快照所属的 Team 名称 |
| `Snapshots[].UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Snapshots[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Snapshots[].Status` | `*string` | 可缺 | 状态 |
| `Snapshots[].CPUCount` | `*float32` | 可缺 | 创建快照时的 vCPU 核数 |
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
| `Code`、`Message` | `*string` | 可缺 | 本页的业务码和说明。 |
| `RequestID` | `*string` | 可缺 | 本页请求 ID，正文省略时取响应头。 |

**调用**

```go
page, err := client.Snapshot.List(ctx, sandbox.ListSnapshotsRequest{TeamID: teamID, SandboxID: &sandboxID, Name: &snapshotName})
if err != nil { return err }
for _, item := range page.Snapshots {
    if item.Status != nil {
        fmt.Println(item.SnapshotID, *item.Status)
    }
}
```

**输出**

```text
<快照 ID> Available
```

**读取这次列表响应的计数和请求 ID**

```go
page, err := client.Snapshot.List(ctx, sandbox.ListSnapshotsRequest{
    TeamID: teamID, MaxResults: sandbox.Ptr(int32(1)),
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
| `Snapshot.Name` | `*string` | 可缺 | 名称 |
| `Snapshot.Tag` | `*string` | 可缺 | 快照的版本标签 |
| `Snapshot.TeamID` | `*string` | 可缺 | Team ID |
| `Snapshot.TeamName` | `*string` | 可缺 | 快照所属的 Team 名称 |
| `Snapshot.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Snapshot.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Snapshot.Status` | `*string` | 可缺 | 状态 |
| `Snapshot.CPUCount` | `*float32` | 可缺 | 创建快照时的 vCPU 核数 |
| `Snapshot.MemoryMB` | `*int32` | 可缺 | 内存容量（MB） |
| `Snapshot.SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshot.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshot.ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshot.ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshot.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshot.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |

若服务正文带有 `success`（`bool`）或 `httpStatusCode`（`json.Number`），可用 `result.ResponseMetadata.EnvelopeFields` 按原键读取。实际 HTTP 状态在 `result.ResponseMetadata.StatusCode`。

**调用**

```go
result, err := client.Snapshot.GetInfo(ctx, sandbox.GetSnapshotRequest{TeamID: teamID, SnapshotID: snapshotID})
if err != nil { return err }
if result.Snapshot.CPUCount != nil && result.Snapshot.MemoryMB != nil {
    fmt.Println(result.Snapshot.SnapshotID, *result.Snapshot.CPUCount, *result.Snapshot.MemoryMB)
}
```

**输出**

```text
<快照 ID> 2 2048
```

### Snapshot.Delete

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

**调用**

```go
result, err := client.Snapshot.Delete(ctx, sandbox.DeleteSnapshotRequest{TeamID: teamID, SnapshotID: snapshotID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**输出**

```text
200 success
```

## Sandbox 数据方法

下列示例中的 `sb` 由 `client.Sandbox.Create` 或 `Connect` 返回，`ctx` 是 `context.Context`。使用标准地域端点时，SDK 从实例连接信息取得 envd 地址、版本和凭据。示例中 `dir` 是实例内的临时目录，`file := dir + "/payload"`。`GetHost`、`DownloadURL`、`UploadURL` 返回 `(string, error)`。这里的 Linux 实例使用 envd 0.6.1，PID 和事件顺序随实例变化。

### 命令

#### Commands.Run

入参 `ctx context.Context, cmd string, opts *CommandOptions`。返回 `(CommandResult, error)`，等待命令结束。

```go
result, err := sb.Commands.Run(ctx, "printf go-stdout; printf go-stderr >&2; exit 7", nil)
var exitErr *sandbox.CommandExitError
if err != nil && !errors.As(err, &exitErr) { return err }
fmt.Println(result.ExitCode, result.Stdout, result.Stderr)
if result.Error != nil { fmt.Println(*result.Error) }
```

输出

```text
7 go-stdout go-stderr
exit status 7
```

#### Commands.Start

入参 `ctx context.Context, cmd string, opts *CommandOptions`。返回 `(*CommandHandle, error)`，取得后台进程的 PID 后返回。

```go
h, err := sb.Commands.Start(ctx, "cat", &sandbox.CommandOptions{Stdin: sandbox.Ptr(true)})
if err != nil { return err }
fmt.Println(h.PID)
```

输出

```text
559
```

#### Commands.List

入参 `ctx context.Context`。返回 `([]ProcessInfo, error)`。每项有 `PID uint32`、`Cmd string`、`Args []string`、`Envs map[string]string`、`Cwd *string`、`Tag *string`。

这里的 `h` 是上一步启动的 `cat` 进程。

```go
items, err := sb.Commands.List(ctx)
if err != nil { return err }
for _, item := range items {
    if item.PID == h.PID { fmt.Println(item.PID, item.Cmd, item.Args) }
}
```

输出

```text
559 /bin/bash [-l -c cat]
```

#### Commands.Connect

入参 `ctx context.Context, pid uint32, opts *ConnectOptions`。返回 `(*CommandHandle, error)`，连接已有进程的输出。

```go
connected, err := sb.Commands.Connect(ctx, h.PID, nil)
if err != nil { return err }
defer connected.Disconnect()
fmt.Println(connected.PID)
```

输出

```text
559
```

#### Commands.SendStdin

入参 `ctx context.Context, pid uint32, data any`（`string` 或 `[]byte`）。返回 `error`，向启用了标准输入的进程写入数据。

```go
err := sb.Commands.SendStdin(ctx, h.PID, []byte("go-stdin"))
fmt.Println(err)
if err != nil { return err }
```

输出

```text
<nil>
```

#### Commands.CloseStdin

入参 `ctx context.Context, pid uint32`。返回 `error`，发送 EOF。要求 envd 0.5.2 或更高。

调用后 `h.Wait(ctx)` 得到 `Stdout == "go-stdin"`、`ExitCode == 0`。

```go
err := sb.Commands.CloseStdin(ctx, h.PID)
fmt.Println(err)
if err != nil { return err }
```

输出

```text
<nil>
```

#### Commands.Kill

入参 `ctx context.Context, pid uint32`。返回 `(bool, error)`，发送 SIGKILL。进程不存在时返回 `false, nil`。

这里的 `process` 是另一个正在运行的 `sleep 60` 命令。

```go
killed, err := sb.Commands.Kill(ctx, process.PID)
if err != nil { return err }
fmt.Println(killed)
```

输出

```text
true
```

`CommandOptions` 可为 `nil`。

| 字段 | 类型 | 默认值或用途 |
| --- | --- | --- |
| `Cwd`, `User` | `string` | 空字符串使用实例默认工作目录或用户。 |
| `Envs` | `map[string]string` | 本次命令的环境变量。 |
| `Stdin` | `*bool` | 默认为关闭。显式关闭要求 envd 0.3.0 或更高。 |
| `Timeout` | `*time.Duration` | 输出连接默认 60 秒。传入指向 `0` 的指针可关闭这一时限。`ctx` 的期限仍然有效。 |
| `RequestTimeout` | `*time.Duration` | 等待服务确认 PID 的时限，默认 60 秒，指向 `0` 时仅受 `ctx` 和 `Timeout` 限制。 |
| `Stdout`, `Stderr` | `io.Writer` | 在 `Run` 或 `handle.Wait(ctx)` 读取输出时，分别写入 UTF-8 文本。 |

`CommandResult` 有 `Stdout string`、`Stderr string`、`ExitCode int`、`Error *string`。进程正常退出时 `err == nil`。进程以非零状态退出时仍会返回结果，可用 `errors.As(err, &exitErr)` 识别 `var exitErr *sandbox.CommandExitError`，`exitErr.Result` 含同一份输出和退出码。

### 交互终端

#### PTY.Create

入参 `ctx context.Context, size PTYSize, opts *PTYOptions`。返回 `(*CommandHandle, error)`，启动交互 shell。`size.Rows`、`size.Cols` 的类型为 `uint32`，单位为字符格。创建和调整终端时，SDK 会将零值传给 envd，由服务决定是否接受。

```go
var terminalOutput bytes.Buffer
term, err := sb.PTY.Create(ctx, sandbox.PTYSize{Rows: 24, Cols: 80}, &sandbox.PTYOptions{Output: &terminalOutput})
if err != nil { return err }
fmt.Println(term.PID)
```

输出

```text
567
```

#### PTY.Connect

入参 `ctx context.Context, pid uint32, opts *ConnectOptions`。返回 `(*CommandHandle, error)`。`opts.Output.PTY` 接收终端原始字节。

```go
connected, err := sb.PTY.Connect(ctx, term.PID, nil)
if err != nil { return err }
defer connected.Disconnect()
fmt.Println(connected.PID)
```

输出

```text
567
```

#### PTY.Resize

入参 `ctx context.Context, pid uint32, size PTYSize`。返回 `error`。

```go
err := sb.PTY.Resize(ctx, term.PID, sandbox.PTYSize{Rows: 28, Cols: 90})
fmt.Println(err)
if err != nil { return err }
```

输出

```text
<nil>
```

#### PTY.SendStdin

入参 `ctx context.Context, pid uint32, data []byte`。返回 `error`。可以发送回车和终端控制字符。

终端退出后，`sb.Files.Read(ctx, dir+"/pty", nil)` 读到 `"terminal-result"`。

```go
err := sb.PTY.SendStdin(ctx, term.PID, []byte("printf '%s' terminal-result > " + dir + "/pty; exit\r"))
fmt.Println(err)
if err != nil { return err }
```

输出

```text
<nil>
```

#### PTY.Kill

入参 `ctx context.Context, pid uint32`。返回 `(bool, error)`。进程不存在时返回 `false, nil`。

这里的 `otherTerm` 是另一个正在运行的终端。

```go
killed, err := sb.PTY.Kill(ctx, otherTerm.PID)
if err != nil { return err }
fmt.Println(killed)
```

输出

```text
true
```

`PTYOptions` 可设置 `User`、`Cwd`、`Envs`、`Timeout`、`RequestTimeout`，类型与 `CommandOptions` 相同。`Output io.Writer` 接收 `Wait` 读取的终端原始字节。终端句柄不支持 `SendStdin`、`CloseStdin`，调用返回错误；向终端写入使用 `sb.PTY.SendStdin`。

### 文件

`path` 是实例里的路径。`Write` 和 `WriteEntry.Data` 接受文本 `string`、二进制 `[]byte`、已打开的 `io.Reader`。字符串按内容写入。上传本地文件时，通过 `os.Open` 打开文件，在上传完成后关闭它。Base64 数据先用 `sandbox.DecodeBase64` 解码，再将返回的 `[]byte` 传给 `Write`。

#### Files.Read

入参 `ctx context.Context, path string, opts *ReadOptions`。返回 `(string, error)`。读取文本，按服务声明的字符集解码，默认 UTF-8。

```go
value, err := sb.Files.Read(ctx, dir+"/a", nil)
if err != nil { return err }
fmt.Println(value)
```

输出

```text
a
```

#### Files.ReadBytes

入参 `ctx context.Context, path string, opts *ReadOptions`。返回 `([]byte, error)`，完整的原始文件内容。

```go
value, err := sb.Files.ReadBytes(ctx, file, nil)
if err != nil { return err }
fmt.Printf("% x\n", value)
```

输出

```text
47 6f 00 ff 0d 0a
```

#### Files.ReadStream

入参 `ctx context.Context, path string, opts *ReadOptions`。返回 `(io.ReadCloser, error)`。调用方关闭流。

```go
r, err := sb.Files.ReadStream(ctx, file, &sandbox.ReadOptions{Gzip: true})
if err != nil { return err }
defer r.Close()
data, err := io.ReadAll(r)
if err != nil { return err }
fmt.Printf("% x\n", data)
```

输出

```text
47 6f 00 ff 0d 0a
```

#### Files.Write

入参 `ctx context.Context, path string, data any, opts *WriteOptions`。返回 `(WriteInfo, error)`，创建或覆盖文件。

```go
entry, err := sb.Files.Write(ctx, file, bytes.NewReader([]byte{'G', 'o', 0, 255, '\r', '\n'}), nil)
if err != nil { return err }
if entry.Type != nil { fmt.Println(entry.Name, entry.Path, *entry.Type) }
```

输出

```text
payload /tmp/<目录名>/payload file
```

#### Files.WriteFiles

入参 `ctx context.Context, files []WriteEntry, opts *WriteOptions`。返回 `([]WriteInfo, error)`。每项填写 `Path` 和 `Data`。逐文件上传时会返回失败前已收到的回执，请核对各目标路径。

```go
entries, err := sb.Files.WriteFiles(ctx, []sandbox.WriteEntry{{Path: dir+"/a", Data: strings.NewReader("a")}, {Path: dir+"/b", Data: strings.NewReader("b")}}, nil)
if err != nil { return err }
for _, entry := range entries {
    if entry.Type != nil { fmt.Println(entry.Name, entry.Path, *entry.Type) }
}
```

输出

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
first, err := sb.Files.ReadBytes(ctx, files[0].Path, nil)
if err != nil { return err }
second, err := sb.Files.ReadBytes(ctx, files[1].Path, nil)
if err != nil { return err }
fmt.Println(len(rows), string(first), string(second))
```

```text
2 first second
```

#### Files.List

入参 `ctx context.Context, path string, opts *ListOptions`。返回 `([]EntryInfo, error)`。省略 `Depth` 查询一层。`Depth: sandbox.Some(uint32(n))` 查询正数 `n` 层，`Depth: sandbox.Null[uint32]()` 查询全部层级。

```go
entries, err := sb.Files.List(ctx, dir, nil)
if err != nil { return err }
for _, entry := range entries { fmt.Println(entry.Name, entry.Size) }
```

输出

```text
a 1
b 1
payload 6
```

#### Files.GetInfo

入参 `ctx context.Context, path string, opts *FileOptions`。返回 `(EntryInfo, error)`。

```go
entry, err := sb.Files.GetInfo(ctx, file, nil)
if err != nil { return err }
fmt.Printf("%s %d %04o %s\n", entry.Name, entry.Size, entry.Mode, entry.Permissions)
```

输出

```text
payload 6 0644 -rw-r--r--
```

#### Files.Exists

入参 `ctx context.Context, path string, opts *FileOptions`。返回 `(bool, error)`。找不到路径时返回 `false, nil`。

```go
value, err := sb.Files.Exists(ctx, file, nil)
if err != nil { return err }
fmt.Println(value)
```

输出

```text
true
```

#### Files.MakeDir

入参 `ctx context.Context, path string, opts *FileOptions`。返回 `(bool, error)`。成功为 `true`。服务报告目录已存在时为 `false`；envd 0.5.2 对已存在目录可能仍返回 `true`。

```go
value, err := sb.Files.MakeDir(ctx, dir, nil)
if err != nil { return err }
fmt.Println(value)
```

输出

```text
true
```

#### Files.Rename

入参 `ctx context.Context, oldPath, newPath string, opts *FileOptions`。返回 `(EntryInfo, error)`，包含新路径。

```go
entry, err := sb.Files.Rename(ctx, file, dir+"/moved", nil)
if err != nil { return err }
fmt.Println(entry.Name, entry.Path, entry.Size)
```

输出

```text
moved /tmp/<目录名>/moved 6
```

#### Files.Remove

入参 `ctx context.Context, path string, opts *FileOptions`。返回 `error`，删除文件或目录。

随后 `sb.Files.Exists(ctx, dir+"/moved", nil)` 返回 `false, nil`。

```go
err := sb.Files.Remove(ctx, dir+"/moved", nil)
fmt.Println(err)
if err != nil { return err }
```

输出

```text
<nil>
```

#### Files.WatchDirStream

入参 `ctx context.Context, path string, opts *WatchStreamOptions`。返回 `(*WatchStream, error)`，收到服务的监听确认后返回。通过 `Next()` 接收推送事件，用 `Close()` 释放流。

另一个协程在监听就绪后在该目录创建了文件 `push`。

```go
life, open := 40*time.Second, 10*time.Second
watch, err := sb.Files.WatchDirStream(ctx, dir, &sandbox.WatchStreamOptions{Timeout: &life, RequestTimeout: &open})
if err != nil { return err }
defer watch.Close()
event, err := watch.Next()
if err != nil { return err }
fmt.Println(event.Name, event.Type, event.Entry == nil)
```

输出

```text
push create true
```

#### Files.WatchDir

入参 `ctx context.Context, path string, opts *WatchOptions`。返回 `(*WatchHandle, error)`，开始监听目录。

写入文件后，通过 `w.GetNewEvents(ctx)` 读取新事件。

```go
w, err := sb.Files.WatchDir(ctx, dir, nil)
if err != nil { return err }
defer w.Stop(ctx)
fmt.Printf("%T\n", w)
```

输出

```text
*sandbox.WatchHandle
```

所有文件操作的 `opts` 均可传 `nil`。`User string` 可指定实例内用户。`ReadOptions.Gzip` 表示接受 gzip 下载，服务仍可能返回未压缩内容。`ReadStream` 的 `StreamIdleTimeout *time.Duration` 限制等待响应头以及每次读取的时间，默认 60 秒，传指向 `0` 的指针可关闭；`ctx` 的期限限制整个下载。`WriteOptions` 的其他字段如下。

| 字段 | 类型 | 用途 |
| --- | --- | --- |
| `Gzip` | `bool` | 请求压缩上传。envd 0.5.7 之前使用未压缩的 multipart。 |
| `OctetStream` | `*bool` | 在 envd 0.5.7 及以上，默认对含 `io.Reader` 的上传逐文件发送二进制数据，纯字符串或字节批量使用 multipart。开启 gzip 时使用二进制上传。 |
| `Metadata` | `map[string]string` | 同批各文件共享的自定义属性。要求 envd 0.6.2 或更高。 |

`WriteInfo` 提供 `Name string`、`Path string`、`Type *FileType`、`Metadata map[string]string`。服务未返回类型或属性时，对应字段为 `nil`。`EntryInfo` 另有 `Size int64`（字节）、`Mode uint32`、`Permissions string`、`Owner string`、`Group string`、`ModifiedTime time.Time`、`SymlinkTarget *string`。类型值包括 `file`、`dir` 和 `symlink`。

上传的超时按内容形态计算：

| 上传内容 | 超时如何计算 |
| --- | --- |
| 内存中的字符串或字节 | 每个请求各有 60 秒默认时限，限制这次上传的总时长。 |
| 打开的文件，以 `octet-stream` 上传 | 文件传输没有客户端总时限，沿用 `ctx` 或 `HTTPClient.Timeout`。批量上传时每个文件单独请求。 |
| 打开的文件，以 `multipart` 上传 | 普通路径整批共用一个请求。若批量路径含回车或换行，按单文件 multipart 提交，真实路径通过查询参数传递。含 `io.Reader` 时没有客户端总时限。 |

`WatchOptions` 有 `Recursive bool`（envd ≥ 0.1.4）、`IncludeEntry bool`（≥ 0.6.3）和 `AllowNetworkMounts bool`（≥ 0.6.4）。版本门槛在启用该项时生效，实例 envd 不支持时返回 `*sandbox.EnvdVersionError`。

### 健康检查、端口和文件链接

#### IsRunning

入参 `ctx context.Context`。返回 `(bool, error)`。实例内 envd 健康检查成功为 `true`，网关返回 502 为 `false`；认证失败或请求超时返回错误。

```go
value, err := sb.IsRunning(ctx)
if err != nil { return err }
fmt.Println(value)
```

输出

```text
true
```

#### GetHost

入参 `port int`。返回 `(string, error)`，业务端口的主机名。需要已确认的实例端口域名。

```go
host, err := sb.GetHost(8080)
if err != nil { return err }
fmt.Println(host)
```

输出

```text
8080-<实例 ID>.cn-hangzhou.e2b.fc.aliyuncs.com
```

#### DownloadURL

入参 `path string, opts *FileURLOptions`。返回 `(string, error)`，文件下载 URL。

本次 GET 携带实例令牌后，下载内容为 `47 6f 00 ff 0d 0a`。

```go
link, err := sb.DownloadURL(file, nil)
if err != nil { return err }
parsed, err := url.Parse(link)
if err != nil { return err }
fmt.Println(parsed.Path, parsed.Query().Get("signature") != "")
```

输出

```text
/files true
```

#### UploadURL

入参 `path string, opts *FileURLOptions`。返回 `(string, error)`，文件上传 URL。

本次 multipart POST 后，从 `dir+"/signed"` 读回 `47 6f 00 ff 0d 0a`。

```go
link, err := sb.UploadURL(dir+"/signed", nil)
if err != nil { return err }
parsed, err := url.Parse(link)
if err != nil { return err }
fmt.Println(parsed.Path, parsed.Query().Get("signature") != "")
```

输出

```text
/files true
```

访问受保护实例时，外部程序使用签名 URL 还要在请求头 `X-Access-Token` 中传实例令牌；使用 `sb.Files` 时 SDK 自动填写。`FileURLOptions.SignatureExpirationSeconds` 是签名有效秒数，`User` 指定实例内用户。连接信息不足时返回 `sandbox.ErrDataUnavailable`。

## 数据对象、分页与本地辅助方法

### 已有实例的连接信息

在标准地域端点上，`Create` 和 `Connect` 已经准备好实例句柄。通过自定义网关访问同一实例时，可以使用以下本地方法。示例中的 `receipt` 是已有的 `*sandbox.SandboxConnectionResult`，例如 `sb.Result`。`conn` 是服务提供方给出的 `sandbox.DataConnection{URL: envdURL, DirectURL: fileOrigin, Version: envdVersion}`。本例已有访问令牌、业务流量令牌及杭州实例域名。

| 调用（先检查返回的 `err`） | 结果 |
| --- | --- |
| `handle, err := client.Sandbox.FromConnection(receipt, conn)` | 返回 `*sandbox.Sandbox`。`handle.SandboxID == receipt.Sandbox.SandboxID` 为 `true` |
| `bound, err := handle.BindData(conn)` | 返回指向同一实例、使用指定数据地址的新句柄。`bound.SandboxID == handle.SandboxID` 为 `true` |
| `domain := bound.SandboxDomain()` | 读取控制回执中的域名，本例为 `cn-hangzhou.e2b.fc.aliyuncs.com` |
| `addr, err := bound.EnvdAPIURL()` | 返回用于文件和进程服务的地址。本例 `addr == conn.URL` 为 `true` |
| `direct, err := bound.EnvdDirectURL()` | 返回生成文件链接使用的地址。本例 `direct == conn.DirectURL` 为 `true` |
| `token := bound.TrafficAccessToken()` | 本例 `token != ""` 为 `true`。请求受保护的业务端口时，将其作为 `e2b-traffic-access-token` 请求头的值 |

`URL` 与 `Version` 必填。`DirectURL` 可选。手动绑定使用可信的实例地址。回执给出 envd 版本时需与其一致。回执缺少版本时，可以更正显式版本并取得新的句柄。缺少有效实例令牌时仍能读取已确认的地址，发送数据请求需要有效令牌。[手动指定实例地址](data.md#手动指定实例地址)

### CommandHandle

`Commands.Start`、`Commands.Connect`、`PTY.Create`、`PTY.Connect` 返回 `*sandbox.CommandHandle`。

| 调用 | 返回类型与用途 | 示例结果 |
| --- | --- | --- |
| `result, err := h.Wait(ctx)` | `(CommandResult, error)`，读取输出直到进程退出 | 对上例的 `cat` 写入 `"go-stdin"` 并关闭标准输入后，`result.Stdout == "go-stdin"`、`result.ExitCode == 0` |
| `err := h.SendStdin(ctx, []byte("handle-input"))` | `error`，向启用了标准输入的命令发送文本或字节 | `nil` |
| `err := h.CloseStdin(ctx)` | `error`，向命令发送 EOF | `nil`。随后 `h.Wait(ctx)` 得到 `Stdout == "handle-input"`、`ExitCode == 0` |
| `err := h.Disconnect()` | `error`，释放本地输出连接 | `nil`。随后还能通过 `sb.Commands.List(ctx)` 查到该 `sleep 60` 进程的 `h.PID` |
| `killed, err := h.Kill(ctx)` | `(bool, error)`，终止该 PID 的进程 | 对上一步断开输出的进程返回 `true, nil` |

`h.PID` 是 `uint32`。向 PTY 发送字节请使用 `sb.PTY.SendStdin(ctx, h.PID, data)`。

`ConnectOptions` 的 `Timeout` 和 `RequestTimeout` 与 `CommandOptions` 含义相同。`Output` 的类型为 `sandbox.ProcessOutput`，`Output.Stdout`、`Output.Stderr` 和 `Output.PTY` 都接受 `io.Writer`。创建或连接时传入的 `ctx` 需要在整个输出连接期间保持有效，取消该 `ctx` 会停止接收输出，需要结束进程时调用 `Kill`。通过 `Config.HTTPClient` 自行设置 `Transport` 时，该传输也用于命令流。默认配置为长连接使用 HTTP/1.1，使输出打开时可同时发送输入或查询 PID。

### WatchHandle

`Files.WatchDir` 返回 `*sandbox.WatchHandle`，用于轮询目录事件。

| 方法 | 返回值 |
| --- | --- |
| `events, err := watch.GetNewEvents(ctx)` | `([]FilesystemEvent, error)`。上例写文件后，读到一项 `Name="payload"`、`Type="write"`、`Entry=nil`。每项有 `Name string`、`Type string` 和 `Entry *EntryInfo`。事件类型为 `create`、`write`、`remove`、`rename`、`chmod`。 |
| `err := watch.Stop(ctx)` | `error`。上例释放监听器后返回 `nil`。 |

### WatchStream

`Files.WatchDirStream` 返回 `*sandbox.WatchStream`，用于持续推送。`WatchStreamOptions.WatchOptions` 接受与 `WatchDir` 相同的筛选条件，`Timeout`、`RequestTimeout` 默认 60 秒。

| 方法 | 返回值 |
| --- | --- |
| `event, err := watch.Next()` | `(FilesystemEvent, error)`，阻塞等待下一个事件。上例创建文件后读到 `event.Name == "push"`、`event.Type == "create"`。流结束返回 `io.EOF`。 |
| `err := watch.Close()` | `error`。上例关闭事件流后返回 `nil`。 |

### FileStreamReader

`Files.ReadStream` 返回 `io.ReadCloser`。对于 [Files.ReadStream](#filesreadstream) 示例中的六字节文件，`data, err := io.ReadAll(r)` 得到 `47 6f 00 ff 0d 0a` 和 `nil`。读取完成后调用 `err = r.Close()` 释放连接，正常关闭返回 `nil`。`ctx` 的期限限制整个下载，`ReadOptions.StreamIdleTimeout` 限制等待响应头和每次读取的时间。

### Pager

资源的 `Pages(req)` 返回 `(*sandbox.Pager[T], error)`，按构造时的筛选条件顺序读页。

| 方法 | 返回值 |
| --- | --- |
| `pager.NextPage(ctx)` | `(*T, error)`。读完最后一页后返回 `io.EOF`。读取失败保留游标。分页契约错误返回该页和 `*sandbox.PaginationError`（`Action`、`Reason`、`LastResult`）。 |

空页也可能带下一页游标，不能把空页当成全部为空。Team 和 API Key 最多可查询 10000 页；达到上限仍有未读记录时返回 `*sandbox.PaginationError`。

### TemplateBuildConfig

`sandbox.FromImage(image, auth...)` 从镜像开始编写本地构建配方，返回 `(TemplateBuildConfig, error)`。私有仓库传入一个 `CreateTemplateRegistryAuthConfig`，`UserName` 和 `Password` 都须非空，原样传递。各方法在配置的副本上追加一步并返回 `(TemplateBuildConfig, error)`，不修改原配置。

| 调用示例（每一步先检查 `err`） | 结果对象中的值 |
| --- | --- |
| `cfg, err := sandbox.FromImage("registry.example.com/reports:1")` | `cfg.Image == "registry.example.com/reports:1"` |
| `cfg, err = cfg.RunCmd("pip install pandas")` | 新步骤的 `Type` 为 `"RUN"`，`Args` 为 `[]string{"pip install pandas"}` |
| `cfg, err = cfg.RunCmds([]string{"mkdir -p /work", "chmod 755 /work"})` | 新增一个 `"RUN"` 步骤，`Args` 为 `[]string{"mkdir -p /work && chmod 755 /work"}` |
| `cfg, err = cfg.SetWorkdir("/work")` | 新增 `"WORKDIR"` 步骤，`Args` 为 `[]string{"/work"}` |
| `cfg, err = cfg.SetUser("user:user")` | 新增 `"USER"` 步骤，`Args` 为 `[]string{"user:user"}` |
| `cfg, err = cfg.SetEnvs(map[string]string{"MODE": "report"})` | 新增 `"ENV"` 步骤，`Args` 为 `[]string{"MODE", "report"}` |
| `cfg, err = cfg.SetStartCmd("python -m http.server 8080", "curl -fsS localhost:8080")` | `*cfg.StartCommand` 和 `*cfg.ReadyCommand` 分别为这两条命令 |
| `cfg, err = cfg.SetReadyCmd("curl -fsS localhost:8080/health")` | `*cfg.ReadyCommand == "curl -fsS localhost:8080/health"` |

`RunCmd`、`RunCmds` 可以再传一个用户名或 UID。最近追加的步骤是 `cfg.Steps[len(cfg.Steps)-1]`。`SetUser` 同时指定组时用 `name:name` 或 `uid:gid`。`SetEnvs` 接受环境变量名到值的映射，空映射保留已有步骤。命令和文本须非空且不含 NUL，启动和就绪命令不超过 16 KiB。将最终的 `cfg` 赋给 `sandbox.CreateTemplateRequest.BuildConfig`，创建模板时提交配方。

### 从本地路径或 Base64 取得内容

`Files.Write` 的字符串参数表示文件正文。上传本地文件时，用 `os.Open` 得到流，传给 `Files.Write` 并在上传结束后关闭。已知内容是标准 Base64 时可用 `sandbox.DecodeBase64` 得到原始字节，再传给 `Files.Write`。此函数要求正确的填充，拒绝空白和换行。

```go
content, err := sandbox.DecodeBase64("aGVsbG8K")
if err != nil { return err }
fmt.Printf("%q\n", content)
_, err = sb.Files.Write(ctx, "/tmp/hello.txt", content, nil)
return err
```

解码得到的内容

```text
"hello\n"
```
