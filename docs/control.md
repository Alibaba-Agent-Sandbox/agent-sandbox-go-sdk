# 控制方法

方法都接受 `context.Context` 和一个请求结构。模块导入名为 `sandbox`。示例中的 ID、镜像地址 image、OSS 域名 ossEndpoint、存储桶 bucketName 和角色 roleARN 请替换为自己的值。

| 入口 | 用途 | 方法 |
| --- | --- | --- |
| `client.Sandbox` | 运行实例 | `Create`, `List`, `GetInfo`, `Update`, `Pause`, `Connect`, `Kill`, `AllocateL4Endpoint` |
| `client.Template` | 模板 | `Create`, `List`, `GetInfo`, `Update`, `Delete` |
| `client.Team` | 团队 | `Create`, `List`, `GetInfo`, `Update`, `Delete` |
| `client.APIKey` | 团队凭据 | `Create`, `List`, `GetInfo`, `Update`, `Reset`, `Delete` |
| `client.Quota` | 团队配额 | `List`, `GetInfo`, `Update`, `Delete` |
| `client.Volume` | 挂载卷 | `Create`, `List`, `GetInfo`, `Update`, `Delete` |
| `client.Snapshot` | 实例快照 | `Create`, `List`, `GetInfo`, `Delete` |
| `client.TemplateCache` | 模板缓存 | `Create`, `List`, `GetInfo`, `Delete` |
| `client.WarmPool` | 预热池 | `Create`, `List`, `GetInfo`, `Update`, `Delete` |

可选标量用 `sandbox.Ptr(value)`。字段类型为 `sandbox.Optional[T]` 时，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。切片和映射的零值表示省略，空切片或空映射表示显式传空。

查询一页用 `List(ctx, req)`。连续翻页用 `Pages(req)` 和 `NextPage(ctx)`，读完后返回 `io.EOF`。空页也可能带下一页游标。每次调用可通过 context 设置期限，自定义控制请求头使用 `client.WithAPIHeaders(headers)`。

调用失败时检查返回的 error。每个结果对象的 `ResponseMetadata` 包含 `StatusCode int`、`RequestID string`、`Headers http.Header` 和 `EnvelopeFields map[string]any`。服务返回的其他允许字段保存在 `ExtraFields map[string]any`。表中的嵌套字段以父对象有值为前提，`[]` 表示列表中的一项。

## Sandbox

