# 多规格模板

创建普通模板时，同时填写 `RuntimeConfig.CPU` 和 `RuntimeConfig.MemorySize`。SDK 默认准备 2 核 4096 MB、4 核 8192 MB、8 核 16384 MB，并把你指定的组合作为默认规格。例如，填 1 核 2048 MB 会创建四份，填 4 核 8192 MB 会创建三份。只填一项的普通模板以及 Layer 模板各创建一份。

## 创建模板

`image` 填所属 Team 可以拉取的镜像，`teamID` 填实际 Team ID。

```go
client, err := sandbox.NewClient(sandbox.Config{
    Endpoint: "sandbox.cn-hangzhou.aliyuncs.com",
})
if err != nil { return err }

created, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: teamID, Name: "reports",
    BuildConfig: sandbox.TemplateBuildConfig{Image: image},
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{
        CPU: sandbox.Ptr(float32(1)), MemorySize: sandbox.Ptr(int32(2048)),
    }),
})
if err != nil { return err }
id := created.Template.TemplateID
```

`id` 是默认档的真实模板 ID。要额外加入一档，可把环境变量 `AGENT_SANDBOX_TEMPLATE_PROFILES_FILE` 设为一个 UTF-8 JSON 文件的路径。文件内容例如 `[{"cpu":4,"memory_size":12288}]`，单位为核和 MB。重复组合只建一份。文件仅在创建时使用。

SDK 显示你填写的名称。上例在控制台的默认档名为 `abx_reports_1_2048_d`，4 核档名为 `abx_reports_4_8192`。名称以字母或数字开头，只含 ASCII 字母、数字、连字符和下划线，生成的每个名称最长 36 个字符。多规格模板最多可自定义 18 个标签，`abx-profile-set`、`abx-profile-sizes` 由 SDK 使用。创建后请保留这两个标签。

## 查询和启动

`Template.Create` 成功表示各档已取得 ID。用任一仍可读的成员 ID 查询 `Template.GetInfo`，可取得默认档的详细配置，以及各档的 ID 和构建状态。全部档的 `Status.State` 都为 `ready` 后可以启动。构建中为 `building`，构建失败为 `error`，服务提供的原因在 `Status.Reason`。

```go
info, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{
    TeamID: teamID, TemplateID: id,
})
if err != nil { return err }
for _, p := range info.Template.Profiles {
    if p.Status != nil {
        fmt.Println(p.TemplateID, p.CPU, p.MemorySize, p.Status.State)
    }
}
```

`Template.List` 为每个多规格模板显示一个名称。按 `ResourceTags` 筛选时，各档均须包含所填标签。

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, TemplateID: &id,
    CPU: sandbox.Ptr(float32(4)), MemorySize: sandbox.Ptr(int32(8192)),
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

| 启动参数 | 结果 |
| --- | --- |
| 省略 `CPU` 和 `MemorySize` | 使用创建模板时指定的默认档。 |
| 同时传两项 | 启动一台规格完全匹配的实例。 |
| 只传一项 | 仅匹配一档时可以启动。无匹配或匹配多档时返回错误，列出可选组合。 |
| 用 `SnapshotName` 恢复 | 使用快照规格，不能指定 CPU 或内存。 |

`sb.SandboxID` 是新实例 ID，`*sb.Result.Sandbox.TemplateID` 是默认档 ID。选其他档仅影响这一次启动。可用 Team 内唯一的 `TemplateName` 代替 `TemplateID`。按实例 ID 重连或查询时，能够核实模板来源便返回默认档 ID。失去模板读取权限或模板已删除时，实例仍返回服务提供的模板值。

`Sandbox.List` 允许用仍可读的任一档 ID 筛选从同一模板直接启动的实例。每次调用只筛选服务的一页实例，空页仍可有 `NextToken`。服务返回疑似匹配的实例但缺少可核验的来源时，返回错误。

预热池和模板缓存使用实际要操作的那一档 ID。例如，可先调用以下方法，随后将 `physicalID` 传给 `WarmPool.Create` 或 `TemplateCache.GetInfo`。

