# 多规格模板

普通模板在创建时同时填写 `RuntimeConfig.CPU` 和 `RuntimeConfig.MemorySize`，就可以在启动实例时选规格。默认准备 2 核 4096 MB、4 核 8192 MB 和 8 核 16384 MB。创建时填的规格作为默认档；与已有规格相同只创建一份，例如填 1 核 2048 MB 共建四份。

## 配置共享表

在表格存储 Tablestore 中准备一张专用数据表，唯一主键为字符串 `scope`，数据保留期设为永久。访问同一账号、地域和 Team 的 Python、Go 客户端使用同一张表。表权限对整张表生效，获准读写的身份可以直接访问其中所有模板的配置。不同账号、权限相互隔离的 Team 应分表。示例中的 `ots` 是已配置该表访问权限的 `*tablestore.TableStoreClient`。

```go
import (
    sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
    "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/profilestoretables"
)

client, err := sandbox.NewClient(sandbox.Config{
    Endpoint:             "sandbox.cn-hangzhou.aliyuncs.com",
    TemplateProfileStore: profilestoretables.New(ots, "sandbox_template_profiles"),
})
if err != nil { return err }
```

创建多规格模板前须配置共享表。表格存储的每个 Team 模板登记受单列 2 MB 上限约束。已有支持按版本有条件写入的云存储，也可以实现 Go 的 `TemplateProfileStore` 接口。已有单规格模板仍可直接使用；创建普通模板时只填内存或只填 CPU，仍创建一份。Layer 沿用单模板调用。

使用短期 STS 凭据、`SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID`、`SANDBOX_TEMPLATE_ID` 和 `OTS_ENDPOINT`、`OTS_INSTANCE`、`OTS_TABLE` 运行 `go run ./examples/template-profiles`，可查看已有模板的实际规格、ID 和构建状态。[完整示例](../examples/template-profiles/main.go)

## 创建、查询和启动

```go
created, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: teamID, Name: "reports",
    ClientToken: sandbox.Ptr(token),
    BuildConfig: sandbox.TemplateBuildConfig{Image: image},
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{
        CPU: sandbox.Ptr(float32(1)), MemorySize: sandbox.Ptr(int32(2048)),
    }),
})
if err != nil { return err }
id := created.Template.TemplateID

info, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{TeamID: teamID, TemplateID: id})
if err != nil { return err }
for _, p := range info.Template.Profiles {
    if p.Status != nil { fmt.Println(p.CPU, p.MemorySize, p.TemplateID, p.Status.State) }
}
```

`image` 为 Team 可以拉取的镜像。多规格模板不接受含明文密码的镜像仓库配置。可选的 `ClientToken` 标识一次多规格创建。模板名以字母或数字开头，可用字母、数字、连字符和下划线。控制台中的默认档名形如 `abx_reports_1_2048_d`，其他档形如 `abx_reports_4_8192`，每个完整云名最长 36 个字符。SDK 列表中显示一项 `reports`。各档都取得 ID 后，创建方法即返回；构建状态从详情读取。

要增加可选规格，将 `AGENT_SANDBOX_TEMPLATE_PROFILES_FILE` 指向 UTF-8 JSON 文件，例如 `[{"cpu":4,"memory_size":12288}]`。文件中的规格与默认三档、创建时的规格合并去重，仅在创建时读取。

