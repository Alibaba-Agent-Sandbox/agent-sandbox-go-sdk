# 客户端配置与权限

## 配置 RAM 凭据

使用具有相应权限的 RAM 身份访问地域内的 Team 和资源。在 RAM 控制台把所需的权限策略授予实际运行程序的角色或用户。使用 ECS 实例角色时，将角色绑定到运行应用的实例。使用 STS 时，须同时配置临时 AccessKey ID、AccessKey Secret 和 Security Token。[阿里云 Go SDK 凭据配置](https://help.aliyun.com/zh/sdk/developer-reference/v2-manage-go-access-credentials)

```go
client, err := sandbox.NewClient(sandbox.Config{
    Endpoint: "sandbox.cn-hangzhou.aliyuncs.com",
})
```

| 配置 | 类型 | 用途 |
| --- | --- | --- |
| `Endpoint` | `string`，必填 | 资源所在地域的服务端点。 |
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
