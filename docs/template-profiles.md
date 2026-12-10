# 用同一个模板启动不同规格的实例

创建普通模板时同时填写 CPU 和内存，SDK 会准备多个规格。模板有一个公开名称，默认档使用你填写的 CPU 和内存，即使其他档更小。每次调用 `Sandbox.Create` 只启动一台实例。

<a id="自定义规格清单"></a>

## 自定义规格

创建模板前可设置 `AGENT_SANDBOX_TEMPLATE_PROFILES`，用自定义清单替换内置三档。

```sh
export AGENT_SANDBOX_TEMPLATE_PROFILES='[{"cpu":4,"memory_size":12288}]'
```

每项填写 `cpu`（正整数，单位核）和 `memory_size`（正整数，单位 MB）。下面的示例用 1 核、2048 MB 创建模板，最终得到 1 核、2048 MB（默认）和 4 核、12288 MB 两档。设为 `[]` 只创建填写的默认档。未设置或空字符串时使用内置的 2 核、4096 MB，4 核、8192 MB 和 8 核、16384 MB。相同规格只创建一次。更改变量只影响之后新建的模板。

## 创建模板

配置有权限的阿里云 RAM 凭据。`teamID` 是目标 Team 的 ID，`image` 是该地域可拉取的 Linux 镜像。[凭据配置](configuration.md)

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

`id` 是创建时填写的 CPU 和内存对应的真实模板 ID。`created.Template.Profiles[i].TemplateID` 是第 i 档自己的真实 ID，默认档排第一。如果去重后一共有 10 档，SDK 先创建默认档，取得它的 ID 后并发提交其余 9 档。若另配 10 个不同的附加档，就会提交全部 10 个附加请求。每档各占一个云模板配额，分别构建。

同一 Team 已有同名模板时创建会报错。要用原名称更换规格，先按现有模板 ID 删除，确认成功后再创建。新模板会获得新的 ID。

只填 CPU、只填内存或都不填时，SDK 只提交一次普通模板创建请求，只发送已填的规格字段。服务拒绝时返回原错误。要明确只建指定的一档，填齐 CPU 和内存，并将 `AGENT_SANDBOX_TEMPLATE_PROFILES` 设为 `[]`。Layer 模板单独创建。

使用上面的自定义清单时，控制台显示 `abx_reports_1_2048_d`（默认档）和 `abx_reports_4_12288`。各云模板名最长 36 个字符。SDK 写入两个资源标签，`abx-profile-set` 标记同一次创建，`abx-profile-sizes` 记录创建时的规格清单。还可以填写 18 个自己的标签。规格以 `CPUx内存MB` 用点号连接，最长 128 个字符。

<a id="查询和启动"></a>

## 选择规格

用任一档的 ID 调用 `Template.GetInfo`，返回默认档详情和各档自己的规格、真实 ID 和构建状态。`info.Template.TemplateID` 始终指向创建时指定的默认档，包括还有更小规格的情况。`info.Template.Profiles[i].TemplateID` 指向第 i 档的云模板。先确认所选档的状态为 `ready`。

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

SDK 核对传入 ID 对应的档、默认档和所选档。默认档或所选档暂时查不到时返回 `*sandbox.TemplateOperationError`。其他档暂时不可见或规格发生变化，仍可启动已核实的所选档。`sb.SandboxID` 是新实例 ID，`*sb.Result.Sandbox.TemplateID` 是已核实的默认档 ID。仅用 Team Key 直接启动时使用服务返回的模板标识。

按名称或按 ID 指定规格，需要该 Team 的模板读取权限。使用 Team Key 直接启动默认档时，传创建结果中的 `created.Template.TemplateID`。创建实例时，`Metadata` 的 `abx:profile-default`、`abx:profile-physical` 为保留键。

如果传入的 `TemplateID` 是实例服务支持的别名，模板查询可能返回 `TemplateNotFound`。省略规格时，SDK 将这个标识提交给实例服务一次，并返回创建结果或服务错误。指定规格时，SDK 直接返回模板查询错误。

| 操作 | 用法 |
| --- | --- |
| 查询各档 | 用 `client.Template.GetInfo(ctx, req)` 读取默认详情和 `info.Template.Profiles`。任一档缺失时返回操作失败。 |
| 列出模板 | 用 `client.Template.List(ctx, req)` 取一页。读到默认档时显示该公开名称一次。`Prefix` 按公开名称区分大小写匹配，省略或传空字符串时沿用其他条件。按 `ResourceTags` 筛选时各档均须可见并包含指定标签。 |
| 更新配置 | 用 `client.Template.Update(ctx, req)` 更新镜像等共用配置。各档保留原有的 CPU 和内存。用 `[]` 创建的模板也保留创建时的规格。 |
| 筛选实例 | 用 `client.Sandbox.List(ctx, req)` 按固定模板 ID 或多规格任一档 ID 筛选直接启动的实例。每次筛选一页，空页仍可有游标。缺档或候选实例来源无法确认时返回错误。 |
| 删除模板 | 用 `client.Template.Delete(ctx, req)` 删除模板。单规格只删传入的 ID，多规格删除同一次创建的各档，默认档最后删。传入的 ID 不可见时返回查询错误。 |

`MaxResults=10` 表示每个服务页最多 10 个物理模板。合并后，第一页可能显示 10 个公开模板，第二页 5 个，第三页 8 个，某页也可能为空。手动翻页时传回上一页的 `NextToken` 并保留 `Prefix` 和其他条件，也可用 `client.Template.Pages(req)` 生成分页器，调用 `NextPage(ctx)` 直到返回 `io.EOF`。

