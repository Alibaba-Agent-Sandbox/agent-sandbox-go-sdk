# 多规格模板

创建普通模板时，同时填写 `RuntimeConfig.CPU` 和 `RuntimeConfig.MemorySize`。SDK 默认准备 2 核 4096 MB、4 核 8192 MB、8 核 16384 MB，并把你指定的组合作为默认规格。例如，填 1 核 2048 MB 会创建四份，填 4 核 8192 MB 会创建三份。

只填 CPU、只填内存或都不填时，SDK 只提交一次普通模板创建请求，只发送已填的规格字段。服务拒绝时返回原错误。要明确只建指定的一档，填齐 CPU 和内存，并将 `AGENT_SANDBOX_TEMPLATE_PROFILES` 设为 `[]`。Layer 模板单独创建。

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

`id` 是默认档的模板 ID，也就是创建时填写的 CPU 和内存对应的那一档，不是最小规格档的 ID。`created.Template.Profiles` 包含各档自己的 ID、名称和规格。默认档先创建，其余各档同时提交；配置了 10 个附加档，就提交这 10 个创建请求，SDK 不设置额外并发档数上限。

SDK 显示你填写的名称。使用内置清单时，上例在控制台的默认档名为 `abx_reports_1_2048_d`，4 核档名为 `abx_reports_4_8192`。名称以字母或数字开头，只含 ASCII 字母、数字、连字符和下划线，生成的每个名称最长 36 个字符。

多规格模板最多可自定义 18 个标签。SDK 会添加 `abx-profile-set` 标识同一次创建的模板，添加 `abx-profile-sizes` 记录默认档和各可选档。请保留这两个标签，以便查询、启动和删除时识别各档。

### 自定义规格清单

创建模板前可设置环境变量 `AGENT_SANDBOX_TEMPLATE_PROFILES`，用自己的清单替换内置三档。创建时填写的 CPU 和内存始终保留为默认档。

```sh
export AGENT_SANDBOX_TEMPLATE_PROFILES='[{"cpu":4,"memory_size":12288}]'
```

每项填写 `cpu`（正整数，单位核）和 `memory_size`（正整数，单位 MB）。按上面的示例创建模板，可得到 1 核、2048 MB 的默认档和 4 核、12288 MB 的可选档。重复规格只创建一次。

更改环境变量只影响以后新建的模板。同一 Team 中已有同名模板时，再用这个名称创建多规格模板会报错。要用原名称更换规格，先按现有模板 ID 删除，确认删除成功后再创建。新模板会获得新的 ID。

未设置变量或设为空字符串时使用内置三档。设为 `[]` 时只创建默认档。规格清单按 `CPUx内存MB` 用点号相连后最长 128 个字符，例如 `1x2048.4x12288`。查询、启动和删除直接使用云上的模板，均可省略这个变量。

## 查询和启动

`Template.Create` 成功表示各档已取得 ID。用任一档的 ID 调用 `Template.GetInfo`，可取得默认档的详细配置，以及各档自己的 ID、规格和构建状态。返回的 `Template.TemplateID` 是默认档 ID；`Profiles[i].TemplateID` 是该档自己的真实 ID。创建时声明的某一档当前查不到时，查询返回 `*sandbox.TemplateOperationError`。`Status.State` 为 `ready` 表示该档已构建完成，`building` 表示仍在构建。构建失败时状态为 `error`，服务给出的原因在 `Status.Reason`；这是返回数据，不会让 `GetInfo` 调用本身失败。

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

`Template.List` 读到默认档时显示该多规格模板一次。`Prefix` 按创建时填写的公开名称匹配，区分大小写。`MaxResults` 限制服务本页返回的物理模板数，不是合并后的模板数。服务第一页返回 10 份物理模板，合并后可能只显示 5 个模板；第二页返回 10 份，合并后可能显示 8 个；某页也可能全是非默认档，合并后为空。只要服务仍返回 `NextToken`，就继续读取下一页。SDK 不为凑满 `MaxResults` 额外补页。按 `ResourceTags` 筛选时，各档均须包含所填标签。

下面用默认档 ID 启动前例配置的 4 核、12288 MB 档。使用内置清单时，可改为 4 核、8192 MB。

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, TemplateID: &id,
    CPU: sandbox.Ptr(float32(4)), MemorySize: sandbox.Ptr(int32(12288)),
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
| 省略 `CPU` 和 `MemorySize` | 能读取多规格模板时使用默认档；仅有 Team Key 并直传真实 ID 时使用该 ID 对应的规格。 |
| 同时传两项 | 按 ID 或名称查询云模板，选择 CPU 和内存都匹配的一档，启动一台实例。单规格模板也须匹配。没有匹配档时返回错误，列出可选规格。 |
| 只传一项 | 返回参数错误，不发送云请求。 |
| 用 `SnapshotName` 恢复 | 使用快照规格，不能指定 CPU 或内存。 |

默认档和所选档都有 ID 时，SDK 就会提交启动请求。若其中一档暂时查不到，返回 `*sandbox.TemplateOperationError`。未选中的其他档正在构建或构建失败，不影响启动所选档。

