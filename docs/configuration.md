# 客户端配置与权限

`Endpoint` 必填，填写资源所在地域，例如 `sandbox.cn-hangzhou.aliyuncs.com`。同一个客户端可以供多个 goroutine 使用。

| 配置 | 类型 | 用途 |
| --- | --- | --- |
| `Endpoint` | `string` | 阿里云 Agent Sandbox 地域端点。 |
| `Credential` | `CredentialProvider` | RAM 凭据提供者。省略时使用阿里云 Go SDK 的默认凭据链，包括环境中的访问密钥、STS 或实例角色。 |
| `APIKey`、`APIKeyTeamID` | `string` | 成对填写已有 Team API Key 的明文和它所属的 Team ID。 |
| `CreateAPIKeyIfMissing` | `bool` | 默认 `false`。显式启用后，若目标 Team 缺少有效 Key，客户端可创建一把长期 Key。需要该 Team 的建 Key 权限。 |
| `SandboxEndpoint` | `string` | 使用自定义控制地址时填写对应的 Sandbox 网关。标准地域地址可自动确定网关。 |
| `RequestTimeout` | `*time.Duration` | 控制请求的网络超时。默认传输建连期限为 5 秒，等待响应头及每次读取为 10 秒。指向 0 时关闭 SDK 的这些期限。 |
| `TemplateProfileStore` | `TemplateProfileStore` | 仅供已经使用该配置的应用管理原有模板，新建多规格模板可省略。 |
| `HTTPClient` | `*http.Client` | 可指定 HTTP 传输、代理及 CA 等。自定义 Transport 决定其建连和响应头期限。调用方传入的 Context 可限定整次调用。 |

## Team API Key

实例的创建、查询、更新、暂停、重连、释放和 TCP 端点分配使用 Team API Key。在控制台或已有 Key 的创建回执中取得明文。它只用于所属 Team。

```go
client, err := sandbox.NewClient(sandbox.Config{
    Endpoint: "sandbox.cn-hangzhou.aliyuncs.com",
    APIKey: os.Getenv("SANDBOX_API_KEY"), APIKeyTeamID: os.Getenv("SANDBOX_TEAM_ID"),
})
```

只配置 RAM 凭据时，SDK 会查找目标 Team 唯一已启用、未过期并能读取完整值的 Key。Team 内有多把有效 Key，或查询只返回掩码时，传入要使用的明文及 Team ID。自动签发需要显式启用；已有明文和自动签发选项互斥。停用、重置或删除 Key 会影响使用它的客户端。

按模板名称创建实例还会查询 Team 的模板。按已有单规格模板的 ID 启动且省略规格时，可直接使用 Team Key。按规格启动时，需要 RAM 读取模板详情和模板列表。[多规格模板与权限](template-profiles.md)

实例内的命令、文件和 PTY 使用创建或重连回执中的实例令牌。通过受保护的业务端口发送 HTTP 请求时使用 `sb.TrafficAccessToken()`，请求头为 `e2b-traffic-access-token`。请将返回的令牌保存在需要访问实例的一方。

## RAM 身份

为实际运行 Go 程序的 RAM 用户或角色授予所需的操作。使用临时 STS 时，配置 `ALIBABA_CLOUD_ACCESS_KEY_ID`、`ALIBABA_CLOUD_ACCESS_KEY_SECRET`、`ALIBABA_CLOUD_SECURITY_TOKEN`；使用支持的角色凭据链时可省略这些环境变量。[官方 Go 凭据配置](https://help.aliyun.com/zh/sdk/developer-reference/v2-manage-go-access-credentials) · [RAM 授权](https://help.aliyun.com/zh/ram/user-guide/grant-permissions-to-a-ram-role)

仅为目标 Team 查找已有 Key 时，向该身份授予下列操作。现行服务的这两个 RAM Action 声明的资源范围均为 `*`。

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

在 RAM 控制台打开“权限策略”，新建自定义策略并填入 JSON，再将策略授予程序使用的角色或用户。若配置的实际身份不同，应给该身份授权。只有需要自动签发时才额外授予 `sandbox:CreateApiKey`。配置私网入口或分配 L4 地址还取决于服务开通和 Team Key 的权限。

| 用户操作 | RAM Action | 服务声明的资源范围 |
| --- | --- | --- |
| `APIKey.Create` | `sandbox:CreateApiKey` | `*` |
| `APIKey.Delete` | `sandbox:DescribeApiKey`, `sandbox:DeleteApiKey` | `*` |
| `APIKey.GetInfo` | `sandbox:DescribeApiKey` | `*` |
| `APIKey.List` | `sandbox:ListApiKeys` | `*` |
| `APIKey.Reset` | `sandbox:DescribeApiKey`, `sandbox:ResetApiKey` | `*` |
| `APIKey.Update` | `sandbox:DescribeApiKey`, `sandbox:UpdateApiKey` | `*` |
| `Quota.Delete` | `sandbox:DeleteQuota` | `*` |
| `Quota.GetInfo` | `sandbox:DescribeQuota` | `*` |
| `Quota.List` | `sandbox:ListQuota` | `*` |
| `Quota.Update` | `sandbox:UpdateQuota` | `*` |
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
| `Template.Delete` | `sandbox:GetTemplate`, `sandbox:DeleteTemplate` | `*` |
| `Template.GetInfo` | `sandbox:GetTemplate` | `*` |
| `Template.List` | `sandbox:ListTemplates` | `*` |
| `Template.Update` | `sandbox:GetTemplate`, `sandbox:UpdateTemplate` | `*` |
| `TemplateCache.Create` | `sandbox:CreateTemplateCache` | `*` |
| `TemplateCache.Delete` | `sandbox:DeleteTemplateCache` | `*` |
| `TemplateCache.GetInfo` | `sandbox:DescribeTemplateCache` | `*` |
| `TemplateCache.List` | `sandbox:ListTemplateCache` | `*` |
| `Volume.Create` | `sandbox:CreateVolume` | `*` |
| `Volume.Delete` | `sandbox:DeleteVolume` | `*` |
| `Volume.GetInfo` | `sandbox:GetVolume` | `*` |
| `Volume.List` | `sandbox:ListVolumes` | `*` |
| `Volume.Update` | `sandbox:UpdateVolume` | `*` |
| `WarmPool.Create` | `sandbox:CreateWarmPool` | `*` |
| `WarmPool.Delete` | `sandbox:DeleteWarmPool` | `*` |
| `WarmPool.GetInfo` | `sandbox:DescribeWarmPool` | `*` |
| `WarmPool.List` | `sandbox:ListWarmPools` | `*` |
| `WarmPool.Update` | `sandbox:UpdateWarmPool` | `*` |

将 ARN 中的地域和账号替换为实际值。需要多项操作时，逐项授权。[阿里云 Sandbox 操作授权定义](https://api.aliyun.com/product/Sandbox)

## 从已有连接回执构造实例

已有 `*sandbox.SandboxConnectionResult` 和服务方提供的实例地址时，可以在本地构造句柄。正常的 `Create` 或 `Connect` 已经返回实例，无需这一步。

```go
sb, err := client.Sandbox.FromConnection(receipt, sandbox.DataConnection{
    URL: envdURL, Version: envdVersion, DirectURL: fileOrigin,
})
```

`URL` 和 `Version` 必填。`DirectURL` 选填，表示专用于该实例的文件签名地址。从回执手动构造的句柄只使用其中已确认的 Team ID。回执含实例凭据，请在可信环境内传递。
