# 用同一个模板启动不同规格的实例

创建普通模板时同时填写 CPU 和内存，SDK 会准备多个规格。模板有一个公开名称，默认档使用你填写的 CPU 和内存，即使其他档更小。每次调用 `Sandbox.Create` 只启动一台实例。

<a id="自定义规格清单"></a>

## 自定义规格

要用自己的清单替换内置三档，在运行创建模板的程序前设置这个环境变量。

```sh
export AGENT_SANDBOX_TEMPLATE_PROFILES='[{"cpu":4,"memory_size":12288}]'
```

变量值是 JSON 数组，每项填写 `cpu`（正整数，单位核）和 `memory_size`（正整数，单位 MB）。下面的示例用 1 核、2048 MB 创建模板，最终只有 1 核、2048 MB（默认）和 4 核、12288 MB 两档。设为 `[]` 只创建填写的默认档。未设置或空字符串时使用内置三档。更改变量只影响以后创建的模板。

## 创建模板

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

只填 CPU、只填内存或都不填时，SDK 只提交一次普通模板创建请求，只发送已填的规格字段。服务拒绝时返回原错误。要明确只建指定的一档，填齐 CPU 和内存，并将 `AGENT_SANDBOX_TEMPLATE_PROFILES` 设为 `[]`。Layer 模板单独创建。

使用上面的自定义清单时，控制台显示 `abx_reports_1_2048_d`（默认档）和 `abx_reports_4_12288`。公开名称以英文字母或数字开头，可包含英文字母、数字、连字符和下划线。控制台中每档的完整名称最长 36 个字符。SDK 自动写入两个资源标签。`abx-profile-set` 标识同一次创建的模板，`abx-profile-sizes` 记录创建时的规格。你还可以填写 18 个自己的标签。规格按 `1x2048.4x12288` 的格式写入标签，最长 128 个字符。

<a id="查询和启动"></a>

## 选择规格

等 4 核、12288 MB 档的构建状态为 `ready` 后，传默认档的 ID 和所需规格。SDK 会查到这档的真实 ID，用它启动实例。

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

| 输入 | 结果 |
| --- | --- |
| 省略 `CPU` 和 `MemorySize` | 传物理 ID 时直接启动该档，无需读取模板。成功查到受管公开名称时使用该模板的默认档。 |
| 同时传两项 | 按 ID 或名称查询云模板，选择 CPU 和内存都匹配的一档，启动一台实例。单规格模板也须匹配。没有匹配档时返回错误，列出可选规格。 |
| 只传一项 | 返回参数错误，不发送云请求。 |
| 用 `SnapshotID` 或 `SnapshotName` 恢复 | 使用快照规格，不能指定 CPU 或内存。 |

SDK 核对传入 ID 对应的档、默认档和所选档。默认档或所选档暂时不可见时返回 `*sandbox.TemplateOperationError`。其他档暂时缺失、构建失败或规格发生变化时，仍可启动已核实的目标档。若同一真实 ID 出现在不同规格且涉及目标档，SDK 会在创建实例前报错。

省略规格且使用 `TemplateName` 时，`名称:构建标签` 会直接交给实例服务。对于不带构建标签的名称，SDK 尝试在该 Team 查找受管模板。如果没有匹配项、没有可用的 RAM 凭据，或查询返回 HTTP 401、403，SDK 按原名向实例服务请求一次。其他查询错误直接返回。指定 CPU 和内存时必须能读到匹配的模板规格。

`sb.SandboxID` 是新实例 ID。已核实多规格模板时，`*sb.Result.Sandbox.TemplateID` 是默认档 ID，选择其他档仅影响本次启动。省略规格并按真实 ID 直接启动时，`sb.Result.Sandbox.TemplateID` 取自服务回执，可能是云模板名，也可能为 `nil`。可用 Team 内唯一的 `TemplateName` 代替 `TemplateID`。按实例 ID 查询或重连只需要 Team Key，返回实例服务提供的模板标识。

调用方提供的 `Metadata` 保留原始键值。

## 查询、更新和删除模板

| 操作 | 用法 |
| --- | --- |
| 查询各档 | 用任一档的 ID 调用 `client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{TeamID: teamID, TemplateID: id})`。`result.Template.TemplateID` 是默认档的 ID。`result.Template.Profiles` 含各档自己的 ID、规格和构建状态。某档构建失败时返回该档的 `Status.State == "error"`。若某档暂时查不到，调用返回 `*sandbox.TemplateOperationError` |
| 列出模板 | `client.Template.List(ctx, sandbox.ListTemplatesRequest{TeamID: teamID})` 读取一页。多规格模板按默认档显示一行。`Prefix` 按公开名称的前缀匹配，区分大小写。省略或传空字符串时保留符合其他筛选条件的所有模板。带用户标签筛选时，各档都须可见并匹配。`MaxResults` 限制服务每页读取的模板数。合并后，三页可能分别有 10、5、8 个模板，也可能出现空页。有 `NextToken` 时继续读取 |
| 更新配置 | `client.Template.Update(ctx, req)` 更新各档的共同配置。按规格清单创建的模板保留各档原有的 CPU 和内存，包括用 `[]` 创建的默认档。普通单规格模板可以修改 CPU 和内存 |
| 筛选实例 | `client.Sandbox.List(ctx, sandbox.ListSandboxesRequest{TeamID: teamID, TemplateID: &id})` 返回从该模板直接启动的实例。可传固定模板 ID 或多规格模板任一档的 ID。空页仍可有 `NextToken`。缺少某档的 ID 时返回 `*sandbox.TemplateOperationError`。服务返回的信息不足以判断某台实例是否匹配时返回 `*sandbox.UnsupportedError` |
| 删除模板 | `client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{TeamID: teamID, TemplateID: id})`。单规格只删传入的 ID，多规格可传其中任一档的 ID，默认档最后删除。ID 不存在或无权读取时，返回查询错误 |

