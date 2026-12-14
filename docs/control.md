# 控制方法、参数与返回值

## 按任务查找方法

方法都接受 `context.Context` 和一个请求结构。模块导入名为 `sandbox`。示例中的 ID、镜像地址 image、OSS 域名 ossEndpoint、存储桶 bucketName 和角色 roleARN 请替换为自己的值。

域名、资源组变更、指标和资源用量使用所在地域的 Sandbox/2026-08-20 接口。

| 入口 | 用途 | 方法 |
| --- | --- | --- |
| `client.Sandbox` | 运行实例 | [Create](#sandboxcreate), [List](#sandboxlist), [GetInfo](#sandboxgetinfo), [Update](#sandboxupdate), [Pause](#sandboxpause), [Connect](#sandboxconnect), [Kill](#sandboxkill), [AllocateL4Endpoint](#sandboxallocatel4endpoint) |
| `client.Template` | 模板 | [Create](#templatecreate), [List](#templatelist), [GetInfo](#templategetinfo), [Update](#templateupdate), [Delete](#templatedelete) |
| `client.Team` | 团队 | [Create](#teamcreate), [List](#teamlist), [GetInfo](#teamgetinfo), [Update](#teamupdate), [Delete](#teamdelete) |
| `client.APIKey` | 团队凭据 | [Create](#apikeycreate), [List](#apikeylist), [GetInfo](#apikeygetinfo), [Update](#apikeyupdate), [Reset](#apikeyreset), [Delete](#apikeydelete) |
| `client.Quota` | 团队配额 | [List](#quotalist), [GetInfo](#quotagetinfo), [Update](#quotaupdate), [Delete](#quotadelete) |
| `client.Volume` | 挂载卷 | [Create](#volumecreate), [List](#volumelist), [GetInfo](#volumegetinfo), [Update](#volumeupdate), [Delete](#volumedelete) |
| `client.Snapshot` | 实例快照 | [Create](#snapshotcreate), [List](#snapshotlist), [GetInfo](#snapshotgetinfo), [Delete](#snapshotdelete) |
| `client.CustomDomain` | 自定义域名 | [Create](#customdomaincreate), [List](#customdomainlist), [GetInfo](#customdomaingetinfo), [Update](#customdomainupdate), [Delete](#customdomaindelete) |
| `client.ResourceGroup` | 移动团队资源组 | [Change](#resourcegroupchange) |
| `client.Metrics` | 监控指标 | [GetInfo](#metricsgetinfo) |
| `client.ResourceUsage` | 资源用量 | [GetInfo](#resourceusagegetinfo) |

## 如何调用资源方法

可选标量用 `sandbox.Ptr(value)`。字段类型为 `sandbox.Optional[T]` 时，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。切片和映射的零值表示省略，空切片或空映射表示显式传空。

`page, err := resource.List(ctx, req)` 返回首页。继续读取请调用 `page.NextPage(ctx)`，读完后返回 `io.EOF`。空页也可能带下一页游标。每一页可用 context 设置期限。从 `client.WithAPIHeaders(headers)` 返回的客户端调用 `List`，设置的请求头适用于每一页。用 `page.NextPage(ctx, overrides)` 覆盖本页的同名请求头，其他请求头继续发送。再调用 `NextPage(ctx)` 时沿用该客户端的设置。

调用失败时检查返回的 error。每个结果对象的 `ResponseMetadata` 包含 `StatusCode int`、`RequestID string`、`Headers http.Header` 和 `EnvelopeFields map[string]any`。服务返回的其他允许字段保存在 `ExtraFields map[string]any`。表中的嵌套字段以父对象有值为前提，`[]` 表示列表中的一项。

Team、ApiKey、Template、Sandbox、Volume 和 Snapshot 列表都可以用 `MaxResults` 指定每页条数，用 `NextToken` 续读。手动续读时保留原来的地域、Team、筛选条件和每页条数，原样传回上一页的非空游标。不要解析游标或在不同接口之间复用。CustomDomain 另支持按页码和每页条数查询。

### 读取请求 ID 和公共响应信息

创建或连接实例后读 `sb.Result.ResponseMetadata`。其他成功响应读 `result.ResponseMetadata`，列表首页和续页读 `page.ResponseMetadata`。每次成功响应的 `StatusCode`、`RequestID` 都对应这次 HTTP 请求。

```go
var apiErr *sandbox.APIError
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.RequestID)
}
```

服务返回的业务码可从 `apiErr.Code` 读取字符串形式。从 `apiErr.RawCode` 可区分 JSON 字符串（`string`）和数字（`json.Number`）。服务省略业务码时这两个字段分别为 `""` 和 `nil`。HTTP 状态码单独从 `apiErr.StatusCode` 读取。

服务已响应但缺少必须字段时，`*sandbox.ContractError` 提供有问题的 `Field` 和收到的 `RequestID`。在发送前发现输入错误时没有云端请求 ID。实例内命令、文件和终端的错误使用相应的数据接口。[实例方法](data-examples.md)

## Sandbox

### Sandbox.Create

**入参**

TemplateID、TemplateName、SnapshotID、SnapshotName 必须选一项。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `ClientToken` | `*string` | 非必填 | 最少字符 `1` |
| `TemplateID` | `*string` | 非必填 | 按模板 ID 创建 |
| `TemplateName` | `*string` | 非必填 | 按 Team 内的模板名创建 |
| `SnapshotID` | `*string` | 非必填 | 按快照 ID 创建，格式为 UUID |
| `SnapshotName` | `*string` | 非必填 | 按快照名称创建，格式为 TeamName/name[:tag] |
| `Timeout` | `*int32` | 非必填 | 总时长（秒）。省略或传 0 时使用地域默认值，1 至 59 按 60 秒计算。≥ `0`，≤ `604800`，格式 `int32` |
| `OnTimeout` | `*string` | 非必填 | 到期动作。可取 kill、pause、pause_filesystem |
| `AutoResume` | `*bool` | 非必填 | 是否在访问实例时自动恢复。使用 pause_filesystem 时不能为 true |
| `IdleTimeout` | `*int64` | 非必填 | 空闲时长（秒），须小于实际总时长。≥ `1`，格式 `int64` |
| `PausedRetention` | `*int64` | 非必填 | 暂停后的保留秒数。格式 `int64` |
| `Metadata` | `map[string]string` | 非必填 | 自定义键值，不能使用平台保留键 |
| `EnvVars` | `map[string]string` | 非必填 | — |
| `ResourceTags` | `[]ResourceTag` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `string` | 必填 | 标签键 |
| `ResourceTags[].TagValue` | `string` | 必填 | 标签值 |
| `Network` | `*SandboxNetworkCreate` | 非必填 | 实例网络设置 |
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
| `IAM` | `*SandboxIdentity` | 非必填 | — |
| `IAM.ManagedIdentity` | `*ManagedIdentity` | 非必填 | 托管身份配置 |
| `IAM.ManagedIdentity.Name` | `string` | 必填 | 名称 |
| `IAM.ManagedIdentity.SessionPolicy` | `map[string]any` | 非必填 | 会话权限策略 |
| `IAM.ManagedIdentity.RoleDomains` | `[]string` | 非必填 | 允许使用的角色域名 |
| `IAM.ManagedIdentity.FailStrategy` | `*string` | 非必填 | 身份准备失败时的处理方式 |
| `IAM.ManagedIdentity.OAuth` | `*OAuthConfiguration` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.M2m` | `[]OAuthProvider` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.M2m[].Provider` | `string` | 必填 | — |
| `IAM.ManagedIdentity.OAuth.M2m[].Scopes` | `[]string` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.M2m[].CredentialRef` | `*string` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.M2m[].CustomParameters` | `map[string]any` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.UserFederation` | `[]OAuthProvider` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.UserFederation[].Provider` | `string` | 必填 | — |
| `IAM.ManagedIdentity.OAuth.UserFederation[].Scopes` | `[]string` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.UserFederation[].CredentialRef` | `*string` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.UserFederation[].CustomParameters` | `map[string]any` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.UserAssertionRef` | `*string` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.UserID` | `*string` | 非必填 | 团队所属用户 ID |
| `IAM.ManagedIdentity.OAuth.AuthorizationState` | `*string` | 非必填 | — |
| `IAM.ManagedIdentity.OAuth.CallbackURL` | `*string` | 非必填 | — |
| `IngressVPCConfig` | `*VPCConfig` | 非必填 | — |
| `IngressVPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `IngressVPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `IngressVPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `EgressVPCConfig` | `*VPCConfig` | 非必填 | 实例的出站 VPC 配置 |
| `EgressVPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `EgressVPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `EgressVPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `VolumeMounts` | `[]SandboxVolumeMount` | 非必填 | 服务返回的卷挂载列表 |
| `VolumeMounts[].Name` | `string` | 必填 | 名称 |
| `VolumeMounts[].Path` | `string` | 必填 | 挂载位置的绝对路径 |
| `SandboxID` | `*string` | 非必填 | 自定义实例 ID。最少字符 `1` |
| `LayerTemplateMounts` | `[]LayerTemplateMount` | 非必填 | — |
| `LayerTemplateMounts[].MountDir` | `string` | 必填 | — |
| `LayerTemplateMounts[].LayerTemplates` | `[]LayerTemplateRef` | 必填 | — |
| `LayerTemplateMounts[].LayerTemplates[].LayerTemplateID` | `string` | 必填 | — |
| `Connection` | `*DataConnection` | 非必填 | 实例连接选项。URL、DirectURL、Version、RequestTimeout、APIHeaders、Proxy 和 Logger 均可单独指定 |

**出参**

返回 `*sandbox.Sandbox`。用 `sb.SandboxID` 读取实例 ID，`sb.TeamID` 读取 Team ID，`sb.Result` 读取本次调用的结果。连接就绪后，可使用 `sb.Commands`、`sb.Files` 和 `sb.PTY`。下表列出 `sb.Result` 的字段。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Sandbox` | `SandboxConnectionInfo` | 必返 | 实例及其连接信息 |
| `Sandbox.SandboxID` | `string` | 必返 | 实例 ID |
| `Sandbox.TeamID` | `*string` | 必返 | Team ID |
| `Sandbox.State` | `*string` | 必返 | 实例状态 |
| `Sandbox.PauseMode` | `*string` | 可缺 | 最近一次暂停保存的内容 |
| `Sandbox.CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Sandbox.UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Sandbox.StartedAt` | `*string` | 可缺 | 启动时间 |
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
| `Sandbox.Network.Rules` | `Optional[map[string][]map[string]any]` | 可缺 | 以目标主机为键的规则列表 |
| `Sandbox.ResourceTags` | `[]ResourceTagInfo` | 可缺 | 资源标签 |
| `Sandbox.ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Sandbox.ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Sandbox.TemplateID` | `*string` | 可缺 | 模板 ID |
| `Sandbox.TemplateName` | `*string` | 可缺 | 模板名称 |
| `Sandbox.SnapshotID` | `*string` | 可缺 | 快照 ID |
| `Sandbox.EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Sandbox.Timeout` | `*int64` | 可缺 | 实例运行时限（秒） |
| `Sandbox.OnTimeout` | `*string` | 必返 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `Sandbox.AutoResume` | `*bool` | 必返 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `Sandbox.IdleTimeout` | `*int64` | 可缺 | 空闲时限（秒） |
| `Sandbox.PausedRetention` | `*int64` | 可缺 | 暂停保留时长（秒） |
| `Sandbox.Domain` | `*string` | 必返 | 实例端口的基础域名 |
| `Sandbox.AccessToken` | `*string` | 必返 | 访问实例 envd 的令牌 |
| `Sandbox.TrafficAccessToken` | `*string` | 可缺 | 访问受保护业务端口的令牌 |
| `Sandbox.Alias` | `Optional[string]` | 可缺 | 模板别名 |
| `Sandbox.ClientID` | `Optional[string]` | 可缺 | 客户端 ID |
| `Sandbox.EnvdVersion` | `Optional[string]` | 可缺 | 实例服务的 envd 版本 |
| `Sandbox.AccountID` | `Optional[string]` | 可缺 | 云账号 ID |
| `Sandbox.UserID` | `Optional[string]` | 可缺 | 团队所属用户 ID |
| `Sandbox.MemoryMB` | `Optional[int]` | 可缺 | 实例网关的原始 `memoryMB` 值。分配的规格请读 `MemorySize` |
| `Sandbox.DiskSizeMB` | `Optional[int]` | 可缺 | 实例网关的原始 `diskSizeMB` 值。分配的规格请读 `DiskSize` |
| `Sandbox.SandboxIdleTimeoutInSeconds` | `Optional[int]` | 可缺 | 实例空闲超时（秒） |
| `Sandbox.Secure` | `Optional[bool]` | 可缺 | 实例是否启用安全模式 |
| `Sandbox.VolumeMounts` | `[]SandboxVolumeMountInfo` | 可缺 | 服务返回的卷挂载列表 |
| `Sandbox.VolumeMounts[].Name` | `string` | 必返 | 名称 |
| `Sandbox.VolumeMounts[].Path` | `string` | 必返 | 挂载位置的绝对路径 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID,
    TemplateID: sandbox.Ptr(templateID),
    Timeout: sandbox.Ptr(int32(120)),
})
if err != nil { return err }
fmt.Println(sb.SandboxID)
fmt.Println(sb.Result.ResponseMetadata.StatusCode, sb.Result.ResponseMetadata.RequestID)
```

### Sandbox.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null`，最少字符 `1` |
| `TemplateID` | `*string` | 非必填 | 最少字符 `1` |
| `MaxResults` | `*int` | 非必填 | 服务默认 `20`，≥ `1`，≤ `100` |
| `State` | `[]string` | 非必填 | 按状态筛选。省略时包括仍可见的 `terminated` 记录 |
| `ResourceTags` | `[]ResourceTag` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `string` | 必填 | 标签键 |
| `ResourceTags[].TagValue` | `string` | 必填 | 标签值 |
| `TemplateName` | `*string` | 非必填 | 当前 Team 的完整模板名称，区分大小写。与 TemplateID 互斥 |

SDK 在当前 Team 遍历模板列表，按完整名称匹配一个普通模板，再向实例列表提交真实模板 ID。需要读取模板和实例列表的权限。没有匹配模板或匹配到多个不同 ID 时返回查找错误。分页期间沿用首次确定的 ID。

**出参**

返回 `*sandbox.SandboxPage`。`page.Query` 保留调用者传入的参数，每页都有独立副本。可从 `page.Query.TemplateName` 和 `page.Query.MaxResults` 读取名称与请求页大小。`page.MaxResults` 表示本页结果携带的值。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Sandboxes` | `[]SandboxInfo` | 必返 | 本页条目列表，可以为空 |
| `Sandboxes[].SandboxID` | `*string` | 必返 | 实例 ID |
| `Sandboxes[].TeamID` | `*string` | 必返 | Team ID |
| `Sandboxes[].State` | `*string` | 必返 | 实例状态 |
| `Sandboxes[].PauseMode` | `*string` | 可缺 | 最近一次暂停保存的内容 |
| `Sandboxes[].CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Sandboxes[].UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Sandboxes[].StartedAt` | `*string` | 可缺 | 启动时间 |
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
| `Sandboxes[].Network.Rules` | `Optional[map[string][]map[string]any]` | 可缺 | 以目标主机为键的规则列表 |
| `Sandboxes[].ResourceTags` | `[]ResourceTagInfo` | 可缺 | 资源标签 |
| `Sandboxes[].ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Sandboxes[].ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Sandboxes[].TemplateID` | `*string` | 可缺 | 模板 ID |
| `Sandboxes[].TemplateName` | `*string` | 可缺 | 模板名称 |
| `Sandboxes[].SnapshotID` | `*string` | 可缺 | 快照 ID |
| `Sandboxes[].EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Sandboxes[].Timeout` | `*int64` | 可缺 | 实例运行时限（秒） |
| `Sandboxes[].OnTimeout` | `*string` | 必返 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `Sandboxes[].AutoResume` | `*bool` | 必返 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `Sandboxes[].IdleTimeout` | `*int64` | 可缺 | 空闲时限（秒） |
| `Sandboxes[].PausedRetention` | `*int64` | 可缺 | 暂停保留时长（秒） |
| `Sandboxes[].Alias` | `Optional[string]` | 可缺 | 模板别名 |
| `Sandboxes[].ClientID` | `Optional[string]` | 可缺 | 客户端 ID |
| `Sandboxes[].EnvdVersion` | `Optional[string]` | 可缺 | 实例服务的 envd 版本 |
| `Sandboxes[].AccountID` | `Optional[string]` | 可缺 | 云账号 ID |
| `Sandboxes[].UserID` | `Optional[string]` | 可缺 | 团队所属用户 ID |
| `Sandboxes[].MemoryMB` | `Optional[int]` | 可缺 | 实例网关的原始 `memoryMB` 值。分配的规格请读 `MemorySize` |
| `Sandboxes[].DiskSizeMB` | `Optional[int]` | 可缺 | 实例网关的原始 `diskSizeMB` 值。分配的规格请读 `DiskSize` |
| `Sandboxes[].SandboxIdleTimeoutInSeconds` | `Optional[int]` | 可缺 | 实例空闲超时（秒） |
| `Sandboxes[].Secure` | `Optional[bool]` | 可缺 | 实例是否启用安全模式 |
| `Sandboxes[].VolumeMounts` | `[]SandboxVolumeMountInfo` | 可缺 | 服务返回的卷挂载列表 |
| `Sandboxes[].VolumeMounts[].Name` | `string` | 必返 | 名称 |
| `Sandboxes[].VolumeMounts[].Path` | `string` | 必返 | 挂载位置的绝对路径 |
| `Sandboxes[].EnvdAccessToken` | `Optional[string]` | 可缺 | 访问实例 envd 的令牌 |
| `MaxResults` | `*int32` | 必返 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.Sandbox.List(ctx, sandbox.ListSandboxesRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(10),
})
if err != nil { return err }
fmt.Println(len(page.Sandboxes))
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID)
```

### Sandbox.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 最少字符 `1` |

**出参**

返回 `*sandbox.SandboxInfo`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `SandboxID` | `*string` | 必返 | 实例 ID |
| `TeamID` | `*string` | 必返 | Team ID |
| `State` | `*string` | 必返 | 实例状态 |
| `PauseMode` | `*string` | 可缺 | 最近一次暂停保存的内容 |
| `CreatedAt` | `*string` | 可缺 | 创建时间 |
| `UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `StartedAt` | `*string` | 可缺 | 启动时间 |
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
| `Network.Rules` | `Optional[map[string][]map[string]any]` | 可缺 | 以目标主机为键的规则列表 |
| `ResourceTags` | `[]ResourceTagInfo` | 可缺 | 资源标签 |
| `ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `TemplateID` | `*string` | 可缺 | 模板 ID |
| `TemplateName` | `*string` | 可缺 | 模板名称 |
| `SnapshotID` | `*string` | 可缺 | 快照 ID |
| `EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Timeout` | `*int64` | 可缺 | 实例运行时限（秒） |
| `OnTimeout` | `*string` | 必返 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `AutoResume` | `*bool` | 必返 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `IdleTimeout` | `*int64` | 可缺 | 空闲时限（秒） |
| `PausedRetention` | `*int64` | 可缺 | 暂停保留时长（秒） |
| `Alias` | `Optional[string]` | 可缺 | 模板别名 |
| `ClientID` | `Optional[string]` | 可缺 | 客户端 ID |
| `EnvdVersion` | `Optional[string]` | 可缺 | 实例服务的 envd 版本 |
| `AccountID` | `Optional[string]` | 可缺 | 云账号 ID |
| `UserID` | `Optional[string]` | 可缺 | 团队所属用户 ID |
| `MemoryMB` | `Optional[int]` | 可缺 | 实例网关的原始 `memoryMB` 值。分配的规格请读 `MemorySize` |
| `DiskSizeMB` | `Optional[int]` | 可缺 | 实例网关的原始 `diskSizeMB` 值。分配的规格请读 `DiskSize` |
| `SandboxIdleTimeoutInSeconds` | `Optional[int]` | 可缺 | 实例空闲超时（秒） |
| `Secure` | `Optional[bool]` | 可缺 | 实例是否启用安全模式 |
| `VolumeMounts` | `[]SandboxVolumeMountInfo` | 可缺 | 服务返回的卷挂载列表 |
| `VolumeMounts[].Name` | `string` | 必返 | 名称 |
| `VolumeMounts[].Path` | `string` | 必返 | 挂载位置的绝对路径 |
| `EnvdAccessToken` | `Optional[string]` | 可缺 | 访问实例 envd 的令牌 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
})
if err != nil { return err }
if result.State != nil { fmt.Println(*result.State) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Sandbox.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 该团队中正在运行、创建来源明确为 `pop` 的实例 ID。可见且非终态的实例若来源为 `e2b`、缺失或未知，服务返回 403。实例代际和 SDK 版本都不能确定创建来源。最少字符 `1` |
| `Timeout` | `*int` | 非必填 | 总时长（秒）。1 至 59 按 60 秒计算。≥ `1`，≤ `604740` |
| `IdleTimeout` | `Optional[int64]` | 非必填 | 空闲时长（秒），须小于实际总时长。null 取消空闲超时。≥ `1`，格式 `int64` |
| `Network` | `*SandboxNetworkUpdate` | 非必填 | 完整的新网络规则 |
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
| `VolumeMounts` | `[]SandboxVolumeMount` | 非必填 | 完整挂载列表，原有项顺序不变，新卷加在末尾。最少项 `1`，最多项 `50`，元素唯一 |
| `VolumeMounts[].Name` | `string` | 必填 | 名称 |
| `VolumeMounts[].Path` | `string` | 必填 | 挂载位置的绝对路径 |

**出参**

返回 `*sandbox.SandboxInfo`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `SandboxID` | `*string` | 必返 | 实例 ID |
| `TeamID` | `*string` | 必返 | Team ID |
| `State` | `*string` | 必返 | 实例状态 |
| `PauseMode` | `*string` | 可缺 | 最近一次暂停保存的内容 |
| `CreatedAt` | `*string` | 可缺 | 创建时间 |
| `UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `StartedAt` | `*string` | 可缺 | 启动时间 |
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
| `Network.Rules` | `Optional[map[string][]map[string]any]` | 可缺 | 以目标主机为键的规则列表 |
| `ResourceTags` | `[]ResourceTagInfo` | 可缺 | 资源标签 |
| `ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `TemplateID` | `*string` | 可缺 | 模板 ID |
| `TemplateName` | `*string` | 可缺 | 模板名称 |
| `SnapshotID` | `*string` | 可缺 | 快照 ID |
| `EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Timeout` | `*int64` | 可缺 | 实例运行时限（秒） |
| `OnTimeout` | `*string` | 必返 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `AutoResume` | `*bool` | 必返 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `IdleTimeout` | `*int64` | 可缺 | 空闲时限（秒） |
| `PausedRetention` | `*int64` | 可缺 | 暂停保留时长（秒） |
| `Alias` | `Optional[string]` | 可缺 | 模板别名 |
| `ClientID` | `Optional[string]` | 可缺 | 客户端 ID |
| `EnvdVersion` | `Optional[string]` | 可缺 | 实例服务的 envd 版本 |
| `AccountID` | `Optional[string]` | 可缺 | 云账号 ID |
| `UserID` | `Optional[string]` | 可缺 | 团队所属用户 ID |
| `MemoryMB` | `Optional[int]` | 可缺 | 实例网关的原始 `memoryMB` 值。分配的规格请读 `MemorySize` |
| `DiskSizeMB` | `Optional[int]` | 可缺 | 实例网关的原始 `diskSizeMB` 值。分配的规格请读 `DiskSize` |
| `SandboxIdleTimeoutInSeconds` | `Optional[int]` | 可缺 | 实例空闲超时（秒） |
| `Secure` | `Optional[bool]` | 可缺 | 实例是否启用安全模式 |
| `VolumeMounts` | `[]SandboxVolumeMountInfo` | 可缺 | 服务返回的卷挂载列表 |
| `VolumeMounts[].Name` | `string` | 必返 | 名称 |
| `VolumeMounts[].Path` | `string` | 必返 | 挂载位置的绝对路径 |
| `EnvdAccessToken` | `Optional[string]` | 可缺 | 访问实例 envd 的令牌 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Sandbox.Update(ctx, sandbox.UpdateSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    Timeout: sandbox.Ptr(180),
    IdleTimeout: sandbox.Null[int64](),
})
if err != nil { return err }
if result.State != nil { fmt.Println(*result.State) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Sandbox.Pause

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 最少字符 `1` |
| `Memory` | `*bool` | 非必填 | 支持的模板可传 false，仅保存文件系统。服务默认 `true` |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Sandbox.Pause(ctx, sandbox.PauseSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    Memory: sandbox.Ptr(false),
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Sandbox.Connect

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 最少字符 `1` |
| `Timeout` | `*int` | 非必填 | 运行秒数，仅延长剩余运行时间。服务默认 `300`，≥ `1`，≤ `604740` |
| `Memory` | `*bool` | 非必填 | 从仅保留文件系统的暂停状态恢复时传 false。服务默认 `true` |
| `Connection` | `*DataConnection` | 非必填 | 实例连接选项。URL、DirectURL、Version、RequestTimeout、APIHeaders、Proxy 和 Logger 均可单独指定 |
| `Retries` | `*int` | 非必填 | 同一实例连接的 429 重试次数，要求有效 Retry-After 且在截止时间内。默认 0 |

**出参**

返回 `*sandbox.Sandbox`。用 `sb.SandboxID` 读取实例 ID，`sb.TeamID` 读取 Team ID，`sb.Result` 读取本次调用的结果。连接就绪后，可使用 `sb.Commands`、`sb.Files` 和 `sb.PTY`。下表列出 `sb.Result` 的字段。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Sandbox` | `SandboxConnectionInfo` | 必返 | 实例及其连接信息 |
| `Sandbox.SandboxID` | `string` | 必返 | 实例 ID |
| `Sandbox.TeamID` | `*string` | 必返 | Team ID |
| `Sandbox.State` | `*string` | 必返 | 实例状态 |
| `Sandbox.PauseMode` | `*string` | 可缺 | 最近一次暂停保存的内容 |
| `Sandbox.CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Sandbox.UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Sandbox.StartedAt` | `*string` | 可缺 | 启动时间 |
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
| `Sandbox.Network.Rules` | `Optional[map[string][]map[string]any]` | 可缺 | 以目标主机为键的规则列表 |
| `Sandbox.ResourceTags` | `[]ResourceTagInfo` | 可缺 | 资源标签 |
| `Sandbox.ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Sandbox.ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Sandbox.TemplateID` | `*string` | 可缺 | 模板 ID |
| `Sandbox.TemplateName` | `*string` | 可缺 | 模板名称 |
| `Sandbox.SnapshotID` | `*string` | 可缺 | 快照 ID |
| `Sandbox.EndAt` | `*string` | 可缺 | 预计到期时间 |
| `Sandbox.Timeout` | `*int64` | 可缺 | 实例运行时限（秒） |
| `Sandbox.OnTimeout` | `*string` | 必返 | 达到超时限制时执行的操作，如 `kill`（终止）或 `pause`（暂停） |
| `Sandbox.AutoResume` | `*bool` | 必返 | 是否允许访问流量自动恢复已完整暂停的实例 |
| `Sandbox.IdleTimeout` | `*int64` | 可缺 | 空闲时限（秒） |
| `Sandbox.PausedRetention` | `*int64` | 可缺 | 暂停保留时长（秒） |
| `Sandbox.Domain` | `*string` | 必返 | 实例端口的基础域名 |
| `Sandbox.AccessToken` | `*string` | 必返 | 访问实例 envd 的令牌 |
| `Sandbox.TrafficAccessToken` | `*string` | 可缺 | 访问受保护业务端口的令牌 |
| `Sandbox.Alias` | `Optional[string]` | 可缺 | 模板别名 |
| `Sandbox.ClientID` | `Optional[string]` | 可缺 | 客户端 ID |
| `Sandbox.EnvdVersion` | `Optional[string]` | 可缺 | 实例服务的 envd 版本 |
| `Sandbox.AccountID` | `Optional[string]` | 可缺 | 云账号 ID |
| `Sandbox.UserID` | `Optional[string]` | 可缺 | 团队所属用户 ID |
| `Sandbox.MemoryMB` | `Optional[int]` | 可缺 | 实例网关的原始 `memoryMB` 值。分配的规格请读 `MemorySize` |
| `Sandbox.DiskSizeMB` | `Optional[int]` | 可缺 | 实例网关的原始 `diskSizeMB` 值。分配的规格请读 `DiskSize` |
| `Sandbox.SandboxIdleTimeoutInSeconds` | `Optional[int]` | 可缺 | 实例空闲超时（秒） |
| `Sandbox.Secure` | `Optional[bool]` | 可缺 | 实例是否启用安全模式 |
| `Sandbox.VolumeMounts` | `[]SandboxVolumeMountInfo` | 可缺 | 服务返回的卷挂载列表 |
| `Sandbox.VolumeMounts[].Name` | `string` | 必返 | 名称 |
| `Sandbox.VolumeMounts[].Path` | `string` | 必返 | 挂载位置的绝对路径 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
sb, err := client.Sandbox.Connect(ctx, sandbox.ConnectSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    Timeout: sandbox.Ptr(180),
    Memory: sandbox.Ptr(false),
})
if err != nil { return err }
fmt.Println(sb.SandboxID)
fmt.Println(sb.Result.ResponseMetadata.StatusCode, sb.Result.ResponseMetadata.RequestID)
```

### Sandbox.Kill

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 最少字符 `1` |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Sandbox.Kill(ctx, sandbox.DeleteSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Sandbox.AllocateL4Endpoint

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 创建时已设置 ingress_vpc_config 的运行中实例 ID。最少字符 `1` |
| `InternalPort` | `int32` | 必填 | 不能映射管理端口 49983。≥ `1`，≤ `65535`，格式 `int32` |
| `Protocol` | `*string` | 非必填 | 仅支持 TCP，大小写均可。服务默认 `tcp` |

**出参**

返回 `*sandbox.L4EndpointInfo`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Host` | `string` | 必返 | 主机地址 |
| `Port` | `int32` | 必返 | 对外分配的端口（1–65535） |
| `InternalPort` | `int32` | 必返 | 实例内的目标端口 |
| `Protocol` | `string` | 必返 | 传输协议，值为 `tcp` |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Sandbox.AllocateL4Endpoint(ctx, sandbox.AllocateSandboxL4EndpointRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    InternalPort: int32(8080),
    Protocol: sandbox.Ptr("tcp"),
})
if err != nil { return err }
fmt.Println(result.Host, result.Port)
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Template

### Template.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `ClientToken` | `*string` | 非必填 | 最少字符 `1` |
| `Name` | `string` | 必填 | 团队内唯一的模板名称。普通模板 最少字符 `1`，Layer 模板 正则 `\S` |
| `RuntimeConfig` | `Optional[TemplateRuntimeConfig]` | 非必填 | 普通模板的 CPU、内存和网络。Layer 模板可省略或传 null |
| `RuntimeConfig.CPU` | `*float32` | 非必填 | vCPU 核数 |
| `RuntimeConfig.MemorySize` | `*int32` | 非必填 | 内存容量（MB） |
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
| `BuildConfig` | `TemplateBuildConfig` | 必填 | 镜像及构建配置。Image 必填，普通模板可使用 FromImage 构造的配方 |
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
| `TemplateType` | `*string` | 普通模板非必填，Layer 模板必填 | 普通模板可省略或传 default，创建 Layer 必须传 layer。Layer 的 BuildConfig 只接受 Image、VPCConfig 和 RegistryConfig |
| `QoS` | `Optional[string]` | 仅适用于 Layer 模板，非必填 | 创建 Layer 时可显式传 sandbox.Null[string]()，普通模板应省略 |

**出参**

返回 `*sandbox.TemplateCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.QoS` | `*string` | 普通模板必返，Layer 模板省略 | 套餐。取值为 economy、default、performance |
| `Template.TemplateID` | `string` | 必返 | 模板 ID |
| `Template.Name` | `*string` | 必返 | 名称 |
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
| `Template.RuntimeConfig.SandboxConfig` | `*PublicTemplateRuntimeConfigInfoSandboxConfig` | 可缺 | 实例配置 |
| `Template.RuntimeConfig.SandboxConfig.Generation` | `*int32` | 可缺 | 实例代际 |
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
| `Template.BuildConfig.ACRInstanceID` | `*string` | 可缺 | ACR 企业版实例 ID |
| `Template.BuildConfig.Copy` | `*PublicTemplateBuildConfigInfoCopy` | 可缺 | 镜像复制目标 |
| `Template.BuildConfig.Copy.Enabled` | `*bool` | 可缺 | 是否启用 |
| `Template.BuildConfig.Copy.Image` | `*string` | 可缺 | 镜像地址 |
| `Template.BuildConfig.Copy.RegistryType` | `*string` | 可缺 | 镜像仓库类型 |
| `Template.BuildConfig.Copy.ACRInstanceID` | `*string` | 可缺 | ACR 企业版实例 ID |
| `Template.BuildConfig.EnvdInject` | `*PublicTemplateBuildConfigInfoEnvdInject` | 可缺 | envd 注入设置 |
| `Template.BuildConfig.EnvdInject.Enabled` | `*bool` | 可缺 | 是否启用 |
| `Template.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Template.Status` | `*PublicTemplateStatusInfo` | 必返 | 状态 |
| `Template.Status.State` | `string` | 必返 | 实例状态 |
| `Template.Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Template.Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Template.Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Template.Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Template.ResourceTags` | `[]TemplateInfoResourceTagsItem` | 必返 | 资源标签 |
| `Template.ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Template.ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Template.TemplateType` | `*string` | 必返 | 模板类型，服务省略时按 `default` 读取。取值为 `default`、`layer` |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: teamID,
    Name: "report-template",
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{CPU: sandbox.Ptr(float32(2)), MemorySize: sandbox.Ptr(int32(4096))}),
    BuildConfig: sandbox.TemplateBuildConfig{Image: image},
})
if err != nil { return err }
fmt.Println(result.Template.TemplateID)
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Template.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 仅列出该 Team 中可见的二代普通模板和 Layer。最少字符 `1` |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，≥ `1`，≤ `100`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null` |
| `ResourceTags` | `[]ListTemplatesResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |
| `Prefix` | `*string` | 非必填 | 按服务返回的模板名区分大小写筛选。省略或空字符串保留全部匹配项，空页仍可有下一页 |

**出参**

返回 `*sandbox.TemplatePage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `Templates` | `[]TemplateInfo` | 必返 | 本页条目列表，可以为空 |
| `Templates[].QoS` | `*string` | 普通模板必返，Layer 模板省略 | 套餐。取值为 economy、default、performance |
| `Templates[].TemplateID` | `string` | 必返 | 模板 ID |
| `Templates[].Name` | `*string` | 必返 | 名称 |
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
| `Templates[].RuntimeConfig.SandboxConfig` | `*PublicTemplateRuntimeConfigInfoSandboxConfig` | 可缺 | 实例配置 |
| `Templates[].RuntimeConfig.SandboxConfig.Generation` | `*int32` | 可缺 | 实例代际 |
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
| `Templates[].BuildConfig.ACRInstanceID` | `*string` | 可缺 | ACR 企业版实例 ID |
| `Templates[].BuildConfig.Copy` | `*PublicTemplateBuildConfigInfoCopy` | 可缺 | 镜像复制目标 |
| `Templates[].BuildConfig.Copy.Enabled` | `*bool` | 可缺 | 是否启用 |
| `Templates[].BuildConfig.Copy.Image` | `*string` | 可缺 | 镜像地址 |
| `Templates[].BuildConfig.Copy.RegistryType` | `*string` | 可缺 | 镜像仓库类型 |
| `Templates[].BuildConfig.Copy.ACRInstanceID` | `*string` | 可缺 | ACR 企业版实例 ID |
| `Templates[].BuildConfig.EnvdInject` | `*PublicTemplateBuildConfigInfoEnvdInject` | 可缺 | envd 注入设置 |
| `Templates[].BuildConfig.EnvdInject.Enabled` | `*bool` | 可缺 | 是否启用 |
| `Templates[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Templates[].Status` | `*PublicTemplateStatusInfo` | 必返 | 状态 |
| `Templates[].Status.State` | `string` | 必返 | 实例状态 |
| `Templates[].Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Templates[].Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Templates[].Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Templates[].Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Templates[].ResourceTags` | `[]TemplateInfoResourceTagsItem` | 必返 | 资源标签 |
| `Templates[].ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Templates[].ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Templates[].TemplateType` | `*string` | 必返 | 模板类型，服务省略时按 `default` 读取。取值为 `default`、`layer` |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.Template.List(ctx, sandbox.ListTemplatesRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
if err != nil { return err }
fmt.Println(len(page.Templates))
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID)
```

### Template.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `TemplateID` | `string` | 必填 | 二代普通模板或 Layer 的 ID。一代或代际不明的普通模板返回 404 |

**出参**

返回 `*sandbox.TemplateGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.QoS` | `*string` | 普通模板必返，Layer 模板省略 | 套餐。取值为 economy、default、performance |
| `Template.TemplateID` | `string` | 必返 | 模板 ID |
| `Template.Name` | `*string` | 必返 | 名称 |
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
| `Template.RuntimeConfig.SandboxConfig` | `*PublicTemplateRuntimeConfigInfoSandboxConfig` | 可缺 | 实例配置 |
| `Template.RuntimeConfig.SandboxConfig.Generation` | `*int32` | 可缺 | 实例代际 |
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
| `Template.BuildConfig.ACRInstanceID` | `*string` | 可缺 | ACR 企业版实例 ID |
| `Template.BuildConfig.Copy` | `*PublicTemplateBuildConfigInfoCopy` | 可缺 | 镜像复制目标 |
| `Template.BuildConfig.Copy.Enabled` | `*bool` | 可缺 | 是否启用 |
| `Template.BuildConfig.Copy.Image` | `*string` | 可缺 | 镜像地址 |
| `Template.BuildConfig.Copy.RegistryType` | `*string` | 可缺 | 镜像仓库类型 |
| `Template.BuildConfig.Copy.ACRInstanceID` | `*string` | 可缺 | ACR 企业版实例 ID |
| `Template.BuildConfig.EnvdInject` | `*PublicTemplateBuildConfigInfoEnvdInject` | 可缺 | envd 注入设置 |
| `Template.BuildConfig.EnvdInject.Enabled` | `*bool` | 可缺 | 是否启用 |
| `Template.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Template.Status` | `*PublicTemplateStatusInfo` | 必返 | 状态 |
| `Template.Status.State` | `string` | 必返 | 实例状态 |
| `Template.Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Template.Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Template.Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Template.Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Template.ResourceTags` | `[]TemplateInfoResourceTagsItem` | 必返 | 资源标签 |
| `Template.ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Template.ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Template.TemplateType` | `*string` | 必返 | 模板类型，服务省略时按 `default` 读取。取值为 `default`、`layer` |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{
    TeamID: teamID,
    TemplateID: templateID,
})
if err != nil { return err }
fmt.Println(result.Template.TemplateID)
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Template.Update

**入参**

清除可空配置字段时，显式传 Null 对应类型。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `TemplateID` | `string` | 必填 | 支持更新的二代普通模板 ID。一代、代际不明的普通模板和 Layer 返回 400，仅修改套餐也受此限制 |
| `RuntimeConfig` | `Optional[TemplateRuntimeUpdateConfig]` | 非必填 | 省略的字段保留原值。允许为空的字段传 null 恢复默认值，列表须完整填写 |
| `RuntimeConfig.CPU` | `Optional[float32]` | 非必填 | vCPU 核数 |
| `RuntimeConfig.MemorySize` | `Optional[int32]` | 非必填 | 内存容量（MB） |
| `RuntimeConfig.DiskSize` | `Optional[int32]` | 非必填 | 磁盘容量，单位 MB |
| `RuntimeConfig.AllowInternetAccess` | `Optional[bool]` | 非必填 | 默认是否允许实例访问互联网 |
| `RuntimeConfig.EgressVPCConfig` | `Optional[PublicUpdateTemplateVPCConfig]` | 非必填 | 实例的出站 VPC 配置 |
| `RuntimeConfig.EgressVPCConfig.VPCID` | `Optional[string]` | 非必填 | VPC ID |
| `RuntimeConfig.EgressVPCConfig.SecurityGroupID` | `Optional[string]` | 非必填 | 安全组 ID |
| `RuntimeConfig.EgressVPCConfig.VSwitchIDs` | `Optional[[]string]` | 非必填 | 交换机 ID 列表 |
| `RuntimeConfig.EgressVPCConfig.Role` | `Optional[string]` | 非必填 | 用于配置出站网络的 RAM 角色 |
| `RuntimeConfig.AllowedVPCs` | `Optional[[]string]` | 非必填 | 允许的入站来源 VPC ID |
| `RuntimeConfig.LogConfig` | `Optional[PublicUpdateTemplateLogConfig]` | 非必填 | 日志投递位置 |
| `RuntimeConfig.LogConfig.Project` | `Optional[string]` | 非必填 | 日志服务 Project 名称 |
| `RuntimeConfig.LogConfig.Logstore` | `Optional[string]` | 非必填 | 日志服务 Logstore 名称 |
| `BuildConfig` | `Optional[TemplateBuildUpdateConfig]` | 非必填 | 省略的字段保留原值。允许为空的字段传 null 恢复默认值，列表须完整填写 |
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
| `QoS` | `Optional[string]` | 非必填 | 普通模板套餐。单独传入，null 恢复默认值。可选 `economy`、`default`、`performance` |

**出参**

返回 `*sandbox.TemplateUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.QoS` | `*string` | 普通模板必返，Layer 模板省略 | 套餐。取值为 economy、default、performance |
| `Template.TemplateID` | `string` | 必返 | 模板 ID |
| `Template.Name` | `*string` | 必返 | 名称 |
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
| `Template.RuntimeConfig.SandboxConfig` | `*PublicTemplateRuntimeConfigInfoSandboxConfig` | 可缺 | 实例配置 |
| `Template.RuntimeConfig.SandboxConfig.Generation` | `*int32` | 可缺 | 实例代际 |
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
| `Template.BuildConfig.ACRInstanceID` | `*string` | 可缺 | ACR 企业版实例 ID |
| `Template.BuildConfig.Copy` | `*PublicTemplateBuildConfigInfoCopy` | 可缺 | 镜像复制目标 |
| `Template.BuildConfig.Copy.Enabled` | `*bool` | 可缺 | 是否启用 |
| `Template.BuildConfig.Copy.Image` | `*string` | 可缺 | 镜像地址 |
| `Template.BuildConfig.Copy.RegistryType` | `*string` | 可缺 | 镜像仓库类型 |
| `Template.BuildConfig.Copy.ACRInstanceID` | `*string` | 可缺 | ACR 企业版实例 ID |
| `Template.BuildConfig.EnvdInject` | `*PublicTemplateBuildConfigInfoEnvdInject` | 可缺 | envd 注入设置 |
| `Template.BuildConfig.EnvdInject.Enabled` | `*bool` | 可缺 | 是否启用 |
| `Template.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Template.Status` | `*PublicTemplateStatusInfo` | 必返 | 状态 |
| `Template.Status.State` | `string` | 必返 | 实例状态 |
| `Template.Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Template.Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Template.Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Template.Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Template.ResourceTags` | `[]TemplateInfoResourceTagsItem` | 必返 | 资源标签 |
| `Template.ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Template.ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Template.TemplateType` | `*string` | 必返 | 模板类型，服务省略时按 `default` 读取。取值为 `default`、`layer` |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Template.Update(ctx, sandbox.UpdateTemplateRequest{
    TeamID: teamID,
    TemplateID: templateID,
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeUpdateConfig{MemorySize: sandbox.Some(int32(4096))}),
})
if err != nil { return err }
fmt.Println(result.Template.TemplateID)
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Template.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `TemplateID` | `string` | 必填 | 二代普通模板或 Layer 的 ID。一代或代际不明的普通模板返回 404 |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{
    TeamID: teamID,
    TemplateID: templateID,
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Team

### Team.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `Description` | `*string` | 非必填 | 说明 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 服务套餐。可选 `economy`、`default`、`performance` |

**出参**

返回 `*sandbox.TeamCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `Team.Plan` | `*string` | 可缺 | 套餐 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Team.Create(ctx, sandbox.CreateTeamRequest{
    Name: sandbox.Ptr("acceptance"),
    Description: sandbox.Ptr("test group"),
    QoS: sandbox.Ptr("economy"),
})
if err != nil { return err }
if result.Team.TeamID != nil { fmt.Println(*result.Team.TeamID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Team.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，≥ `1`，≤ `100`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null`，最少字符 `1` |
| `QoS` | `*string` | 非必填 | 服务套餐。可选 `economy`、`default`、`performance` |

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
| `Teams[].Plan` | `*string` | 可缺 | 套餐 |
| `Teams[].LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `Total` | `*int32` | 可缺 | 匹配查询的团队总数 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{
    MaxResults: sandbox.Ptr(int32(10)),
})
if err != nil { return err }
fmt.Println(len(page.Teams))
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID)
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
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `Team.Plan` | `*string` | 可缺 | 套餐 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{
    TeamID: teamID,
})
if err != nil { return err }
if result.Team.TeamID != nil { fmt.Println(*result.Team.TeamID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Team.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Description` | `*string` | 非必填 | 说明 |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 服务套餐。可选 `economy`、`default`、`performance` |

**出参**

返回 `*sandbox.TeamUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `Team.Plan` | `*string` | 可缺 | 套餐 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Team.Update(ctx, sandbox.UpdateTeamRequest{
    TeamID: teamID,
    Description: sandbox.Ptr("updated group"),
    Name: sandbox.Ptr("updated"),
    QoS: sandbox.Ptr("default"),
})
if err != nil { return err }
if result.Team.TeamID != nil { fmt.Println(*result.Team.TeamID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Team.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Team.Delete(ctx, sandbox.DeleteTeamRequest{
    TeamID: teamID,
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## APIKey

### APIKey.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `Name` | `*string` | 非必填 | 名称 |
| `ExpireTime` | `*string` | 非必填 | 到期时间 |
| `IPWhitelist` | `[]IPConfig` | 非必填 | 允许访问的来源 IP 规则 |
| `IPWhitelist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPWhitelist[].Description` | `*string` | 非必填 | 说明 |
| `IPBlacklist` | `[]IPConfig` | 非必填 | 禁止访问的来源 IP 规则 |
| `IPBlacklist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPBlacklist[].Description` | `*string` | 非必填 | 说明 |
| `AllowedVPCs` | `Optional[[]string]` | 非必填 | 省略、传 null 或 [] 均允许从任意 VPC 使用 |

**出参**

返回 `*sandbox.APIKeyCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `APIKey.TeamID` | `*string` | 可缺 | Team ID |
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
| `APIKey.TeamPlan` | `*string` | 可缺 | 所属 Team 的套餐 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.APIKey.Create(ctx, sandbox.CreateAPIKeyRequest{
    TeamID: teamID,
    Name: sandbox.Ptr("demo"),
    IPWhitelist: []sandbox.IPConfig{sandbox.IPConfig{IPAddress: sandbox.Ptr("192.0.2.4/32"), Description: sandbox.Ptr("office")}},
})
if err != nil { return err }
if result.APIKey.APIKeyID != nil { fmt.Println(*result.APIKey.APIKeyID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### APIKey.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 状态 |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null` |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `UserID` | `*string` | 非必填 | 团队所属用户 ID |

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
| `APIKeys[].TeamPlan` | `*string` | 可缺 | 所属 Team 的套餐 |
| `APIKeys[].LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.APIKey.List(ctx, sandbox.ListAPIKeysRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
if err != nil { return err }
fmt.Println(len(page.APIKeys))
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID)
```

### APIKey.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |

**出参**

返回 `*sandbox.APIKeyGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `APIKey.TeamID` | `*string` | 可缺 | Team ID |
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
| `APIKey.TeamPlan` | `*string` | 可缺 | 所属 Team 的套餐 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.APIKey.GetInfo(ctx, sandbox.DescribeAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
if err != nil { return err }
if result.APIKey.APIKeyID != nil { fmt.Println(*result.APIKey.APIKeyID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### APIKey.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 状态 |
| `ExpireTime` | `*string` | 非必填 | 到期时间 |
| `IPWhitelist` | `Optional[[]IPConfig]` | 非必填 | 与黑名单不能同时非空。传列表时，未填或为 null 的黑名单会清空 |
| `IPWhitelist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPWhitelist[].Description` | `*string` | 非必填 | 说明 |
| `IPBlacklist` | `Optional[[]IPConfig]` | 非必填 | 传列表时，未填或为 null 的白名单会清空。两份名单都未传列表时保留原值 |
| `IPBlacklist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPBlacklist[].Description` | `*string` | 非必填 | 说明 |
| `AllowedVPCs` | `Optional[[]string]` | 非必填 | 省略或传 null 保留，[] 清空 |
| `EmptyBody` | `bool` | 非必填 | 设为 true 并省略更新字段，显式提交空对象 |

**出参**

返回 `*sandbox.APIKeyUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `APIKey.TeamID` | `*string` | 可缺 | Team ID |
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
| `APIKey.TeamPlan` | `*string` | 可缺 | 所属 Team 的套餐 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.APIKey.Update(ctx, sandbox.UpdateAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
    Name: sandbox.Ptr("reports-reader"),
})
if err != nil { return err }
if result.APIKey.APIKeyID != nil { fmt.Println(*result.APIKey.APIKeyID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### APIKey.Reset

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |

**出参**

返回 `*sandbox.APIKeyResetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `APIKey.TeamID` | `*string` | 可缺 | Team ID |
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
| `APIKey.TeamPlan` | `*string` | 可缺 | 所属 Team 的套餐 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.APIKey.Reset(ctx, sandbox.ResetAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
if err != nil { return err }
if result.APIKey.APIKeyID != nil { fmt.Println(*result.APIKey.APIKeyID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### APIKey.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.APIKey.Delete(ctx, sandbox.DeleteAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Quota

### Quota.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null` |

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
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.Quota.List(ctx, sandbox.ListQuotaRequest{
    MaxResults: sandbox.Ptr(int32(10)),
})
if err != nil { return err }
fmt.Println(len(page.Quotas))
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID)
```

### Quota.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |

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
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Quota.GetInfo(ctx, sandbox.GetTeamQuotaRequest{
    TeamID: teamID,
})
if err != nil { return err }
if result.Quota.CPU != nil { fmt.Println(*result.Quota.CPU) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Quota.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `CPU` | `*float32` | 非必填 | 单位 vCPU。与 memory_size 同时传 -1 可清除两项配额。≥ `-1`，格式 `float`，须为 `1` 的整数倍 |
| `MemorySize` | `*int32` | 非必填 | 单位 MB。≥ `-1`，格式 `int32` |
| `InstanceCount` | `*int32` | 非必填 | 格式 `int32` |
| `ScalingCPUPerMinute` | `Optional[int64]` | 非必填 | 每分钟可新增的 vCPU 核数。0 禁止增加，-1 使用账号共享额度，省略或传 null 保留。格式 `int64` |
| `CreateSnapshotConcurrency` | `*int32` | 非必填 | 格式 `int32` |
| `PauseConcurrency` | `*int32` | 非必填 | 格式 `int32` |
| `ResumeConcurrency` | `*int32` | 非必填 | 格式 `int32` |
| `CreateSandboxConcurrency` | `*int32` | 非必填 | 格式 `int32` |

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
| `Usage` | `QuotaUsageInfo` | 必返 | 当前已占用的额度 |
| `Usage.CPU` | `*float32` | 可缺 | vCPU 核数 |
| `Usage.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Usage.InstanceCount` | `*int64` | 可缺 | 实例数配额 |
| `Usage.ScalingCPUPerMinute` | `*float64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Usage.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Usage.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Usage.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Usage.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Quota.Update(ctx, sandbox.UpdateTeamQuotaRequest{
    TeamID: teamID,
    CPU: sandbox.Ptr(float32(2)),
    MemorySize: sandbox.Ptr(int32(4096)),
    InstanceCount: sandbox.Ptr(int32(0)),
})
if err != nil { return err }
if result.Quota.CPU != nil { fmt.Println(*result.Quota.CPU) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Quota.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Quota.Delete(ctx, sandbox.DeleteTeamQuotaRequest{
    TeamID: teamID,
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Volume

### Volume.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `Name` | `string` | 必填 | 最多字符 `128`，正则 `^[a-zA-Z0-9_-]+$` |
| `OSSVolumeConfig` | `*OSSVolumeConfig` | 非必填 | OSS 存储配置 |
| `OSSVolumeConfig.BucketName` | `string` | 必填 | 存放数据的 OSS Bucket 名称 |
| `OSSVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `OSSVolumeConfig.Endpoint` | `string` | 必填 | Bucket 的访问地址 |
| `OSSVolumeConfig.ReadOnly` | `*bool` | 非必填 | 团队是否只读 |
| `Role` | `*string` | 非必填 | OSS、Agentic Bucket 或 AgenticFS 使用的角色 ARN |
| `VPCConfig` | `*CreateVolumeVPCConfig` | 非必填 | AgenticFS 或 JuiceFS 使用的 VPC 配置 |
| `VPCConfig.VPCID` | `string` | 必填 | VPC ID |
| `VPCConfig.SecurityGroupID` | `string` | 必填 | 安全组 ID |
| `VPCConfig.VSwitchIDs` | `[]string` | 必填 | 交换机 ID 列表 |
| `AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfig` | 非必填 | Agentic Bucket 配置 |
| `AgenticBucketVolumeConfig.AgenticBucket` | `string` | 必填 | 关联的 Agentic Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketName` | `string` | 必填 | 存放数据的 OSS Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `AgenticBucketVolumeConfig.Endpoint` | `string` | 必填 | Bucket 的访问地址 |
| `AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 非必填 | 团队是否只读 |
| `JuiceFSVolumeConfig` | `*JuiceFSVolumeConfig` | 非必填 | JuiceFS 存储配置 |
| `JuiceFSVolumeConfig.Name` | `string` | 必填 | 名称 |
| `JuiceFSVolumeConfig.BaseURL` | `string` | 必填 | 服务地址 |
| `JuiceFSVolumeConfig.RemoteDir` | `*string` | 非必填 | 卷对应的远端目录 |
| `JuiceFSVolumeConfig.Token` | `string` | 必填 | 访问存储服务的令牌 |
| `JuiceFSVolumeConfig.Args` | `[]string` | 非必填 | 参数列表 |
| `AgenticFSVolumeConfig` | `*CreateVolumeAgenticFSVolumeConfig` | 非必填 | AgenticFS 文件系统配置 |
| `AgenticFSVolumeConfig.ServerAddr` | `string` | 必填 | 文件系统挂载地址 |
| `AgenticFSVolumeConfig.UserID` | `*int32` | 非必填 | 团队所属用户 ID |
| `AgenticFSVolumeConfig.GroupID` | `*int32` | 非必填 | 文件访问使用的 POSIX 组 ID |

**出参**

返回 `*sandbox.VolumeCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 必返 | Bucket 的访问地址 |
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
| `Volume.AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 必返 | 关联的 Agentic Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketName` | `*string` | 必返 | 存放数据的 OSS Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.AgenticBucketVolumeConfig.Endpoint` | `*string` | 必返 | Bucket 的访问地址 |
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 必返 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 必返 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `Volume.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Volume.Create(ctx, sandbox.CreateVolumeRequest{
    TeamID: teamID,
    Name: "work",
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{BucketName: bucketName, Endpoint: ossEndpoint},
    Role: sandbox.Ptr(roleARN),
})
if err != nil { return err }
if result.Volume.VolumeID != nil { fmt.Println(*result.Volume.VolumeID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Volume.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 状态。可选 `CREATING`、`AVAILABLE`、`ERROR`、`DELETING` |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `UserID` | `*string` | 非必填 | 团队所属用户 ID |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，≥ `1`，≤ `100`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null` |
| `StorageClass` | `*string` | 非必填 | 存储类型。可选 `OSS`、`AGENTIC_BUCKET`、`AGENTIC_FS`、`JUICE_FS` |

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
| `Volumes[].OSSVolumeConfig.Endpoint` | `*string` | 必返 | Bucket 的访问地址 |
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
| `Volumes[].AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 必返 | 关联的 Agentic Bucket 名称 |
| `Volumes[].AgenticBucketVolumeConfig.BucketName` | `*string` | 必返 | 存放数据的 OSS Bucket 名称 |
| `Volumes[].AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volumes[].AgenticBucketVolumeConfig.Endpoint` | `*string` | 必返 | Bucket 的访问地址 |
| `Volumes[].AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volumes[].JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volumes[].JuiceFSVolumeConfig.Name` | `*string` | 必返 | 名称 |
| `Volumes[].JuiceFSVolumeConfig.BaseURL` | `*string` | 必返 | 服务地址 |
| `Volumes[].JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volumes[].JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `Volumes[].UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.Volume.List(ctx, sandbox.ListVolumesRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
if err != nil { return err }
fmt.Println(len(page.Volumes))
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID)
```

### Volume.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `VolumeID` | `string` | 必填 | 存储卷 ID |

**出参**

返回 `*sandbox.VolumeGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 必返 | Bucket 的访问地址 |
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
| `Volume.AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 必返 | 关联的 Agentic Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketName` | `*string` | 必返 | 存放数据的 OSS Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.AgenticBucketVolumeConfig.Endpoint` | `*string` | 必返 | Bucket 的访问地址 |
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 必返 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 必返 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `Volume.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Volume.GetInfo(ctx, sandbox.GetVolumeRequest{
    TeamID: teamID,
    VolumeID: volumeID,
})
if err != nil { return err }
if result.Volume.VolumeID != nil { fmt.Println(*result.Volume.VolumeID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Volume.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `VolumeID` | `string` | 必填 | 状态为 AVAILABLE 或 ERROR 的卷 ID |
| `OSSVolumeConfig` | `*OSSVolumeConfig` | 非必填 | OSS 存储配置 |
| `OSSVolumeConfig.BucketName` | `string` | 必填 | 存放数据的 OSS Bucket 名称 |
| `OSSVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `OSSVolumeConfig.Endpoint` | `string` | 必填 | Bucket 的访问地址 |
| `OSSVolumeConfig.ReadOnly` | `*bool` | 非必填 | 团队是否只读 |
| `Role` | `Optional[string]` | 非必填 | 省略保留，null 清除 |
| `VPCConfig` | `Optional[UpdateVolumeVPCConfig]` | 非必填 | 省略保留，null 清除。传字典时填写完整配置 |
| `VPCConfig.VPCID` | `string` | 必填 | VPC ID |
| `VPCConfig.SecurityGroupID` | `string` | 必填 | 安全组 ID |
| `VPCConfig.VSwitchIDs` | `[]string` | 必填 | 交换机 ID 列表 |
| `AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfig` | 非必填 | Agentic Bucket 配置 |
| `AgenticBucketVolumeConfig.AgenticBucket` | `string` | 必填 | 关联的 Agentic Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketName` | `string` | 必填 | 存放数据的 OSS Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `AgenticBucketVolumeConfig.Endpoint` | `string` | 必填 | Bucket 的访问地址 |
| `AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 非必填 | 团队是否只读 |
| `JuiceFSVolumeConfig` | `*JuiceFSVolumeConfig` | 非必填 | JuiceFS 存储配置 |
| `JuiceFSVolumeConfig.Name` | `string` | 必填 | 名称 |
| `JuiceFSVolumeConfig.BaseURL` | `string` | 必填 | 服务地址 |
| `JuiceFSVolumeConfig.RemoteDir` | `*string` | 非必填 | 卷对应的远端目录 |
| `JuiceFSVolumeConfig.Token` | `string` | 必填 | 访问存储服务的令牌 |
| `JuiceFSVolumeConfig.Args` | `[]string` | 非必填 | 参数列表 |
| `AgenticFSVolumeConfig` | `*UpdateVolumeAgenticFSVolumeConfig` | 非必填 | AgenticFS 文件系统配置 |
| `AgenticFSVolumeConfig.ServerAddr` | `string` | 必填 | 文件系统挂载地址 |
| `AgenticFSVolumeConfig.UserID` | `*int32` | 非必填 | 团队所属用户 ID |
| `AgenticFSVolumeConfig.GroupID` | `*int32` | 非必填 | 文件访问使用的 POSIX 组 ID |

**出参**

返回 `*sandbox.VolumeUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 必返 | Bucket 的访问地址 |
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
| `Volume.AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 必返 | 关联的 Agentic Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketName` | `*string` | 必返 | 存放数据的 OSS Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.AgenticBucketVolumeConfig.Endpoint` | `*string` | 必返 | Bucket 的访问地址 |
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 必返 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 必返 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `Volume.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Volume.Update(ctx, sandbox.UpdateVolumeRequest{
    TeamID: teamID,
    VolumeID: volumeID,
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{BucketName: bucketName, Endpoint: ossEndpoint},
    Role: sandbox.Some(roleARN),
})
if err != nil { return err }
if result.Volume.VolumeID != nil { fmt.Println(*result.Volume.VolumeID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Volume.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `VolumeID` | `string` | 必填 | 存储卷 ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Volume.Delete(ctx, sandbox.DeleteVolumeRequest{
    TeamID: teamID,
    VolumeID: volumeID,
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Snapshot

### Snapshot.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `ClientToken` | `*string` | 非必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 该团队中创建来源明确为 `pop` 的实例 ID。可见实例若来源为 `e2b`、缺失或未知，服务返回 403 |
| `SnapshotRetention` | `*int64` | 非必填 | 快照保留秒数，省略时使用地域默认值。格式 `int64` |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceTags` | `[]CreateSnapshotResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

**出参**

返回 `*sandbox.SnapshotCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `Snapshot.MemoryMB` | `*int32` | 可缺 | 创建快照时的内存规格 |
| `Snapshot.SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshot.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshot.ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshot.ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshot.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshot.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Snapshot.Create(ctx, sandbox.CreateSnapshotRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    SnapshotRetention: sandbox.Ptr(int64(86400)),
    Name: sandbox.Ptr("daily"),
    ResourceTags: []sandbox.CreateSnapshotResourceTagsItem{sandbox.CreateSnapshotResourceTagsItem{TagKey: sandbox.Ptr("env"), TagValue: sandbox.Ptr("blue & green")}},
})
if err != nil { return err }
fmt.Println(result.Snapshot.SnapshotID)
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Snapshot.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `*string` | 非必填 | 实例 ID |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null` |
| `ResourceTags` | `[]ListSnapshotsResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

**出参**

返回 `*sandbox.SnapshotPage`。每页可从 `page.Query.Name`、`page.Query.SandboxID`、`page.Query.MaxResults` 读取最初传入的参数，即使本页为空也能读取。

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
| `Snapshots[].MemoryMB` | `*int32` | 可缺 | 创建快照时的内存规格 |
| `Snapshots[].SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshots[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshots[].ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshots[].ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshots[].ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshots[].ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `TotalCount` | `*int64` | 可缺 | 匹配记录总数 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.Snapshot.List(ctx, sandbox.ListSnapshotsRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
if err != nil { return err }
fmt.Println(len(page.Snapshots))
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID)
```

### Snapshot.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SnapshotID` | `string` | 必填 | 快照 ID |

**出参**

返回 `*sandbox.SnapshotGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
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
| `Snapshot.MemoryMB` | `*int32` | 可缺 | 创建快照时的内存规格 |
| `Snapshot.SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshot.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshot.ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshot.ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshot.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshot.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Snapshot.GetInfo(ctx, sandbox.GetSnapshotRequest{
    TeamID: teamID,
    SnapshotID: snapshotID,
})
if err != nil { return err }
fmt.Println(result.Snapshot.SnapshotID)
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

### Snapshot.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SnapshotID` | `string` | 必填 | 快照 ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Snapshot.Delete(ctx, sandbox.DeleteSnapshotRequest{
    TeamID: teamID,
    SnapshotID: snapshotID,
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## CustomDomain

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
    DomainName: sandbox.Ptr(domainName),
    Description: sandbox.Ptr("示例域名"),
    CertConfig: &sandbox.RegionalCertConfig{
        CertName: sandbox.Ptr("sdk-domain-acceptance"),
        Certificate: sandbox.Ptr(string(certificatePEM)),
        PrivateKey: sandbox.Ptr(string(privateKeyPEM)),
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
    PageSize: sandbox.Ptr(50),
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
    DomainName: domainName,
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
fmt.Println(result.ResponseMetadata.RequestID)
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Metrics

### Metrics.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 按 Team 查询时填写。省略时查询当前账号。账号配额和 Team 配额须分别查询 |
| `TemplateID` | `*string` | 非必填 | 要查询的模板 ID。请同时填写模板所属的 teamID |
| `SandboxPlan` | `*string` | 非必填 | 按沙箱版本查询沙箱数量。仅适用于 sandboxCount，可选 eco、std、pro、ent |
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
| `SandboxPlan` | `*string` | 非必填 | 要查询的沙箱版本，可选 eco、std、pro、ent |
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

## 嵌套输入字段

每个资源方法的入参表按父对象列出可填写的子字段，`[]` 表示列表项。网络、身份和卷挂载见 [Sandbox.Create](#sandboxcreate)，镜像、构建和运行规格见 [Template.Create](#templatecreate)，密钥来源限制见 [APIKey.Update](#apikeyupdate)。