各档构建状态均为 `ready` 后可启动实例。

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, TemplateID: sandbox.Ptr(id),
    CPU: sandbox.Ptr(float32(4)), MemorySize: sandbox.Ptr(int32(8192)),
})
if err != nil { return err }
defer func() {
    cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    if _, err := sb.Kill(cleanup); err != nil { log.Printf("release %s: %v", sb.SandboxID, err) }
}()
```

| 传入的字段 | 结果 |
| --- | --- |
| 省略 CPU 和 MemorySize | 使用创建模板时指定的默认档。 |
| 同时传两项 | 启动一台与两项都相符的实例。 |
| 只传一项 | 只有一个规格符合时可启动。没有匹配项、或匹配多项时返回错误并列出可用或相符的规格。 |
| 按快照启动时传任一项 | 返回错误。快照沿用自己的规格。 |

杭州服务上，用 Go 选择 4 核 8192 MB 档后，以下调用读到了实例中的命令输出。

```go
out, err := sb.Commands.Run(ctx, "printf go-profile-ready", nil)
if err != nil { return err }
fmt.Printf("stdout=%s exit_code=%d\n", out.Stdout, out.ExitCode)
```

```text
stdout=go-profile-ready exit_code=0
```

按多规格模板直接启动时，`sb.SandboxID` 是本次实例 ID，`*sb.Result.Sandbox.TemplateID` 是默认档 ID。指定另一档只影响本次实例。通过 `TemplateName` 启动时须使用 Team 内唯一的公开名称。凭模板获得各档物理 ID 用 `Template.ResolveID`。预热池和模板缓存只操作传入 ID 对应的一档。

## 更新、删除和续办

`Template.Update` 修改各档的共同配置。多规格模板的 CPU 和内存固定，不能用更新方法修改。`Template.Delete` 删除各档，默认档最后删除。用任一原始成员 ID 均可查询该模板。删除途中仍有可读成员时，详情列出已删、失败和待处理的档。若所有成员已不可见、最后的删除结果仍不确定，有模板列表读取权限时可查到已登记的 ID 和操作进度。删除模板后，已有实例仍可按实例 ID 操作。

| 情况 | 可以读取的结果 |
| --- | --- |
| 单档创建被拒 | 错误类型为 `*sandbox.TemplateOperationIncomplete`。`Members` 列出每档的 ID 和进度。当前失败档已有物理 ID 时，`TemplateID` 为该档的 ID。 |
| 各档已取得 ID，部分构建失败 | `Template.GetInfo` 返回对应档的 `Status.State` 和服务提供的 `Status.Reason`。可用 `Template.Update` 修正共同配置，或删除模板。 |
| 部分删除、更新失败 | `op.Resume(ctx)` 跳过已完成的档。重复用原 ID 调用删除可继续处理未完成项。 |
| 物理写入已发出，回执不明 | 可见 `unknown` 或 `in_flight`。SDK 不自动重发。原始结果无法核实时，续办会报错。 |
| 实例已创建，记录来源失败 | `TemplateOperationIncomplete.SandboxID` 有值时，可按该 ID 查询或释放实例。 |

```go
var pending *sandbox.TemplateOperationIncomplete
if errors.As(err, &pending) {
    op, lookupErr := client.Template.GetOperation(ctx, sandbox.GetTemplateOperationRequest{
        TeamID: teamID, OperationID: pending.OperationID,
    })
    if lookupErr != nil { return lookupErr }
    for _, member := range op.Members {
        fmt.Println(member.TemplateID, member.OperationState)
        if member.Error != nil && member.Error.Code != nil {
            fmt.Println(*member.Error.Code)
        }
    }
}
```

创建或取消操作也可以用初次创建的 `ClientToken` 查询。更新、删除操作按当前 `OperationID` 查询。续办返回原方法的结果；`op.Cancel(ctx)` 可取消尚未完成、各档结果明确的创建，并删除已知成员。杭州续办一次部分完成的模板删除，`op.Resume(ctx)` 返回 `*sandbox.OperationSuccessResult`，读取 `*result.Code` 和 `*result.Message` 分别得到 `"200"` 和 `"success"`。

多规格调用按物理档分别计入服务请求和资源配额。详情读取各档状态，分页可能需要读取多页才能返回指定数量的逻辑模板。

## 权限

POP 操作的资源范围为 `*`。启动、连接和查询实例使用目标 Team 的 API Key。仅配置 RAM 身份时，获取已有 Team Key 还需要 `sandbox:ListApiKeys` 和 `sandbox:DescribeApiKey`。[客户端凭据和 RAM 配置](configuration.md)

| 功能 | Sandbox RAM Action | Tablestore Action，限专用表 |
| --- | --- | --- |
| 创建多规格模板 | `sandbox:ListTemplates`、`sandbox:CreateTemplate` | `ots:GetRow`、`ots:PutRow` |
| 列出模板、按共同标签筛选 | `sandbox:ListTemplates`；按共同标签另需 `sandbox:GetTemplate` | `ots:GetRow` |
| 查询模板详情、解析物理 ID | `sandbox:GetTemplate`；最后一档不可见且删除待确认时另需 `sandbox:ListTemplates` | `ots:GetRow` |
| 更新或删除模板 | `sandbox:GetTemplate` 及 `sandbox:UpdateTemplate` 或 `sandbox:DeleteTemplate`；读取已完成删除的回执另需 `sandbox:ListTemplates` | `ots:GetRow`、`ots:PutRow` |
| 查询操作、续办或取消 | `sandbox:ListTemplates`；续办或取消另需原操作读写权限，取消已有档需 `sandbox:GetTemplate` 和 `sandbox:DeleteTemplate` | 查询用 `ots:GetRow`，续办或取消另需 `ots:PutRow` |
| 启动并记录实例来源 | `sandbox:GetTemplate`，按公开模板名启动另需 `sandbox:ListTemplates` | `ots:GetRow`、`ots:PutRow` |
| 读取或筛选实例来源 | 使用该 Team 的 API Key | 详情和连接用 `ots:GetRow`，列表另需 `ots:BatchGetRow` |

例如，为要创建多规格模板的程序添加以下策略，将 ARN 替换为实际专用表。要列出实例来源时，在表的 Action 中加上 `ots:BatchGetRow`。在 RAM 控制台新建自定义策略并授予运行程序的 RAM 角色或用户。[Tablestore RAM 授权定义](https://www.alibabacloud.com/help/en/tablestore/table-store-service/authorization-policy-syntax-and-elements)

```json
{
  "Version": "1",
  "Statement": [
    {"Effect": "Allow", "Action": ["sandbox:ListTemplates", "sandbox:CreateTemplate"], "Resource": "*"},
    {"Effect": "Allow", "Action": ["ots:GetRow", "ots:PutRow"], "Resource": "acs:ots:cn-hangzhou:1234567890123456:instance/my-instance/table/sandbox_template_profiles"}
  ]
}
```