例如，`Prefix="rep"` 可以匹配公开名称 `reports`，`"Rep"` 不匹配。SDK 先按 `rep` 查询普通云模板，再按 `abx_rep` 查询受管云模板并还原公开名称。阶段切换时也可能返回空页。手动翻页须沿用同一个前缀和其他筛选条件。

要查看各档的构建状态，传入创建时返回的 ID。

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

要逐页读取，用 `client.Template.List(ctx, req)` 或 `client.Sandbox.List(ctx, req)` 读取首页，之后调用 `page.NextPage(ctx)`，直到返回 `io.EOF`。设置 `SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID` 和 `SANDBOX_TEMPLATE_ID` 后，可运行 `go run ./examples/template-profiles` 查看已有模板的规格。[可运行示例](../examples/template-profiles/main.go)

## 调用和实际返回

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

## 失败后怎么处理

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

按创建回执或错误中的原 ID，在同一地域和 Team 的控制台或原生 POP `GetTemplate` 查询每个云模板。缺档时，SDK 的 `Template.GetInfo` 会返回整体失败。若未取得创建 ID 但有 `CreationMarker`，用原生 `ListTemplates` 按标签 `abx-profile-set` 查找候选云模板，再核对云名和规格。列表暂未查到时稍后再查。只有能确认归属的资源才可单独清理。[控制台管理云模板](https://help.aliyun.com/zh/agent-sandbox/console-management-custom-templates)

每个写请求只发一次。保留默认设置时，模板详情、模板列表和按模板筛选的实例列表遇到 HTTP 429、502、503、504 或临时网络故障，每个读请求最多发送三次。第二、三次分别至少等待 1 秒和 2 秒，遵守有效的 `Retry-After` 和调用期限。 显式设置 `Retries` 后，模板读使用[客户端的限流重试设置](client-options.md#设置客户端默认值和单次覆盖)。

<a id="权限"></a>

## RAM 权限

下表各项的 RAM 资源范围均为 `"*"`，请求中填写目标 `TeamID`。Sandbox 实例操作还需要所属 Team 的 API Key，可显式传入，也可用 RAM 凭据查询唯一有效且可读取完整值的既有 Key。[Sandbox API 授权元数据](https://api.aliyun.com/meta/v1/products/Sandbox/versions/2026-08-20/api-docs.json)

| 功能 | RAM Action |
| --- | --- |
| 创建多规格模板 | `sandbox:ListTemplates`、`sandbox:CreateTemplate` |
| 创建部分失败后清理已确认创建的档 | `sandbox:DeleteTemplate` |
| 列出模板、按共同标签筛选 | `sandbox:ListTemplates` |
| 按受管公开名称查默认档或指定规格 | `sandbox:ListTemplates`。指定规格且列表缺少 CPU 或内存时，还需 `sandbox:GetTemplate` |
| 按 ID 查询、选规格或筛选实例，模板只有一档（含用 `[]` 创建的默认档） | `sandbox:GetTemplate` |
| 用默认档 ID 并指定默认规格启动 | `sandbox:GetTemplate` |
| 传真实模板 ID 或带构建标签的名称，省略规格直接启动 | 使用所属 Team 的 API Key，无须模板读取权限 |
| 两档及以上，按 ID 查询所有档、从非默认档 ID 选档、从默认档 ID 启动另一档或筛选实例 | `sandbox:GetTemplate`、`sandbox:ListTemplates` |
| 指定 `PhysicalOnly: true` 更新或删除单个云模板 ID | `sandbox:UpdateTemplate` 或 `sandbox:DeleteTemplate` |
| 按 ID 更新或删除整个模板 | `sandbox:GetTemplate`，以及 `sandbox:UpdateTemplate` 或 `sandbox:DeleteTemplate`。两档及以上还需 `sandbox:ListTemplates` |
| 按实例 ID 查询、重连、更新、暂停或终止 | 使用所属 Team 的 API Key，无须模板权限 |
| 通过 RAM 查找既有 Team API Key | `sandbox:ListApiKeys`、`sandbox:DescribeApiKey` |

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
