# 客户端配置与权限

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

使用 [VPC 接入点](https://help.aliyun.com/zh/agent-sandbox/api-sandbox-2026-08-20-endpoint) 时，POP 地址只配置管理请求。如需私网访问实例，请单独核对[私网连接和实例地址](https://help.aliyun.com/zh/agent-sandbox/access-the-sandbox-instance-through-the-private-network)。

创建客户端时，`Endpoint` 和 `APIURL` 都表示地域 POP 地址，任选一个即可。请勿填写 Team Key 网关地址。Sandbox 管控操作直接使用 RAM 签名，无需查找 Team API Key。[实例指标 `GetMetrics`](data-examples.md#sbgetmetrics) 单独使用所属 Team 的 API Key，可在调用时传 `GetMetricsOptions.APIParams.APIKey` 或为对应地址设置 `E2B_API_KEY`。

| 配置 | 类型 | 用途 |
| --- | --- | --- |
| `Endpoint`、`APIURL` | `string`，至少填一项 | 资源所在地域的 POP 地址。同时提供时须指向同一协议、主机和端口。 |
| `Credential` | `CredentialProvider`，选填 | 阿里云 RAM 凭据提供者。省略时使用官方 Go SDK 默认凭据链。 |
| `RequestTimeout` | `*time.Duration` | 控制和实例请求的默认期限。指向 0 关闭设置的期限。可用 `sandbox.WithRequestTimeout(ctx, d)` 逐次覆盖。 |
| `APIHeaders` | `http.Header` | 附加控制请求头，实例 HTTP 使用其中的 User-Agent。 |
| `Proxy` | `string` | 控制和实例请求的 HTTP 或 SOCKS5 代理 URL。 |
| `Logger` | `*slog.Logger` | 接收请求日志。 |
| `Retries` | `int` | 同一实例限流重连的重试次数，默认 0。 |
| `HTTPClient` | `*http.Client`，选填 | 配置代理、CA 或传输。自定义 Transport 决定建连和响应头期限。 |

## 按方法授予权限

以下策略仅允许列出指定账号和地域的 Team。将尖括号中的占位符换成实际值。

```json
{
  "Version": "1",
  "Statement": [{
    "Effect": "Allow",
    "Action": "sandbox:ListTeams",
    "Resource": "acs:sandbox:<region>:<account-id>:teams/*"
  }]
}
```

请管理员在 RAM 控制台的“权限管理 → 权限策略”中[创建自定义策略](https://help.aliyun.com/zh/ram/create-a-custom-policy)，用脚本编辑模式填入 JSON。再到“权限管理 → 授权”，选择应用实际使用的 RAM 用户或角色，[授予该策略](https://help.aliyun.com/zh/ram/user-guide/grant-permissions-to-a-ram-role)。

表中的 `teams/…` 之前均为 `acs:sandbox:<region>:<account-id>:`。花括号表示实际资源 ID。`APIKey` 资源的 create、reset 和 delete 等权限只授予管理凭据的身份。实例内的 Commands、Files 和 PTY 使用对应实例的访问令牌。

| Go 方法 | RAM Action | 资源范围 |
| --- | --- | --- |
| `CustomDomain.List` | `sandbox:ListCustomDomains` | `*` |
| `CustomDomain.Create` | `sandbox:CreateCustomDomain` | `*` |
| `CustomDomain.GetInfo` | `sandbox:GetCustomDomain` | `*` |
| `CustomDomain.Update` | `sandbox:UpdateCustomDomain` | `*` |
| `CustomDomain.Delete` | `sandbox:DeleteCustomDomain` | `*` |
| `ResourceGroup.Change` | `sandbox:ChangeResourceGroup` | `acs:sandbox:{regionId}:{accountId}:teams/{TeamID}` |
| `Metrics.GetInfo` | `sandbox:GetMetricData` | `*` |
| `ResourceUsage.GetInfo` | `sandbox:GetResourceUsage` | `*` |
| `APIKey.Create` | `sandbox:CreateApiKey` | `teams/{teamId}/apikeys/*` |
| `APIKey.Delete` | `sandbox:DeleteApiKey` | `teams/{teamId}/apikeys/*` |
| `APIKey.GetInfo` | `sandbox:DescribeApiKey` | `teams/{teamId}/apikeys/*` |
| `APIKey.List` | `sandbox:ListApiKeys` | `teams/{teamId}/apikeys/*` |
| `APIKey.Reset` | `sandbox:ResetApiKey` | `teams/{teamId}/apikeys/*` |
| `APIKey.Update` | `sandbox:UpdateApiKey` | `teams/{teamId}/apikeys/*` |
| `Quota.Delete` | `sandbox:DeleteQuota` | `teams/{teamId}/quotas/*` |
| `Quota.GetInfo` | `sandbox:DescribeQuota` | `teams/{teamId}/quotas/*` |
| `Quota.List` | `sandbox:ListQuota` | `teams/{teamId}/quotas/*` |
| `Quota.Update` | `sandbox:UpdateQuota` | `teams/{teamId}/quotas/*` |
| `Sandbox.AllocateL4Endpoint` | 本版接口未公布 Action 名 | 当前 Team 的指定实例 |
| `Sandbox.Connect` | 本版接口未公布 Action 名 | 当前 Team 的指定实例 |
| `Sandbox.Create` | 本版接口未公布 Action 名 | 当前 Team |
| `Sandbox.GetInfo` | 本版接口未公布 Action 名 | 当前 Team 的指定实例 |
| `Sandbox.Kill` | 本版接口未公布 Action 名 | 当前 Team 的指定实例 |
| `Sandbox.List` | 本版实例列表未公布具体 RAM Action。按模板名查询还需 `sandbox:ListTemplates`，独立分页器续接已解析的模板名时还需 `sandbox:GetTemplate` | 实例列表限当前 Team，模板读取范围见 `Template.List` 和 `Template.GetInfo` |
| `Sandbox.Pause` | 本版接口未公布 Action 名 | 当前 Team 的指定实例 |
| `Sandbox.Update` | 本版接口未公布 Action 名 | 当前 Team 的指定实例 |
| `Snapshot.Create` | `sandbox:CreateSnapshot` | `teams/{teamId}/snapshots/*` |
| `Snapshot.Delete` | `sandbox:DeleteSnapshot` | `teams/{teamId}/snapshots/{snapshotId}` |
| `Snapshot.GetInfo` | `sandbox:GetSnapshot` | `teams/{teamId}/snapshots/{snapshotId}` |
| `Snapshot.List` | `sandbox:ListSnapshots` | `teams/{teamId}/snapshots/*` |
| `Team.Create` | `sandbox:CreateTeam` | `teams/{teamId}` |
| `Team.Delete` | `sandbox:DeleteTeam` | `teams/{teamId}` |
| `Team.GetInfo` | `sandbox:GetTeam` | `teams/{teamId}` |
| `Team.List` | `sandbox:ListTeams` | `teams/*` |
| `Team.Update` | `sandbox:UpdateTeam` | `teams/{teamId}` |
| `Template.Create` | `sandbox:CreateTemplate` | `teams/{teamId}/templates/*` |
| `Template.Delete` | `sandbox:DeleteTemplate` | `teams/{teamId}/templates/{templateId}` |
| `Template.GetInfo` | `sandbox:GetTemplate` | `teams/{teamId}/templates/{templateId}` |
| `Template.List` | `sandbox:ListTemplates` | `teams/{teamId}/templates/*` |
| `Template.Update` | `sandbox:UpdateTemplate` | `teams/{teamId}/templates/{templateId}` |
| `Volume.Create` | `sandbox:CreateVolume` | `acs:*:<region>:<account-id>:*`、`teams/{teamId}/volumes/*` |
| `Volume.Delete` | `sandbox:DeleteVolume` | `teams/{teamId}/volumes/{volumeId}`、`acs:*:<region>:<account-id>:*` |
| `Volume.GetInfo` | `sandbox:GetVolume` | `teams/{teamId}/volumes/{volumeId}`、`acs:*:<region>:<account-id>:*` |
| `Volume.List` | `sandbox:ListVolumes` | `acs:*:<region>:<account-id>:*`、`teams/{teamId}/volumes/*` |
| `Volume.Update` | `sandbox:UpdateVolume` | `acs:*:<region>:<account-id>:*`、`teams/{teamId}/volumes/{volumeId}` |

Sandbox 实例的八个控制方法均使用 RAM。为这些操作授权时，以目标地域在 RAM 中列出的 Action 和资源格式为准。[阿里云 Sandbox API](https://api.aliyun.com/product/Sandbox)


## 从已有连接回执构造实例

已有 `*sandbox.SandboxConnectionResult` 和服务方提供的实例地址时，可以在本地构造句柄。正常的 `Create` 或 `Connect` 已经返回实例，无需这一步。

```go
sb, err := client.Sandbox.FromConnection(receipt, sandbox.DataConnection{
    URL: envdURL, Version: envdVersion, DirectURL: fileOrigin,
})
```

`URL` 和 `Version` 必填。`DirectURL` 选填，表示专用于该实例的文件签名地址。从回执手动构造的句柄只使用其中已确认的 Team ID。回执含实例凭据，请在可信环境内传递。
