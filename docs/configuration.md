# 访问阿里云 Agent Sandbox 极速版

在 `Endpoint` 或 `APIURL` 填写资源所在地域的 POP 地址，例如 `sandbox.cn-hangzhou.aliyuncs.com`。同一个客户端可以供多个 goroutine 使用。

| 配置 | 类型 | 用途 |
| --- | --- | --- |
| `Endpoint`、`APIURL` | `string` | POP 管理地址。任选一个，同时提供时须指向同一协议、主机和端口。 |
| `APIClient` | `*APIClient` | 可选。仅用于与其同源的 POP 或 Team 网关请求。未指定 `SandboxURL` 时会继承该客户端显式配置的实例地址。[自定义 HTTP 客户端](client-options.md#自定义-http-客户端) |
| `Credential` | `CredentialProvider` | RAM 凭据提供者。省略时使用阿里云 Go SDK 的默认凭据链，包括环境中的访问密钥、STS 或实例角色。 |
| `APIKey`、`APIKeyTeamID` | `string` | 成对填写已有 Team API Key 的明文和它所属的 Team ID。 |
| `CreateAPIKeyIfMissing` | `bool` | 默认 `false`。显式启用后，若目标 Team 缺少有效 Key，客户端可创建一把长期 Key。需要该 Team 的建 Key 权限。 |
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

SDK 已依赖阿里云的 `credentials-go` 模块。使用默认凭据链时，应用只需导入 Sandbox SDK。自行构造 `cred` 时按下例导入 `credentials`，无需单独执行 `go get`。在项目中运行 `go mod tidy` 可同步直接依赖。

应用已从密钥管理服务取得 RAM 用户的 AccessKey ID（`ak`）和 AccessKey Secret（`sk`）时，可直接构造 `cred` 传给 `Credential`，无需设置凭据环境变量。请勿把密钥写入源码或日志。

```go
package app

import (
    "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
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

使用 STS 临时凭据时，将函数参数改为 `ak, sk, token string`，传入同一次签发的三个值。将 `credentials.Config` 中的类型改为 `Type: sandbox.Ptr("sts")` 并加上 `SecurityToken: &token`。直接传入的临时凭据到期前需更新。

省略 `Credential` 时，SDK 使用阿里云默认凭据链。已绑定 RAM 角色的 ECS 实例可使用实例角色。若通过环境变量提供凭据，设置 `ALIBABA_CLOUD_ACCESS_KEY_ID` 和 `ALIBABA_CLOUD_ACCESS_KEY_SECRET`，使用 STS 时还要设置 `ALIBABA_CLOUD_SECURITY_TOKEN`。[阿里云 Go 凭据配置](https://help.aliyun.com/zh/sdk/developer-reference/v2-manage-go-access-credentials)

## 按方法授予权限

下面的最小策略仅允许查找和读取已有的 Team API Key。SDK 按调用中指定的 Team ID 查找。两个 Action 的授权资源均为 `*`，该策略的授权范围不限于单个 Team。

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
| `CustomDomain.List` | `sandbox:ListCustomDomains` | `*` |
| `CustomDomain.Create` | `sandbox:CreateCustomDomain` | `*` |
| `CustomDomain.GetInfo` | `sandbox:GetCustomDomain` | `*` |
| `CustomDomain.Update` | `sandbox:UpdateCustomDomain` | `*` |
| `CustomDomain.Delete` | `sandbox:DeleteCustomDomain` | `*` |
| `ResourceGroup.Change` | `sandbox:ChangeResourceGroup` | `acs:sandbox:{regionId}:{accountId}:teams/{TeamID}` |
| `Metrics.GetInfo` | `sandbox:GetMetricData` | `*` |
| `ResourceUsage.GetInfo` | `sandbox:GetResourceUsage` | `*` |
| `APIKey.Create` | `sandbox:CreateApiKey` | `*` |
| `APIKey.Delete` | `sandbox:DeleteApiKey`。提供 `TeamID` 时还需 `sandbox:DescribeApiKey` | `*` |
| `APIKey.GetInfo` | `sandbox:DescribeApiKey` | `*` |
| `APIKey.List` | `sandbox:ListApiKeys` | `*` |
| `APIKey.Reset` | `sandbox:ResetApiKey`。提供 `TeamID` 时还需 `sandbox:DescribeApiKey` | `*` |
| `APIKey.Update` | `sandbox:UpdateApiKey`。提供 `TeamID` 时还需 `sandbox:DescribeApiKey` | `*` |
| `Quota.Delete` | `sandbox:DeleteQuota` | `*` |
| `Quota.GetInfo` | `sandbox:DescribeQuota` | `*` |
| `Quota.List` | `sandbox:ListQuota` | `*` |
| `Quota.Update` | `sandbox:UpdateQuota` | `*` |
| `Sandbox.List` 按模板名称、模板 ID 或资源标签查询 | 使用地域 POP 的实例列表读取权限。官方控制台权限表列为 `sandbox:ListSandboxesInner` | 官方控制台列出的 Team 范围为 `acs:sandbox:<region>:<account-id>:teams/<team-id>/templates/*/*` |
| `Sandbox.List` 单独按非空模板 ID 识别模板 | `sandbox:GetTemplate`。多规格模板有两档及以上时还需 `sandbox:ListTemplates` | `*` |
| `Sandbox.List` 按公开名查找多规格模板成员 | `sandbox:ListTemplates`、`sandbox:GetTemplate` | `*` |
| `Snapshot.Create` | `sandbox:CreateSnapshot` | `*` |
| `Snapshot.Delete` | `sandbox:DeleteSnapshot` | `*` |
| `Snapshot.GetInfo` | `sandbox:GetSnapshot` | `*` |
| `Snapshot.List` | `sandbox:ListSnapshots` | `*` |
| `Team.Create` | `sandbox:CreateTeam` | `*` |
| `Team.Delete` | `sandbox:DeleteTeam` | `*` |
| `Team.GetInfo` | `sandbox:GetTeam` | `*` |
| `Team.List` | `sandbox:ListTeams` | `acs:sandbox:{#regionId}:{#accountId}:teams/*` |
| `Team.Update` | `sandbox:UpdateTeam` | `*` |
| `Template.Create` | `sandbox:CreateTemplate` | `*` |
| `Template.Delete` | 默认模式需要 `sandbox:GetTemplate` 和 `sandbox:DeleteTemplate`。指定 `PhysicalOnly: true` 只需 `sandbox:DeleteTemplate` | `*` |
| `Template.GetInfo` | `sandbox:GetTemplate` | `*` |
| `Template.List` | `sandbox:ListTemplates` | `*` |
| `Template.Update` | 默认模式需要 `sandbox:GetTemplate` 和 `sandbox:UpdateTemplate`。指定 `PhysicalOnly: true` 只需 `sandbox:UpdateTemplate` | `*` |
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
| 查询模板别名、提交模板配方构建、读取或修改构建标签、查询构建日志及状态 | 当前 Team 的 API Key。用 RAM 寻找已有 Key 时需上文的 Key 查询权限。 |
| 列举物理模板 `Template.ListAvailable`、卷清单 `Volume.ListAvailable` | 绑定当前 Team 的 Key。也可用 RAM 查找该 Team 的唯一有效 Key，所需权限见上方最小策略 |
| 从运行实例创建快照 `Snapshot.Create`、按来源或名称列举 `Snapshot.List`、删除快照 `Snapshot.Delete` | 绑定当前 Team 的 Key，或有相应快照权限的 RAM 身份 |
| 带资源标签创建快照、按标签筛选快照、查询快照完整详情 `Snapshot.GetInfo` | RAM，所需快照 Action 及资源范围见上表 |
| 按标签列模板与卷、管理多规格模板 `Template.List`、查看卷配置 `Volume.List` | RAM，所需模板或卷 Action 及范围见上表 |
| 调用 Team、Quota、API Key 管理、域名或资源组方法 | 有相应 Action 权限的 RAM 用户或角色，见上表 |

创建、查询详情、更新、暂停、重连、释放实例，以及分配 TCP 端点和追加挂载都使用所属 Team 的 API Key。按模板 ID 启动并省略规格时，无须读取模板。指定规格时还需[模板读取权限](template.md#ram-权限)。

[查询实例列表](sandbox.md#sandboxlist)时，根据筛选条件准备凭据。

| `Sandbox.List` 的筛选条件 | 所需凭据 |
| --- | --- |
| 省略模板条件和 `ResourceTags`，如只指定实例状态 | Team Key |
| 省略 `Metadata`，显式传入空的 `ResourceTags` | RAM 签名查询实例，向区域 POP 提交 `[]` |
| 普通模板 ID、模板名称或非空资源标签，且没有非空的 `Metadata` | RAM 签名查询实例。只指定非空模板 ID 时还需读取模板详情 |
| 同时指定模板 ID 和云模板名 | RAM 签名查询实例，直接按两个条件查询，无需读取模板 |
| 多规格模板的任一成员 ID 或公开名 | RAM 核对模板成员并读取区域实例列表 |
| 非空 `Metadata` | Team Key 读取实例列表。不能与模板 ID、模板名或非空资源标签同时筛选 |

将已有 Key 的明文和所属 Team ID 一起传给客户端。Team ID 可向管理员索取或通过 [Team 列表](team.md#查询云资源)取得。Key 由 Team 管理员提供，也可使用创建时安全保存的值。

```go
client, err := sandbox.NewClient(sandbox.Config{
    Endpoint: "sandbox.cn-hangzhou.aliyuncs.com",
    APIKey: os.Getenv("SANDBOX_API_KEY"), APIKeyTeamID: os.Getenv("SANDBOX_TEAM_ID"),
})
```

只配置 RAM 凭据时，SDK 按需使用 `sandbox:ListApiKeys` 权限查找目标 Team 已启用且未过期的 Key。若只有一把，SDK 再使用 `sandbox:DescribeApiKey` 权限获取当前明文。没有有效 Key 时默认报错。若有多把有效 Key，或详情只返回掩码，请显式配置要使用的 Key 明文和 Team ID。

若希望在没有有效 Key 时自动创建长期 Key，请设置 `CreateAPIKeyIfMissing: true` 并授予 `sandbox:CreateApiKey` 权限。此选项与显式 Key 互斥。创建回执中的明文只用于本次调用。SDK 不缓存自动获取的 Key ID 或明文，之后仍需上述两项查询权限。

同一客户端对同一 Team 最多发送一次自动创建请求。若创建结果不明，请先在控制台核对。多个进程共用一个 Team 时，可以预先配置同一把 Key，避免重复创建。

更新、重置或删除 Key 时，只提供 `APIKeyID` 即可直接调用相应写操作。另传 `TeamID` 时，SDK 先调用 `DescribeApiKey` 核对归属，核对成功后再提交写请求。删除前先用 `client.APIKey.Update` 将状态改为 `inactive`，再调用 `client.APIKey.Delete`。直接删除活动 Key 会收到 `InvalidApiKeyStatus`。[Key 的调用与返回](api-key.md#apikey)

传真实模板 ID 并省略 `CPU`、`MemorySize` 时，直接使用所属 Team 的 API Key 启动该档，无须读取模板。按 ID 选规格需要 `sandbox:GetTemplate`。如果要从其他档找到默认档，或从默认档找到另一档，还需 `sandbox:ListTemplates`。只按名称启动时，若没有模板读取权限，SDK 将该名称交给实例服务解析。按受管名称选择 CPU 和内存时需要 `sandbox:ListTemplates`，列表缺少目标规格时还需 `sandbox:GetTemplate`。[多规格模板与权限](template.md#用同一个模板启动不同规格的实例)

配置私网 TCP 访问时，需要先开通相应服务，Team Key 还需要 `sandbox.runtime.vpc.configure` 权限。给端口分配地址还需要 `sandbox-endpoint:allocate` 权限。[四层端点](sandbox.md#sandboxallocatel4endpoint)

实例内的命令、文件和 PTY 使用创建或重连回执中的实例令牌。通过受保护的业务端口发送 HTTP 请求时使用 `sb.TrafficAccessToken()`，请求头为 `e2b-traffic-access-token`。请将返回的令牌保存在需要访问实例的一方。

## 配置多规格模板

创建普通模板时，填写 `TeamID` 和非空名称，并为 CPU 核数和内存容量（MB）分别指定正整数，即可按规格清单创建模板。默认规格含小数核时只提交一个模板。多规格清单中的附加档可以填写小数核，可用规格由服务决定。[多规格模板用法和 RAM 权限](template.md#用同一个模板启动不同规格的实例)

## 连接实例

使用 [VPC 接入点](https://help.aliyun.com/zh/agent-sandbox/api-sandbox-2026-08-20-endpoint) 时，POP 地址只配置管理请求。需要 Team Key 的操作请另设 `SandboxEndpoint`。指定官方私网网关时，请选择同地域的 POP 地址。若回执仅提供公网域名，SDK 保留实例回执，不自动连接该公网地址。如需私网访问实例，请单独核对[私网连接和实例地址](https://help.aliyun.com/zh/agent-sandbox/access-the-sandbox-instance-through-the-private-network)。

将标准公网地域 POP 地址填入 `Endpoint` 或 `APIURL`，SDK 会自动选用同地域的 Team Key 网关。自定义网关地址单独填入 `SandboxEndpoint`，不要将网关地址填入 POP 地址字段。杭州的标准网关地址为 `https://api.cn-hangzhou.e2b.fc.aliyuncs.com`。

通过标准公网地域地址创建或连接实例后，可直接使用 `sb.Commands`、`sb.Files` 和 `sb.PTY`。访问实例内受保护的 Web 服务时，把 `sb.TrafficAccessToken()` 放到请求头 `e2b-traffic-access-token` 中。

对已有实例调用 `client.Sandbox.Connect` 后，从返回的实例重新获取 `Commands`、`Files` 或 `PTY`。之前保存的子对象仍使用旧连接。也可以用已有的 `sb.Result` 和 `DataConnection.Version` [手动指定实例地址](data.md#手动指定实例地址)。只需在本地生成文件签名链接时，指定 `DirectURL` 即可，无需填写 `URL`。

更新实例的 `Network` 会替换整组网络规则，请同时传入需要保留的配置。[Sandbox 参数与返回](sandbox.md#sandbox)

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

## 原生 POP 操作

自定义域名、移动团队资源组、查询监控和资源用量可通过本 SDK 调用。独立的资源组管理和资源标签管理使用相应产品的 API。[资源管理 API](https://api.aliyun.com/product/ResourceManager) · [标签 API](https://api.aliyun.com/product/Tag)

SDK 也支持资源自身的相关字段。`Team.List` 传 `ResourceGroupID` 按资源组筛选团队，`Snapshot.Create` 传 `ResourceTags` 为新快照附上标签，`Quota.GetInfo` 返回该 Team 的配额和服务提供的当前用量。