### Sandbox.Create

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID,
    TemplateID: sandbox.Ptr(templateID),
    Timeout: sandbox.Ptr(int32(120)),
})
```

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
| `VolumeMounts` | `[]SandboxVolumeMount` | 非必填 | — |
| `VolumeMounts[].Name` | `string` | 必填 | 名称 |
| `VolumeMounts[].Path` | `string` | 必填 | 挂载位置的绝对路径 |
| `SandboxID` | `*string` | 非必填 | 自定义实例 ID。最少字符 `1` |
| `LayerTemplateMounts` | `[]LayerTemplateMount` | 非必填 | — |
| `LayerTemplateMounts[].MountDir` | `string` | 必填 | — |
| `LayerTemplateMounts[].LayerTemplates` | `[]LayerTemplateRef` | 必填 | — |
| `LayerTemplateMounts[].LayerTemplates[].LayerTemplateID` | `string` | 必填 | — |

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

### Sandbox.List

```go
page, err := client.Sandbox.List(ctx, sandbox.ListSandboxesRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(10),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null`，最少字符 `1` |
| `TemplateID` | `*string` | 非必填 | 最少字符 `1` |
| `MaxResults` | `*int` | 非必填 | 服务默认 `20`，≥ `1`，≤ `100` |
| `State` | `[]string` | 非必填 | 按状态筛选，例如 `["terminated"]` |
| `ResourceTags` | `[]ResourceTag` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `string` | 必填 | 标签键 |
| `ResourceTags[].TagValue` | `string` | 必填 | 标签值 |

返回 `*sandbox.SandboxPage`。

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
| `MaxResults` | `*int32` | 必返 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |

### Sandbox.GetInfo

```go
result, err := client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 最少字符 `1` |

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

### Sandbox.Update

```go
result, err := client.Sandbox.Update(ctx, sandbox.UpdateSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    Timeout: sandbox.Ptr(180),
    IdleTimeout: sandbox.Null[int64](),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 该团队使用本版接口创建且正在运行的实例 ID。最少字符 `1` |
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

### Sandbox.Pause

```go
result, err := client.Sandbox.Pause(ctx, sandbox.PauseSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    Memory: sandbox.Ptr(false),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 最少字符 `1` |
| `Memory` | `*bool` | 非必填 | 支持的模板可传 false，仅保存文件系统。服务默认 `true` |

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |

### Sandbox.Connect

```go
sb, err := client.Sandbox.Connect(ctx, sandbox.ConnectSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    Timeout: sandbox.Ptr(180),
    Memory: sandbox.Ptr(false),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 最少字符 `1` |
| `Timeout` | `*int` | 非必填 | 运行秒数，仅延长剩余运行时间。服务默认 `300`，≥ `1`，≤ `604740` |
| `Memory` | `*bool` | 非必填 | 从仅保留文件系统的暂停状态恢复时传 false。服务默认 `true` |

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

### Sandbox.Kill

```go
result, err := client.Sandbox.Kill(ctx, sandbox.DeleteSandboxRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 最少字符 `1` |

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |

### Sandbox.AllocateL4Endpoint

```go
result, err := client.Sandbox.AllocateL4Endpoint(ctx, sandbox.AllocateSandboxL4EndpointRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    InternalPort: int32(8080),
    Protocol: sandbox.Ptr("tcp"),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 创建时已设置 ingress_vpc_config 的运行中实例 ID。最少字符 `1` |
| `InternalPort` | `int32` | 必填 | 不能映射管理端口 49983。≥ `1`，≤ `65535`，格式 `int32` |
| `Protocol` | `*string` | 非必填 | 仅支持 TCP，大小写均可。服务默认 `tcp` |

返回 `*sandbox.L4EndpointInfo`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Host` | `string` | 必返 | 主机地址 |
| `Port` | `int32` | 必返 | 对外分配的端口（1–65535） |
| `InternalPort` | `int32` | 必返 | 实例内的目标端口 |
| `Protocol` | `string` | 必返 | 传输协议，值为 `tcp` |

## Template

### Template.Create

```go
result, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: teamID,
    Name: "report-template",
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{CPU: sandbox.Ptr(float32(2)), MemorySize: sandbox.Ptr(int32(4096))}),
    BuildConfig: sandbox.TemplateBuildConfig{Image: image},
})
```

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
| `TemplateType` | `*string` | 非必填 | 默认为 default。创建 layer 时，BuildConfig 只接受 Image、VPCConfig 和 RegistryConfig。可选 `default` |
| `QoS` | `Optional[string]` | 非必填 | 服务套餐 |

返回 `*sandbox.TemplateCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.QoS` | `*string` | 可缺 | 服务套餐 |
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
| `Template.Status` | `*PublicTemplateStatusInfo` | 必返 | 状态 |
| `Template.Status.State` | `string` | 必返 | 实例状态 |
| `Template.Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Template.Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Template.Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Template.Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Template.ResourceTags` | `[]TemplateInfoResourceTagsItem` | 必返 | 资源标签 |
| `Template.ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Template.ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Template.TemplateType` | `*string` | 可缺 | 模板类型 |

### Template.List

```go
page, err := client.Template.List(ctx, sandbox.ListTemplatesRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，≥ `1`，≤ `100`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null` |
| `ResourceTags` | `[]ListTemplatesResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

返回 `*sandbox.TemplatePage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `Templates` | `[]TemplateInfo` | 必返 | 本页条目列表，可以为空 |
| `Templates[].QoS` | `*string` | 可缺 | 服务套餐 |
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
| `Templates[].Status` | `*PublicTemplateStatusInfo` | 必返 | 状态 |
| `Templates[].Status.State` | `string` | 必返 | 实例状态 |
| `Templates[].Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Templates[].Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Templates[].Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Templates[].Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Templates[].ResourceTags` | `[]TemplateInfoResourceTagsItem` | 必返 | 资源标签 |
| `Templates[].ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Templates[].ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Templates[].TemplateType` | `*string` | 可缺 | 模板类型 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |

### Template.GetInfo

```go
result, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{
    TeamID: teamID,
    TemplateID: templateID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `TemplateID` | `string` | 必填 | 模板 ID |

返回 `*sandbox.TemplateGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.QoS` | `*string` | 可缺 | 服务套餐 |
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
| `Template.Status` | `*PublicTemplateStatusInfo` | 必返 | 状态 |
| `Template.Status.State` | `string` | 必返 | 实例状态 |
| `Template.Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Template.Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Template.Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Template.Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Template.ResourceTags` | `[]TemplateInfoResourceTagsItem` | 必返 | 资源标签 |
| `Template.ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Template.ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Template.TemplateType` | `*string` | 可缺 | 模板类型 |

### Template.Update

```go
result, err := client.Template.Update(ctx, sandbox.UpdateTemplateRequest{
    TeamID: teamID,
    TemplateID: templateID,
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeUpdateConfig{MemorySize: sandbox.Some(int32(4096))}),
})
```

清除可空配置字段时，显式传 Null 对应类型。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `TemplateID` | `string` | 必填 | 二代普通模板 ID |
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

返回 `*sandbox.TemplateUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Template` | `TemplateInfo` | 必返 | 模板信息 |
| `Template.QoS` | `*string` | 可缺 | 服务套餐 |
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
| `Template.Status` | `*PublicTemplateStatusInfo` | 必返 | 状态 |
| `Template.Status.State` | `string` | 必返 | 实例状态 |
| `Template.Status.Reason` | `*PublicTemplateStatusReasonInfo` | 可缺 | 失败原因 |
| `Template.Status.Reason.Message` | `*string` | 可缺 | 结果说明 |
| `Template.Status.Reason.Step` | `*string` | 可缺 | 出错的步骤 |
| `Template.Status.FinishedAt` | `*string` | 可缺 | 构建或更新的完成时间 |
| `Template.ResourceTags` | `[]TemplateInfoResourceTagsItem` | 必返 | 资源标签 |
| `Template.ResourceTags[].TagKey` | `string` | 必返 | 标签键 |
| `Template.ResourceTags[].TagValue` | `string` | 必返 | 标签值 |
| `Template.TemplateType` | `*string` | 可缺 | 模板类型 |

### Template.Delete

```go
result, err := client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{
    TeamID: teamID,
    TemplateID: templateID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `TemplateID` | `string` | 必填 | 模板 ID |

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |

## Team

### Team.Create

```go
result, err := client.Team.Create(ctx, sandbox.CreateTeamRequest{
    Name: sandbox.Ptr("acceptance"),
    Description: sandbox.Ptr("test group"),
    QoS: sandbox.Ptr("economy"),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `Description` | `*string` | 非必填 | 说明 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 服务套餐。可选 `economy`、`default`、`performance` |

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

### Team.List

```go
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{
    MaxResults: sandbox.Ptr(int32(10)),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，≥ `1`，≤ `100`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null`，最少字符 `1` |
| `QoS` | `*string` | 非必填 | 服务套餐。可选 `economy`、`default`、`performance` |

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

### Team.GetInfo

```go
result, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{
    TeamID: teamID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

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

### Team.Update

```go
result, err := client.Team.Update(ctx, sandbox.UpdateTeamRequest{
    TeamID: teamID,
    Description: sandbox.Ptr("updated group"),
    Name: sandbox.Ptr("updated"),
    QoS: sandbox.Ptr("default"),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Description` | `*string` | 非必填 | 说明 |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 服务套餐。可选 `economy`、`default`、`performance` |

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

### Team.Delete

```go
result, err := client.Team.Delete(ctx, sandbox.DeleteTeamRequest{
    TeamID: teamID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |

## APIKey

### APIKey.Create

```go
result, err := client.APIKey.Create(ctx, sandbox.CreateAPIKeyRequest{
    TeamID: teamID,
    Name: sandbox.Ptr("demo"),
    IPWhitelist: []sandbox.IPConfig{sandbox.IPConfig{IPAddress: sandbox.Ptr("192.0.2.4/32"), Description: sandbox.Ptr("office")}},
})
```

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

### APIKey.List

```go
page, err := client.APIKey.List(ctx, sandbox.ListAPIKeysRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 状态 |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null` |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `UserID` | `*string` | 非必填 | 团队所属用户 ID |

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

### APIKey.GetInfo

```go
result, err := client.APIKey.GetInfo(ctx, sandbox.DescribeAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |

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

### APIKey.Update

```go
result, err := client.APIKey.Update(ctx, sandbox.UpdateAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
    Name: sandbox.Ptr("reports-reader"),
})
```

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

### APIKey.Reset

```go
result, err := client.APIKey.Reset(ctx, sandbox.ResetAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |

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

### APIKey.Delete

```go
result, err := client.APIKey.Delete(ctx, sandbox.DeleteAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |

## Quota

### Quota.List

```go
page, err := client.Quota.List(ctx, sandbox.ListQuotaRequest{
    MaxResults: sandbox.Ptr(int32(10)),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null` |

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

### Quota.GetInfo

```go
result, err := client.Quota.GetInfo(ctx, sandbox.GetTeamQuotaRequest{
    TeamID: teamID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |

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

### Quota.Update

```go
result, err := client.Quota.Update(ctx, sandbox.UpdateTeamQuotaRequest{
    TeamID: teamID,
    CPU: sandbox.Ptr(float32(2)),
    MemorySize: sandbox.Ptr(int32(4096)),
    InstanceCount: sandbox.Ptr(int32(0)),
})
```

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
| `Usage` | `*QuotaUsageInfo` | 必返 | 当前已占用的额度 |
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

### Quota.Delete

```go
result, err := client.Quota.Delete(ctx, sandbox.DeleteTeamQuotaRequest{
    TeamID: teamID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |

## Volume

### Volume.Create

```go
result, err := client.Volume.Create(ctx, sandbox.CreateVolumeRequest{
    TeamID: teamID,
    Name: "work",
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{BucketName: bucketName, Endpoint: ossEndpoint},
    Role: sandbox.Ptr(roleARN),
})
```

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

### Volume.List

```go
page, err := client.Volume.List(ctx, sandbox.ListVolumesRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
```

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
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |

### Volume.GetInfo

```go
result, err := client.Volume.GetInfo(ctx, sandbox.GetVolumeRequest{
    TeamID: teamID,
    VolumeID: volumeID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `VolumeID` | `string` | 必填 | 存储卷 ID |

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

### Volume.Update

```go
result, err := client.Volume.Update(ctx, sandbox.UpdateVolumeRequest{
    TeamID: teamID,
    VolumeID: volumeID,
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{BucketName: bucketName, Endpoint: ossEndpoint},
    Role: sandbox.Some(roleARN),
})
```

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

### Volume.Delete

```go
result, err := client.Volume.Delete(ctx, sandbox.DeleteVolumeRequest{
    TeamID: teamID,
    VolumeID: volumeID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `VolumeID` | `string` | 必填 | 存储卷 ID |

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |

## Snapshot

### Snapshot.Create

```go
result, err := client.Snapshot.Create(ctx, sandbox.CreateSnapshotRequest{
    TeamID: teamID,
    SandboxID: sandboxID,
    SnapshotRetention: sandbox.Ptr(int64(86400)),
    Name: sandbox.Ptr("daily"),
    ResourceTags: []sandbox.CreateSnapshotResourceTagsItem{sandbox.CreateSnapshotResourceTagsItem{TagKey: sandbox.Ptr("env"), TagValue: sandbox.Ptr("blue & green")}},
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `ClientToken` | `*string` | 非必填 | 最少字符 `1` |
| `SandboxID` | `string` | 必填 | 该团队使用本版接口创建的实例 ID |
| `SnapshotRetention` | `*int64` | 非必填 | 快照保留秒数，省略时使用地域默认值。格式 `int64` |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceTags` | `[]CreateSnapshotResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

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
| `Snapshot.MemoryMB` | `*int32` | 可缺 | 内存容量（MB） |
| `Snapshot.SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshot.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshot.ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshot.ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshot.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshot.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |

### Snapshot.List

```go
page, err := client.Snapshot.List(ctx, sandbox.ListSnapshotsRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
```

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

### Snapshot.GetInfo

```go
result, err := client.Snapshot.GetInfo(ctx, sandbox.GetSnapshotRequest{
    TeamID: teamID,
    SnapshotID: snapshotID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SnapshotID` | `string` | 必填 | 快照 ID |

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
| `Snapshot.MemoryMB` | `*int32` | 可缺 | 内存容量（MB） |
| `Snapshot.SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshot.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshot.ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshot.ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshot.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshot.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |

### Snapshot.Delete

```go
result, err := client.Snapshot.Delete(ctx, sandbox.DeleteSnapshotRequest{
    TeamID: teamID,
    SnapshotID: snapshotID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 最少字符 `1` |
| `SnapshotID` | `string` | 必填 | 快照 ID |

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |

## TemplateCache

### TemplateCache.Create

```go
result, err := client.TemplateCache.Create(ctx, sandbox.CreateTemplateCacheRequest{
    TeamID: teamID,
    TemplateID: templateID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 模板 ID |

返回 `*sandbox.TemplateCacheCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `TemplateCache` | `TemplateCacheInfo` | 必返 | 模板缓存信息 |
| `TemplateCache.TeamID` | `*string` | 必返 | Team ID |
| `TemplateCache.TemplateID` | `*string` | 必返 | 模板 ID |
| `TemplateCache.Status` | `*string` | 可缺 | 状态 |
| `TemplateCache.StatusReason` | `*string` | 可缺 | 缓存状态的原因 |
| `TemplateCache.Progress` | `*int32` | 可缺 | 预热进度，以百分比表示 |
| `TemplateCache.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `TemplateCache.ImageDigest` | `*string` | 可缺 | 缓存所用镜像的摘要 |
| `TemplateCache.ImageSizeMB` | `*int32` | 可缺 | 镜像大小（MB） |
| `TemplateCache.ReadyTime` | `*string` | 可缺 | 缓存就绪时间 |

### TemplateCache.List

```go
page, err := client.TemplateCache.List(ctx, sandbox.ListTemplateCacheRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `*string` | 非必填 | 模板 ID |
| `Status` | `*string` | 非必填 | 状态 |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null` |

返回 `*sandbox.TemplateCachePage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `TemplateCaches` | `[]TemplateCacheInfo` | 必返 | 本页条目列表，可以为空 |
| `TemplateCaches[].TeamID` | `*string` | 可缺 | Team ID |
| `TemplateCaches[].TemplateID` | `*string` | 可缺 | 模板 ID |
| `TemplateCaches[].Status` | `*string` | 可缺 | 状态 |
| `TemplateCaches[].StatusReason` | `*string` | 可缺 | 缓存状态的原因 |
| `TemplateCaches[].Progress` | `*int32` | 可缺 | 预热进度，以百分比表示 |
| `TemplateCaches[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `TemplateCaches[].ImageDigest` | `*string` | 可缺 | 缓存所用镜像的摘要 |
| `TemplateCaches[].ImageSizeMB` | `*int32` | 可缺 | 镜像大小（MB） |
| `TemplateCaches[].ReadyTime` | `*string` | 可缺 | 缓存就绪时间 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |

### TemplateCache.GetInfo

```go
result, err := client.TemplateCache.GetInfo(ctx, sandbox.DescribeTemplateCacheRequest{
    TemplateID: templateID,
    TeamID: teamID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TemplateID` | `string` | 必填 | 模板 ID |
| `TeamID` | `string` | 必填 | Team ID |

返回 `*sandbox.TemplateCacheGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `TemplateCache` | `TemplateCacheInfo` | 必返 | 模板缓存信息 |
| `TemplateCache.TeamID` | `*string` | 必返 | Team ID |
| `TemplateCache.TemplateID` | `*string` | 必返 | 模板 ID |
| `TemplateCache.Status` | `*string` | 可缺 | 状态 |
| `TemplateCache.StatusReason` | `*string` | 可缺 | 缓存状态的原因 |
| `TemplateCache.Progress` | `*int32` | 可缺 | 预热进度，以百分比表示 |
| `TemplateCache.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `TemplateCache.ImageDigest` | `*string` | 可缺 | 缓存所用镜像的摘要 |
| `TemplateCache.ImageSizeMB` | `*int32` | 可缺 | 镜像大小（MB） |
| `TemplateCache.ReadyTime` | `*string` | 可缺 | 缓存就绪时间 |

### TemplateCache.Delete

```go
result, err := client.TemplateCache.Delete(ctx, sandbox.DeleteTemplateCacheRequest{
    TemplateID: templateID,
    TeamID: teamID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TemplateID` | `string` | 必填 | 模板 ID |
| `TeamID` | `string` | 必填 | Team ID |

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |

## WarmPool

### WarmPool.Create

```go
result, err := client.WarmPool.Create(ctx, sandbox.CreateWarmPoolRequest{
    TeamID: teamID,
    TemplateID: templateID,
    CapacityPolicy: sandbox.WarmPoolCapacityPolicyInput{MinReadySandboxes: int64(2)},
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 模板 ID |
| `CapacityPolicy` | `WarmPoolCapacityPolicyInput` | 必填 | 预热容量设置 |
| `CapacityPolicy.MinReadySandboxes` | `int64` | 必填 | 预热的实例数 |
| `CapacityPolicy.ScheduledPolicies` | `[]WarmPoolScheduledPolicyInput` | 非必填 | 定时调整目标容量的规则列表 |
| `CapacityPolicy.ScheduledPolicies[].Name` | `string` | 必填 | 名称 |
| `CapacityPolicy.ScheduledPolicies[].ScheduleExpression` | `string` | 必填 | 生效时间的 Cron 表达式 |
| `CapacityPolicy.ScheduledPolicies[].StartTime` | `*string` | 非必填 | 规则开始时间 |
| `CapacityPolicy.ScheduledPolicies[].EndTime` | `*string` | 非必填 | 规则结束时间 |
| `CapacityPolicy.ScheduledPolicies[].TimeZone` | `*string` | 非必填 | 规则执行时使用的时区 |
| `CapacityPolicy.ScheduledPolicies[].Target` | `int64` | 必填 | 触发后所需的就绪实例数 |

返回 `*sandbox.WarmPoolCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `WarmPool` | `WarmPoolInfo` | 必返 | 预热池信息 |
| `WarmPool.TeamID` | `*string` | 必返 | Team ID |
| `WarmPool.TemplateID` | `*string` | 必返 | 模板 ID |
| `WarmPool.CapacityPolicy` | `*WarmPoolCapacityPolicyInfo` | 可缺 | 预热容量设置 |
| `WarmPool.CapacityPolicy.MinReadySandboxes` | `*int64` | 可缺 | 预热的实例数 |
| `WarmPool.CapacityPolicy.ScheduledPolicies` | `[]WarmPoolScheduledPolicyInfo` | 可缺 | 定时调整目标容量的规则列表 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].Name` | `*string` | 可缺 | 名称 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].ScheduleExpression` | `*string` | 可缺 | 生效时间的 Cron 表达式 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].StartTime` | `*string` | 可缺 | 规则开始时间 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].EndTime` | `*string` | 可缺 | 规则结束时间 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].TimeZone` | `*string` | 可缺 | 规则执行时使用的时区 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].Target` | `*int64` | 可缺 | 触发后所需的就绪实例数 |
| `WarmPool.Deleting` | `*bool` | 可缺 | 是否正在删除预热池 |
| `WarmPool.SourceUnavailable` | `*bool` | 可缺 | 关联模板的来源是否不可用 |
| `WarmPool.TargetCapacity` | `*int64` | 可缺 | 当前目标容量，单位为实例数 |
| `WarmPool.Ready` | `Optional[int64]` | 可缺 | 已就绪的实例数 |
| `WarmPool.Preparing` | `Optional[int64]` | 可缺 | 正在准备的实例数 |
| `WarmPool.Releasing` | `Optional[int64]` | 可缺 | 正在释放的实例数 |
| `WarmPool.CapacityObservedTime` | `Optional[string]` | 可缺 | 最近一次获取上述容量数据的时间 |
| `WarmPool.CurrentError` | `Optional[string]` | 可缺 | 当前错误信息 |

### WarmPool.List

```go
page, err := client.WarmPool.List(ctx, sandbox.ListWarmPoolsRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `MaxResults` | `*int32` | 非必填 | 服务默认 `20`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 服务默认 `null` |

返回 `*sandbox.WarmPoolPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `WarmPools` | `[]WarmPoolConfigInfo` | 必返 | 本页条目列表，可以为空 |
| `WarmPools[].TeamID` | `*string` | 可缺 | Team ID |
| `WarmPools[].TemplateID` | `*string` | 可缺 | 模板 ID |
| `WarmPools[].CapacityPolicy` | `*WarmPoolCapacityPolicyInfo` | 可缺 | 预热容量设置 |
| `WarmPools[].CapacityPolicy.MinReadySandboxes` | `*int64` | 可缺 | 预热的实例数 |
| `WarmPools[].CapacityPolicy.ScheduledPolicies` | `[]WarmPoolScheduledPolicyInfo` | 可缺 | 定时调整目标容量的规则列表 |
| `WarmPools[].CapacityPolicy.ScheduledPolicies[].Name` | `*string` | 可缺 | 名称 |
| `WarmPools[].CapacityPolicy.ScheduledPolicies[].ScheduleExpression` | `*string` | 可缺 | 生效时间的 Cron 表达式 |
| `WarmPools[].CapacityPolicy.ScheduledPolicies[].StartTime` | `*string` | 可缺 | 规则开始时间 |
| `WarmPools[].CapacityPolicy.ScheduledPolicies[].EndTime` | `*string` | 可缺 | 规则结束时间 |
| `WarmPools[].CapacityPolicy.ScheduledPolicies[].TimeZone` | `*string` | 可缺 | 规则执行时使用的时区 |
| `WarmPools[].CapacityPolicy.ScheduledPolicies[].Target` | `*int64` | 可缺 | 触发后所需的就绪实例数 |
| `WarmPools[].Deleting` | `*bool` | 可缺 | 是否正在删除预热池 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `Optional[string]` | 必返 | 下一页游标 |

### WarmPool.GetInfo

```go
result, err := client.WarmPool.GetInfo(ctx, sandbox.DescribeWarmPoolRequest{
    TeamID: teamID,
    TemplateID: templateID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 模板 ID |

返回 `*sandbox.WarmPoolGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `WarmPool` | `WarmPoolInfo` | 必返 | 预热池信息 |
| `WarmPool.TeamID` | `*string` | 必返 | Team ID |
| `WarmPool.TemplateID` | `*string` | 必返 | 模板 ID |
| `WarmPool.CapacityPolicy` | `*WarmPoolCapacityPolicyInfo` | 可缺 | 预热容量设置 |
| `WarmPool.CapacityPolicy.MinReadySandboxes` | `*int64` | 可缺 | 预热的实例数 |
| `WarmPool.CapacityPolicy.ScheduledPolicies` | `[]WarmPoolScheduledPolicyInfo` | 可缺 | 定时调整目标容量的规则列表 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].Name` | `*string` | 可缺 | 名称 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].ScheduleExpression` | `*string` | 可缺 | 生效时间的 Cron 表达式 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].StartTime` | `*string` | 可缺 | 规则开始时间 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].EndTime` | `*string` | 可缺 | 规则结束时间 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].TimeZone` | `*string` | 可缺 | 规则执行时使用的时区 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].Target` | `*int64` | 可缺 | 触发后所需的就绪实例数 |
| `WarmPool.Deleting` | `*bool` | 可缺 | 是否正在删除预热池 |
| `WarmPool.SourceUnavailable` | `*bool` | 可缺 | 关联模板的来源是否不可用 |
| `WarmPool.TargetCapacity` | `*int64` | 可缺 | 当前目标容量，单位为实例数 |
| `WarmPool.Ready` | `Optional[int64]` | 可缺 | 已就绪的实例数 |
| `WarmPool.Preparing` | `Optional[int64]` | 可缺 | 正在准备的实例数 |
| `WarmPool.Releasing` | `Optional[int64]` | 可缺 | 正在释放的实例数 |
| `WarmPool.CapacityObservedTime` | `Optional[string]` | 可缺 | 最近一次获取上述容量数据的时间 |
| `WarmPool.CurrentError` | `Optional[string]` | 可缺 | 当前错误信息 |

### WarmPool.Update

```go
result, err := client.WarmPool.Update(ctx, sandbox.UpdateWarmPoolRequest{
    TeamID: teamID,
    TemplateID: templateID,
    CapacityPolicy: sandbox.WarmPoolCapacityPolicyInput{MinReadySandboxes: int64(0)},
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 模板 ID |
| `CapacityPolicy` | `WarmPoolCapacityPolicyInput` | 必填 | 预热容量设置 |
| `CapacityPolicy.MinReadySandboxes` | `int64` | 必填 | 预热的实例数 |
| `CapacityPolicy.ScheduledPolicies` | `[]WarmPoolScheduledPolicyInput` | 非必填 | 定时调整目标容量的规则列表 |
| `CapacityPolicy.ScheduledPolicies[].Name` | `string` | 必填 | 名称 |
| `CapacityPolicy.ScheduledPolicies[].ScheduleExpression` | `string` | 必填 | 生效时间的 Cron 表达式 |
| `CapacityPolicy.ScheduledPolicies[].StartTime` | `*string` | 非必填 | 规则开始时间 |
| `CapacityPolicy.ScheduledPolicies[].EndTime` | `*string` | 非必填 | 规则结束时间 |
| `CapacityPolicy.ScheduledPolicies[].TimeZone` | `*string` | 非必填 | 规则执行时使用的时区 |
| `CapacityPolicy.ScheduledPolicies[].Target` | `int64` | 必填 | 触发后所需的就绪实例数 |

返回 `*sandbox.WarmPoolUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `WarmPool` | `WarmPoolInfo` | 必返 | 预热池信息 |
| `WarmPool.TeamID` | `*string` | 必返 | Team ID |
| `WarmPool.TemplateID` | `*string` | 必返 | 模板 ID |
| `WarmPool.CapacityPolicy` | `*WarmPoolCapacityPolicyInfo` | 可缺 | 预热容量设置 |
| `WarmPool.CapacityPolicy.MinReadySandboxes` | `*int64` | 可缺 | 预热的实例数 |
| `WarmPool.CapacityPolicy.ScheduledPolicies` | `[]WarmPoolScheduledPolicyInfo` | 可缺 | 定时调整目标容量的规则列表 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].Name` | `*string` | 可缺 | 名称 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].ScheduleExpression` | `*string` | 可缺 | 生效时间的 Cron 表达式 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].StartTime` | `*string` | 可缺 | 规则开始时间 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].EndTime` | `*string` | 可缺 | 规则结束时间 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].TimeZone` | `*string` | 可缺 | 规则执行时使用的时区 |
| `WarmPool.CapacityPolicy.ScheduledPolicies[].Target` | `*int64` | 可缺 | 触发后所需的就绪实例数 |
| `WarmPool.Deleting` | `*bool` | 可缺 | 是否正在删除预热池 |
| `WarmPool.SourceUnavailable` | `*bool` | 可缺 | 关联模板的来源是否不可用 |
| `WarmPool.TargetCapacity` | `*int64` | 可缺 | 当前目标容量，单位为实例数 |
| `WarmPool.Ready` | `Optional[int64]` | 可缺 | 已就绪的实例数 |
| `WarmPool.Preparing` | `Optional[int64]` | 可缺 | 正在准备的实例数 |
| `WarmPool.Releasing` | `Optional[int64]` | 可缺 | 正在释放的实例数 |
| `WarmPool.CapacityObservedTime` | `Optional[string]` | 可缺 | 最近一次获取上述容量数据的时间 |
| `WarmPool.CurrentError` | `Optional[string]` | 可缺 | 当前错误信息 |

### WarmPool.Delete

```go
result, err := client.WarmPool.Delete(ctx, sandbox.DeleteWarmPoolRequest{
    TeamID: teamID,
    TemplateID: templateID,
})
```

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 模板 ID |

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
