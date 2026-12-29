# 创建、构建和管理模板

先按团队查询可用模板。已有就绪模板时，用它的 ID 启动实例。需要自己的运行环境时，可提交镜像或在代码中定义构建步骤，查询构建状态，等模板就绪后创建沙箱。[按 CPU 和内存选择规格](#用同一个模板启动不同规格的实例) · [用模板创建沙箱](sandbox.md)

[配置凭据](configuration.md) · [读取请求 ID](control.md#读取请求-id-和公共响应信息)

**查找和管理模板**　[`List`](#templatelist)、[`GetInfo`](#templategetinfo)、[`Create`](#templatecreate)、[`Update`](#templateupdate)、[`Delete`](#templatedelete)

**用 Team Key 查看物理模板和构建**　[`ListAvailable`](#templatelistavailable)、[`Exists`](#templateexists)、[`AliasExists`](#templatealiasexists)、[`GetBuildStatus`](#templategetbuildstatus)

**提交构建及标记版本**　[`Build`](#templatebuild)、[`BuildInBackground`](#templatebuildinbackground)、[`GetTags`](#templategettags)、[`AssignTags`](#templateassigntags)、[`RemoveTags`](#templateremovetags)

[选择基础镜像、编写构建步骤并设置就绪条件](#模板构建配方)

## 从镜像启动一个沙箱

1. 在 Team 中用自己的镜像[创建模板](#templatecreate)，保存返回的 `result.Template.TemplateID`。如果已经有模板 ID，可直接查询它的状态。
2. 查询模板详情，确认返回的 `Status.State` 指向 `"ready"` 后，使用同一个模板 ID 启动实例。[Template.GetInfo](#templategetinfo) · [Sandbox.Create](sandbox.md#sandboxcreate)
3. 用完实例后释放它。模板可以继续用于创建其他实例。需要一起清理时，再用模板 ID [删除模板](#templatedelete)。

使用 `Template.Build` 或 `Template.BuildInBackground` 提交构建时，可以保存返回的模板 ID 和构建 ID，凭这两个 ID 逐次读取构建日志。[编写构建配置](#模板构建配方) · [查询构建状态](#templategetbuildstatus) · [打印构建日志](#打印模板构建日志)

## 配置销毁前的钩子

销毁前的钩子在沙箱内执行指定命令，可用于提交任务状态或保存数据。使用[本版 SDK](../README.md#从源码安装)，按[从镜像创建模板](template-to-sandbox.md)准备地域、Team、镜像和凭据。示例镜像应包含可由 `/bin/sh` 读取执行的 `/opt/hooks/prestop.sh`。选择该 Team 中未使用的模板名。每项操作所需的 RAM 权限见[操作权限表](configuration.md#按方法授予权限)。

下面将钩子执行时限设为 5 秒。省略 `TimeoutSeconds` 或使用 `sandbox.Null[int32]()` 时，服务默认给钩子 3 秒。

```go
hook := &sandbox.TemplateLifecycleHookConfig{
    PreStop: &sandbox.TemplateLifecycleHookPreStop{
        Exec: &sandbox.TemplateLifecycleHookExec{
            Command: []string{"/bin/sh", "/opt/hooks/prestop.sh"},
        },
        TimeoutSeconds: sandbox.Some(int32(5)),
    },
}
result, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: sandbox.Ptr(teamID),
    Name: "worker-hook-test",
    BuildConfig: sandbox.TemplateBuildConfig{Image: image},
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{LifecycleHookConfig: hook}),
})
if err != nil {
    return err
}
fmt.Println(result.Template.TemplateID, result.ResponseMetadata.RequestID)
```

给已有模板设置时，使用该模板的 ID，并确认它的镜像已包含所用脚本。

```go
result, err := client.Template.Update(ctx, sandbox.UpdateTemplateRequest{
    TeamID: teamID, TemplateID: templateID,
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeUpdateConfig{LifecycleHookConfig: hook}),
})
if err != nil {
    return err
}
fmt.Println(result.Template.TemplateID, result.ResponseMetadata.RequestID)
```

如需核实执行，可让脚本向外部存储写入一条本次测试专用的记录，并为它提供访问目标位置所需的最小权限。

1. 用回执的模板 ID 查询状态。模板就绪后，从该 ID 创建测试实例。模板回执不返回钩子字段。
2. 确认测试记录尚未出现，保存实例 ID，再调用 `sb.Kill`。删除请求需要等钩子执行，示例用 `WithRequestTimeout` 为该调用设置 30 秒请求时限。父级 `ctx` 的截止时间仍然生效。删除返回超时时，可以[查询原实例](sandbox.md#sandboxgetinfo)核对状态。

   ```go
   killCtx, err := sandbox.WithRequestTimeout(ctx, 30*time.Second)
   if err != nil {
       return err
   }
   if _, err := sb.Kill(killCtx); err != nil {
       return err
   }
   ```

3. 在实例之外读回测试记录。测试结束后清理本次创建的模板和记录。

杭州实测中，`Template.Update` 成功、`Template.GetInfo` 显示 `ready` 后，新建实例仍曾执行旧钩子。验证更新时，让新旧脚本写入不同标记，用新建实例核实新标记后再切换生产任务。若仍记录到旧钩子，或需要按模板 ID 切换，使用 `Template.Create` 新建带新钩子的模板。验证新模板后，再用它的 `TemplateID` 创建实例。

[创建钩子字段](https://help.aliyun.com/zh/agent-sandbox/api-sandbox-2026-08-20-createtemplatelifecyclehookconfig) · [更新钩子字段](https://help.aliyun.com/zh/agent-sandbox/api-sandbox-2026-08-20-publicupdatetemplatelifecyclehookconfig)

## Template

### Template.List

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

**入参**

`Prefix` 匹配普通模板和多规格模板的公开名称。按 `ResourceTags` 筛选多规格模板时，SDK 会额外查询其他规格，确认每一档都匹配。列表读到默认档时显示一次多规格模板。`MaxResults` 限制服务本页读取的物理模板数，筛选并合并后页中可能只剩少量条目或为空。例如设置 `MaxResults=10`，连续三页可能分别显示 10、5、8 个公开模板。使用 `page.NextPage(ctx)` 沿用原来的前缀和其他筛选条件，直至返回 `io.EOF`。手动续页时检查 `page.NextToken != nil && *page.NextToken != ""`。

如果某一档的规格或标签信息不足以确认它所属的多规格模板，列表会按该档在云端的原名和 ID 单独显示。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 要查询普通模板和 Layer 的 Team ID。需要 `sandbox:ListTemplates` 权限 |
| `Prefix` | `*string` | 非必填 | 按模板公开名称前缀筛选，区分大小写。省略或传入空字符串时返回符合其他条件的全部模板。手动续页时保留相同前缀 |
| `MaxResults` | `*int32` | 非必填 | 请求的每页物理模板数，省略时采用服务默认值 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记。按前缀查询时，可用普通模板的原生游标。`tpl:ordinary:` 和 `tpl:managed:` 开头的标记用于区分查询阶段，完整遍历时请原样沿用 SDK 返回的标记 |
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
| `Templates[].RuntimeConfig.SandboxConfig` | `*TemplateGenerationConfigInfo` | 可缺 | 实例代际配置。服务省略时为 `nil`。 |
| `Templates[].RuntimeConfig.SandboxConfig.Generation` | `*int32` | 可缺 | 服务返回的实例代际 |
| `Templates[].RuntimeConfig.AllowInternetAccess` | `*bool` | 可缺 | 默认是否允许实例访问互联网。服务省略时为 `nil`，明确关闭时指向 `false`。 |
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
| `Templates[].TemplateType` | `*string` | 必返 | 普通模板为 `default`，Layer 为 `layer`。服务省略类型或返回空字符串时按 `default` 读取，其他非空字符串原样返回。 |
| `NextToken` | `*string` | 可缺 | 下一页游标。`nil` 或指向空字符串表示已到末页 |
| `MaxResults` | `*int32` | 可缺 | 服务返回的物理模板页上限，服务省略时为 `nil`。合并后的实际条数用 `len(page.Templates)` 读取。 |
| `Templates[].Profiles` | `[]TemplateProfile` | 此接口省略，为 nil | 各档 ID 与状态用 Template.GetInfo 读取 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

### Template.GetInfo

默认详情使用创建时指定规格的真实模板 ID。每个 `Profiles[i].TemplateID` 属于该档，`Profiles[i].Status` 给出该档的构建状态。各档都为 `ready` 才表示全部构建就绪。

**入参**

单规格模板返回自己的详情。多规格模板可用任一档的真实 ID 查询。创建时声明的某一档暂时查不到时，整次查询返回 `*sandbox.TemplateOperationError`。各档均可查时，构建失败的档位会返回指向 `"error"` 的 `Status.State`。

如果该物理模板的规格或标签不足以确认它所属的多规格模板，按 ID 查询会返回它在云端的原名、ID 和详情，不汇总其他档位。更新、删除及显式选规格仍须能确认多规格成员。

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
| `Template.RuntimeConfig.SandboxConfig` | `*TemplateGenerationConfigInfo` | 可缺 | 实例代际配置。服务省略时为 `nil`。 |
| `Template.RuntimeConfig.SandboxConfig.Generation` | `*int32` | 可缺 | 服务返回的实例代际 |
| `Template.RuntimeConfig.AllowInternetAccess` | `*bool` | 可缺 | 默认是否允许实例访问互联网。服务省略时为 `nil`，明确关闭时指向 `false`。 |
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
| `Template.TemplateType` | `*string` | 必返 | 普通模板为 `default`，Layer 为 `layer`。服务省略类型或返回空字符串时按 `default` 读取，其他非空字符串原样返回。 |
| `Template.Profiles` | `[]TemplateProfile` | 多规格模板 | 第一项为默认档 |
| `Template.Profiles[].CloudName` | `string` | 多规格模板 | 该档在控制台显示的名称 |
| `Template.Profiles[].CPU` | `float64` | 多规格模板 | vCPU 核数 |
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

### Template.Create

**入参**

创建普通模板时，如果指定了 `TeamID` 和非空名称，且 CPU 核数和内存容量（MB）都是清单能精确表示的正整数，SDK 会按[规格清单](#用同一个模板启动不同规格的实例)创建模板。你填写的规格是默认档，每档占一个云模板配额。

例如，`RuntimeConfig` 中填写 `CPU: sandbox.Ptr(0.5), MemorySize: sandbox.Ptr(int32(2048))` 只提交一次创建请求，服务决定是否接受这组规格。省略 Team 或任一规格字段，设置零值、负数或无法按档位格式精确表示的规格，或创建 Layer 时，SDK 也只提交一次，并保留已填的规格值。

创建时若提供 `Copy` 或 `EnvdInject`，服务文档要求同时填写该动作的 `Enabled`。SDK 保留省略状态，是否接受由服务决定。

创建成功表示已取得模板 ID。要确认构建结果，请读取 `Template.GetInfo` 的 `result.Template.Status.State` 和 `result.Template.Status.Reason.Message`（如有）。例如，杭州一次使用 0.5 核、2048 MB 的请求返回了模板 ID，随后构建状态为 `error`，原因是该运行时要求整数核。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 单次创建普通模板或 Layer 时，省略会使用账号的默认 Team。多规格模板必须指定 Team ID。创建需要 sandbox:CreateTemplate，多规格还需 sandbox:ListTemplates，清理已建档需 sandbox:DeleteTemplate |
| `Name` | `string` | 必填 | Team 内的模板名，名称格式由服务校验。创建多规格模板时使用非空公开名称，服务按各档实际名称校验 |
| `RuntimeConfig` | `Optional[TemplateRuntimeConfig]` | 非必填 | 普通模板的 CPU、内存与网络。创建 Layer 时传 null 与省略运行配置等价，仍会提交指定的源镜像等设置 |
| `RuntimeConfig.CPU` | `*float64` | 非必填 | vCPU 核数，可含小数。服务决定可用规格 |
| `RuntimeConfig.MemorySize` | `*int32` | 非必填 | 内存容量（MB），例如 `8192` |
| `RuntimeConfig.SandboxConfig` | `*TemplateGenerationConfig` | 非必填 | 模板的实例代际配置 |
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
| `RuntimeConfig.LifecycleHookConfig` | `*TemplateLifecycleHookConfig` | 非必填 | 沙箱的销毁前钩子配置。见[配置销毁前的钩子](#配置销毁前的钩子) |
| `RuntimeConfig.LifecycleHookConfig.PreStop` | `*TemplateLifecycleHookPreStop` | 非必填 | 沙箱销毁前执行的操作 |
| `RuntimeConfig.LifecycleHookConfig.PreStop.Exec` | `*TemplateLifecycleHookExec` | 必填 | 设置 PreStop 时提供执行配置 |
| `RuntimeConfig.LifecycleHookConfig.PreStop.Exec.Command` | `[]string` | 必填 | 设置 PreStop 时填写。第一项为可执行文件，其余项为参数。创建模板时传空切片表示不设置钩子 |
| `RuntimeConfig.LifecycleHookConfig.PreStop.TimeoutSeconds` | `Optional[int32]` | 非必填 | 钩子时限，单位秒。服务要求正整数，省略或显式传 null 时默认 3 秒 |
| `BuildConfig` | `TemplateBuildConfig` | 非必填 | 普通模板与 Layer 均可提交源镜像设置、构建动作或[通过代码生成的构建配置](#模板构建配方)。零值省略，`sandbox.EmptyTemplateBuildConfig()` 显式发送空构建对象 |
| `BuildConfig.Image` | `string` | 非必填 | 源镜像地址。需要显式发送空字符串时可用 `sandbox.TemplateBuildConfig{}.WithImage("")` |
| `BuildConfig.RegistryType` | `*string` | 非必填 | 源镜像仓库类型，支持 `oci`、`acr`、`acree`。 |
| `BuildConfig.ACRInstanceID` | `*string` | 非必填 | 源 ACR 企业版实例 ID。创建时源类型为 `acree` 必填，字符串原值交由服务校验。 |
| `BuildConfig.Copy` | `*TemplateImageCopyConfig` | 非必填 | 目标镜像仓库的复制配置，凭据、TLS 和网络可与源镜像仓库分别设置。 |
| `BuildConfig.Copy.Enabled` | `*bool` | 非必填 | 是否启用镜像复制。用 `sandbox.Ptr(false)` 明确关闭，`nil` 省略该字段，由服务判断 |
| `BuildConfig.EnvdInject` | `*TemplateEnvdInjectCreateConfig` | 非必填 | 镜像构建时的 envd 注入设置 |
| `BuildConfig.EnvdInject.Enabled` | `*bool` | 非必填 | 是否请求注入 envd。用 `sandbox.Ptr(false)` 明确关闭，`nil` 省略该字段，由服务判断 |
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
| `BuildConfig.Steps[].Type` | `*string` | 非必填 | 常见指令有 `USER`、`WORKDIR`、`ENV` 和 `RUN`。例如 `sandbox.Ptr("RUN")`。`nil` 省略字段，`sandbox.Ptr("")` 传空字符串。指令是否支持由服务判断。 |
| `BuildConfig.Steps[].Args` | `[]string` | 非必填 | 本步骤的有序参数，nil 省略，空切片发送空数组。[构建配置示例](#templatebuildconfig) |
| `BuildConfig.InstallStorageClients` | `*bool` | 非必填 | 是否安装存储客户端 |
| `ResourceTags` | `[]CreateTemplateResourceTagsItem` | 非必填 | 自定义资源标签。多规格模板保留 `abx-profile-set`、`abx-profile-sizes` 两个标签键 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |
| `TemplateType` | `*string` | 非必填 | 省略或传 `"default"` 创建普通模板。传 `"layer"` 创建 Layer 模板，账号未开通 Layer 时返回 403。其他字符串原样提交，由服务判断是否支持。仅普通模板启用多规格和默认代际 |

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
| `Template.Profiles[].CPU` | `float64` | 多规格模板 | CPU 核数 |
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

每档开始构建后可以查询状态。用完实例后按模板 ID 删除本次创建的模板。[多规格模板](#创建模板)

### Template.Update

**入参**

下表中的 `Optional[T]` 字段留零值表示省略，用 `sandbox.Some(value)` 提交具体值，用 `sandbox.Null[T]()` 显式提交 JSON `null`。例如，在 `TemplateBuildUpdateConfig` 中填写 `RegistryConfig: sandbox.Null[sandbox.PublicUpdateTemplateRegistryConfig]()`，会向服务提交 `"registryConfig": null`。服务决定是否接受该值以及是否清除已有设置。

传入多规格模板中任一档的 ID 会更新所有档的共同配置。请省略各档的 CPU 和内存，也不要将整个 `RuntimeConfig` 设为 `null`，使用 `[]` 只创建默认档时同样适用。任一档更新失败，整次更新返回 `*sandbox.TemplateOperationError`，SDK 停止提交后续档。对 Layer 调用更新时，服务返回本次写入结果或错误。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 要更新的模板 ID。需要 `sandbox:GetTemplate`、`sandbox:UpdateTemplate`，两档及以上还需 `sandbox:ListTemplates` |
| `RuntimeConfig` | `Optional[TemplateRuntimeUpdateConfig]` | 非必填 | 只设置本次修改的字段。用 `sandbox.Null[sandbox.TemplateRuntimeUpdateConfig]()` 提交 `null` |
| `RuntimeConfig.CPU` | `Optional[float64]` | 非必填 | 普通模板可提交含小数的 vCPU 数值，服务决定可用规格。受管多规格模板的 CPU 不能改 |
| `RuntimeConfig.MemorySize` | `Optional[int32]` | 非必填 | 内存容量，单位 MB，服务决定可用规格。受管多规格模板的内存不能改 |
| `RuntimeConfig.SandboxConfig` | `*TemplateGenerationConfig` | 非必填 | 模板的实例代际配置 |
| `RuntimeConfig.SandboxConfig.Generation` | `*int32` | 非必填 | 普通模板的实例代际，1 表示一代，2 表示二代。省略时保持原有代际。 |
| `RuntimeConfig.DiskSize` | `Optional[int32]` | 非必填 | 磁盘容量，单位 MB |
| `RuntimeConfig.AllowInternetAccess` | `Optional[bool]` | 非必填 | 默认是否允许实例访问互联网 |
| `RuntimeConfig.EgressVPCConfig` | `Optional[PublicUpdateTemplateVPCConfig]` | 非必填 | 实例的出站 VPC 配置 |
| `RuntimeConfig.EgressVPCConfig.VPCID` | `Optional[string]` | 非必填 | VPC ID |
| `RuntimeConfig.EgressVPCConfig.SecurityGroupID` | `Optional[string]` | 非必填 | 安全组 ID |
| `RuntimeConfig.EgressVPCConfig.VSwitchIDs` | `Optional[[]string]` | 非必填 | 交换机 ID 列表 |
| `RuntimeConfig.EgressVPCConfig.Role` | `Optional[string]` | 非必填 | 用于配置出站网络的 RAM 角色 |
| `RuntimeConfig.AllowedVPCs` | `Optional[[]string]` | 非必填 | 可传 VPC ID 列表。用 `sandbox.Some([]string{})` 请求清除绑定，`sandbox.Null[[]string]()` 发送 `null` |
| `RuntimeConfig.LogConfig` | `Optional[PublicUpdateTemplateLogConfig]` | 非必填 | 日志投递位置 |
| `RuntimeConfig.LogConfig.Project` | `Optional[string]` | 非必填 | 日志服务 Project 名称 |
| `RuntimeConfig.LogConfig.Logstore` | `Optional[string]` | 非必填 | 日志服务 Logstore 名称 |
| `RuntimeConfig.LifecycleHookConfig` | `*TemplateLifecycleHookConfig` | 非必填 | 沙箱的销毁前钩子配置。见[配置销毁前的钩子](#配置销毁前的钩子) |
| `RuntimeConfig.LifecycleHookConfig.PreStop` | `*TemplateLifecycleHookPreStop` | 非必填 | 沙箱销毁前执行的操作 |
| `RuntimeConfig.LifecycleHookConfig.PreStop.Exec` | `*TemplateLifecycleHookExec` | 必填 | 设置 PreStop 时提供执行配置 |
| `RuntimeConfig.LifecycleHookConfig.PreStop.Exec.Command` | `[]string` | 必填 | 设置 PreStop 时填写。第一项为可执行文件，其余项为参数 |
| `RuntimeConfig.LifecycleHookConfig.PreStop.TimeoutSeconds` | `Optional[int32]` | 非必填 | 钩子时限，单位秒。服务要求正整数，省略或显式传 null 时默认 3 秒 |
| `BuildConfig` | `Optional[TemplateBuildUpdateConfig]` | 非必填 | 只设置本次修改的构建字段。用 `sandbox.Null[sandbox.TemplateBuildUpdateConfig]()` 提交 `null` |
| `BuildConfig.Image` | `Optional[string]` | 非必填 | 镜像地址 |
| `BuildConfig.RegistryType` | `*string` | 非必填 | 源镜像仓库类型，支持 `oci`、`acr`、`acree`。 |
| `BuildConfig.ACRInstanceID` | `*string` | 非必填 | 源 ACR 企业版实例 ID。创建时源类型为 `acree` 必填，字符串原值交由服务校验。 |
| `BuildConfig.OSType` | `*string` | 非必填 | 更新模板的操作系统类型，例如 `linux-amd64`。 |
| `BuildConfig.Copy` | `*TemplateImageCopyUpdateConfig` | 非必填 | 按需填写复制字段。省略时不提交此动作，传入 `&sandbox.TemplateImageCopyUpdateConfig{}` 会提交空对象。 |
| `BuildConfig.Copy.Enabled` | `*bool` | 非必填 | 是否启用镜像复制。传 `false` 明确关闭。 |
| `BuildConfig.EnvdInject` | `*TemplateEnvdInjectConfig` | 非必填 | 镜像构建时的 envd 注入设置 |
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
| `BuildConfig.Steps[].Type` | `*string` | 非必填 | 常见指令有 `USER`、`WORKDIR`、`ENV` 和 `RUN`。例如 `sandbox.Ptr("RUN")`。`nil` 省略字段，`sandbox.Ptr("")` 传空字符串。指令是否支持由服务判断。 |
| `BuildConfig.Steps[].Args` | `[]string` | 非必填 | 本步骤的有序参数，nil 省略，空切片发送空数组。[构建配置示例](#templatebuildconfig) |
| `BuildConfig.InstallStorageClients` | `Optional[bool]` | 非必填 | 是否安装存储客户端 |
| `QoS` | `*string` | 非必填 | 模板订阅计划，如 `eco`、`std`、`pro`。可用值由服务决定。 |

`sandbox.Some(sandbox.TemplateBuildUpdateConfig{})` 提交空构建对象。传入空的 `Steps` 切片会提交空数组。服务拒绝更新时可读取返回的错误码和请求 ID。

同一请求无法同时将对象设为 `null` 并设置其子字段。以下两种组合会在发送请求前返回 `*sandbox.UnsupportedError`。

- 将 `RuntimeConfig` 设为 `null`，同时设置源镜像、仓库、构建网络、操作系统、启动命令、就绪命令或步骤。这些设置都写入 `runtimeConfig.sandboxConfig`。
- 将 `BuildConfig.RegistryConfig` 设为 `null`，同时填写 `BuildConfig.NetworkConfig`。构建网络属于源仓库配置。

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

### Template.Delete

**入参**

传入多规格模板中任一档的 ID 会删除同一次创建的所有档，最后删除默认档。普通模板只删除传入 ID 对应的模板。读取模板详情失败时，SDK 返回查询错误，不发送删除请求。只要有一档缺少删除确认，整次删除返回 `*sandbox.TemplateOperationError`。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `TemplateID` | `string` | 必填 | 要删除的模板 ID。需要 `sandbox:GetTemplate`、`sandbox:DeleteTemplate`，两档及以上还需 `sandbox:ListTemplates`。仍被引用的 Layer 可能无法删除 |

**出参**

返回 `*sandbox.OperationSuccessResult`。多规格模板删除成功时，顶层结果来自默认档。各档的回执见 `result.ResponseMetadata.TemplateWrites`。缺少任一档的删除确认时，调用返回 `*sandbox.TemplateOperationError`。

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

### Template.ListAvailable

按页读取当前 Team 在该地域可见的物理模板。使用 RAM 模板列表可按公开名称前缀和资源标签筛选，或查看多规格模板。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 可设置取消和超时 |
| `TeamID` | `string` | 必填 | 当前 Key 绑定的 Team ID。使用 RAM 查找已有 Key 时用于限定 Team |
| `Limit` | `*int` | 非必填 | 可选整数。省略时由网关决定页大小，显式值按原值提交 |
| `NextToken` | `*string` | 非必填 | 使用上一页返回的游标 |

**出参**　`*sandbox.AvailableResourcePage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `page.Items` | `[]map[string]any` | 必返 | 可为空列表。每项都包含非空的 `templateID` 字符串，其他字段按服务返回读取 |
| `page.NextToken` | `*string` | 可缺 | 取自响应头 `X-Next-Token`。缺省为 `nil`。缺省或空字符串表示已结束 |
| `page.ResponseMetadata` | `ResponseMetadata` | 必返 | 本次 HTTP 状态和公共响应头。服务提供请求 ID 时可从这里读取 |

每项的 `templateID` 可用于启动实例。杭州回包还提供了 `aliases`、`names`、`public`、`cpuCount`、`memoryMB`、`diskSizeMB`、`buildID`、`buildStatus`、`buildCount`、`spawnCount`、`envdVersion`、`createdAt`、`updatedAt`、`lastSpawnedAt`、`createdBy`、`accountID`、`userID`。请按字段是否存在读取。

通过 `page.ResponseMetadata.RequestID` 读取本次请求 ID。

**调用及输出**

```go
page, err := client.Template.ListAvailable(ctx, sandbox.ListAvailableTemplatesRequest{TeamID: teamID, Limit: sandbox.Ptr(1)})
if err != nil { return err }
fmt.Println(len(page.Items), page.NextToken != nil && *page.NextToken != "", page.ResponseMetadata.StatusCode)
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

### Template.Build

使用当前地域和 Team 的 API Key 提交构建配置并等待构建。回调按顺序接收提交消息和构建日志。当服务报告 `ready` 或 `error` 时，SDK 读完剩余日志，再返回结果或错误。收到其他状态字符串时，SDK 继续轮询。

可用 `ctx` 限制总等待时间。要自行控制轮询间隔，请用 [`BuildInBackground`](#templatebuildinbackground) 提交，再调用 [`GetBuildStatus`](#templategetbuildstatus) 查询。停止轮询不会取消云端构建。

已经分配两个 ID 后遇到错误时，可通过 `errors.As(err, &buildErr)` 取得 `*sandbox.TemplateBuildError`，读取 `TemplateID`、`BuildID`、申请时的 `RequestMetadata.RequestID` 和失败请求的 `ResponseMetadata.RequestID`。云端拒绝的原因可从其包装的 `*sandbox.APIError` 读取。构建以 `error` 结束时，`buildErr.Error()` 提供服务返回的原因，`APIError.Details` 保留服务返回的步骤、日志和附加字段。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 在调用方设定整体截止时间或取消 |
| `TeamID` | `string` | 必填 | 执行构建的 Team |
| `Template` | `TemplateBuildConfig` | 必填 | 用 FromImage、FromTemplate 或其他构建配置构造方法准备镜像、步骤和启动命令 |
| `Name` | `*string` | 非必填 | 模板名称，支持 `name:tag`。用 `sandbox.Ptr(name)` 提供；nil 省略。非空 Name 优先于 Alias |
| `Alias` | `*string` | 非必填 | 兼容名称。Name 为 nil 或空字符串时使用已提供的 Alias；两项均为 nil 时不发送名称。`sandbox.Ptr("")` 保留显式空字符串 |
| `Tags` | `[]string` | 非必填 | 构建标签，nil 省略，显式空切片发送空数组 |
| `CPUCount` | `*float64` | 非必填 | 构建模板的 vCPU 核数，使用 `sandbox.Ptr(2.0)` 或 `sandbox.Ptr(0.5)`。服务决定可用规格 |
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
| `Name` | `string` | 必返 | 本次提交的模板名称。省略名称时为空字符串 |
| `Alias` | `string` | 必返 | 本次提交的名称，与 Name 相同。省略名称时为空字符串 |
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
    TeamID: teamID, Template: recipe, Name: sandbox.Ptr(name),
})
if err != nil { return err }
fmt.Println(result.RequestMetadata.StatusCode, result.ResponseMetadata.StatusCode,
    result.TemplateID != "", result.BuildID != "", result.ResponseMetadata.RequestID != "")
```

杭州的一次从普通镜像构建的调用输出如下。前台约 4.14 秒返回，按回执两个 ID 查询为 ready，有 6 条结构化日志。删除后按模板 ID 查询得到 404。

```text
202 202 true true true
```

### Template.BuildInBackground

使用当前地域和 Team 的 API Key 提交构建配置。服务接受启动请求后立即返回模板 ID 和构建 ID。后台模式的回调只接收提交阶段的消息。用这两个 ID 调用 [`GetBuildStatus`](#templategetbuildstatus) 查询状态和日志。

已经分配两个 ID 后遇到错误时，可通过 `errors.As(err, &buildErr)` 取得 `*sandbox.TemplateBuildError`，读取 `TemplateID`、`BuildID`、申请时的 `RequestMetadata.RequestID` 和失败请求的 `ResponseMetadata.RequestID`。云端拒绝的原因可从其包装的 `*sandbox.APIError` 读取。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 在调用方设定整体截止时间或取消 |
| `TeamID` | `string` | 必填 | 执行构建的 Team |
| `Template` | `TemplateBuildConfig` | 必填 | 用 FromImage、FromTemplate 或其他构建配置构造方法准备镜像、步骤和启动命令 |
| `Name` | `*string` | 非必填 | 模板名称，支持 `name:tag`。用 `sandbox.Ptr(name)` 提供；nil 省略。非空 Name 优先于 Alias |
| `Alias` | `*string` | 非必填 | 兼容名称。Name 为 nil 或空字符串时使用已提供的 Alias；两项均为 nil 时不发送名称。`sandbox.Ptr("")` 保留显式空字符串 |
| `Tags` | `[]string` | 非必填 | 构建标签，nil 省略，显式空切片发送空数组 |
| `CPUCount` | `*float64` | 非必填 | 构建模板的 vCPU 核数，使用 `sandbox.Ptr(2.0)` 或 `sandbox.Ptr(0.5)`。服务决定可用规格 |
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
| `Name` | `string` | 必返 | 本次提交的模板名称。省略名称时为空字符串 |
| `Alias` | `string` | 必返 | 本次提交的名称，与 Name 相同。省略名称时为空字符串 |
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
    TeamID: teamID, Template: recipe, Name: sandbox.Ptr(name),
})
if err != nil { return err }
fmt.Println(result.RequestMetadata.StatusCode, result.ResponseMetadata.StatusCode,
    result.TemplateID != "", result.BuildID != "", result.ResponseMetadata.RequestID != "")
```

杭州的一次从普通镜像构建的调用输出如下。后台约 0.30 秒返回，按两个 ID 立即查询为 building，之后查询为 ready。删除后按模板 ID 查询得到 404。

```text
202 202 true true true
```

### Template.GetBuildStatus

每次调用查询一次构建状态和日志，按原值返回状态字符串。可直接使用 `BuildInBackground` 返回的 `TemplateID` 和 `BuildID`，也可以从物理模板列表读取 `templateID` 和 `buildID`。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制取消与调用期限 |
| `TeamID` | `string` | 必填 | 此地域的 Team Key 所属 Team |
| `TemplateID` | `string` | 必填 | 模板 ID 或名称 |
| `BuildID` | `string` | 必填 | 要查询的构建 ID |
| `LogsOffset` | `*int` | 非必填 | 日志起始偏移，省略时由服务决定 |

**出参**　`*sandbox.TemplateBuildStatusResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `TemplateID` | `string` | 必返 | 模板 ID |
| `BuildID` | `string` | 必返 | 构建 ID |
| `Status` | `string` | 必返 | 构建状态 |
| `Logs` | `[]string` | 必返 | 服务的文本日志，可为空列表 |
| `LogEntries` | `[]map[string]any` | 必返 | 结构化日志，保留服务字段，可为空列表 |
| `Reason` | `Optional[map[string]any]` | 可缺 | 可为对象或显式 `null`，省略时未设置 |
| `ExtraFields` | `map[string]any` | 必返 | 其余响应字段，没有附加字段时为空映射 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次响应的 HTTP 状态 |
| `ResponseMetadata.RequestID` | `string` | 可缺 | 服务未提供请求 ID 时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 本次响应可读的公共头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 为 `nil` | 此调用没有外层响应字段 |

**调用**

```go
v, err := client.Template.GetBuildStatus(ctx, sandbox.GetTemplateBuildStatusRequest{TeamID: teamID, TemplateID: templateID, BuildID: buildID, LogsOffset: sandbox.Ptr(0)})
if err != nil { return err }
fmt.Println(v.Status, len(v.LogEntries), v.ResponseMetadata.StatusCode, v.ResponseMetadata.RequestID != "")
```

杭州一次实际输出为 `ready 3 200 true`。

### Template.GetTags

查询 `default` 对应的源构建时，把模板的物理 ID 传给 `TemplateID`。查询新分配的标签时，改传同一模板的名称，省略 `:标签` 后缀。杭州同一个模板按 ID 只查到 `default`，按名称能查到新增标签。两次查询中 `default` 的 `buildID` 可能不同。

核对新增标签时，将它的 `buildID` 与源构建 ID 及分配回执中的构建 ID 比较。杭州服务曾接受带有未分配或已移除标签的实例创建请求，仅凭创建成功无法确定实例使用了哪个构建。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制取消与调用期限 |
| `TeamID` | `string` | 必填 | 此地域的 Team Key 所属 Team |
| `TemplateID` | `string` | 必填 | 物理 ID 用于查源构建，模板名称用于查新增或已移除的标签 |

**出参**　`*sandbox.TemplateTagsResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Items` | `[]map[string]any` | 必返 | 列表可为空。每项保留网关原字段 |
| `Items[i]["tag"]` | `string` | 每项必返 | 构建标签 |
| `Items[i]["buildID"]` | `string` | 每项必返 | 标签关联的构建 ID |
| `Items[i]["createdAt"]` | `string` | 每项必返 | 服务返回的创建时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次响应的 HTTP 状态 |
| `ResponseMetadata.RequestID` | `string` | 可缺 | 服务未提供请求 ID 时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 本次响应可读的公共头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 为 `nil` | 此调用没有外层响应字段 |

**调用**

```go
source, err := client.Template.GetTags(ctx, sandbox.GetTemplateTagsRequest{TeamID: teamID, TemplateID: templateID})
if err != nil { return err }
var sourceID string
for _, tag := range source.Items {
    if tag["tag"] == "default" {
        sourceID, _ = tag["buildID"].(string)
        break
    }
}
v, err := client.Template.GetTags(ctx, sandbox.GetTemplateTagsRequest{TeamID: teamID, TemplateID: templateName})
if err != nil { return err }
matches := false
for _, tag := range v.Items {
    if sourceID != "" && tag["tag"] == "review" && tag["buildID"] == sourceID {
        matches = true
        break
    }
}
fmt.Println(v.ResponseMetadata.StatusCode, len(v.Items), v.ResponseMetadata.RequestID != "", matches)
```

杭州一次查询的输出为 `200 5 true true`。模板有默认标签和四个新增标签。最后一项表示 `review` 指向按物理 ID 查到的源构建。

### Template.AssignTags

在指定模板的构建上分配标签，一次提交整个列表。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制取消与调用期限 |
| `TeamID` | `string` | 必填 | 此地域的 Team Key 所属 Team |
| `TargetName` | `string` | 必填 | 如 templateName:sourceTag，指向目标构建 |
| `Tags` | `[]string` | 必填 | 一个或多个标签，元素保持传入的顺序 |

**出参**　`*sandbox.AssignedTemplateTags`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `BuildID` | `string` | 必返 | 服务指定的构建 ID |
| `Tags` | `[]string` | 必返 | 服务返回的标签，可为空列表 |
| `ExtraFields` | `map[string]any` | 必返 | 其余响应字段，没有附加字段时为空映射 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次响应的 HTTP 状态 |
| `ResponseMetadata.RequestID` | `string` | 可缺 | 服务未提供请求 ID 时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 本次响应可读的公共头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 为 `nil` | 此调用没有外层响应字段 |

**调用**

```go
v, err := client.Template.AssignTags(ctx, sandbox.AssignTemplateTagsRequest{TeamID: teamID, TargetName: templateName + ":default", Tags: []string{"review"}})
if err != nil { return err }
fmt.Println(v.ResponseMetadata.StatusCode, v.ResponseMetadata.RequestID != "")
```

杭州一次调用输出 `201 true`，回执含提交的标签，构建 ID 与来源相同。核对时，按[模板名称查询标签](#templategettags)，将对应条目的 `buildID` 与 `v.BuildID` 比较。

### Template.RemoveTags

从指定模板移除标签，一次提交整个列表。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 控制取消与调用期限 |
| `TeamID` | `string` | 必填 | 此地域的 Team Key 所属 Team |
| `Name` | `string` | 必填 | 模板名称 |
| `Tags` | `[]string` | 必填 | 要移除的标签 |

**出参**　`*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 响应头中的请求 ID，服务未提供时为 `nil` |
| `Code` | `*string` | 为 `nil` | 成功时 HTTP 204 无正文 |
| `Message` | `*string` | 为 `nil` | 成功时 HTTP 204 无正文 |
| `ExtraFields` | `map[string]any` | 必返 | 其余响应字段，没有附加字段时为空映射 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次响应的 HTTP 状态 |
| `ResponseMetadata.RequestID` | `string` | 可缺 | 服务未提供请求 ID 时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 本次响应可读的公共头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 为 `nil` | 此调用没有外层响应字段 |

**调用**

```go
v, err := client.Template.RemoveTags(ctx, sandbox.RemoveTemplateTagsRequest{TeamID: teamID, Name: templateName, Tags: []string{"review"}})
if err != nil { return err }
fmt.Println(v.ResponseMetadata.StatusCode, v.ResponseMetadata.RequestID != "")
```

杭州一次调用输出 `204 true`，再次按模板名称查询标签，清单中已没有本次移除的标签。

<a id="编写构建配方"></a>

<a id="templatebuildconfig"></a>

<a id="模板构建配方"></a>

### 用代码定义模板构建步骤

通过 `sandbox.FromImage(...)` 等方法选择基础镜像、添加构建步骤，并设置启动和就绪命令，生成可提交的模板构建配置。这些调用在本机准备配置；调用 `client.Template.Create(...)`、`Build` 或 `BuildInBackground` 时才向服务提交构建。后文的 `recipe` 或 `cfg` 是保存这些设置的变量，类型为 `TemplateBuildConfig`。

就绪检查在模板的实例中运行。可以把下面任意一个 `sandbox.ReadyCmd` 直接传给 `cfg.SetReadyCmd(...)` 或 `cfg.SetStartCmd(start, ...)`。

| 就绪条件 | 调用 |
| --- | --- |
| 文件存在 | `sandbox.WaitForFile("/srv/ready")` |
| 监听指定端口 | `sandbox.WaitForPort(8080)` |
| 进程匹配名称 | `sandbox.WaitForProcess("worker")` |
| 等待一段时间 | `sandbox.WaitForTimeout(2500)`，毫秒向下取整到秒，最短一秒 |
| URL 返回指定 HTTP 状态 | `sandbox.WaitForURL("http://localhost:8080/health", sandbox.Ptr(204))`，传 `nil` 时为 200 |

可用 `cmd.GetCmd()` 查看命令。端口、进程、URL 检查分别需要镜像中提供 `ss`、`pgrep`、`curl` 和 `grep`。

`sandbox.FromImage(image, auth...)` 从镜像开始编写本地构建配置，返回 `(TemplateBuildConfig, error)`。私有仓库传入一个 `CreateTemplateRegistryAuthConfig`，`UserName` 和 `Password` 成对提供。两项的空字符串均随构建配置提交。`RunCmd`、`SetUser`、`SetWorkdir` 和 `SetEnvs` 在当前构建配置变量上追加步骤，并返回更新后的配置。`SetStartCmd` 和 `SetReadyCmd` 返回可提交的最终构建配置。如要继续追加步骤，请使用调用这两个方法前的构建配置变量。

<a id="镜像构建步骤与配方导出"></a>

#### 基础镜像、构建步骤与配置导出

地域构建通过 `client.Template.Build` 或 `BuildInBackground` 接收构建配置。需要准备本机文件时，先用 `builder := sandbox.NewTemplateRecipe(&sandbox.RecipeOptions{FileContextPath: ".", FileIgnorePatterns: []string{"**/*.tmp"}})` 指定上下文。传 `nil` 时使用工作目录。省略忽略规则时仍会读取上下文的 `.dockerignore`。

直接填写 `cfg.Steps` 时，每步用 `Type` 指定指令。除需要本机文件的 `COPY` 外，构建请求和 `cfg.ToJSON()` 原样保留指令名和参数顺序。省略 `Args` 时不发送该字段，传 `[]string{}` 时发送空数组。指令和参数是否可用由构建服务判断。导出 Dockerfile 时，`RUN` 接受一条命令和一个可选用户，`ENV` 的参数需按键和值成对提供。

| 构建配置方法 | 输入与作用 |
| --- | --- |
| `builder.FromTemplate(template)` | 从已有模板 ID 或别名开始。生成的 JSON 保留 `fromTemplate`，该来源无法导出为 Dockerfile。 |
| `builder.FromDockerfile(contentOrPath)` | 读取本机 Dockerfile 路径或解析直接传入的文本，支持单一构建阶段，含 `FROM image AS name`。`ENV REPORT="a b=c"` 保留完整的值 `a b=c`。也可用 `SetEnvs` 直接指定键值。 |
| `builder.FromAWSRegistry(image, accessKeyID, secretAccessKey, region)` | 使用指定镜像与 AWS ECR 的区域和身份。 |
| `builder.FromGCPRegistry(image, serviceAccountJSON)` | 接受服务账号对象或本机 JSON 文件路径。镜像仓库凭据会出现在导出 JSON 中。 |
| `builder.SkipCache()`、`cfg.SkipCache()` | 在选择来源前调用会同时跳过基础层缓存。在步骤之间调用只影响其后的步骤。 |
| `cfg.CopyFiles(src, dest, options...)` | `src` 接受上下文中的相对路径、通配符或 `[]string`，`dest` 是模板内路径。`RecipeCopyOptions` 含 `ForceUpload`、`User`、`Mode`、`ResolveSymlinks`、`Gzip`。省略 `Mode` 或传 `nil` 时不指定权限，`Mode: sandbox.Ptr(0)` 提交 `0000`。缺省保留符号链接并压缩上传。 |
| `cfg.CopyItems(items)` | 按顺序追加 `[]sandbox.RecipeCopyItem`。每项含 `Src`、`Dest`，可设置嵌入的 `RecipeCopyOptions`。`Mode` 与 `CopyFiles` 含义相同。 |
| `cfg.AddMCPServer(servers)` | 添加一个或多个 MCP 服务器名。可使用装有 `mcp-gateway` 命令的自定义镜像或模板。 |
| `cfg.BetaDevContainerPrebuild(directory)`、`cfg.BetaSetDevContainerStart(directory)` | 为装有 `devcontainer` 的镜像或模板预构建目录，或设置启动和就绪命令。启动需要 `sudo` 和 `/prepare-exec.sh`，并会写入 `/devcontainer.sh` 和 `/devcontainer.up`。 |

复制符号链接时，`ResolveSymlinks: sandbox.Ptr(true)` 会读取目标内容，包括当前用户有权限读取的上下文外文件。省略或传 `sandbox.Ptr(false)` 会保留链接本身。选中指向目录的链接时，两种设置都会将目录子项加入归档。悬空链接可保留，要求读取其目标时会在准备上传归档时报文件不存在。

`cfg.ToJSON()` 会为 COPY 读取本机文件并计算哈希。SDK 在申请构建前读取本地文件并计算哈希。请在上传完成前保持文件不变。需要上传时，归档内容与缓存查询的哈希不一致会中止本次构建，不会上传变化后的内容。杭州一次 COPY 查询返回缓存已存在，随后服务拒绝了构建步骤并返回 400。已启用的构建步骤和可用基础模板由地域服务决定。

以下方法在本机生成构建配置。传入镜像标签可以使用镜像仓库提供的其他版本，构建时由构建服务拉取镜像、执行步骤。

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

构建配置的 `MakeDir` 省略为零的 `Mode`，`GitClone` 省略为零的 `Depth` 和空的分支或路径。选项中的空 `User` 沿用镜像用户。要明确指定目录权限 `0000`，可写 `cfg.RunCmd("mkdir -p -m 0000 /app")`。显式传递空用户可用 `cfg.RunCmd("id", "")`。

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

使用 POP 创建模板时，可以将只含适用镜像和步骤的构建配置赋给 `sandbox.CreateTemplateRequest{TeamID: &teamID, Name: "my-python", BuildConfig: cfg}`，再调用 `client.Template.Create(ctx, req)`。服务返回的模板 ID 用于查询构建状态。指定模板来源、云仓库身份、跳过缓存或本地文件复制时，使用地域 `Template.Build` 或 `BuildInBackground`。POP 的其他原生构建配置可直接填入 `BuildConfig`。

#### sandbox.FromImage

**调用**　`cfg, err := sandbox.FromImage("registry.example.com/reports:1")`

**出参**　`cfg.Image == "registry.example.com/reports:1"`

#### TemplateBuildConfig.RunCmd

省略用户时只提交命令。显式调用 `cfg.RunCmd("id", "")` 时，空字符串作为 `RUN` 步骤的第二个参数提交。

**调用**　`cfg, err = cfg.RunCmd("pip install pandas")`

**出参**　新步骤为 `sandbox.TemplateBuildStep{Type: sandbox.Ptr("RUN"), Args: []string{"pip install pandas"}}`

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

`cfg.RunCmd("id", "app:staff")` 只设置本条命令的用户和组。用 `SetUser` 设置后续步骤的用户。最近追加的步骤是 `cfg.Steps[len(cfg.Steps)-1]`。`SetEnvs` 接受环境变量名到值的映射，构建配置 JSON 保留空字符串和多行值。导出 Dockerfile 时，键和值不能含换行或 NUL。键按字典序生成参数，空映射保留已有步骤。若需保留特定的 ENV 参数顺序，可按该顺序填写 `TemplateBuildStep.Args` 中的键值对。

构建配置 JSON 会保留镜像名、`SetUser` 指定的用户、工作目录和命令中的空字符串、空白和 NUL。服务决定能否用于构建。创建普通模板或 Layer 时，将通过代码生成的构建配置赋给 `sandbox.CreateTemplateRequest.BuildConfig`。

## 打印模板构建日志


`sandbox.DefaultBuildLogger(minLevel)` 返回本机回调，传 `nil` 时默认显示 `slog.LevelInfo` 及以上级别。级别从低到高依次为 `slog.LevelDebug`、`slog.LevelInfo`、`slog.LevelWarn`、`slog.LevelError`。每条普通日志提供时间、级别和消息，调用回调后显示在标准输出。

如果服务返回新的日志级别，`OnBuildLogs` 会收到一条 `slog.LevelInfo` 记录。通过 `record.Attrs` 读取 `build_level` 属性即可取得原始级别。

```go
log := sandbox.DefaultBuildLogger(sandbox.Ptr(slog.LevelWarn))
log(slog.Record{Time: time.Now(), Level: slog.LevelWarn, Message: "重试镜像拉取"})
```

要获取地域服务返回的日志，调用 `client.Template.GetBuildStatus(ctx, req)`。结果的 `Logs` 是文本行，`LogEntries` 保留结构化记录。用 `time.Parse(time.RFC3339Nano, timestamp)` 和 `level.UnmarshalText([]byte(levelName))` 解析时间和 `slog.Level`，连同 `message` 传给 `slog.Record` 即可逐条显示。[查询构建状态](#templategetbuildstatus)

## 用同一个模板启动不同规格的实例

创建普通模板时，提供 `TeamID` 和非空名称，并填写完整规格，例如 1 核、2048 MB。SDK 以这组规格为默认档，按下方清单创建其他档位。每次调用 `Sandbox.Create` 只启动一台实例。

默认档使用正整数核和正整数 MB。默认规格含小数核、零值或负值，或者无法用原有默认档格式精确表示时，SDK 以你填写的名称和规格只提交一个模板。

附加档的 CPU 可以填小数，例如 `0.5`。每档的 CPU 和内存都原样提交。服务决定是否接受以及能否完成构建。拿到模板 ID 后，启动前请查询该档的构建状态。

<a id="自定义规格清单"></a>

### 自定义规格

要用自己的清单替换内置三档，在运行创建模板的程序前设置这个环境变量。

```sh
export AGENT_SANDBOX_TEMPLATE_PROFILES='[{"cpu":4,"memory_size":12288}]'
```

变量值是 JSON 数组，每项填写 `cpu`（数值，单位核）和 `memory_size`（有符号 32 位整数，单位 MB）。下面的示例用 1 核、2048 MB 创建模板，最终只有 1 核、2048 MB（默认）和 4 核、12288 MB 两档。设为 `[]` 只创建填写的默认档。未设置或空字符串时使用内置三档。更改变量只影响以后创建的模板。

### 创建模板

配置阿里云 RAM 凭据，`teamID` 填目标 Team 的 ID，`image` 填该地域可拉取的 Linux 镜像。示例中的 `ctx` 是调用方传入的 `context.Context`。[凭据配置](configuration.md)

```go
client, err := sandbox.NewClient(sandbox.Config{
    Endpoint: "sandbox.cn-hangzhou.aliyuncs.com",
})
if err != nil { return err }

created, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: sandbox.Ptr(teamID), Name: "reports",
    BuildConfig: sandbox.TemplateBuildConfig{Image: image},
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{
        CPU: sandbox.Ptr(float64(1)), MemorySize: sandbox.Ptr(int32(2048)),
    }),
})
if err != nil { return err }
id := created.Template.TemplateID
for _, p := range created.Template.Profiles {
    fmt.Println(p.CPU, p.MemorySize, p.TemplateID)
}
```

`created.Template.TemplateID` 是默认档的 ID。`Profiles` 中每项的 `TemplateID` 属于该项 CPU 和内存对应的规格。创建成功时各档都有 ID，构建状态要另用 `Template.GetInfo` 查询。

同一 Team 中已有同名模板时，再用这个名称创建多规格模板会报错。要用原名称更换规格，先按现有模板 ID 删除，确认删除成功后再创建。新模板会获得新的 ID。

未配置自定义规格时，本例会创建四档。默认档为 1 核、2048 MB，内置三档为 2 核、4096 MB，4 核、8192 MB 和 8 核、16384 MB。相同规格只创建一次。如果去重后一共有 10 档，SDK 先创建默认档，取得它的真实 ID 后并发提交其余 9 档。若另外配置 10 个不同的附加档，SDK 就在同一次调用中提交全部 10 个附加请求。每档各占一个云模板配额，分别构建。

使用上面的自定义清单时，控制台显示 `abx_reports_1_2048_d`（默认档）和 `abx_reports_4_12288`。SDK 为每档添加两个资源标签。`abx-profile-set` 标识同一次创建的模板，`abx-profile-sizes` 记录规格，例如 `1x2048.4x12288`。服务按各档的完整云模板名和全部标签校验名称、标签数量及长度。

请保留这两个标签。删除或改写 `abx-profile-set` 后，SDK 可能将该档识别为普通模板，更新和删除也只会影响该档。若保留了组标记但规格标签缺失或与实际规格不符，详情和写入可能报错。此时请用创建回执中的各档 ID 在控制台核对模板和标签。

<a id="查询和启动"></a>

### 选择规格

等 4 核、12288 MB 档的构建状态为 `ready` 后，传默认档的 ID 和所需规格。SDK 会查到这档的真实 ID，用它启动实例。

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, TemplateID: &id,
    CPU: sandbox.Ptr(float64(4)), MemorySize: sandbox.Ptr(int32(12288)),
})
if err != nil { return err }
defer func() {
    cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    if _, err := sb.Kill(cleanup); err != nil { log.Print(err) }
}()
out, err := sb.Commands.Run(ctx, "printf ready", nil)
if err != nil { return err }
fmt.Println(out.Stdout)
```

| 输入 | 结果 |
| --- | --- |
| 省略 `CPU` 和 `MemorySize` | 传物理 ID 时直接启动该档，无需读取模板。成功查到受管公开名称时使用该模板的默认档。 |
| 同时传两项 | 按 ID 或名称查询云模板。单规格和多规格都按 CPU 和内存精确匹配，包括服务返回的小数核。用匹配的真实模板 ID 启动实例。没有匹配档时返回错误，不创建实例。 |
| 只传一项 | 返回参数错误，不发送云请求。 |
| 用 `SnapshotID` 或 `SnapshotName` 恢复 | 使用快照规格，不能指定 CPU 或内存。 |

SDK 核对传入 ID 对应的档、默认档和所选档。默认档或所选档暂时不可见时返回 `*sandbox.TemplateOperationError`。其他档暂时缺失、构建失败或规格发生变化时，仍可启动已核实的目标档。若同一真实 ID 出现在不同规格且涉及目标档，SDK 会在创建实例前报错。

省略规格且使用 `TemplateName` 时，未携带 `IdempotencyKey` 的调用会先按原名向实例服务发送 `templateName`；若成功或返回非 404 错误则直接返回。仅当实例服务返回 HTTP 404 时，SDK 才在该 Team 查找受管多规格默认档并用默认档真实 ID 启动；没有匹配项、仅配置 Team Key、没有可用的 RAM 凭据或查询返回 HTTP 400、401、403 时，原样返回首次 404 错误。携带 `IdempotencyKey` 且配置了 RAM 凭据时，SDK 会前置单次查询受管多规格默认档，命中发默认档真实 ID、未命中发 `templateName`，保证同一个幂等键只提交一次创建请求。指定 CPU 和内存时必须能读到匹配的模板规格。

无法确认多规格归属的模板项不会用于推导公开名称；省略规格时，调用者填写的物理名称仍交给实例服务处理。

`sb.SandboxID` 是新实例 ID。已核实多规格模板时，`*sb.Result.Sandbox.TemplateID` 是默认档 ID，选择其他档仅影响本次启动。省略规格并按真实 ID 直接启动时，`sb.Result.Sandbox.TemplateID` 取自服务回执，可能是云模板名，也可能为 `nil`。可用 Team 内唯一的 `TemplateName` 代替 `TemplateID`。按实例 ID 查询或重连只需要 Team Key，返回实例服务提供的模板标识。

调用方提供的 `Metadata` 保留原始键值。

### 查询、更新和删除模板

| 操作 | 用法 |
| --- | --- |
| 查询各档 | 用任一档的 ID 调用 `client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{TeamID: teamID, TemplateID: id})`。`result.Template.TemplateID` 是默认档的 ID。`result.Template.Profiles` 含各档自己的 ID、规格和构建状态。构建失败的档位会返回指向 `"error"` 的 `Status.State`。若某档暂时查不到，调用返回 `*sandbox.TemplateOperationError` |
| 列出模板 | `client.Template.List(ctx, sandbox.ListTemplatesRequest{TeamID: teamID})` 读取一页。多规格模板按默认档显示一行。`Prefix` 按公开名称的前缀匹配，区分大小写。省略或传空字符串时保留符合其他筛选条件的所有模板。带用户标签筛选时，各档都须可见并匹配。`MaxResults` 限制服务每页读取的模板数。合并后，三页可能分别有 10、5、8 个模板，也可能出现空页。有非空续页游标时继续读取 |
| 更新配置 | `client.Template.Update(ctx, req)` 更新各档的共同配置。按规格清单创建的模板保留各档原有的 CPU 和内存，包括用 `[]` 创建的默认档。普通单规格模板可以修改 CPU 和内存 |
| 筛选实例 | `client.Sandbox.List(ctx, sandbox.ListSandboxesRequest{TeamID: teamID, TemplateID: &id})` 可传多规格模板任一档的 ID。按多规格聚合时只列出从各档直接启动的实例，排除快照恢复的实例。缺少某档的 ID 时返回 `*sandbox.TemplateOperationError`。按普通或历史模板 ID 查询，或同时传 `TemplateID` 和 `TemplateName` 时，按物理模板查询，保留服务返回的全部实例。空页仍可能有非空的 `NextToken` |
| 删除模板 | `client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{TeamID: teamID, TemplateID: id})`。单规格只删传入的 ID，多规格可传其中任一档的 ID，默认档最后删除。ID 不存在或无权读取时，返回查询错误 |

例如，`Prefix="rep"` 可以匹配公开名称 `reports`，`"Rep"` 不匹配。SDK 先按 `rep` 查询普通云模板，再按 `abx_rep` 查询受管云模板并还原公开名称。阶段切换时也可能返回空页。手动翻页须沿用同一个前缀和其他筛选条件。

要查看各档的构建状态，传入创建时返回的 ID。

```go
info, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{
    TeamID: teamID, TemplateID: id,
})
if err != nil { return err }
for _, p := range info.Template.Profiles {
    if p.Status != nil && p.Status.State != nil {
        fmt.Println(p.TemplateID, p.CPU, p.MemorySize, *p.Status.State)
    }
}
```

要逐页读取，用 `client.Template.List(ctx, req)` 或 `client.Sandbox.List(ctx, req)` 读取首页，之后调用 `page.NextPage(ctx)`，直到返回 `io.EOF`。设置 `SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID` 和 `SANDBOX_TEMPLATE_ID` 后，可运行 `go run ./examples/template-profiles` 查看已有模板的规格。[可运行示例](../examples/template-profiles/main.go)

### 调用和实际返回

以下调用来自杭州的同一个 Go 示例。创建模板时使用内置清单，默认规格为 2 核、4096 MB。`<T1>` 至 `<T3>` 代替模板 ID，`<S1>` 代替实例 ID。表中列出与选档有关的输入和实际返回字段。

| Go 调用及输入 | 读取的字段和实际值 |
| --- | --- |
| `r, err := client.Template.Create(ctx, req)`，`req.RuntimeConfig` 中 CPU 为 2，内存为 4096 MB | `r.Template.TemplateID` → `"<T1>"`。依次打印各项的 `p.CPU, p.MemorySize, p.TemplateID` 得到 `2 4096 <T1>`、`4 8192 <T2>`、`8 16384 <T3>` |
| `r, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{TeamID: teamID, TemplateID: "<T2>"})` | `r.Template.TemplateID` → `"<T1>"`。依次打印各项的 `p.TemplateID, *p.Status.State` 得到 `<T1> ready`、`<T2> ready`、`<T3> ready` |
| `page, err := client.Template.List(ctx, req)`，按本次创建的资源标签筛选，`MaxResults` 为 1 | `len(page.Templates)` → `1`，`page.Templates[0].TemplateID` → `"<T1>"` |
| `sb, err := client.Sandbox.Create(ctx, req)`，传模板的公开名称，CPU 为 4，内存为 8192 MB | `sb.SandboxID` → `"<S1>"`，`*sb.Result.Sandbox.TemplateID` → `"<T1>"`。重连该实例后调用 `connected.Commands.Run(ctx, "printf ready", nil)`，`out.Stdout` 为 `"ready"`，`out.ExitCode` 为 `0` |
| `page, err := client.Sandbox.List(ctx, req)`，用 `"<T2>"` 和 `State: []string{"running"}` 筛选 | 该页有 1 项。读取 `*item.SandboxID, *item.TemplateID, *item.State` 得到 `<S1> <T1> running` |
| `r, err := client.Template.Update(ctx, req)`，传 `"<T2>"`，将 `AllowInternetAccess` 设为 `false` | `r.Template.TemplateID` → `"<T1>"`，`*r.Code` → `"200"`。三个原 ID 查得的出网设置均为 `false` |
| `r, err := client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{TeamID: teamID, TemplateID: "<T1>"})` | `*r.Code` → `"200"`，`r.RequestID != nil && *r.RequestID != ""` → `true`。删除后按三个原 ID 分别查询均返回 404 |

本例先用 `sb.Kill(ctx)` 释放实例，再删除模板。

<a id="更新删除和重试"></a>

### 失败后怎么处理

任一档的创建、更新或删除请求失败，整次调用就失败。服务直接拒绝默认档创建时，SDK 返回该服务错误。创建请求已提交却缺少有效回执，或多档写入未完成时，应用会收到一个 `*sandbox.TemplateOperationError`。已受理的写入可能继续生效。

创建返回 ID 后，各档分别构建。所有档的 `Status.State` 均为 `ready` 才表示整组就绪。首次构建中为 `building`，更新中为 `updating`。如果某档首次构建失败（`error`）或更新失败（`updateFailed`），可从详情读取该状态及服务返回的 `Status.Reason`。

部分创建失败后，SDK 尝试删除本次取得真实 ID 的档。还有其他档的结果未知或清理失败时保留默认档。更新失败会停止后续提交，已受理的修改保留。删除失败也会停止，已删除的档保持已删除。如果最后删除默认档时丢失回执，需另行核对默认档。

需要核对时，用 `var failure *sandbox.TemplateOperationError` 和 `errors.As(err, &failure)` 取得以下字段。

成功后可遍历 `result.ResponseMetadata.TemplateWrites`。每条回执含操作名 `Action`、云模板 ID `TemplateID`、请求 ID `RequestID` 和 HTTP 状态 `StatusCode`。部分失败时从 `failure.TemplateWrites` 读取同一组字段。

| 字段 | 可以核对什么 |
| --- | --- |
| `failure.TemplateID`、`failure.FailedTemplateID` | 已知的默认档 ID，以及出错请求已知的目标 ID。尚未取得的值为空字符串 |
| `failure.RemainingTemplateIDs`、`failure.MissingSizes` | 已取得且本次更新或删除尚未确认成功的真实 ID，以及缺少 ID 的规格。列表缺项可能是暂时不可见 |
| `failure.CreationMarker` | 创建结果不明且没拿到 ID 时的本次创建标记 |
| `failure.RequestIDs`、`failure.Cause` | 服务实际给出的相关请求 ID 和底层错误，包含清理错误。用 `errors.As` 可继续读取具体服务错误 |

按创建回执或错误中的原 ID，在同一地域和 Team 的控制台或原生 POP `GetTemplate` 查询每个云模板。缺档时，SDK 的 `Template.GetInfo` 会返回整体失败。若未取得创建 ID 但有 `CreationMarker`，用原生 `ListTemplates` 按标签 `abx-profile-set` 查找候选云模板，再核对云名和规格。列表暂未查到时稍后再查。如需单独清理已核实归属的残留档，请使用控制台或原生 POP。[控制台管理云模板](https://help.aliyun.com/zh/agent-sandbox/console-management-custom-templates)

模板写入请求只发送一次。未指定 `Retries` 时，模板详情和模板列表，遇到 HTTP 429、502、503、504 或临时网络错误后最多尝试三次。第二、三次尝试前分别至少等待 1 秒和 2 秒，并遵守服务的 `Retry-After` 和调用期限。区域 POP 的实例列表查询或显式指定 `Retries` 时，使用[客户端的限流重试设置](client-options.md#设置客户端默认值和单次覆盖)。

<a id="权限"></a>

### RAM 权限

下表中的模板和 Key 管理操作的 RAM 资源范围均为 `"*"`，请求中填写目标 `TeamID`。启动实例还需要所属 Team 的 API Key，可显式传入，也可用 RAM 凭据查询唯一有效且可读取完整值的既有 Key。[Sandbox API 授权元数据](https://api.aliyun.com/meta/v1/products/Sandbox/versions/2026-08-20/api-docs.json)

| 功能 | RAM Action |
| --- | --- |
| 创建多规格模板 | `sandbox:ListTemplates`、`sandbox:CreateTemplate` |
| 创建部分失败后清理已确认创建的档 | `sandbox:DeleteTemplate` |
| 列出模板、按共同标签筛选 | `sandbox:ListTemplates` |
| 按受管公开名称查默认档或指定规格 | `sandbox:ListTemplates`。指定规格且列表缺少 CPU 或内存时，还需 `sandbox:GetTemplate` |
| 按 ID 查询或选规格，模板只有一档（含用 `[]` 创建的默认档） | `sandbox:GetTemplate` |
| 用默认档 ID 并指定默认规格启动 | `sandbox:GetTemplate` |
| 传真实模板 ID 或实例网关可直接识别的 `TemplateName`，省略规格直接启动 | 使用所属 Team 的 API Key，无须模板读取权限 |
| 两档及以上，按 ID 查询所有档、从非默认档 ID 选档或从默认档 ID 启动另一档 | `sandbox:GetTemplate`、`sandbox:ListTemplates` |
| 按 ID 更新或删除整个模板 | `sandbox:GetTemplate`，以及 `sandbox:UpdateTemplate` 或 `sandbox:DeleteTemplate`。两档及以上还需 `sandbox:ListTemplates` |
| 按实例 ID 查询、重连、更新、暂停或终止 | 使用所属 Team 的 API Key，无须模板权限 |
| 通过 RAM 查找既有 Team API Key | `sandbox:ListApiKeys`、`sandbox:DescribeApiKey` |

按多规格模板筛选实例时，确认成员需要 `sandbox:GetTemplate`，按公开名查找或有多个档位时还需 `sandbox:ListTemplates`。读取实例列表使用 RAM 签名的区域 POP，不能与非空 `Metadata` 同时筛选。具体要求见[查询实例所需的凭据](configuration.md#配置-team-api-key)和[实例列表权限](configuration.md#配置-ram-凭据)。

已配置 Team Key、仅需选档启动时，RAM 管理员可在「权限管理 → 权限策略」创建下列自定义策略，再授予实际运行应用的 RAM 用户或角色。

```json
{
  "Version": "1",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["sandbox:GetTemplate", "sandbox:ListTemplates"],
    "Resource": "*"
  }]
}
```