```go
physicalID, err := client.Template.ResolveID(ctx, sandbox.ResolveTemplateIDRequest{
    TeamID: teamID, TemplateID: id,
    CPU: sandbox.Ptr(float32(4)), MemorySize: sandbox.Ptr(int32(8192)),
})
if err != nil { return err }
```

使用已有 RAM 凭据，设置 `SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID`、`SANDBOX_TEMPLATE_ID`，可运行 `go run ./examples/template-profiles` 查看各档规格。[可运行示例](../examples/template-profiles/main.go)

## 更新、删除和重试

`Template.Update` 修改所有档的共同配置。创建后的多规格模板保持各档原有的 CPU 和内存。`Template.Delete` 按真实 ID 删除，默认档最后删除。批量写入可能部分成功，每档写请求只发一次。

| 情况 | 返回或处理方式 |
| --- | --- |
| 创建请求被拒 | `*sandbox.TemplateOperationIncomplete.Members` 列出已取得的 ID、失败的档和未提交的档。 |
| 已取得 ID，构建失败 | 在 `Template.GetInfo` 读取该档的 `Status.Reason`。 |
| 更新或删除部分失败 | 用 `errors.As` 取得各档的 `OperationState` 和服务错误码。某个非默认档删除失败时，默认档仍可用于查询和继续删除。如果默认档的删除请求已经发出却丢失回执，它可能已经被删除。 |
| 写请求中断，结果未确定 | 该档标为 `unknown`。可按已有 ID 查询详情。 |
| 详情缺少某一档 | 该档标为 `missing`，表示当前查询未找到它。已删除的 ID 无法用来查其他档。 |

```go
var partial *sandbox.TemplateOperationIncomplete
if errors.As(err, &partial) {
    for _, p := range partial.Members {
        fmt.Println(p.CPU, p.MemorySize, p.TemplateID, p.OperationState)
        if p.Error != nil && p.Error.Code != nil { fmt.Println(*p.Error.Code) }
    }
}
```

`pending` 表示该档的写请求尚未发出，`done` 表示收到成功回执，`failed` 表示请求被明确拒绝。权限不足、限流或写入结果不确定时停止本次批量操作。其他明确的更新或删除拒绝会记入对应档，SDK 继续处理其余独立档。若无法核实某个成员的真实 ID 或同名模板已被替换，SDK 停止操作。

用于多规格处理的模板详情、模板列表和实例列表读取遇到 HTTP 429、502、503、504，或暂时的网络故障（如超时、连接重置），最多尝试三次，含首次。两次重试分别至少等 1 秒、2 秒，服务要求更长的 `Retry-After` 时按其等待。单项读取的剩余期限不足、调用已取消、证书验证失败或其他服务错误会直接返回。

正常使用无需额外的存储服务。原来显式配置过 `TemplateProfileStore` 的应用仍用原配置管理那批模板。`ClientToken`、`Template.GetOperation`、`Resume`、`Cancel` 仅在该模式提供。若旧客户端对使用默认配置新建的模板执行更新或删除，SDK 会提示改用未设置 `TemplateProfileStore` 的客户端。

## 权限

将所需 RAM Action 授予运行 Go 程序的身份。以下操作的 RAM 资源范围为 `*`。实例生命周期操作另需该 Team 的 API Key。若由 RAM 读取已有 Key，还需 `sandbox:ListApiKeys` 和 `sandbox:DescribeApiKey`。[配置凭据和 RAM 权限](configuration.md)

| 功能 | RAM Action |
| --- | --- |
| 创建多规格模板 | `sandbox:ListTemplates`、`sandbox:CreateTemplate` |
| 列出模板及按标签筛选 | `sandbox:ListTemplates` |
| 查询详情、选择启动规格、解析物理 ID 或核实实例的模板来源 | `sandbox:GetTemplate`、`sandbox:ListTemplates` |
| 修改所有档的配置 | `sandbox:GetTemplate`、`sandbox:ListTemplates`、`sandbox:UpdateTemplate` |
| 删除多规格模板 | `sandbox:GetTemplate`、`sandbox:ListTemplates`、`sandbox:DeleteTemplate` |

只有 Team Key 时，可以直接传目标物理模板 ID，省略 CPU 和内存，启动该档。要通过公开模板名称启动，或由 SDK 根据 CPU、内存选择物理档，请配置相应的模板读取权限。