配置 `SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID`、`SANDBOX_TEMPLATE_ID` 后，可运行 `go run ./examples/template-profiles` 查看各档的规格、ID 和状态。[可运行示例](../examples/template-profiles/main.go)

## 调用和实际返回

杭州一次 Go 调用使用了内置规格，以 2 核、4096 MB 为默认档。下表摘录同次调用的入参和返回字段。`<T1>` 至 `<T3>` 分别替代三个真实模板 ID，`<S1>` 替代新实例 ID。

| Go 调用 | 读取的字段和实际值 |
| --- | --- |
| `created, err := client.Template.Create(ctx, createReq)`，默认 2 核、4096 MB，传入镜像、公开名和标签 | `created.Template.TemplateID` 为 `<T1>`。各 `Template.Profiles` 的 CPU、MemorySize、TemplateID 分别为 `2 4096 <T1>`、`4 8192 <T2>`、`8 16384 <T3>` |
| `info, err := client.Template.GetInfo(ctx, infoReq)`，查询本次创建的模板 | `info.Template.TemplateID` 为 `<T1>`，三个 `info.Template.Profiles[i].Status.State` 均为 `ready` |
| `page, err := client.Template.List(ctx, listReq)`，按本次创建的用户标签查询 | `page.Templates` 有一项，`page.Templates[0].TemplateID` 为 `<T1>` |
| `sb, err := client.Sandbox.Create(ctx, createSandboxReq)`，按公开模板名选 4 核、8192 MB | `sb.SandboxID` 为 `<S1>`，`*sb.Result.Sandbox.TemplateID` 为 `<T1>`。重连该实例执行 `printf ready` 得到 `out.Stdout == "ready"`、`out.ExitCode == 0` |
| `page, err := pages.NextPage(ctx)`，`client.Sandbox.Pages` 按 `<T2>` 和 `running` 筛选 | 本页一项，`*item.SandboxID`、`*item.TemplateID`、`*item.State` 分别为 `<S1>`、`<T1>`、`running` |
| `updated, err := client.Template.Update(ctx, updateReq)`，对 `<T2>` 传入 `AllowInternetAccess: sandbox.Some(false)` | `updated.Template.TemplateID` 为 `<T1>`，`*updated.Code` 为 `"200"`。三个原云模板的出网设置均读回 `false` |
| `deleted, err := client.Template.Delete(ctx, deleteReq)`，释放实例后按 `<T1>` 删除模板 | `*deleted.Code` 为 `"200"`，`deleted.ResponseMetadata.RequestID` 有值。三个原 ID 的后续查询均返回 404 |

各请求的完整 Go 类型、可传字段和错误处理见[逐方法手册](control.md)。

<a id="更新删除和重试"></a>

## 失败后怎么处理

任一档的创建、更新或删除请求失败，整次调用就失败。服务直接拒绝默认档创建时，SDK 返回该服务错误。多个档的写入已开始后，应用会收到一个 `*sandbox.TemplateOperationError`。已受理的写入可能继续生效。

创建返回 ID 后，各档分别构建。所有档的 `Status.State` 均为 `ready` 才表示整组就绪。首次构建中为 `building`，更新中为 `updating`。如果某档首次构建失败（`error`）或更新失败（`updateFailed`），可从详情读取该状态及服务返回的 `Status.Reason`。

部分创建失败后，SDK 尝试删除本次取得真实 ID 的档。还有其他档的结果未知或清理失败时保留默认档。更新失败会停止后续提交，已受理的修改保留。删除失败也会停止，已删除的档保持已删除。如果最后删除默认档时丢失回执，需另行核对默认档。

需要核对时，用 `var failure *sandbox.TemplateOperationError` 和 `errors.As(err, &failure)` 取得以下字段。

| 字段 | 可以核对什么 |
| --- | --- |
| `failure.TemplateID`、`failure.FailedTemplateID` | 已知的默认档 ID，以及出错请求已知的目标 ID。尚未取得的值为空字符串 |
| `failure.RemainingTemplateIDs`、`failure.MissingSizes` | 已取得且尚未确认删除的真实 ID，以及缺少 ID 的规格。列表缺项可能是暂时不可见 |
| `failure.CreationMarker` | 创建结果不明且没拿到 ID 时的本次创建标记 |
| `failure.RequestIDs`、`failure.Cause` | 服务实际给出的相关请求 ID 和底层错误，包含清理错误。用 `errors.As` 可继续读取具体服务错误 |

按创建回执或错误中的原 ID，在同一地域和 Team 的控制台或原生 POP `GetTemplate` 查询每个云模板。缺档时，SDK 的 `Template.GetInfo` 会返回整体失败。若未取得创建 ID 但有 `CreationMarker`，用原生 `ListTemplates` 按标签 `abx-profile-set` 查找候选云模板，再核对云名和规格。列表暂未查到时稍后再查。只有能确认归属的资源才可单独清理。[控制台管理云模板](https://help.aliyun.com/zh/agent-sandbox/console-management-custom-templates)

每个写请求只发一次。模板详情、模板列表和按模板筛选的实例列表遇到 HTTP 429、502、503、504 或临时网络故障，每个读请求最多发送三次。第二、三次分别至少等待 1 秒和 2 秒，遵守有效的 `Retry-After` 和调用期限。

<a id="权限"></a>

## RAM 权限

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

已配置 Team Key、仅需选档启动时，RAM 管理员可在「权限管理 → 权限策略」创建下列自定义策略，再授予实际运行 Go 程序的 RAM 用户或角色。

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
