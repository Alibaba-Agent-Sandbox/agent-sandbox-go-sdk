# 0.0.1-preview 方法手册与返回示例

本手册适用于 Go 模块 `0.0.1-preview`，导入名为 `sandbox`。标为「实际输出」的代码块来自对应的运行记录，ID、凭据、镜像地址等值已替换为 `<redacted>` 或尖括号。命令、文件和终端使用实例内的 envd 服务。方法都接受 `context.Context` 和一个请求结构。API Key 的创建、更新、重置、删除，以及 Volume 的创建、查询、更新、删除，尚未在 Go 真实运行中取得回执，只列出参数、返回和调用示例。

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
| 检查 envd 是否运行 | `sb` | [IsRunning](#健康检查端口和文件链接) |
| 获取业务端口主机名、文件传输 URL | `sb` | [GetHost、UploadURL、DownloadURL](#健康检查端口和文件链接) |
| 启动、连接、查看和结束进程 | `sb.Commands` | [Run、Start、Connect、List、Kill](#命令) |
| 向命令写入或关闭标准输入 | `sb.Commands` | [SendStdin、CloseStdin](#命令) |
| 创建和操作交互终端 | `sb.PTY` | [Create、Connect、SendStdin、Resize、Kill](#交互终端) |
| 读写文件、批量写入 | `sb.Files` | [Read、ReadBytes、ReadStream、Write、WriteFiles](#文件) |
| 查询路径和目录内容 | `sb.Files` | [Exists、GetInfo、List](#文件) |
| 创建目录、重命名、删除和监听 | `sb.Files` | [MakeDir、Rename、Remove、WatchDir、WatchDirStream](#文件) |

### 处理返回对象和本地输入

| 任务 | 入口或返回对象 | 方法 |
| --- | --- | --- |
| 等待或结束进程、断开输出连接 | 命令或 PTY 返回的进程句柄 | [Wait、Kill、Disconnect](#commandhandle) |
| 给命令句柄写入或关闭标准输入 | 命令句柄 | [SendStdin、CloseStdin](#commandhandle) |
| 读取目录事件、停止监听 | `WatchDir` 返回的句柄、`WatchDirStream` 返回的流 | [GetNewEvents、Stop](#watchhandle)；流式用 [Next、Close](#watchstream) |
| 释放文件读取流 | `ReadStream` 返回的 `io.ReadCloser` | [Close](#filestreamreader) |
| 读取下一页云资源 | 资源 `Pages(req)` 返回的分页器 | [NextPage](#pager) |
| 从镜像开始编写本地模板配方 | `sandbox.FromImage` | [RunCmd、RunCmds、SetUser、SetWorkdir、SetEnvs、SetStartCmd、SetReadyCmd](#templatebuildconfig) |
| 读取本地文件或解码 Base64 | `os.Open`、`sandbox.DecodeBase64` | 见[从本地路径或 Base64 取得内容](#从本地路径或-base64-取得内容) |

## 如何调用资源方法

```go
client, err := sandbox.NewClient(sandbox.Config{
    Endpoint: "sandbox.cn-hangzhou.aliyuncs.com",
})
```

管理模板、团队等资源需要有相应权限的 RAM 身份。管理 Sandbox 使用所属 Team 的 API Key，可以显式提供，也可以用 RAM 凭据查找该 Team 中唯一有效且能读取完整值的 Key。[配置凭据](configuration.md)

将 `teamID`、`sandboxID`、`templateID` 换成自己的资源 ID，`image` 填写该地域能拉取的镜像地址。写操作请使用自己的测试资源。每次调用通过 `ctx` 设置期限，自定义控制请求头使用 `client.WithAPIHeaders(headers)`。

可选标量用 `sandbox.Ptr(value)`。字段类型为 `sandbox.Optional[T]` 时，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。切片和映射的零值表示省略，空切片或空映射表示显式传空。出参表中的「可缺」表示服务未返回时读到 `nil`；「始终为 nil」表示当前 preview 不返回该字段。表中的嵌套字段以父对象有值为前提，`[]` 表示列表中的一项。

每个结果对象的 `ResponseMetadata` 包含 `StatusCode int`、`RequestID string`、`Headers http.Header` 和 `EnvelopeFields map[string]any`。服务返回的其他允许字段保存在 `ExtraFields map[string]any`，例如实例回执中的 `envdVersion`、`clientID`、`alias`，以及保留原始 MiB 值的 `memoryMB`、`diskSizeMB`。

查询一页用 `List(ctx, req)`。连续翻页用 `Pages(req)` 和 `NextPage(ctx)`，读完后返回 `io.EOF`。空页也可能带下一页游标。Team 和 API Key 最多可查询 10000 页；如果最后一页仍有未读记录，返回该页和 `*sandbox.PaginationError`。

```go
pages, err := client.Team.Pages(sandbox.ListTeamsRequest{MaxResults: sandbox.Ptr(int32(10))})
if err != nil {
    return err
}
for {
    page, err := pages.NextPage(ctx)
    if err == io.EOF {
        break
    }
    if err != nil {
        return err
    }
    for _, item := range page.Teams {
        fmt.Println(item.Name)
    }
}
```

### 错误类型

调用失败时检查返回的 error，可用 `errors.As` 识别具体类型：

| 错误类型 | 含义 | 可读取的字段 |
| --- | --- | --- |
| `*sandbox.APIError` | 云服务返回的错误 | `StatusCode`、`Code`、`Message`、`RequestID`、`Headers`、`Details`、`AccessDeniedDetail` |
| `*sandbox.UnsupportedError` | 当前 preview 不支持所传选项 | `Action`、`Reason` |
| `*sandbox.ContractError` | 服务响应不符合约定 | `Action`、`Field`、`SandboxID`。创建回执无法完整解码但已确认 `SandboxID` 时，可用该 ID 核对实例 |
| `*sandbox.PaginationError` | 分页契约错误 | `Action`、`Reason`、`LastResult`（服务返回的该页）。原因包括缺少条目列表、游标不是字符串、游标重复、达到页数上限仍有未读记录 |
| `*sandbox.CommandExitError` | 命令以非零状态退出 | `Result`（同一份输出和退出码） |
| `*sandbox.EnvdVersionError` | 实例 envd 不支持所请求功能 | `Option`、`Required`、`Actual` |

读取类请求遇到 429/502/503/504 或临时网络故障时，SDK 最多尝试三次；写请求不自动重放。权限、参数、证书错误和取消不重试。写入结果未知时，先用资源身份核对，再决定是否重试。

## Sandbox

### Sandbox.Create

**入参**

TemplateID、TemplateName、SnapshotName 必须选一项。模板 ID 不能是 UUID。CPU 和 MemorySize 须同时指定或同时省略。指定规格时，SDK 按模板 ID 或名称查询云上可用规格，启动匹配的一档。省略规格且能读取多规格模板时使用默认档。仅有 Team Key 时，可省略规格按真实模板 ID 启动该档。快照恢复时省略这两项。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `ClientToken` | `*string` | 非必填 | 创建请求的去重标识。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
| `TemplateID` | `*string` | 非必填 | 模板 ID。选规格需 sandbox:GetTemplate。用默认档 ID 启动默认档只查该 ID。需要查其他档时还需 sandbox:ListTemplates。省略规格也可传当前 Team 可用的模板别名 |
| `TemplateName` | `*string` | 非必填 | 当前 Team 内唯一的普通模板名，需 sandbox:ListTemplates。列表缺少所选规格的字段时还需 sandbox:GetTemplate |
| `SnapshotID` | `*string` | 非必填 | 快照 UUID。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError`；按快照恢复请使用 `SnapshotName` |
| `SnapshotName` | `*string` | 非必填 | 使用 `TeamName/name[:tag]`。无法覆盖源实例的环境变量、挂载卷、VPC 或身份配置 |
| `Timeout` | `*int32` | 非必填 | 实例运行时限，0 至 604800 秒。传 0 使用服务默认值，1 至 59 秒按 60 秒计算 |
| `OnTimeout` | `*string` | 非必填 | 到期动作。默认 `"kill"`，终止实例。`"pause"` 保存内存和文件系统，要求模板支持完整暂停。当前 preview 不支持 `"pause_filesystem"`，传入返回 `*sandbox.UnsupportedError` |
| `AutoResume` | `*bool` | 非必填 | 默认 false。设为 true 时，OnTimeout 必须为 "pause" |
| `IdleTimeout` | `*int64` | 非必填 | 空闲时限，单位秒。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
| `PausedRetention` | `*int64` | 非必填 | 暂停后的保留秒数。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
| `Metadata` | `map[string]string` | 非必填 | 自定义键值对。键不能以 `fc.sandbox.` 开头，也不能使用 `layerTemplateMounts`。按模板创建时还保留 `abx:profile-default`、`abx:profile-physical` |
| `EnvVars` | `map[string]string` | 非必填 | 实例环境变量 |
| `ResourceTags` | `[]ResourceTag` | 非必填 | 实例资源标签。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
| `ResourceTags[].TagKey` | `string` | 必填 | 标签键 |
| `ResourceTags[].TagValue` | `string` | 必填 | 标签值 |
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
| `IAM.ManagedIdentity.OAuth` | `*OAuthConfiguration` | 非必填 | 托管身份的 OAuth 配置。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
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
| `LayerTemplateMounts` | `[]LayerTemplateMount` | 非必填 | 挂载 Layer 模板。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
| `LayerTemplateMounts[].MountDir` | `string` | 必填 | — |
| `LayerTemplateMounts[].LayerTemplates` | `[]LayerTemplateRef` | 必填 | — |
| `LayerTemplateMounts[].LayerTemplates[].LayerTemplateID` | `string` | 必填 | — |
| `CPU` | `*float32` | 非必填 | 正整核，与 MemorySize 同时指定或同时省略，只填一项返回错误 |
| `MemorySize` | `*int32` | 非必填 | 正整数，单位 MB，1 至 2147483647，与 CPU 同时指定 |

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
    TeamID: teamID,
    TemplateID: sandbox.Ptr(templateID),
    Timeout: sandbox.Ptr(int32(120)),
})
```

**实际输出**

返回 `*sandbox.Sandbox`

```json
{
  "requestId": "<redacted>",
  "sandbox": {
    "accessToken": "<redacted>",
    "domain": "<redacted>",
    "sandboxId": "<redacted>",
    "templateId": "<redacted>",
    "trafficAccessToken": "<redacted>"
  }
}
```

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
| `ResourceTags` | `[]ResourceTag` | 非必填 | 实例资源标签筛选。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
| `ResourceTags[].TagKey` | `string` | 必填 | 标签键 |
| `ResourceTags[].TagValue` | `string` | 必填 | 标签值 |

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
    TeamID: teamID,
    MaxResults: sandbox.Ptr(10),
})
```

**实际输出**

返回 `*sandbox.SandboxPage`

```json
{
  "requestId": "<redacted>",
  "sandboxes": [
    {
      "cpu": 2,
      "endAt": "<redacted>",
      "metadata": {
        "go-sdk-test": "<redacted>"
      },
      "sandboxId": "<redacted>",
      "startedAt": "<redacted>",
      "state": "running",
      "templateId": "<redacted>"
    },
    {
      "cpu": 2,
      "endAt": "<redacted>",
      "metadata": {
        "go-sdk-test": "<redacted>"
      },
      "sandboxId": "<redacted>",
      "startedAt": "<redacted>",
      "state": "running",
      "templateId": "<redacted>"
    }
  ]
}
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
result, err := client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
})
```

**实际输出**

返回 `*sandbox.SandboxInfo`

```json
{
  "autoResume": false,
  "cpu": 2,
  "endAt": "<redacted>",
  "metadata": {
    "go-sdk-test": "<redacted>"
  },
  "network": {
    "allowInternetAccess": true,
    "allowPublicTraffic": false
  },
  "onTimeout": "kill",
  "sandboxId": "<redacted>",
  "startedAt": "<redacted>",
  "state": "running",
  "templateId": "<redacted>"
}
```

### Sandbox.Update

**入参**

Timeout 和 Network 每次只能修改一项。成功时返回的 SandboxInfo 可以没有实例字段。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 实例 ID |
| `Timeout` | `*int` | 非必填 | 实例运行时限，1 至 604740 秒。1 至 59 秒按 60 秒计算 |
| `IdleTimeout` | `Optional[int64]` | 非必填 | 空闲时限，单位秒。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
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
| `VolumeMounts` | `[]SandboxVolumeMount` | 非必填 | 追加卷挂载。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
| `VolumeMounts[].Name` | `string` | 必填 | 名称 |
| `VolumeMounts[].Path` | `string` | 必填 | 挂载位置的绝对路径 |

**出参**

返回 `*sandbox.SandboxInfo`。

读取本次调用的响应信息用 `result.ResponseMetadata`。

**调用**

```go
result, err := client.Sandbox.Update(ctx, sandbox.UpdateSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    Timeout: sandbox.Ptr(900),
})
```

**实际输出**

返回 `*sandbox.SandboxInfo`

```json
{}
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

服务返回空正文时，`Code` 和 `Message` 为 nil。请求 ID 也可来自响应头。空正文用 `json.Marshal(result)` 序列化为 `{}`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |

**调用**

```go
result, err := client.Sandbox.Pause(ctx, sandbox.PauseSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
})
```

**实际输出**

返回 `*sandbox.OperationSuccessResult`

```json
{}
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
sb, err := client.Sandbox.Connect(ctx, sandbox.ConnectSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    Timeout: sandbox.Ptr(180),
})
```

**实际输出**

返回 `*sandbox.Sandbox`

```json
{
  "requestId": "<redacted>",
  "sandbox": {
    "accessToken": "<redacted>",
    "domain": "<redacted>",
    "sandboxId": "<redacted>",
    "templateId": "<redacted>",
    "trafficAccessToken": "<redacted>"
  }
}
```

### Sandbox.Kill

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 实例 ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

服务返回空正文时，`Code` 和 `Message` 为 nil。请求 ID 也可来自响应头。空正文用 `json.Marshal(result)` 序列化为 `{}`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |

**调用**

```go
result, err := client.Sandbox.Kill(ctx, sandbox.DeleteSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
})
```

**实际输出**

返回 `*sandbox.OperationSuccessResult`

```json
{}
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
```

**实际错误（实例未配置入站 VPC）**

```text
*sandbox.APIError StatusCode=503
```

## Template

### Template.Create

**入参**

普通模板在 RuntimeConfig 中同时指定 CPU 和 MemorySize 时，该组合作为默认档。result.Template.TemplateID 是默认档 ID，不是最小规格档的 ID。默认档先创建，其余各档同时提交，SDK 不设置额外并发档数上限。只要有一档失败，整次创建返回 *sandbox.TemplateOperationError。最多可添加 18 个自定义标签。可用环境变量 `AGENT_SANDBOX_TEMPLATE_PROFILES` 替换内置的三个可选规格，传 `[]` 只创建默认档。[自定义规格清单](template-profiles.md#自定义规格清单)

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team ID。固定模板需 sandbox:CreateTemplate。多规格创建还需 sandbox:ListTemplates，部分失败后的清理需 sandbox:DeleteTemplate |
| `ClientToken` | `*string` | 非必填 | 创建请求的去重标识。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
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
| `BuildConfig.VPCConfig` | `*CreateTemplateBuildNetworkConfig` | 非必填 | 挂载卷时连接存储服务的 VPC 配置 |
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
| `QoS` | `Optional[string]` | 非必填 | 模板套餐覆盖。当前 preview 不支持，传入非省略值返回 `*sandbox.UnsupportedError` |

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

```go
result, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: teamID,
    Name: "report-template",
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{CPU: sandbox.Ptr(float32(2)), MemorySize: sandbox.Ptr(int32(4096))}),
    BuildConfig: sandbox.TemplateBuildConfig{Image: image},
})
```

**实际输出**

以下为杭州同一模板的七次 SDK 调用。示例用 `<T1>`、`<T2>`、`<T3>` 代替模板 ID，`<S1>` 代替实例 ID。创建时指定 2 核、4096 MB，生成三档。各方法的完整输入和返回类型见对应方法条目。

| Go 调用和输入 | 实际返回字段 |
| --- | --- |
| `client.Template.Create(ctx, req)`，`req.RuntimeConfig` 中 CPU 为 2、MemorySize 为 4096 | `result.Template.TemplateID` 为 `"<T1>"`。按 `CPU, MemorySize, TemplateID` 读取 `result.Template.Profiles`，依次为 `2, 4096, "<T1>"`、`4, 8192, "<T2>"`、`8, 16384, "<T3>"` |
| `client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{TeamID: teamID, TemplateID: id})`，`id` 为 `<T2>` | `result.Template.TemplateID` 为 `"<T1>"`，各档的 `Status.State` 均为 `"ready"` |
| `client.Template.List(ctx, req)`，按本次创建时设置的资源标签筛选 | `len(page.Templates)` 为 `1`，`page.Templates[0].TemplateID` 为 `"<T1>"` |
| `client.Sandbox.Create(ctx, req)`，`TemplateName` 为创建时的公开名称，CPU 为 4、MemorySize 为 8192 | `sb.SandboxID` 为 `"<S1>"`，`*sb.Result.Sandbox.TemplateID` 为 `"<T1>"`。运行 `printf ready` 得到 `Stdout == "ready"`、`ExitCode == 0` |
| `client.Sandbox.List(ctx, req)`，`TemplateID` 为 `<T2>`，`State` 为 `[]string{"running"}` | 匹配项的 `SandboxID`、`TemplateID`、`State` 分别指向 `"<S1>"`、`"<T1>"`、`"running"` |
| `client.Template.Update(ctx, req)`，以 `<T2>` 为模板 ID，将 `AllowInternetAccess` 设为 `false` | `result.Template.TemplateID` 为 `"<T1>"`，`*result.Code` 为 `"200"`。按三个原 ID 读取的出网设置均为 `false` |
| `client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{TeamID: teamID, TemplateID: id})`，`id` 为 `<T1>` | `*result.Code` 为 `"200"`，返回请求 ID。按三个原 ID 分别查询均返回 404 |

[创建模板与启动实例的完整示例](template-profiles.md#创建模板)

### Template.List

**入参**

列表读到默认档时显示该多规格模板一次。MaxResults 限制服务本页返回的物理模板数，不是合并后的模板数；本页可能变短或为空，只要 NextToken 有值就继续翻页。ResourceTags 筛选各档共有的标签。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 要查询普通模板和 Layer 的 Team ID。需要 `sandbox:ListTemplates` 权限 |
| `MaxResults` | `*int32` | 非必填 | 每页 1 至 100 个模板，默认 20 |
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
| `Templates[].BuildConfig.StartCommand` | `*string` | 可缺 | 启动命令 |
| `Templates[].BuildConfig.ReadyCommand` | `*string` | 可缺 | 就绪检查命令 |
| `Templates[].BuildConfig.Steps` | `[]PublicTemplateStepInfo` | 可缺 | 按执行顺序排列的构建步骤 |
| `Templates[].BuildConfig.Steps[].Type` | `*string` | 可缺 | 类型 |
| `Templates[].BuildConfig.Steps[].Args` | `[]string` | 可缺 | 参数列表 |
| `Templates[].BuildConfig.InstallStorageClients` | `*bool` | 可缺 | 是否安装存储客户端 |
| `Templates[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Templates[].Status` | `*PublicTemplateStatusInfo` | 可缺 | 状态 |
| `Templates[].Status.State` | `string` | 必返 | 实例状态 |
| `Templates[].Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Templates[].Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Templates[].Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Templates[].Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Templates[].ResourceTags` | `[]TemplateInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Templates[].ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Templates[].ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Templates[].TemplateType` | `*string` | 必返 | 模板类型 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |

**调用**

```go
page, err := client.Template.List(ctx, sandbox.ListTemplatesRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
```

**实际输出**

返回 `*sandbox.TemplatePage`

```json
{
  "code": "200",
  "maxResults": 100,
  "message": "success",
  "requestId": "<redacted>",
  "templates": [
    {
      "buildConfig": {
        "image": "<redacted>",
        "installStorageClients": false,
        "osType": "<redacted>"
      },
      "createdTime": "<redacted>",
      "name": "<redacted>",
      "resourceGroupId": "<redacted>",
      "resourceTags": [
        {
          "tagKey": "<redacted>",
          "tagValue": "<redacted>"
        }
      ],
      "runtimeConfig": {
        "allowInternetAccess": true,
        "cpu": 1,
        "diskSize": 15360,
        "memorySize": 2048
      },
      "status": {
        "finishedAt": "<redacted>",
        "state": "ready"
      },
      "teamId": "<redacted>",
      "teamName": "<redacted>",
      "templateId": "<redacted>",
      "templateType": "default"
    }
  ]
}
```

### Template.GetInfo

**入参**

单规格模板返回自己的详情。多规格可传其中任一档的 ID，返回默认档详情和各档自己的 ID、规格、构建状态。默认档是创建时填写的规格，不是最小规格。创建时声明的某一档当前查不到时返回 *sandbox.TemplateOperationError；某档构建状态为 error 是返回数据，不会让查询本身失败。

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
| `Template.BuildConfig.StartCommand` | `*string` | 可缺 | 启动命令 |
| `Template.BuildConfig.ReadyCommand` | `*string` | 可缺 | 就绪检查命令 |
| `Template.BuildConfig.Steps` | `[]PublicTemplateStepInfo` | 可缺 | 按执行顺序排列的构建步骤 |
| `Template.BuildConfig.Steps[].Type` | `*string` | 可缺 | 类型 |
| `Template.BuildConfig.Steps[].Args` | `[]string` | 可缺 | 参数列表 |
| `Template.BuildConfig.InstallStorageClients` | `*bool` | 可缺 | 是否安装存储客户端 |
| `Template.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Template.Status` | `*PublicTemplateStatusInfo` | 可缺 | 状态 |
| `Template.Status.State` | `string` | 必返 | 实例状态 |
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

```go
result, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{
    TeamID: teamID,
    TemplateID: templateID,
})
```

**实际输出**

返回 `*sandbox.TemplateGetResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "template": {
    "buildConfig": {
      "image": "<redacted>",
      "installStorageClients": false
    },
    "createdTime": "<redacted>",
    "name": "<redacted>",
    "resourceGroupId": "<redacted>",
    "resourceTags": [
      {
        "tagKey": "<redacted>",
        "tagValue": "<redacted>"
      }
    ],
    "runtimeConfig": {
      "cpu": 1,
      "diskSize": 15360,
      "memorySize": 2048
    },
    "status": {
      "state": "building"
    },
    "teamId": "<redacted>",
    "teamName": "<redacted>",
    "templateId": "<redacted>",
    "templateType": "default"
  }
}
```

### Template.Update

**入参**

多规格模板会更新各档的共同配置。`[]` 创建的模板也会保留创建时的 CPU 和内存。只要有一档失败，整次更新返回 *sandbox.TemplateOperationError，并停止提交后续档。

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
| `QoS` | `Optional[string]` | 非必填 | 模板套餐覆盖。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |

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

```go
result, err := client.Template.Update(ctx, sandbox.UpdateTemplateRequest{
    TeamID: teamID,
    TemplateID: templateID,
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeUpdateConfig{DiskSize: sandbox.Some(int32(4096))}),
})
```

**实际输出**

返回 `*sandbox.TemplateUpdateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "template": {
    "templateId": "<redacted>"
  }
}
```

### Template.Delete

**入参**

单规格只删除传入的 ID。多规格删除同一次创建的各档，默认档最后删。ID 不存在或无权读取时返回查询错误。只要有一档缺少删除确认，整次删除返回 *sandbox.TemplateOperationError。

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

## Team

**调用**

```go
result, err := client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{
    TeamID: teamID,
    TemplateID: templateID,
})
```

**实际输出**

返回 `*sandbox.OperationSuccessResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>"
}
```

### Team.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `Description` | `*string` | 非必填 | 说明 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 团队套餐。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |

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
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |

**调用**

```go
result, err := client.Team.Create(ctx, sandbox.CreateTeamRequest{
    Name: sandbox.Ptr("acceptance"),
    Description: sandbox.Ptr("test group"),
    QoS: sandbox.Ptr("economy"),
})
```

**实际输出**

返回 `*sandbox.TeamCreateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "team": {
    "allowUpdateTeamName": true,
    "createdTime": "<redacted>",
    "description": "<redacted>",
    "name": "<redacted>",
    "readOnly": false,
    "resourceGroupId": "<redacted>",
    "status": "active",
    "teamId": "<redacted>",
    "userId": "<redacted>"
  }
}
```

### Team.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 1 至 100，默认 20 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |
| `QoS` | `*string` | 非必填 | 团队套餐筛选。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |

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
| `Teams[].ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `Total` | `*int32` | 可缺 | 匹配查询的团队总数 |

**调用**

```go
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{
    MaxResults: sandbox.Ptr(int32(10)),
})
```

**实际输出**

返回 `*sandbox.TeamPage`

```json
{
  "code": "200",
  "maxResults": 1,
  "message": "success",
  "nextToken": "<redacted>",
  "requestId": "<redacted>",
  "teams": [
    {
      "allowUpdateTeamName": true,
      "createdTime": "<redacted>",
      "description": "",
      "name": "<redacted>",
      "readOnly": false,
      "resourceGroupId": "<redacted>",
      "status": "active",
      "teamId": "<redacted>",
      "userId": "<redacted>"
    }
  ],
  "total": 2
}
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
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |

**调用**

```go
result, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{
    TeamID: teamID,
})
```

**实际输出**

返回 `*sandbox.TeamGetResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "team": {
    "allowUpdateTeamName": true,
    "createdTime": "<redacted>",
    "description": "<redacted>",
    "name": "<redacted>",
    "readOnly": false,
    "resourceGroupId": "<redacted>",
    "status": "active",
    "teamId": "<redacted>",
    "userId": "<redacted>"
  }
}
```

### Team.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Description` | `*string` | 非必填 | 说明 |
| `Name` | `*string` | 非必填 | 新的团队名称，仅允许改名的团队可修改 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 团队套餐。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |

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
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |

**调用**

```go
result, err := client.Team.Update(ctx, sandbox.UpdateTeamRequest{
    TeamID: teamID,
    Description: sandbox.Ptr("updated group"),
    Name: sandbox.Ptr("updated"),
    QoS: sandbox.Ptr("default"),
})
```

**实际输出**

返回 `*sandbox.TeamUpdateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "team": {
    "allowUpdateTeamName": true,
    "createdTime": "<redacted>",
    "description": "<redacted>",
    "name": "<redacted>",
    "readOnly": false,
    "resourceGroupId": "<redacted>",
    "status": "active",
    "teamId": "<redacted>",
    "userId": "<redacted>"
  }
}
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

## APIKey

**调用**

```go
result, err := client.Team.Delete(ctx, sandbox.DeleteTeamRequest{
    TeamID: teamID,
})
```

**实际输出**

返回 `*sandbox.OperationSuccessResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>"
}
```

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
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key信息 |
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
| `APIKey.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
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
result, err := client.APIKey.Create(ctx, sandbox.CreateAPIKeyRequest{
    TeamID: teamID,
    Name: sandbox.Ptr("demo"),
    IPWhitelist: []sandbox.IPConfig{sandbox.IPConfig{IPAddress: sandbox.Ptr("192.0.2.4/32"), Description: sandbox.Ptr("office")}},
})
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
| `APIKeys[].TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `APIKeys[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKeys[].Status` | `*string` | 可缺 | 状态 |
| `APIKeys[].TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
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
page, err := client.APIKey.List(ctx, sandbox.ListAPIKeysRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
```

**实际输出**

返回 `*sandbox.APIKeyPage`

```json
{
  "apiKeys": [
    {
      "apiKeyId": "<redacted>",
      "apiKeyMask": "<redacted>",
      "createdTime": "<redacted>",
      "ipBlacklist": [],
      "ipWhitelist": [],
      "lastUsedTime": "<redacted>",
      "name": "<redacted>",
      "resourceGroupId": "<redacted>",
      "source": "<redacted>",
      "status": "active",
      "teamId": "<redacted>",
      "teamName": "<redacted>",
      "userId": "<redacted>",
      "username": ""
    }
  ],
  "code": "200",
  "maxResults": 1,
  "message": "success",
  "requestId": "<redacted>"
}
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
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key信息 |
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
| `APIKey.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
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
result, err := client.APIKey.GetInfo(ctx, sandbox.DescribeAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
```

**实际输出**

返回 `*sandbox.APIKeyGetResult`

```json
{
  "apiKey": {
    "apiKeyId": "<redacted>",
    "apiKeyMask": "<redacted>",
    "apiKeyValue": "<redacted>",
    "createdTime": "<redacted>",
    "ipBlacklist": [],
    "ipWhitelist": [],
    "lastUsedTime": "<redacted>",
    "name": "<redacted>",
    "resourceGroupId": "<redacted>",
    "source": "<redacted>",
    "status": "active",
    "teamId": "<redacted>",
    "teamName": "<redacted>",
    "userId": "<redacted>",
    "username": ""
  },
  "code": "200",
  "message": "success",
  "requestId": "<redacted>"
}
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
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key信息 |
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
| `APIKey.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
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
result, err := client.APIKey.Update(ctx, sandbox.UpdateAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
    Name: sandbox.Ptr("reports-reader"),
})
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
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key信息 |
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
| `APIKey.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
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
result, err := client.APIKey.Reset(ctx, sandbox.ResetAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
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

## Quota

**调用**

```go
result, err := client.APIKey.Delete(ctx, sandbox.DeleteAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
```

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
page, err := client.Quota.List(ctx, sandbox.ListQuotaRequest{
    MaxResults: sandbox.Ptr(int32(10)),
})
```

**实际输出**

返回 `*sandbox.QuotaPage`

```json
{
  "code": "200",
  "maxResults": 100,
  "message": "success",
  "quotas": [],
  "requestId": "<redacted>"
}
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
result, err := client.Quota.GetInfo(ctx, sandbox.GetTeamQuotaRequest{
    TeamID: teamID,
})
```

**实际输出**

返回 `*sandbox.QuotaGetResult`

```json
{
  "code": "200",
  "message": "success",
  "quota": {
    "instanceCount": 1,
    "tagValue": "<redacted>"
  },
  "requestId": "<redacted>",
  "usage": {
    "cpu": 0,
    "createSandboxConcurrency": 0,
    "createSnapshotConcurrency": 0,
    "instanceCount": 0,
    "memorySize": 0,
    "pauseConcurrency": 0,
    "resumeConcurrency": 0
  }
}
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
result, err := client.Quota.Update(ctx, sandbox.UpdateTeamQuotaRequest{
    TeamID: teamID,
    CPU: sandbox.Ptr(float32(2)),
    MemorySize: sandbox.Ptr(int32(4096)),
    InstanceCount: sandbox.Ptr(int32(0)),
})
```

**实际输出**

返回 `*sandbox.QuotaUpdateResult`

```json
{
  "code": "200",
  "message": "success",
  "quota": {
    "instanceCount": 1,
    "tagValue": "<redacted>"
  },
  "requestId": "<redacted>"
}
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

## Volume

**调用**

```go
result, err := client.Quota.Delete(ctx, sandbox.DeleteTeamQuotaRequest{
    TeamID: teamID,
})
```

**实际输出**

返回 `*sandbox.OperationSuccessResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>"
}
```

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
result, err := client.Volume.Create(ctx, sandbox.CreateVolumeRequest{
    TeamID: teamID,
    Name: "work",
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{BucketName: bucketName, Endpoint: ossEndpoint},
    Role: sandbox.Ptr(roleARN),
})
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
page, err := client.Volume.List(ctx, sandbox.ListVolumesRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
```

**实际输出**

返回 `*sandbox.VolumePage`

```json
{
  "code": "200",
  "maxResults": 1,
  "message": "success",
  "requestId": "<redacted>",
  "volumes": []
}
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
result, err := client.Volume.GetInfo(ctx, sandbox.GetVolumeRequest{
    TeamID: teamID,
    VolumeID: volumeID,
})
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
    TeamID: teamID,
    VolumeID: volumeID,
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{BucketName: bucketName, Endpoint: ossEndpoint},
    Role: sandbox.Some(roleARN),
})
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

## Snapshot

**调用**

```go
result, err := client.Volume.Delete(ctx, sandbox.DeleteVolumeRequest{
    TeamID: teamID,
    VolumeID: volumeID,
})
```

### Snapshot.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `ClientToken` | `*string` | 非必填 | 创建请求的去重标识。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
| `SandboxID` | `string` | 必填 | 支持快照的 MicroSandbox 实例 ID |
| `SnapshotRetention` | `*int64` | 非必填 | 快照保留秒数。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError` |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceTags` | `[]CreateSnapshotResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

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
| `Snapshot.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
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

**调用**

```go
result, err := client.Snapshot.Create(ctx, sandbox.CreateSnapshotRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    SnapshotRetention: sandbox.Ptr(int64(86400)),
    Name: sandbox.Ptr("daily"),
    ResourceTags: []sandbox.CreateSnapshotResourceTagsItem{sandbox.CreateSnapshotResourceTagsItem{TagKey: sandbox.Ptr("env"), TagValue: sandbox.Ptr("blue & green")}},
})
```

**实际输出**

返回 `*sandbox.SnapshotCreateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "snapshot": {
    "cpuCount": 2,
    "createdTime": "<redacted>",
    "expiredTime": "<redacted>",
    "memoryMB": 2048,
    "name": "<redacted>",
    "resourceGroupId": "<redacted>",
    "resourceTags": [],
    "snapshotId": "<redacted>",
    "sourceSandboxId": "<redacted>",
    "status": "Available",
    "tag": "<redacted>",
    "teamId": "<redacted>",
    "teamName": "<redacted>",
    "userId": "<redacted>"
  }
}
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
| `Snapshots[].TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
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

**调用**

```go
page, err := client.Snapshot.List(ctx, sandbox.ListSnapshotsRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
```

**实际输出**

返回 `*sandbox.SnapshotPage`

```json
{
  "maxResults": 20,
  "nextToken": "",
  "snapshots": [
    {
      "cpuCount": 2,
      "createdTime": "<redacted>",
      "expiredTime": "<redacted>",
      "memoryMB": 2048,
      "name": "<redacted>",
      "resourceGroupId": "<redacted>",
      "resourceTags": [],
      "snapshotId": "<redacted>",
      "sourceSandboxId": "<redacted>",
      "status": "Available",
      "tag": "<redacted>",
      "teamId": "<redacted>",
      "teamName": "<redacted>",
      "userId": "<redacted>"
    }
  ]
}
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
| `Snapshot.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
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

**调用**

```go
result, err := client.Snapshot.GetInfo(ctx, sandbox.GetSnapshotRequest{
    TeamID: teamID,
    SnapshotID: snapshotID,
})
```

**实际输出**

返回 `*sandbox.SnapshotGetResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "snapshot": {
    "cpuCount": 2,
    "createdTime": "<redacted>",
    "expiredTime": "<redacted>",
    "memoryMB": 2048,
    "name": "<redacted>",
    "resourceGroupId": "<redacted>",
    "resourceTags": [],
    "snapshotId": "<redacted>",
    "sourceSandboxId": "<redacted>",
    "status": "Available",
    "tag": "<redacted>",
    "teamId": "<redacted>",
    "teamName": "<redacted>",
    "userId": "<redacted>"
  }
}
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
result, err := client.Snapshot.Delete(ctx, sandbox.DeleteSnapshotRequest{
    TeamID: teamID,
    SnapshotID: snapshotID,
})
```

**实际输出**

返回 `*sandbox.OperationSuccessResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>"
}
```

## Sandbox 数据方法

下列示例中的 `sb` 由 `client.Sandbox.Create` 或 `Connect` 返回，`ctx` 是 `context.Context`。使用标准地域端点时，SDK 从实例连接信息取得 envd 地址、版本和凭据。`GetHost`、`DownloadURL`、`UploadURL` 返回 `(string, error)`。实例操作的输出来自杭州的 Linux 实例（envd 0.6.1），PID、时间及文件事件顺序可能不同，临时目录名和实例 ID 中的随机部分已隐去。

### 命令

| 方法 | 入参 | 返回值 |
| --- | --- | --- |
| `sb.Commands.Run` | `ctx context.Context, cmd string, opts *CommandOptions` | `(CommandResult, error)`，等待命令结束。 |
| `sb.Commands.Start` | `ctx context.Context, cmd string, opts *CommandOptions` | `(*CommandHandle, error)`，取得后台进程的 PID 后返回。 |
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
| `Stdout`, `Stderr` | `io.Writer` | 在 `Run` 或 `handle.Wait(ctx)` 读取输出时，分别写入 UTF-8 文本。 |

`CommandResult` 有 `Stdout string`、`Stderr string`、`ExitCode int`、`Error *string`。进程正常退出时 `err == nil`。进程以非零状态退出时仍会返回结果，可用 `errors.As(err, &exitErr)` 识别 `var exitErr *sandbox.CommandExitError`，`exitErr.Result` 含同一份输出和退出码。

### 交互终端

| 方法 | 入参 | 返回值 |
| --- | --- | --- |
| `sb.PTY.Create` | `ctx context.Context, size PTYSize, opts *PTYOptions` | `(*CommandHandle, error)`，启动交互 shell。`size.Rows`、`size.Cols` 是正的 `uint32`，单位为字符格。 |
| `sb.PTY.Connect` | `ctx context.Context, pid uint32, opts *ConnectOptions` | `(*CommandHandle, error)`。`opts.Output.PTY` 接收终端原始字节。 |
| `sb.PTY.Resize` | `ctx context.Context, pid uint32, size PTYSize` | `error`。 |
| `sb.PTY.SendStdin` | `ctx context.Context, pid uint32, data []byte` | `error`。可以发送回车和终端控制字符。 |
| `sb.PTY.Kill` | `ctx context.Context, pid uint32` | `(bool, error)`。进程不存在时返回 `false, nil`。 |

`PTYOptions` 可设置 `User`、`Cwd`、`Envs`、`Timeout`、`RequestTimeout`，类型与 `CommandOptions` 相同。`Output io.Writer` 接收 `Wait` 读取的终端原始字节。终端句柄不支持 `SendStdin`、`CloseStdin`，调用返回错误；向终端写入使用 `sb.PTY.SendStdin`。

### 文件

`path` 是实例里的路径。`Write` 和 `WriteEntry.Data` 接受文本 `string`、二进制 `[]byte`、已打开的 `io.Reader`。字符串按内容写入。上传本地文件时，通过 `os.Open` 打开文件，在上传完成后关闭它。Base64 数据先用 `sandbox.DecodeBase64` 解码，再将返回的 `[]byte` 传给 `Write`。

| 方法 | 入参 | 返回值 |
| --- | --- | --- |
| `sb.Files.Read` | `ctx context.Context, path string, opts *ReadOptions` | `(string, error)`。读取文本，按服务声明的字符集解码，默认 UTF-8。 |
| `sb.Files.ReadBytes` | 同 `Read` | `([]byte, error)`，完整的原始文件内容。 |
| `sb.Files.ReadStream` | 同 `Read` | `(io.ReadCloser, error)`。调用方关闭流。 |
| `sb.Files.Write` | `ctx context.Context, path string, data, opts *WriteOptions` | `(WriteInfo, error)`，创建或覆盖文件。 |
| `sb.Files.WriteFiles` | `ctx context.Context, files []WriteEntry, opts *WriteOptions` | `([]WriteInfo, error)`。每项填写 `Path` 和 `Data`。逐文件上传时会返回失败前已收到的回执，请核对各目标路径。 |
| `sb.Files.List` | `ctx context.Context, path string, opts *ListOptions` | `([]EntryInfo, error)`。省略 `Depth` 查询一层。`Depth: sandbox.Some(uint32(n))` 查询正数 `n` 层，`Depth: sandbox.Null[uint32]()` 查询全部层级。 |
| `sb.Files.GetInfo` | `ctx context.Context, path string, opts *FileOptions` | `(EntryInfo, error)`。 |
| `sb.Files.Exists` | `ctx context.Context, path string, opts *FileOptions` | `(bool, error)`。找不到路径时返回 `false, nil`。 |
| `sb.Files.MakeDir` | `ctx context.Context, path string, opts *FileOptions` | `(bool, error)`。成功为 `true`。服务报告目录已存在时为 `false`；envd 0.5.2 对已存在目录可能仍返回 `true`。 |
| `sb.Files.Rename` | `ctx context.Context, oldPath, newPath string, opts *FileOptions` | `(EntryInfo, error)`，包含新路径。 |
| `sb.Files.Remove` | `ctx context.Context, path string, opts *FileOptions` | `error`，删除文件或目录。 |
| `sb.Files.WatchDirStream` | `ctx context.Context, path string, opts *WatchStreamOptions` | `(*WatchStream, error)`，收到服务的监听确认后返回。通过 `Next()` 接收推送事件，用 `Close()` 释放流。 |
| `sb.Files.WatchDir` | `ctx context.Context, path string, opts *WatchOptions` | `(*WatchHandle, error)`，开始监听目录。 |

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
| 打开的文件，以 `multipart` 上传 | 整批共用一个请求。含 `io.Reader` 时没有客户端总时限。 |

`WatchOptions` 有 `Recursive bool`（envd ≥ 0.1.4）、`IncludeEntry bool`（≥ 0.6.3）和 `AllowNetworkMounts bool`（≥ 0.6.4）。版本门槛在启用该项时生效，实例 envd 不支持时返回 `*sandbox.EnvdVersionError`。

### 健康检查、端口和文件链接

| 方法 | 入参 | 返回值 |
| --- | --- | --- |
| `sb.IsRunning` | `ctx` | `(bool, error)`。实例内 envd 健康检查成功为 `true`，网关返回 502 为 `false`；认证失败或请求超时返回错误。 |
| `sb.GetHost` | `port int` | `(string, error)`，业务端口的主机名。需要已确认的实例端口域名。 |
| `sb.DownloadURL` | `path string, opts *FileURLOptions` | `(string, error)`，文件下载 URL。 |
| `sb.UploadURL` | `path string, opts *FileURLOptions` | `(string, error)`，文件上传 URL。 |

访问受保护实例时，外部程序使用签名 URL 还要在请求头 `X-Access-Token` 中传实例令牌；使用 `sb.Files` 时 SDK 自动填写。`FileURLOptions.SignatureExpirationSeconds` 是签名有效秒数，`User` 指定实例内用户。连接信息不足时返回 `sandbox.ErrDataUnavailable`。

### 调用和返回示例

下面的值来自一次杭州实例调用。`dir` 是该次使用的临时目录，`file := dir + "/payload"`。示例用 `<test-dir>` 和 `<instance>` 代替临时目录名和实例 ID。表中写 `nil` 的方法只返回 `error`。

| 调用 | 实际返回或读取的字段 |
| --- | --- |
| `sb.IsRunning(ctx)` | `true, nil` |
| `sb.GetHost(8080)` | `"8080-<instance>.cn-hangzhou.e2b.fc.aliyuncs.com", nil` |
| `sb.Commands.Run(ctx, "printf go-stdout; printf go-stderr >&2; exit 7", nil)` | `Stdout="go-stdout"`，`Stderr="go-stderr"`，`ExitCode=7`，`*Error="exit status 7"`。错误类型为 `*sandbox.CommandExitError`。 |
| `h, err := sb.Commands.Start(ctx, "cat", &sandbox.CommandOptions{Stdin: sandbox.Ptr(true)})` | `h.PID == 559`，`err == nil`。下面四次命令调用使用这个 PID。 |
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
| `watch, err := sb.Files.WatchDirStream(ctx, dir, opts)` | 返回 `*sandbox.WatchStream`。创建文件 `push` 后 `watch.Next()` 返回 `Name="push"`、`Type="create"`、`Entry=nil`；`watch.Close()` 返回 `nil`。 |
| `w, err := sb.Files.WatchDir(ctx, dir, nil)` | 返回 `*sandbox.WatchHandle`。写文件后调用 `w.GetNewEvents(ctx)`，其中一项为 `Name="payload"`、`Type="write"`、`Entry=nil`。`w.Stop(ctx)` 返回 `nil`。 |
| `sb.Files.Write(ctx, file, bytes.NewReader([]byte{'G', 'o', 0, 255, '\r', '\n'}), nil)` | `Name="payload"`、`Path="/tmp/<test-dir>/payload"`、`*Type="file"`。 |
| `sb.Files.WriteFiles(ctx, []sandbox.WriteEntry{{Path: dir+"/a", Data: strings.NewReader("a")}, {Path: dir+"/b", Data: strings.NewReader("b")}}, nil)` | 返回两个 `WriteInfo`。`Name` 依次为 `"a"`、`"b"`，`Path` 为 `dir+"/a"`、`dir+"/b"`，`*Type` 均为 `"file"`。 |
| `sb.Files.Read(ctx, dir+"/a", nil)` | `"a", nil` |
| `sb.Files.ReadBytes(ctx, file, nil)` | `[]byte{0x47, 0x6f, 0x00, 0xff, 0x0d, 0x0a}, nil` |
| `r, err := sb.Files.ReadStream(ctx, file, &sandbox.ReadOptions{Gzip: true})` | `io.ReadAll(r)` 读出 `[]byte{0x47, 0x6f, 0x00, 0xff, 0x0d, 0x0a}`。 |
| `sb.Files.GetInfo(ctx, file, nil)` | `Name="payload"`、`Size=6`、`Mode=420`（八进制 `0644`）、`Permissions="-rw-r--r--"`、`Owner="user"`、`Group="user"`、`ModifiedTime=2026-12-08T09:08:36.841652327Z`、`SymlinkTarget=nil`。 |
| `sb.Files.Exists(ctx, file, nil)` | `true, nil` |
| `sb.Files.List(ctx, dir, nil)` | 本次三个 `EntryInfo` 的名称和字节数依次为 `("a", 1)`、`("b", 1)`、`("payload", 6)`。 |
| `sb.DownloadURL(file, nil)` | 返回签名 URL。该次 GET 携带实例令牌后下载的内容为 `47 6f 00 ff 0d 0a`（十六进制）。 |
| `sb.UploadURL(dir+"/signed", nil)` | 返回签名 URL。该次 multipart POST 后，从 `dir+"/signed"` 读回 `47 6f 00 ff 0d 0a`（十六进制）。 |
| `sb.Files.Rename(ctx, file, dir+"/moved", nil)` | `Name="moved"`、`Path="/tmp/<test-dir>/moved"`、`Size=6`。 |
| `sb.Files.Remove(ctx, dir+"/moved", nil)` | `nil`。随后 `sb.Files.Exists(ctx, dir+"/moved", nil)` 返回 `false, nil`。 |

## 数据对象、分页与本地辅助方法

### CommandHandle

`Commands.Start`、`Commands.Connect`、`PTY.Create`、`PTY.Connect` 返回 `*sandbox.CommandHandle`。

| 方法或字段 | 返回值和用途 |
| --- | --- |
| `h.PID` | `uint32`，实例内的进程 ID。 |
| `h.Wait(ctx)` | `(CommandResult, error)`，读取输出直到进程退出。 |
| `h.Disconnect()` | `error`，释放本地输出连接。远端进程可以继续运行。 |
| `h.Kill(ctx)` | `(bool, error)`，终止这个 PID。 |
| `h.SendStdin(ctx, data)`、`h.CloseStdin(ctx)` | `error`，写入 `string` 或 `[]byte`，或关闭命令标准输入。终端句柄调用这两项返回错误，向终端写入使用 `sb.PTY.SendStdin`。 |

`ConnectOptions` 的 `Timeout` 和 `RequestTimeout` 与 `CommandOptions` 含义相同。`Output` 的类型为 `sandbox.ProcessOutput`，`Output.Stdout`、`Output.Stderr` 和 `Output.PTY` 都接受 `io.Writer`。创建或连接时传入的 `ctx` 需要在整个输出连接期间保持有效，取消该 `ctx` 会停止接收输出，需要结束进程时调用 `Kill`。通过 `Config.HTTPClient` 自行设置 `Transport` 时，该传输也用于命令流。默认配置为长连接使用 HTTP/1.1，使输出打开时可同时发送输入或查询 PID。

### WatchHandle

`Files.WatchDir` 返回 `*sandbox.WatchHandle`，用于轮询目录事件。

| 方法 | 返回值 |
| --- | --- |
| `watch.GetNewEvents(ctx)` | `([]FilesystemEvent, error)`。每项有 `Name string`、`Type string` 和 `Entry *EntryInfo`。事件类型为 `create`、`write`、`remove`、`rename`、`chmod`。 |
| `watch.Stop(ctx)` | `error`，释放实例内的监听器。 |

### WatchStream

`Files.WatchDirStream` 返回 `*sandbox.WatchStream`，用于持续推送。`WatchStreamOptions.WatchOptions` 接受与 `WatchDir` 相同的筛选条件，`Timeout`、`RequestTimeout` 默认 60 秒。

| 方法 | 返回值 |
| --- | --- |
| `watch.Next()` | `(FilesystemEvent, error)`，阻塞等待下一个事件；流结束返回 `io.EOF`。 |
| `watch.Close()` | `error`，释放流。 |

### FileStreamReader

`Files.ReadStream` 返回 `io.ReadCloser`。读取完成后调用 `Close()` 释放连接。`ctx` 的期限限制整个下载，`ReadOptions.StreamIdleTimeout` 限制等待响应头和每次读取的时间。

### Pager

资源的 `Pages(req)` 返回 `(*sandbox.Pager[T], error)`，按构造时的筛选条件顺序读页。

| 方法 | 返回值 |
| --- | --- |
| `pager.NextPage(ctx)` | `(*T, error)`。读完最后一页后返回 `io.EOF`。读取失败保留游标。分页契约错误返回该页和 `*sandbox.PaginationError`（`Action`、`Reason`、`LastResult`）。 |

空页也可能带下一页游标，不能把空页当成全部为空。Team 和 API Key 最多可查询 10000 页；达到上限仍有未读记录时返回 `*sandbox.PaginationError`。

### TemplateBuildConfig

`sandbox.FromImage(image, auth...)` 从镜像开始编写本地构建配方，返回 `(TemplateBuildConfig, error)`。私有仓库传入一个 `CreateTemplateRegistryAuthConfig`，`UserName` 和 `Password` 都须非空，原样传递。各方法在配置的副本上追加一步并返回 `(TemplateBuildConfig, error)`，不修改原配置。

| 方法 | 入参 | 说明 |
| --- | --- | --- |
| `FromImage` | `image string, auth ...CreateTemplateRegistryAuthConfig` | 起始镜像。至多一个凭据。 |
| `RunCmd` | `command string, user ...string` | 追加一个 RUN 步。可选一个用户名或 UID，不能含冒号。 |
| `RunCmds` | `commands []string, user ...string` | 用 `" && "` 连接多条命令为一个 RUN 步。 |
| `SetWorkdir` | `path string` | 追加 WORKDIR 步。 |
| `SetUser` | `user string` | 追加 USER 步。用 `name:name` 或 `uid:gid` 指定组。 |
| `SetEnvs` | `values map[string]string` | 追加 ENV 步。键须符合环境变量名规则，值不能含换行或 NUL。空映射不追加。 |
| `SetStartCmd` | `start, ready string` | 同时设置启动命令和就绪检查命令。 |
| `SetReadyCmd` | `ready string` | 设置就绪检查命令。 |

命令和文本须非空且不含 NUL；启动和就绪命令不超过 16 KiB。得到的 `TemplateBuildConfig` 传给 `Template.Create` 的 `BuildConfig`。

```go
cfg, err := sandbox.FromImage("registry.cn-hangzhou.aliyuncs.com/team/image:tag")
if err != nil { return err }
cfg, err = cfg.RunCmd("pip install requests")
if err != nil { return err }
cfg, err = cfg.SetStartCmd("python -m http.server 8080", "curl -fsS localhost:8080")
if err != nil { return err }
```

### 从本地路径或 Base64 取得内容

`Files.Write` 的字符串参数表示文件正文。上传本地文件时，用 `os.Open` 得到流，传给 `Files.Write` 并在上传结束后关闭。已知内容是标准 Base64 时可用 `sandbox.DecodeBase64` 得到原始字节，再传给 `Files.Write`。此函数要求正确的填充，拒绝空白和换行。

```go
content, err := sandbox.DecodeBase64("aGVsbG8K")
if err != nil { return err }
_, err = sb.Files.Write(ctx, "/tmp/hello.txt", content, nil)
return err
```
