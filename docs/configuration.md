# 访问阿里云 Agent Sandbox 极速版

先按[安装指南](../README.md#从源码安装)安装 SDK。配置好地域、Team 和凭据后，可以运行[从镜像创建模板并启动沙箱](template-to-sandbox.md)中的完整程序。同一个客户端可以供多个 goroutine 使用。

## 先选择凭据

在 [Agent Sandbox 控制台](https://console.aliyun.com/sandbox)进入极速版，选择资源所在地域和 Team。记录 **Team ID**；它是团队标识，不是 API Key。凭据由运行 Go 程序的本机或可信服务持有，不必放进沙箱。

| 你要完成的任务 | 准备什么 | 如何配置 |
| --- | --- | --- |
| 用已就绪的真实模板 ID 创建实例、执行命令、读写文件并释放 | 该 Team 的 API Key 明文及 Team ID | `APIKey` + `APIKeyTeamID`；见[配置 Team API Key](#配置-team-api-key) |
| 使用 `Template.Create/List/GetInfo/Update/Delete` 或管理团队、API Key、配额、卷等云资源 | RAM 用户的 AK/SK，或角色签发的 STS 临时凭据，并授予相应操作权限 | 默认凭据链或 `Credential`；见[配置 RAM 凭据](#配置-ram-凭据) |
| 同一个程序创建模板，再从该模板启动实例 | RAM 凭据和指定的 Team Key；也可授权 RAM 读取该 Team 的有效已有 Key | 两种凭据可以同时配置；见[同时使用 RAM 和 Team Key](#同时使用-ram-和-team-key) |
| 执行命令或访问实例文件 | 创建或重连返回的实例访问令牌 | `sb.Commands`、`sb.Files`、`sb.PTY` 自动使用，无需手动复制 |
| 从外部 HTTP 客户端访问受保护的业务端口 | 实例的业务流量令牌 | `sb.TrafficAccessToken()`，放入 `e2b-traffic-access-token` 请求头 |

AK/SK 用于阿里云 API 签名；Team API Key 用于 Team 的实例网关。持有 AK/SK 不等于具有所有 RAM 权限，持有 Team Key 也不能代替模板管理权限。镜像仓库密码、模型 API Key 与以上凭据各有用途，不能互换。

以下 Bash 命令适用于 Linux、macOS 或 WSL。`ALIBABA_CLOUD_*` 由阿里云凭据库读取；`SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID`、`SANDBOX_API_KEY` 等是示例程序通过 `os.Getenv` 读取的变量，SDK 不会自动加载 `.env` 文件。部署时可由平台的密钥配置注入这些值。

## 配置地域与客户端

在 `Endpoint` 填写资源所在地域的 POP 主机名，例如 `sandbox.cn-hangzhou.aliyuncs.com`；或在 `APIURL` 填写完整地址 `https://sandbox.cn-hangzhou.aliyuncs.com`。通常只需选一个。公网地域的实例网关与数据连接会自动承接，先不要填写自定义数据地址。[服务接入点](https://help.aliyun.com/zh/agent-sandbox/api-sandbox-2026-08-20-endpoint)

| 配置 | 类型 | 用途 |
| --- | --- | --- |
| `Endpoint`、`APIURL` | `string` | POP 管理地址。任选一个，同时提供时须指向同一协议、主机和端口。 |
| `APIClient` | `*APIClient` | 可选。仅用于与其同源的 POP 或 Team 网关请求。未指定 `SandboxURL` 时会继承该客户端显式配置的实例地址。[自定义 HTTP 客户端](client-options.md#自定义-http-客户端) |
| `Credential` | `CredentialProvider` | RAM 凭据提供者。省略时使用阿里云 Go SDK 的默认凭据链，包括环境中的访问密钥、STS 或实例角色。 |
| `APIKey`、`APIKeyTeamID` | `string` | 成对填写已有 Team API Key 的明文和它所属的 Team ID。 |
| `SandboxURL` | `string` | 多个实例共用的可信 envd 地址。可用 HTTPS 或本机回环 HTTP。默认也用于文件链接。使用依赖实例请求头的共享网关时，请[单独指定文件直连地址](data.md#手动指定实例地址)。 |
| `SandboxEndpoint`、`Domain` | `string` | Team Key 的实例网关。标准公网地域 POP 地址会自动选用对应地域网关。自定义网关可指定完整地址，或填写基础域名 `Domain` 来使用 `https://api.<domain>`。自定义基础域名可以包含端口，例如 `example.com:8443`。 |
| `RequestTimeout` | `*time.Duration` | 控制和实例请求的默认期限。指向 0 关闭设置的期限。可用 `sandbox.WithRequestTimeout(ctx, d)` 逐次覆盖。 |
| `APIHeaders` | `http.Header` | 附加控制请求头，实例 HTTP 使用其中的 User-Agent。 |
| `Proxy` | `string` | 控制和实例请求的 HTTP 或 SOCKS5 代理 URL。 |
| `Logger`、`Debug` | `*slog.Logger`、`bool` | 记录请求方法、主机名和响应状态。提供 Logger 可按 Debug 日志级别接收。开启 Debug 会以 Info 级别记录，省略 Logger 时使用默认日志器。 |
| `Retries` | `*int` | 读取或实例重连遇到 HTTP 429，且有可用的 `Retry-After` 秒数时，最多追加多少次请求。根客户端可用 `Config{Retries: sandbox.Ptr(0)}` 关闭默认重试；省略该字段会沿用各方法默认策略。 |
| `HTTPClient` | `*http.Client` | 可指定 HTTP 传输、代理及 CA 等。自定义 Transport 决定其建连和响应头期限。调用方传入的 Context 可限定整次调用。 |

可通过 `client.WithOptions` 为单个调用或一组调用设置独立选项。配置顺序、分页、代理和日志的示例见[设置客户端默认值和单次覆盖](client-options.md#设置客户端默认值和单次覆盖)。

## 参数校验和数据更新

服务决定套餐、配额、每页条数和构建指令等业务取值是否可用。SDK 会传递接口能表达的值。服务拒绝时可读取错误码和请求 ID。缺少路径参数、字段类型无法编码或同一请求给出冲突的来源时，SDK 会在发送前报错。

每次查询都向服务取数。要复用之前的结果，可在应用中自行保存。客户端会保留你提供的配置，已连接的实例会使用本次连接返回的访问令牌。需要获取新令牌时，按实例 ID 重新连接。

## 配置 RAM 凭据

SDK 已依赖阿里云的 `credentials-go` 模块。使用默认凭据链时，应用只需导入 Sandbox SDK。自行构造凭据时导入 `credentials`，运行 `go mod tidy` 即可同步直接依赖。

AK/SK 可由管理员为应用创建 RAM 用户后，在该用户的 AccessKey 管理页取得。AccessKey Secret 只在创建时显示，请通过密钥管理工具保存并注入程序。已有云上角色身份时可使用角色凭据，不必额外创建长期密钥。[创建 RAM 用户 AccessKey](https://help.aliyun.com/zh/ram/user-guide/create-an-accesskey-pair)

### 通过环境变量使用 AK/SK

在启动 Go 程序的同一个终端中设置以下变量。交互读取不会把密钥值写进示例源码或命令历史。

```bash
export SANDBOX_ENDPOINT='sandbox.cn-hangzhou.aliyuncs.com'
export SANDBOX_TEAM_ID='替换为目标 Team ID'
read -r -p 'AccessKey ID: ' ALIBABA_CLOUD_ACCESS_KEY_ID
read -r -s -p 'AccessKey Secret: ' ALIBABA_CLOUD_ACCESS_KEY_SECRET
printf '\n'
export ALIBABA_CLOUD_ACCESS_KEY_ID ALIBABA_CLOUD_ACCESS_KEY_SECRET
# 仅在使用长期 AK/SK 时，清除上一组 STS 凭据留下的 token。
unset ALIBABA_CLOUD_SECURITY_TOKEN
```

客户端省略 `Credential`，默认凭据链会读取这些值。配置优先级和实例角色的详细用法见[阿里云 Go 凭据配置](https://help.aliyun.com/zh/sdk/developer-reference/v2-manage-go-access-credentials)。更换身份后重新构造客户端；应用不要在并发请求间修改进程环境。

### 显式传入 AK/SK

应用已经从密钥管理工具取得字符串时，可直接构造凭据，不必设置凭据环境变量。下面是完整的客户端工厂函数；`ak`、`sk` 由调用方提供，函数不会打印它们。

```go
package app

import (
    sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
    "github.com/aliyun/credentials-go/credentials"
)

func newSandboxClient(ak, sk string) (*sandbox.Client, error) {
    cred, err := credentials.NewCredential(&credentials.Config{
        Type:            sandbox.Ptr("access_key"),
        AccessKeyId:     &ak,
        AccessKeySecret: &sk,
    })
    if err != nil {
        return nil, err
    }
    return sandbox.NewClient(sandbox.Config{
        Endpoint:   "sandbox.cn-hangzhou.aliyuncs.com",
        Credential: cred,
    })
}
```

### 使用 STS 临时凭据

STS 凭据包含临时 AccessKey ID、临时 AccessKey Secret 和 Security Token，三个值必须来自同一次签发。由管理员或应用的身份系统通过 RAM 角色取得，权限仍取决于该角色和会话策略。把三项注入环境变量后，可继续使用默认凭据链。

```bash
read -r -p 'STS AccessKey ID: ' ALIBABA_CLOUD_ACCESS_KEY_ID
read -r -s -p 'STS AccessKey Secret: ' ALIBABA_CLOUD_ACCESS_KEY_SECRET
printf '\n'
read -r -s -p 'STS Security Token: ' ALIBABA_CLOUD_SECURITY_TOKEN
printf '\n'
export ALIBABA_CLOUD_ACCESS_KEY_ID ALIBABA_CLOUD_ACCESS_KEY_SECRET ALIBABA_CLOUD_SECURITY_TOKEN
```

也可以显式传入同一组临时凭据。

```go
package app

import (
    sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
    "github.com/aliyun/credentials-go/credentials"
)

func newSTSClient(ak, sk, token string) (*sandbox.Client, error) {
    cred, err := credentials.NewCredential(&credentials.Config{
        Type:            sandbox.Ptr("sts"),
        AccessKeyId:     &ak,
        AccessKeySecret: &sk,
        SecurityToken:   &token,
    })
    if err != nil {
        return nil, err
    }
    return sandbox.NewClient(sandbox.Config{
        Endpoint:   "sandbox.cn-hangzhou.aliyuncs.com",
        Credential: cred,
    })
}
```

静态传入的 STS 三元组不会自动续期。到期前请从签发方取得新凭据并构造新客户端，或使用阿里云凭据库提供的可刷新的角色凭据提供者。省略 `Credential` 时，已配置实例角色的 ECS 应用也可以使用默认凭据链取得角色凭据。[凭据类型及刷新方式](https://help.aliyun.com/zh/sdk/developer-reference/v2-manage-go-access-credentials)

### 检查 RAM 配置

以下只读程序按 `SANDBOX_TEAM_ID` 查询模板列表的第一页，验证 POP 地址、签名和 `sandbox:ListTemplates` 权限。它不会创建资源或 Key；查询成功也不证明账号已具有创建模板等其他权限。

将代码保存为 `check_ram.go`，在已安装 SDK 的 Go 模块中执行 `go run check_ram.go`。如身份只被授予指定 Team 的其他操作，请使用对应操作验证，不必为运行这个检查额外扩大授权。

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func main() {
    client, err := sandbox.NewClient(sandbox.Config{Endpoint: os.Getenv("SANDBOX_ENDPOINT")})
    if err != nil { log.Fatal(err) }
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    page, err := client.Template.List(ctx, sandbox.ListTemplatesRequest{
        TeamID: os.Getenv("SANDBOX_TEAM_ID"), MaxResults: sandbox.Ptr(int32(10)),
    })
    if err != nil { log.Fatal(err) }
    fmt.Println("request", page.ResponseMetadata.RequestID)
    for _, template := range page.Templates {
        fmt.Println(template.TemplateID)
    }
}
```

程序打印本次请求 ID 和本页可见的模板 ID。继续读取下一页的方法见[模板列表](template.md#templatelist)。

## 按方法授予权限

下面的最小策略仅允许查找和读取已有的 Team API Key。已提供 Team ID 时，SDK 直接在该 Team 中查找 Key，无需列出全部 Team。两个 Action 的授权资源均为 `*`，该策略的授权范围不限于单个 Team。

```json
{
  "Version": "1",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["sandbox:ListApiKeys", "sandbox:DescribeApiKey"],
    "Resource": "*"
  }]
}
```

请管理员在 RAM 控制台的“权限管理 → 权限策略”中[创建自定义策略](https://help.aliyun.com/zh/ram/create-a-custom-policy)，用脚本编辑模式填入 JSON。再到“权限管理 → 授权”，选择应用实际使用的 RAM 用户或角色，[授予该策略](https://help.aliyun.com/zh/ram/user-guide/grant-permissions-to-a-ram-role)。

下表列出云资源操作的权限。多规格模板还可能用到查找其他规格或清理已创建模板的权限。[多规格模板的 RAM 权限](template.md#ram-权限)

| 用户操作 | RAM Action | 服务声明的资源范围 |
| --- | --- | --- |
| `Team.List` | `sandbox:ListTeams` | `acs:sandbox:{#regionId}:{#accountId}:teams/*` |
| `Team.GetInfo` | `sandbox:GetTeam` | `*` |
| `Team.Create` | `sandbox:CreateTeam` | `*` |
| `Team.Update` | `sandbox:UpdateTeam` | `*` |
| `Team.Delete` | `sandbox:DeleteTeam` | `*` |
| `APIKey.List` | `sandbox:ListApiKeys` | `*` |
| `APIKey.GetInfo` | `sandbox:DescribeApiKey` | `*` |
| `APIKey.Create` | `sandbox:CreateApiKey` | `*` |
| `APIKey.Update` | `sandbox:UpdateApiKey`。提供 `TeamID` 时还需 `sandbox:DescribeApiKey` | `*` |
| `APIKey.Reset` | `sandbox:ResetApiKey`。提供 `TeamID` 时还需 `sandbox:DescribeApiKey` | `*` |
| `APIKey.Delete` | `sandbox:DeleteApiKey`。提供 `TeamID` 时还需 `sandbox:DescribeApiKey` | `*` |
| `Quota.List` | `sandbox:ListQuota` | `*` |
| `Quota.GetInfo` | `sandbox:DescribeQuota` | `*` |
| `Quota.Update` | `sandbox:UpdateQuota` | `*` |
| `Quota.Delete` | `sandbox:DeleteQuota` | `*` |
| `ResourceGroup.Change` | `sandbox:ChangeResourceGroup` | `acs:sandbox:{regionId}:{accountId}:teams/{TeamID}` |
| `Metrics.GetInfo` | `sandbox:GetMetricData` | `*` |
| 按指定 Team ID 查找已有的 API Key | `sandbox:ListApiKeys` | `*` |
| 读取该 Team 有效 Key 的详情 | `sandbox:DescribeApiKey` | `*` |
| `Sandbox.List` 按模板名称、模板 ID 或资源标签查询 | 使用地域 POP 的实例列表读取权限。官方控制台权限表列为 `sandbox:ListSandboxesInner` | 官方控制台列出的 Team 范围为 `acs:sandbox:<region>:<account-id>:teams/<team-id>/templates/*/*` |
| `Sandbox.List` 单独按非空模板 ID 识别模板 | `sandbox:GetTemplate`。多规格模板有两档及以上时还需 `sandbox:ListTemplates` | `*` |
| `Sandbox.List` 按公开名查找多规格模板成员 | `sandbox:ListTemplates`、`sandbox:GetTemplate` | `*` |
| `Snapshot.Create` | `sandbox:CreateSnapshot` | `*` |
| `Snapshot.Delete` | `sandbox:DeleteSnapshot` | `*` |
| `Snapshot.GetInfo` | `sandbox:GetSnapshot` | `*` |
| `Snapshot.List` | `sandbox:ListSnapshots` | `*` |
| `Template.Create` | `sandbox:CreateTemplate`。创建多规格模板还需 `sandbox:ListTemplates`，创建部分失败后清理已创建的档需 `sandbox:DeleteTemplate` | `*` |
| `Template.Delete` | `sandbox:GetTemplate`、`sandbox:DeleteTemplate`。两档及以上还需 `sandbox:ListTemplates` | `*` |
| `Template.GetInfo` | `sandbox:GetTemplate`。两档及以上还需 `sandbox:ListTemplates` | `*` |
| `Template.List` | `sandbox:ListTemplates` | `*` |
| `Template.Update` | `sandbox:GetTemplate`、`sandbox:UpdateTemplate`。两档及以上还需 `sandbox:ListTemplates` | `*` |
| `Volume.Create` | `sandbox:CreateVolume` | `*` |
| `Volume.Delete` | `sandbox:DeleteVolume` | `*` |
| `Volume.GetInfo` | `sandbox:GetVolume` | `*` |
| `Volume.List` | `sandbox:ListVolumes` | `*` |
| `Volume.Update` | `sandbox:UpdateVolume` | `*` |

将 ARN 中的地域和账号替换为实际值。需要多项操作时，逐项授权。[阿里云 Sandbox 操作授权定义](https://api.aliyun.com/product/Sandbox)

按模板 ID、模板名或资源标签查询时，SDK 向所选地域发送 RAM 签名的 `ListSandboxes`。请在 RAM 控制台为运行程序的用户或角色授予实例列表读取权限。上表的 Action 和 ARN 来自阿里云的控制台授权说明。该版公开 POP 目录未单列此调用的授权条款。[实例列表的 RAM 授权](https://help.aliyun.com/en/agent-sandbox/authorize-ram-users-to-access-the-console)

## 配置 Team API Key

要直接使用已有的 Team API Key，请在客户端设置 `APIKey` 和它所属的 `APIKeyTeamID`。客户端同时显式配置 RAM 凭据和 Team Key 时，快照管理使用 RAM。可在单次配置中显式选择已有的 Key，或选择 RAM 凭据。

| 要做什么 | 需要的凭据与范围 |
| --- | --- |
| 查询模板别名、通过 `Template.Build` 或 `Template.BuildInBackground` 构建模板、读取或修改构建标签、查询构建日志及状态 | 当前 Team 的 API Key。用 RAM 寻找已有 Key 时需上文的 Key 查询权限。 |
| 列举物理模板 `Template.ListAvailable`、卷清单 `Volume.ListAvailable` | 绑定当前 Team 的 Key。也可用 RAM 查找该 Team 的有效 Key，所需权限见上方最小策略 |
| 从运行实例创建快照 `Snapshot.Create`、按来源或名称列举 `Snapshot.List`、删除快照 `Snapshot.Delete` | 绑定当前 Team 的 Key，或有相应快照权限的 RAM 身份 |
| 带资源标签创建快照、按标签筛选快照、查询快照完整详情 `Snapshot.GetInfo` | RAM，所需快照 Action 及资源范围见上表 |
| 按标签列模板与卷、管理多规格模板 `Template.List`、查看卷配置 `Volume.List` | RAM，所需模板或卷 Action 及范围见上表 |

创建、查询详情、更新、暂停、重连、释放实例，以及分配 TCP 端点和追加挂载都使用所属 Team 的 API Key。按模板 ID 启动并省略规格时，无须读取模板。指定规格时还需[模板读取权限](template.md#ram-权限)。

[查询实例列表](sandbox.md#sandboxlist)时，根据筛选条件准备凭据。

| `Sandbox.List` 的筛选条件 | 所需凭据 |
| --- | --- |
| 省略模板条件和 `ResourceTags`，如只指定实例状态 | Team Key |
| 省略 `Metadata`，显式传入空的 `ResourceTags` | RAM 签名查询实例，向区域 POP 提交 `[]` |
| 未指定模板，传入 `Metadata`（含空映射）和空的 `ResourceTags` | Team Key 查询实例，空标签列表不随请求发送 |
| 普通模板 ID、模板名称或非空资源标签，且没有非空的 `Metadata` | RAM 签名查询实例。只指定非空模板 ID 时还需读取模板详情 |
| 同时指定模板 ID 和云模板名 | RAM 签名查询实例，直接按两个条件查询，无需读取模板 |
| 多规格模板的任一成员 ID 或公开名 | RAM 核对模板成员并读取区域实例列表 |
| 非空 `Metadata` | Team Key 读取实例列表。不能与模板 ID、模板名或非空资源标签同时筛选 |

### 设置已有 Key 并做只读检查

在极速版控制台的 **API Keys** 页面选择目标 Team，使用创建时保存的完整 Key 明文，或向 Team 管理员索取。`APIKeyID` 和显示掩码都不是可用的 Key 明文。没有 Key 时，由有授权的人显式创建并安全保存；SDK 不会因为找不到 Key 而自动创建。[官方 API Key 使用说明](https://help.aliyun.com/zh/agent-sandbox/getting-started/create-api-key)

```bash
export SANDBOX_ENDPOINT='sandbox.cn-hangzhou.aliyuncs.com'
export SANDBOX_TEAM_ID='替换为该 Key 所属的 Team ID'
read -r -s -p 'Team API Key: ' SANDBOX_API_KEY
printf '\n'
export SANDBOX_API_KEY
```

将以下完整程序保存为 `check_key.go`，在安装 SDK 的 Go 模块中运行 `go run check_key.go`。它仅查询当前 Team 的实例列表首页，没有模板或资源标签筛选，因此不需要 RAM 模板读取权限。列表为空也可以证明此次 Key 请求被受理。

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func main() {
    team, key := os.Getenv("SANDBOX_TEAM_ID"), os.Getenv("SANDBOX_API_KEY")
    if team == "" || key == "" { log.Fatal("set SANDBOX_TEAM_ID and SANDBOX_API_KEY") }
    client, err := sandbox.NewClient(sandbox.Config{
        Endpoint: os.Getenv("SANDBOX_ENDPOINT"),
        APIKey: key, APIKeyTeamID: team,
    })
    if err != nil { log.Fatal(err) }
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    page, err := client.Sandbox.List(ctx, sandbox.ListSandboxesRequest{TeamID: team})
    if err != nil { log.Fatal(err) }
    fmt.Println("request", page.ResponseMetadata.RequestID, "instances on this page", len(page.Sandboxes))
}
```

仅有 AK/SK 或 STS 凭据时，也可以验证自动查找。配置好 [RAM 凭据](#配置-ram-凭据)和[只读权限](#按方法授予权限)后，在上例中将 `func main()` 内从读取 `team, key` 到创建客户端的代码换成以下三行。保留后面的错误处理和实例查询。

```go
team := os.Getenv("SANDBOX_TEAM_ID")
if team == "" { log.Fatal("set SANDBOX_TEAM_ID") }
client, err := sandbox.NewClient(sandbox.Config{Endpoint: os.Getenv("SANDBOX_ENDPOINT")})
```

### 同时使用 RAM 和 Team Key

已按前文设置 RAM 凭据环境变量时，继续把 `APIKey` 和 `APIKeyTeamID` 传入同一个客户端即可。POP 模板管理使用 RAM 签名，实例操作使用显式 Key。若不提供 `APIKey`，才会进入下面的已有 Key 查找流程。团队、配额、监控和 API Key 管理按各自的 RAM Action 授权。显式 Key 无效时，不会静默换另一把 Key 重试。

只配置 RAM 凭据时，SDK 按需使用 `sandbox:ListApiKeys` 权限查找目标 Team 已启用且未过期的 Key，并按顺序使用 `sandbox:DescribeApiKey` 权限读取首个可获取完整明文的 Key。没有有效且可读明文的 Key 时返回 `*sandbox.TeamKeyError`；需要固定使用特定 Key 或详情只返回掩码时，请显式配置 `APIKey` 和 `APIKeyTeamID`。

自动查找只读，不会创建、重置或缓存 Key。需要新 Key 时，请联系 Team 管理员或在[控制台创建并保存 Key](https://help.aliyun.com/zh/agent-sandbox/getting-started/create-api-key)。

传真实模板 ID 并省略 `CPU`、`MemorySize` 时，直接使用所属 Team 的 API Key 启动该档，无须读取模板。按 ID 选规格需要 `sandbox:GetTemplate`。如果要从其他档找到默认档，或从默认档找到另一档，还需 `sandbox:ListTemplates`。只按名称启动且省略规格时，常规调用先直接将 `templateName` 提交给实例服务，仅在实例服务返回 HTTP 404 时通过 `sandbox:ListTemplates` 查找受管多规格默认档（携带 `IdempotencyKey` 且配置了可用 RAM 凭据时前置单次查找）。按名称选择 CPU 和内存时需要 `sandbox:ListTemplates`，列表缺少目标规格时还需 `sandbox:GetTemplate`。[多规格模板与权限](template.md#用同一个模板启动不同规格的实例)

配置私网 TCP 访问时，需要先开通相应服务，Team Key 还需要 `sandbox.runtime.vpc.configure` 权限。给端口分配地址还需要 `sandbox-endpoint:allocate` 权限。[四层端点](sandbox.md#sandboxallocatel4endpoint)

实例内的命令、文件和 PTY 使用创建或重连回执中的实例令牌。通过受保护的业务端口发送 HTTP 请求时使用 `sb.TrafficAccessToken()`，请求头为 `e2b-traffic-access-token`。请将返回的令牌保存在需要访问实例的一方。

## 按错误定位配置问题

| 现象 | 检查顺序 |
| --- | --- |
| 本地找不到 RAM 凭据 | 检查启动进程是否继承了凭据环境变量，或是否传入 `Credential`。`.env` 文件不会被自动读取 |
| POP 请求返回 403 | 保留错误中的请求 ID，核对当前 RAM 用户/角色、地域以及失败操作对应的 Action 和资源范围。Team Key 不会补足 RAM 权限 |
| STS 认证失败或过期 | 确认 AK、SK、Security Token 属于同一组且未到期；更新凭据来源后重新构造客户端 |
| `*sandbox.TeamKeyError` | 确认 Team ID，已有 Key 是否有效且详情可读明文；需要固定 Key 或详情只有掩码时显式配置指定 Key |
| 网关返回 401/403 | 检查 Key 明文、Team 绑定、有效状态、过期时间及 IP/VPC 限制。不要填 APIKey ID、掩码或 RAM AccessKey ID |
| 能创建实例但命令/文件访问失败 | 保留实例 ID，检查客户端到实例数据地址的网络、代理与证书。重连已有实例取得新句柄，不必再创建 |

从 `*sandbox.APIError` 读取 `StatusCode`、`Code`、`RequestID`；本地配置错误可能没有服务请求 ID。[错误及请求 ID](control.md#读取请求-id-和公共响应信息)

## 配置多规格模板

创建普通模板时，填写 `TeamID` 和非空名称，并为 CPU 核数和内存容量（MB）分别指定正整数，即可按规格清单创建模板。默认规格含小数核时只提交一个模板。多规格清单中的附加档可以填写小数核，可用规格由服务决定。[多规格模板用法和 RAM 权限](template.md#用同一个模板启动不同规格的实例)

## 连接实例

将标准公网地域 POP 地址填入 `Endpoint` 或 `APIURL`，SDK 会自动选用同地域的 Team Key 网关。自定义网关地址单独填入 `SandboxEndpoint`，不要将网关地址填入 POP 地址字段。杭州的标准网关地址为 `https://api.cn-hangzhou.e2b.fc.aliyuncs.com`。

通过标准公网地域地址创建或连接实例后，可直接使用 `sb.Commands`、`sb.Files` 和 `sb.PTY`。访问实例内受保护的 Web 服务时，把 `sb.TrafficAccessToken()` 放到请求头 `e2b-traffic-access-token` 中。

对已有实例调用 `client.Sandbox.Connect` 后，从返回的实例重新获取 `Commands`、`Files` 或 `PTY`。之前保存的子对象仍使用旧连接。也可以用已有的 `sb.Result` 和 `DataConnection.Version` [手动指定实例地址](data.md#手动指定实例地址)。只需在本地生成文件签名链接时，指定 `DirectURL` 即可，无需填写 `URL`。

更新实例的 `Network` 会替换整组网络规则，请同时传入需要保留的配置。[Sandbox 参数与返回](sandbox.md#sandbox)

## 通过 PrivateLink 从 VPC 访问实例

从运行 Go 程序的专有网络（VPC）接入沙箱所在地域。实例管控入口负责创建、查询、连接和释放，数据入口负责命令、文件和应用端口。以下以杭州为例。其他地域请替换 `cn-hangzhou`，并在控制台核对可用地域和可用区。

1. **实例管控。** 在客户端 VPC 中为 `com.aliyuncs.privatelink.cn-hangzhou.sandbox` 创建接口终端节点。
2. **实例数据。** 同地域默认可以通过平台提供的 `100.x.x.x` 内网地址访问。需要通过 PrivateLink 访问数据入口时，为 `com.aliyuncs.privatelink.cn-hangzhou.sandbox.data` 另建接口终端节点。跨地域接入时，开启跨地域端点，在客户端 VPC 为沙箱所在地域的两项服务分别创建节点。
3. **DNS 和安全组。** 为已配置的终端节点启用自定义服务域名，允许客户端向节点发起 TCP 443 并允许节点安全组接收该来源。使用下例中的沙箱服务域名建立 HTTPS 连接，终端节点生成的 `*.privatelink.aliyuncs.com` 域名与沙箱服务 TLS 证书不匹配。[阿里云私网接入指南](https://help.aliyun.com/zh/agent-sandbox/access-the-sandbox-instance-through-the-private-network)

需要限制实例的公网入站时，在模板上绑定入站 VPC，再从该模板创建实例。需要限制某个 Team Key 的管控访问时，也给该 Key 绑定来源 VPC。[按绑定的 VPC 限制访问](https://help.aliyun.com/zh/agent-sandbox/restrict-sandbox-access-to-bound-vpcs)

<a id="用-go-连接已有实例"></a>

### 用 SDK 创建或连接

[安装 SDK](../README.md#从源码安装)，在运行程序的 VPC 内设置沙箱所在地域的 `SANDBOX_TEAM_ID` 和已有的 `SANDBOX_API_KEY`。按模板 ID 创建或按实例 ID 连接都可以直接使用该 Team 的 Key，Key 须允许来自此 VPC 的请求。[获取 Team ID 和 Key](#配置-team-api-key)

- **连接已有实例。** 将 `SANDBOX_ID` 设为可从该 VPC 访问的运行中实例 ID，清除 `SANDBOX_TEMPLATE_ID`。程序运行一条测试命令，预期输出 `private-link-ready`，保留已有实例。
- **新建测试实例。** 将 `SANDBOX_TEMPLATE_ID` 设为该 Team 下已就绪模板的 ID，清除 `SANDBOX_ID`。程序先打印本次任务标识，收到回执后打印实例 ID，写入并读回 `private-link-ready`，最后释放本次创建的实例。

将下列代码保存为 `main.go`，在客户端 VPC 内运行 `go run .`。`Endpoint` 用于模板等 RAM 管理 API，`SandboxEndpoint` 用于实例管控。示例用 `WithOptions` 为该客户端关闭环境代理，使实例管控、命令和文件请求直连。

```go
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if err := checkPrivateLink(ctx); err != nil {
		log.Fatal(err)
	}
}

func checkPrivateLink(ctx context.Context) (err error) {
	teamID := os.Getenv("SANDBOX_TEAM_ID")
	key := os.Getenv("SANDBOX_API_KEY")
	sandboxID := os.Getenv("SANDBOX_ID")
	templateID := os.Getenv("SANDBOX_TEMPLATE_ID")
	if teamID == "" || key == "" {
		return errors.New("set SANDBOX_TEAM_ID and SANDBOX_API_KEY")
	}
	if (sandboxID == "") == (templateID == "") {
		return errors.New("set exactly one of SANDBOX_ID and SANDBOX_TEMPLATE_ID")
	}
	client, err := sandbox.NewClient(sandbox.Config{
		Endpoint:        "sandbox-vpc.cn-hangzhou.aliyuncs.com",
		SandboxEndpoint: "https://api.cn-hangzhou-vpc.sandbox.aliyuncs.com",
		APIKey:          key,
		APIKeyTeamID:    teamID,
		RequestTimeout:  sandbox.Ptr(15 * time.Second),
	})
	if err != nil {
		return err
	}
	client, err = client.WithOptions(sandbox.CallOptions{Proxy: sandbox.Ptr("")})
	if err != nil {
		return err
	}
	if sandboxID != "" {
		sb, err := client.Sandbox.Connect(ctx, sandbox.ConnectSandboxRequest{
			TeamID: teamID, SandboxID: sandboxID,
		})
		if err != nil {
			return err
		}
		result, err := sb.Commands.Run(ctx, "printf 'private-link-ready\n'", nil)
		if err != nil {
			return err
		}
		fmt.Print(result.Stdout)
		return nil
	}
	taskID := rand.Text()
	fmt.Println("task_id:", taskID)
	sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
		TeamID:     teamID,
		TemplateID: sandbox.Ptr(templateID),
		Timeout:    sandbox.Ptr(int32(120)),
		Metadata:   map[string]string{"task_id": taskID},
	})
	if err != nil {
		return err
	}
	fmt.Println(sb.SandboxID)
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, releaseErr := sb.Kill(cleanup); releaseErr != nil {
			err = errors.Join(err, fmt.Errorf("release sandbox %s: %w", sb.SandboxID, releaseErr))
		}
	}()
	const path = "/tmp/private-link-check.txt"
	const want = "private-link-ready"
	if _, err := sb.Files.Write(ctx, path, want, nil); err != nil {
		return err
	}
	result, err := sb.Files.Read(ctx, path, nil)
	if err != nil {
		return err
	}
	if result.Text != want {
		return errors.New("sandbox file content differs from what was written")
	}
	fmt.Println(result.Text)
	return nil
}
```

若创建回执丢失，保留程序打印的任务标识，按[查找实例](sandbox.md#创建超时或断连后查找实例)核对创建结果。若程序报告释放失败，使用打印的实例 ID [查询并释放](sandbox.md#sandboxkill)。

选择官方私网网关时，同地域的官方公网回执也可用于生成私网的 envd、文件直连和业务端口地址。`sb.SandboxDomain()` 保留服务回执原值。通过 `sb.EnvdAPIURL()`、`sb.EnvdDirectURL()` 和 `sb.GetHost(port)` 查看生效地址。若回执域名无法核对，检查地域和服务配置，或显式提供可信的 [实例数据地址](data.md#手动指定实例地址)。实例私网请求失败时返回原错误。

在同一台客户端排错时，先检查管控域名是否解析到终端节点，以及 Team Key 的归属、地域和来源 VPC。实例创建或连接成功后，再检查数据域名是否解析到预期内网地址，并用实际命令或文件操作核对。`Config.Proxy` 留空时使用默认代理行为。若客户端沿用环境代理，也可在启动 Go 程序前将实际使用的私网主机加入 `NO_PROXY`。例如，添加 `sandbox-vpc.cn-hangzhou.aliyuncs.com,.cn-hangzhou-vpc.sandbox.aliyuncs.com` 可让杭州的私网管控和数据域名绕过环境代理。

访问受保护的业务端口时，用 `sb.GetHost(port)` 得到地址，并通过 HTTP 头 `e2b-traffic-access-token` 发送 `sb.TrafficAccessToken()`。发起业务请求的 HTTP 客户端也应直连私网域名。受保护实例的[文件签名链接](sandbox.md#downloadurl)仍需实例令牌，日志中请避免保留令牌或已签名的链接。仅用于测试的终端节点确认无其他客户端依赖后可删除，避免继续计费。

### 公网管控配合私网实例数据

客户端运行在模板绑定的 VPC 中，且 Team Key 允许通过公网入口访问时，可以单独选择私网数据地址。用公网 POP `sandbox.cn-hangzhou.aliyuncs.com` 初始化客户端，取得实例句柄后按以下方式给 envd 请求和文件直连使用同一个私网地址。把 `region` 设为实例所在地域。如果公网管控仍需通过环境代理，在启动 Go 程序前把私网数据域名后缀加入 `NO_PROXY`，可同时保留公网管控的代理设置。

```go
region := "cn-hangzhou"
domain := region + "-vpc.sandbox.aliyuncs.com"
dataURL := fmt.Sprintf("https://49983-%s.%s", sb.SandboxID, domain)
privateSB, err := sb.WithOptions(sandbox.CallOptions{SandboxURL: sandbox.Ptr(dataURL)})
if err != nil {
    return err
}
result, err := privateSB.Commands.Run(ctx, "printf 'private-link-ready\n'", nil)
if err != nil {
    return err
}
fmt.Print(result.Stdout)
```

也可以在连接已有实例时，将上述该实例的官方 HTTPS 49983 地址填入 `DataConnection.URL`。匹配这一路由时，SDK 会将自动生成的同地域公网文件直连地址换到私网。单独设置的 `DataConnection.DirectURL` 继续生效。

`privateSB.GetHost(port)` 和 `privateSB.GetMCPURL()` 仍按网关及原回执生成，回执为公网域名时两者仍返回公网地址。以同一实例的私网地址访问应用和 MCP 时，可分别使用 `fmt.Sprintf("https://8080-%s.%s", sb.SandboxID, domain)` 和 `fmt.Sprintf("https://50005-%s.%s/mcp", sb.SandboxID, domain)`，其中 `8080` 按实际应用端口替换。公网网关若返回同地域官方私网域名，SDK 可直接使用该回执生成私网地址。若希望 SDK 自动将同地域的公网域名回执映射到私网地址，按上一节配置 PrivateLink 管控入口。

## 使用出口 VPC

要让实例访问私网资源，在 `EgressVPCConfig` 中填写同地域的 VPC、交换机和安全组 ID。

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, TemplateID: sandbox.Ptr(templateID),
    EgressVPCConfig: &sandbox.VPCConfig{
        VPCID: sandbox.Ptr(vpcID), VSwitchIDs: []string{vSwitchID},
        SecurityGroupID: sandbox.Ptr(securityGroupID),
    },
    Network: &sandbox.SandboxNetworkCreate{AllowPublicTraffic: sandbox.Ptr(false)},
})
if err != nil { return err }
defer sb.Kill(context.Background())
```

实例访问私网资源时仍需目标服务和 VPC 网络规则允许该连接。从 VPC 内连接沙箱的 TCP 服务时，另需在创建时指定 `IngressVPCConfig` 并申请端口。

## 快照资源标签

在 `Snapshot.Create` 中传入 `ResourceTags` 可为新快照附上资源标签。独立的资源组和标签管理请使用[资源管理 API](https://api.aliyun.com/product/ResourceManager) 和[标签 API](https://api.aliyun.com/product/Tag)。
