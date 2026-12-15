# Template

[控制方法与请求 ID](control.md) · [配置与权限](configuration.md) · [分页](pagination.md)

[完整示例：从镜像创建模板、等待就绪、运行命令并清理](template-to-sandbox.md)

[镜像、构建步骤和就绪检查的配方写法](recipes.md)

使用所选地域的 `2026-12-15` 接口。表中业务取值和范围由服务端判定，嵌套字段的必填条件在填写父对象时生效。示例中的 ID 和资源名称请换成自己的值。未附实际输出的示例仅展示调用和取值方式。

## Template.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `ClientToken` | `*string` | 非必填 | 标识同一请求的幂等令牌。最少字符 `1` |
| `Name` | `string` | 必填 | 团队内唯一的模板名称。普通模板 最少字符 `1`，Layer 模板 正则 `\S` |
| `RuntimeConfig` | `Optional[TemplateRuntimeConfig]` | 非必填 | 普通模板的 CPU、内存和网络。Layer 模板可省略或传 null |
| `RuntimeConfig.CPU` | `*float64` | 非必填 | vCPU 核数 |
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
| `BuildConfig.VPCConfig` | `*CreateTemplateBuildNetworkConfig` | 非必填 | 构建时访问镜像仓库的网络。Layer 填写此项时需提供以下三个字段 |
| `BuildConfig.VPCConfig.VPCID` | `*string` | 普通模板非必填，Layer 模板必填 | VPC ID |
| `BuildConfig.VPCConfig.VSwitchID` | `*string` | 普通模板非必填，Layer 模板必填 | 交换机 ID |
| `BuildConfig.VPCConfig.SecurityGroupID` | `*string` | 普通模板非必填，Layer 模板必填 | 安全组 ID |
| `BuildConfig.RegistryConfig` | `*CreateTemplateRegistryConfig` | 非必填 | 镜像仓库的认证和证书设置 |
| `BuildConfig.RegistryConfig.AuthConfig` | `*CreateTemplateRegistryAuthConfig` | 非必填 | Layer 使用认证时同时传入用户名和密码。无需认证时可省略或传空对象 |
| `BuildConfig.RegistryConfig.AuthConfig.UserName` | `*string` | 非必填 | 镜像仓库用户名 |
| `BuildConfig.RegistryConfig.AuthConfig.Password` | `*string` | 非必填 | 镜像仓库密码 |
| `BuildConfig.RegistryConfig.CertConfig` | `*CreateTemplateRegistryCertConfig` | 仅适用于 普通模板，非必填 | 镜像仓库证书设置 |
| `BuildConfig.RegistryConfig.CertConfig.Insecure` | `*bool` | 仅适用于 普通模板，非必填 | 是否允许不安全的镜像仓库连接 |
| `BuildConfig.OSType` | `*string` | 仅适用于 普通模板，非必填 | 操作系统和架构 |
| `BuildConfig.StartCommand` | `*string` | 仅适用于 普通模板，非必填 | 启动命令 |
| `BuildConfig.ReadyCommand` | `*string` | 仅适用于 普通模板，非必填 | 就绪检查命令 |
| `BuildConfig.Steps` | `[]TemplateBuildStep` | 仅适用于 普通模板，非必填 | 按执行顺序排列的构建步骤 |
| `BuildConfig.Steps[].Type` | `string` | 仅适用于 普通模板，必填 | 类型 |
| `BuildConfig.Steps[].Args` | `[]string` | 仅适用于 普通模板，必填 | 参数列表 |
| `BuildConfig.InstallStorageClients` | `*bool` | 仅适用于 普通模板，非必填 | 是否安装存储客户端 |
| `ResourceTags` | `[]CreateTemplateResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |
| `TemplateType` | `*string` | 普通模板非必填，Layer 模板必填 | 普通模板可省略或传 default，创建 Layer 必须传 layer。Layer 的 BuildConfig 只接受 Image、VPCConfig 和 RegistryConfig |
| `QoS` | `Optional[string]` | 仅适用于 Layer 模板，非必填 | 当前服务合同仅为 Layer 声明空值，普通模板应省略。SDK 保留字符串和显式 null，由服务端判断是否接受 |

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
| `Template.RuntimeConfig.CPU` | `*float64` | 可缺 | vCPU 核数 |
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
| `Template.TemplateType` | `*string` | 必返 | 模板类型，例如 `default`、`layer`。服务省略该字段或返回空字符串时按 `default` 读取，其他字符串原样保留 |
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
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{CPU: sandbox.Ptr(float64(2)), MemorySize: sandbox.Ptr(int32(4096))}),
    BuildConfig: sandbox.TemplateBuildConfig{Image: image},
})
if err != nil { return err }
fmt.Println(result.Template.TemplateID)
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Template.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 仅列出该 Team 中可见的二代普通模板和 Layer。最少字符 `1` |
| `MaxResults` | `*int32` | 非必填 | 每页最多返回的条数。服务默认 `20`，≥ `1`，≤ `100`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 上一页返回的续页游标，首次查询时省略。服务默认 `null` |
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
| `Templates[].RuntimeConfig.CPU` | `*float64` | 可缺 | vCPU 核数 |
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
| `Templates[].TemplateType` | `*string` | 必返 | 模板类型，例如 `default`、`layer`。服务省略该字段或返回空字符串时按 `default` 读取，其他字符串原样保留 |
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

## Template.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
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
| `Template.RuntimeConfig.CPU` | `*float64` | 可缺 | vCPU 核数 |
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
| `Template.TemplateType` | `*string` | 必返 | 模板类型，例如 `default`、`layer`。服务省略该字段或返回空字符串时按 `default` 读取，其他字符串原样保留 |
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

## Template.Update

**入参**

清除可空配置字段时，显式传 Null 对应类型。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `TemplateID` | `string` | 必填 | 支持更新的二代普通模板 ID。一代、代际不明的普通模板和 Layer 返回 400，仅修改套餐也受此限制 |
| `RuntimeConfig` | `Optional[TemplateRuntimeUpdateConfig]` | 非必填 | 省略的字段保留原值。允许为空的字段传 null 恢复默认值，列表须完整填写 |
| `RuntimeConfig.CPU` | `Optional[float64]` | 非必填 | vCPU 核数 |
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
| `Template.RuntimeConfig.CPU` | `*float64` | 可缺 | vCPU 核数 |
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
| `Template.TemplateType` | `*string` | 必返 | 模板类型，例如 `default`、`layer`。服务省略该字段或返回空字符串时按 `default` 读取，其他字符串原样保留 |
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

## Template.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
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