`sb.SandboxID` 是新实例 ID。已核实多规格模板时，`*sb.Result.Sandbox.TemplateID` 是默认档 ID，选择其他档仅影响本次启动。仅有 Team Key 且按真实 ID 直接启动时，`sb.Result.Sandbox.TemplateID` 取自服务回执，可能是云模板名，也可能为 `nil`。可用 Team 内唯一的 `TemplateName` 代替 `TemplateID`。按实例 ID 查询或重连只需要 Team Key，返回实例服务提供的模板标识。

`Sandbox.List` 可按固定模板 ID 或多规格模板任一档的 ID，筛选从该模板直接启动的实例。每次调用只筛选服务的一页实例，空页仍可有 `NextToken`。缺少某档的真实 ID 时，取页返回 `*sandbox.TemplateOperationError`。服务返回疑似匹配的实例但缺少可核验的来源时，返回错误。

如果传入的 `TemplateID` 是实例服务支持的别名，模板查询可能返回 `TemplateNotFound`。省略规格时，SDK 将这个标识提交给实例服务一次，并返回创建结果或服务错误。指定规格时，SDK 直接返回模板查询错误。

使用已有 RAM 凭据，设置 `SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID`、`SANDBOX_TEMPLATE_ID`，可运行 `go run ./examples/template-profiles` 查看各档规格。[可运行示例](../examples/template-profiles/main.go)

## 更新、删除和重试

对多规格模板调用 `Template.Update` 会修改各档的共同配置，各档保留原有的 CPU 和内存。只有未按规格清单创建的普通模板可以修改 CPU 和内存。用 `[]` 创建的模板也会保留创建时的规格。

`Template.Delete` 先查传入的模板 ID。单规格只删这个 ID。多规格可传其中任一档的 ID，SDK 删除同一次创建的各档，默认档最后删。传入的 ID 不存在或无权读取时，直接返回查询错误。批量更新或删除可能部分成功，每档写请求只发一次。

| 情况 | 返回或处理方式 |
| --- | --- |
| 默认档创建被拒 | 直接返回服务错误。其他档尚未提交。 |
| 已有档创建成功，后续创建失败 | 整次创建失败。SDK 清理本次已确认创建的档；仍有其他档可能存在时保留默认档。用 `errors.As` 取得 `*sandbox.TemplateOperationError`，已知默认档 ID 在 `TemplateID`，原始错误在 `Cause`。 |
| 已取得 ID，构建失败 | 在 `Template.GetInfo` 读取该档的 `Status.Reason`。 |
| 更新或删除部分失败 | 整次操作失败，返回 `*sandbox.TemplateOperationError`。某档更新失败时，保留之前已成功的修改。某个非默认档删除失败时，保留默认档供查询。仅凭列表缺项无法确认已删除，须按此前记录的原 ID 核实。需要单独清理某档时可在控制台按该 ID 操作。如果默认档的删除请求已经发出却丢失回执，它可能已经被删除。 |
| 写请求中断，结果未确定 | 整次操作失败。可按已有 ID 查询详情。 |
| 详情缺少某一档 | `GetInfo` 返回操作失败。已删除的 ID 无法用来查其他档。 |

```go
var partial *sandbox.TemplateOperationError
if errors.As(err, &partial) {
    fmt.Println(partial.TemplateID, partial.Cause)
}
```

错误不列出各档的成功、失败或尚未提交状态。更新、删除遇到错误即停止提交后续档。

用于多规格处理的模板详情、模板列表和实例列表读取遇到 HTTP 429、502、503、504，或暂时的网络故障（如超时、连接重置），最多尝试三次，含首次。两次重试分别至少等 1 秒、2 秒，服务要求更长的 `Retry-After` 时按其等待。单项读取的剩余期限不足、调用已取消、证书验证失败或其他服务错误会直接返回。

## 权限

将所需 RAM Action 授予运行 Go 程序的身份。以下操作的 RAM 资源范围为 `*`。实例生命周期操作另需该 Team 的 API Key。若由 RAM 读取已有 Key，还需 `sandbox:ListApiKeys` 和 `sandbox:DescribeApiKey`。[配置凭据和 RAM 权限](configuration.md)

| 功能 | RAM Action |
| --- | --- |
| 创建多规格模板 | `sandbox:ListTemplates`、`sandbox:CreateTemplate` |
| 创建部分失败后清理已确认创建的档 | `sandbox:DeleteTemplate` |
| 列出模板及按标签筛选 | `sandbox:ListTemplates` |
| 按 ID 查询、选规格或筛选实例，模板只有一档（含用 `[]` 创建的默认档） | `sandbox:GetTemplate` |
| 用默认档 ID 启动默认档 | `sandbox:GetTemplate` |
| 两档及以上，按 ID 查询所有档、从非默认档 ID 选档、从默认档 ID 启动另一档或筛选实例 | `sandbox:GetTemplate`、`sandbox:ListTemplates` |
| 按公开模板名启动 | `sandbox:ListTemplates`。列表缺少所选规格的字段时还需 `sandbox:GetTemplate` |
| 按 ID 修改模板 | `sandbox:GetTemplate`、`sandbox:UpdateTemplate`。两档及以上还需 `sandbox:ListTemplates` |
| 按 ID 删除模板 | `sandbox:GetTemplate`、`sandbox:DeleteTemplate`。两档及以上还需 `sandbox:ListTemplates` |

只有 Team Key 时，可以直接传目标物理模板 ID，省略 CPU 和内存，启动该档。要通过公开模板名称启动，或由 SDK 根据 CPU、内存选择物理档，请配置相应的模板读取权限。
