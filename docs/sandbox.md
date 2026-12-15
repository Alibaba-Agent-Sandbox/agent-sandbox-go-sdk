# Sandbox

[控制方法与请求 ID](control.md) · [配置与权限](configuration.md) · [分页](pagination.md)

[完整示例：从镜像创建模板、等待就绪、运行命令并清理](template-to-sandbox.md)

使用所选地域的 `2026-12-15` 接口。表中业务取值和范围由服务端判定，嵌套字段的必填条件在填写父对象时生效。示例中的 ID 和资源名称请换成自己的值。未附实际输出的示例仅展示调用和取值方式。

## Sandbox.Create

**入参**

TemplateID、TemplateName、SnapshotID、SnapshotName 必须选一项。

`CPU` 和 `MemorySize` 可同时填写，按已有模板的实际规格选择物理模板 ID。普通模板须匹配指定规格；已有多规格模板按云端标签选择匹配档。按 ID 选档需要 `sandbox:GetTemplate`，跨档或按名称选档还需要 `sandbox:ListTemplates`；名称查询会读取模板分页，候选缺少规格时再读取详情。两项均省略时直接提交原始模板或快照来源，不增加选档查询。这两个选项不会作为 CPU、内存字段发送给创建实例接口，也不会新建模板。仅传一项、快照来源附带规格或无法唯一选档时不创建实例。回执保留服务返回的物理模板 ID。[选档调用示例](template-to-sandbox.md#按已有模板规格创建实例)

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `ClientToken` | `*string` | 非必填 | 标识同一请求的幂等令牌。最少字符 `1` |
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
| `EnvVars` | `map[string]string` | 非必填 | 实例环境变量 |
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
| `IAM` | `*SandboxIdentity` | 非必填 | 实例身份设置 |
| `IAM.ManagedIdentity` | `*ManagedIdentity` | 非必填 | 托管身份配置 |
| `IAM.ManagedIdentity.Name` | `string` | 必填 | 名称 |
| `IAM.ManagedIdentity.SessionPolicy` | `map[string]any` | 非必填 | 会话权限策略 |
| `IAM.ManagedIdentity.RoleDomains` | `[]string` | 非必填 | 允许使用的角色域名 |
| `IAM.ManagedIdentity.FailStrategy` | `*string` | 非必填 | 身份准备失败时的处理方式 |
| `IAM.ManagedIdentity.OAuth` | `*OAuthConfiguration` | 非必填 | OAuth 授权设置 |
| `IAM.ManagedIdentity.OAuth.M2m` | `[]OAuthProvider` | 非必填 | 应用间授权配置 |
| `IAM.ManagedIdentity.OAuth.M2m[].Provider` | `string` | 必填 | 授权提供方 |
| `IAM.ManagedIdentity.OAuth.M2m[].Scopes` | `[]string` | 非必填 | 请求的授权范围 |
| `IAM.ManagedIdentity.OAuth.M2m[].CredentialRef` | `*string` | 非必填 | 凭据引用 |
| `IAM.ManagedIdentity.OAuth.M2m[].CustomParameters` | `map[string]any` | 非必填 | 授权请求使用的自定义参数 |
| `IAM.ManagedIdentity.OAuth.UserFederation` | `[]OAuthProvider` | 非必填 | 用户联合授权配置 |
| `IAM.ManagedIdentity.OAuth.UserFederation[].Provider` | `string` | 必填 | 授权提供方 |
| `IAM.ManagedIdentity.OAuth.UserFederation[].Scopes` | `[]string` | 非必填 | 请求的授权范围 |
| `IAM.ManagedIdentity.OAuth.UserFederation[].CredentialRef` | `*string` | 非必填 | 凭据引用 |
| `IAM.ManagedIdentity.OAuth.UserFederation[].CustomParameters` | `map[string]any` | 非必填 | 授权请求使用的自定义参数 |
| `IAM.ManagedIdentity.OAuth.UserAssertionRef` | `*string` | 非必填 | 用户身份断言的引用 |
| `IAM.ManagedIdentity.OAuth.UserID` | `*string` | 非必填 | 团队所属用户 ID |
| `IAM.ManagedIdentity.OAuth.AuthorizationState` | `*string` | 非必填 | 授权回调时核对的状态值 |
| `IAM.ManagedIdentity.OAuth.CallbackURL` | `*string` | 非必填 | 授权完成后回调的地址 |
| `IngressVPCConfig` | `*VPCConfig` | 非必填 | 访问实例的入站 VPC 配置 |
| `IngressVPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `IngressVPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `IngressVPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `EgressVPCConfig` | `*VPCConfig` | 非必填 | 实例的出站 VPC 配置 |
| `EgressVPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `EgressVPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `EgressVPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `VolumeMounts` | `[]SandboxVolumeMount` | 非必填 | 按顺序指定的全部卷挂载项。最多 50 项，不能重复 |
| `VolumeMounts[].Name` | `string` | 必填 | 名称 |
| `VolumeMounts[].Path` | `string` | 必填 | 挂载位置的绝对路径 |
| `SandboxID` | `*string` | 非必填 | 自定义实例 ID。最少字符 `1` |
| `LayerTemplateMounts` | `[]LayerTemplateMount` | 非必填 | 实例需要挂载的 Layer 模板和目标目录 |
| `LayerTemplateMounts[].MountDir` | `string` | 必填 | 实例内的挂载目录 |
| `LayerTemplateMounts[].LayerTemplates` | `[]LayerTemplateRef` | 必填 | 需要挂载的 Layer 列表 |
| `LayerTemplateMounts[].LayerTemplates[].LayerTemplateID` | `string` | 必填 | Layer 模板 ID |
| `CPU` | `*float64` | 非必填 | 与 MemorySize 同传，按已有模板的 vCPU 核数选档，支持小数 |
| `MemorySize` | `*int32` | 非必填 | 与 CPU 同传，按已有模板的内存容量选档，单位 MB |
| `Connection` | `*DataConnection` | 非必填 | 本次调用及返回的实例句柄使用的连接设置。省略时沿用客户端设置 |
| `Connection.URL` | `string` | 非必填 | 实例的 envd 地址，供命令、文件和健康检查等请求使用 |
| `Connection.DirectURL` | `string` | 非必填 | 生成文件上传和下载链接使用的直连地址，须能从使用链接的一端访问 |
| `Connection.Version` | `string` | 非必填 | 实例运行的 envd 版本。回执包含版本时，显式填写的版本应与回执一致 |
| `Connection.RequestTimeout` | `*time.Duration` | 非必填 | 本次控制请求及新句柄的请求超时。指向零值时关闭 SDK 超时，仍可通过 context 取消 |
| `Connection.APIHeaders` | `http.Header` | 非必填 | 控制请求的附加 HTTP 头。同名字段覆盖客户端设置，认证和签名头由 SDK 生成 |
| `Connection.Proxy` | `string` | 非必填 | 本次控制请求及新句柄的代理 URL，例如 `http://proxy.example:8080` |
| `Connection.Logger` | `*slog.Logger` | 非必填 | 记录本次控制请求及新句柄的请求日志 |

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

## Sandbox.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `NextToken` | `Optional[string]` | 非必填 | 上一页返回的续页游标，首次查询时省略。服务默认 `null`，最少字符 `1` |
| `TemplateID` | `*string` | 非必填 | 模板 ID。最少字符 `1` |
| `MaxResults` | `*int` | 非必填 | 每页最多返回的条数。服务默认 `20`，≥ `1`，≤ `100` |
| `State` | `[]string` | 非必填 | 按状态筛选，每个值对应一个 `state` 查询参数。空列表和省略都不发送 `state`，结果可包含仍可见的 `terminated` 记录 |
| `ResourceTags` | `[]ResourceTag` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `string` | 必填 | 标签键 |
| `ResourceTags[].TagValue` | `string` | 必填 | 标签值 |

**出参**

返回 `*sandbox.SandboxPage`。`page.Query` 保留调用者传入的参数，每页都有独立副本。可从 `page.Query.TemplateID` 和 `page.Query.MaxResults` 读取模板 ID 与请求页大小。`page.MaxResults` 表示本页结果携带的值。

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

## Sandbox.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `SandboxID` | `string` | 必填 | 实例 ID。最少字符 `1` |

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

## Sandbox.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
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

## Sandbox.Pause

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `SandboxID` | `string` | 必填 | 实例 ID。最少字符 `1` |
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

## Sandbox.Connect

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `SandboxID` | `string` | 必填 | 实例 ID。最少字符 `1` |
| `Timeout` | `*int` | 非必填 | 运行秒数，仅延长剩余运行时间。服务默认 `300`，≥ `1`，≤ `604740` |
| `Memory` | `*bool` | 非必填 | 从仅保留文件系统的暂停状态恢复时传 false。服务默认 `true` |
| `Connection` | `*DataConnection` | 非必填 | 本次调用及返回的实例句柄使用的连接设置。省略时沿用客户端设置 |
| `Connection.URL` | `string` | 非必填 | 实例的 envd 地址，供命令、文件和健康检查等请求使用 |
| `Connection.DirectURL` | `string` | 非必填 | 生成文件上传和下载链接使用的直连地址，须能从使用链接的一端访问 |
| `Connection.Version` | `string` | 非必填 | 实例运行的 envd 版本。回执包含版本时，显式填写的版本应与回执一致 |
| `Connection.RequestTimeout` | `*time.Duration` | 非必填 | 本次控制请求及新句柄的请求超时。指向零值时关闭 SDK 超时，仍可通过 context 取消 |
| `Connection.APIHeaders` | `http.Header` | 非必填 | 控制请求的附加 HTTP 头。同名字段覆盖客户端设置，认证和签名头由 SDK 生成 |
| `Connection.Proxy` | `string` | 非必填 | 本次控制请求及新句柄的代理 URL，例如 `http://proxy.example:8080` |
| `Connection.Logger` | `*slog.Logger` | 非必填 | 记录本次控制请求及新句柄的请求日志 |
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

## Sandbox.Kill

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `SandboxID` | `string` | 必填 | 实例 ID。最少字符 `1` |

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

## Sandbox.AllocateL4Endpoint

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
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
