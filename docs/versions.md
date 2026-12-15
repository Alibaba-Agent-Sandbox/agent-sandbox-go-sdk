# Go SDK 从 0.0.1-preview 迁移到 0.0.1

先确认目标地域已经提供 `2026-12-15`。如收到 `InvalidVersion`，请在该地域继续使用可用版本。自定义域名、资源组、监控和资源用量仍使用 `2026-08-20`。不要把 Team API Key 填入 RAM 凭据字段。

按调用顺序检查[客户端配置](configuration.md)、[创建模板](#sdk-template-create)、[创建实例](#sdk-sandbox-create)、[实例筛选](#sdk-sandbox-list)和[分页](pagination.md)。从本机文件构建镜像请查看[配方变化](#sdk-recipe-builder)。[从模板到运行命令的完整示例](template-to-sandbox.md)展示如何取回 ID、等待就绪并释放资源。

## 逐方法入参和出参

仅列有变化的调用。表中的新增和删除均以 preview 为起点。**【可能不兼容变更】** 标记需要检查调用或结果处理的项目。`item` 是当前页的一项。字段按 Go 公开类型列出。业务取值由服务判断，表中的接口约定不代表所有地域都已开放。状态、套餐等列出的字符串是合同约定值；响应中的新字符串仍按原值返回。[Python 方法和类型对照](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/0.0.1/docs/versions.md)

<table>
<thead><tr><th align="left">方法</th><th align="left">变化</th></tr></thead>
<tbody>
<tr>
<td valign="top"><a id="sdk-new-client" name="sdk-new-client"></a><code>NewClient(Config)</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`APIKey`（原非必填，`string`）0.0.1 的 Sandbox 管控调用改用 RAM 签名。** 实例指标 `GetMetrics` 仍使用 Team API Key，可在调用时传 `GetMetricsOptions.APIParams.APIKey` 或为对应的指标地址配置 `E2B_API_KEY`。
  - **`APIKeyTeamID`（原非必填，`string`）原用于绑定 Team API Key 所属的 Team。** 各方法要求的 `TeamID` 仍需填写。
  - **`SandboxEndpoint`（原非必填，`string`）preview 的 Team Key 网关地址。**
  - **`Domain`（原非必填，`string`）preview 的 Team Key 网关基础域名。**
- 调整
  - `Endpoint` 或 `APIURL`（`string`，至少填一项）两版均可使用同一个标准公网地域 POP 地址，如 `sandbox.cn-hangzhou.aliyuncs.com`。preview 据此选择同地域的 Team Key 网关，0.0.1 直接向 POP 发送管控请求。
  - `Credential`（非必填，`CredentialProvider`）两版均可传入同一个 RAM 凭据提供者，省略时使用阿里云默认凭据链。
  - `Retries`（非必填，`*int`） 在 0.0.1 默认不额外重试。若需要限流重试，请显式给出次数。适用于读请求和重连的 429 响应，须有可用的 `Retry-After` 且等待时间未超过请求预算。
  - preview 仅配置 RAM 凭据时，SDK 按需通过 `sandbox:ListApiKeys` 和 `sandbox:DescribeApiKey` 查找指定 Team 中的 Key。有效 Key 须恰好有一把，且能读取明文。**0.0.1 要求调用者的 RAM 身份具备对应的 Sandbox 操作权限。仅有查找 Key 的权限不足以管理实例。**

出参

- 删除
  - **移除自动查找 Team Key 时返回的 `*TeamKeyError`。**
  - `Reason`（`string`，错误字段）。
  - **移除 `*UnsupportedError`。**
  - `Action`（`string`，错误字段）。
  - `Reason`（`string`，错误字段）。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-client-with-options" name="sdk-client-with-options"></a><code>client.WithOptions</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `APIKey`（`string`，原非必填）。
  - `APIKeyTeamID`（`string`，原非必填）。
  - `SandboxEndpoint`（`string`，原非必填）。
  - `Domain`（`string`，原非必填）。

使用 [RAM 身份、POP 地址及本次请求选项](client-options.md)。仍可覆盖代理、重试、超时、调试及默认实例地址。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-with-options" name="sdk-sandbox-with-options"></a><code>sb.WithOptions</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `APIKey`（`string`，原非必填）。
  - `APIKeyTeamID`（`string`，原非必填）。
  - `SandboxEndpoint`（`string`，原非必填）。
  - `Domain`（`string`，原非必填）。

使用 [RAM 身份、POP 地址及本次请求选项](client-options.md)。仍可覆盖代理、重试、超时、调试及默认实例地址。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-metrics-by-id" name="sdk-sandbox-metrics-by-id"></a><code>client.Sandbox.GetMetrics</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **查询单实例历史指标仍需 Team API Key。** 0.0.1 的管控客户端不再持有或查找这个 Key。请在调用中传 `GetMetricsOptions.APIParams.APIKey`（选填，`*string`），或配置 `E2B_API_KEY` 和对应的指标网关地址。要使用 RAM 查询监控指标，请查看 [Metrics](metrics.md)。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-metrics" name="sdk-sandbox-metrics"></a><code>sb.GetMetrics</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **查询单实例历史指标仍需 Team API Key。** 0.0.1 的管控客户端不再持有或查找这个 Key。请在调用中传 `GetMetricsOptions.APIParams.APIKey`（选填，`*string`），或配置 `E2B_API_KEY` 和对应的指标网关地址。要使用 RAM 查询监控指标，请查看 [Metrics](metrics.md)。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-create" name="sdk-sandbox-create"></a><a href="sandbox.md#sandboxcreate"><code>client.Sandbox.Create</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`Network.EgressProxy`（原非必填，`Optional[SandboxEgressProxyConfig]`）中的 `Address`、`Username`、`Password`（各为非必填 `*string`） 在 0.0.1 的实例网络输入中没有对应字段。**
  - **`MCP`（原非必填，`map[string]any`）原样提交 MCP 服务配置，包含显式空对象。0.0.1 创建请求未定义该参数。**
  - **`IAM.Tokens`（原非必填，按名称索引的 `SandboxIAMToken`）的每项包含字符串 `Audience` 和 `TokenType`。0.0.1 仅保留托管身份配置。**
  - **`Network.HTTPSPorts`（原非必填，`[]int`）在 preview 可提交端口列表。0.0.1 创建请求未定义该字段。**
  - **`AutoPauseMemory`（原非必填，`*bool`）可在 preview 区分省略、显式 true 和 false。0.0.1 使用 `OnTimeout` 选择到期动作。**
  - **`Secure`（原非必填，`*bool`）和 `IAM.ManagedIdentity.OAuth.Jwt`（原非必填，`*string`）。** 目标创建合同要求返回实例访问令牌，用户断言改用 `UserAssertionRef` 引用。
- 新增
  - `IAM.ManagedIdentity.OAuth.UserAssertionRef`（非必填，`*string`）可传用户断言引用。
  - `IAM.ManagedIdentity.OAuth.M2m[].CredentialRef`、`IAM.ManagedIdentity.OAuth.UserFederation[].CredentialRef`（非必填，`*string`）可传对应授权配置的凭据引用。这里的 `Provider` 是阿里云 Agent Identity 授权配置名称。
  - `IAM.ManagedIdentity.OAuth.UserFederation`（非必填，`[]OAuthProvider`）按目标合同独立提交授权配置。每项的 `Provider` 为必填 `string`，还可填 `Scopes` 和 `CustomParameters`。preview 仅通过网络规则引用用户委托授权，不另设该配置字段。
  - `ClientToken`（非必填，非空 `*string`）是创建请求的去重标识。服务支持时，同一账号和 Team 内有效期为首次受理后 24 小时。
  - `IdleTimeout`、`PausedRetention`（非必填，`*int64`，秒）分别为空闲时限和暂停保留时间。空闲时限至少为 1 且小于总时长，1–59 秒的总时长按 60 秒计算。
  - `ResourceTags`（非必填，`[]ResourceTag`），每项必填非空 `TagKey` 和可为空字符串的 `TagValue`。
- 调整
  - `CPU`（非必填，`*float64`）与 `MemorySize`（非必填，`*int32`，MB）两版均保留。0.0.1 同时填写时，从现有模板中选择匹配规格的物理模板 ID，再创建实例；不会创建或修改模板。两项均省略时，将原模板 ID 或名称直接提交 POP。按 ID 选档需 `sandbox:GetTemplate`；跨档或按名称选档需 `sandbox:ListTemplates`，名称查询结果缺少规格时再读取相关详情。
  - `Metadata`（非必填，`map[string]string`）仍按原键值提交。preview 使用的私有存储、角色键不保证在目标接口有相同效果；相应配置使用目标接口的卷、网络和身份字段。两版均保留 `LayerTemplateMounts`。
  - **`Network.Rules[host][].Transform` 由非必填的 `*HTTPHeaderTransform` 改为每条规则必填的 `HTTPHeaderTransform`。**
  - 两版均从 `TemplateID`、`TemplateName`、`SnapshotID`、`SnapshotName` 中选择一项（非空 `*string`）。**preview 省略规格时可将模板别名传给 `TemplateID`。0.0.1 按模板 ID 定位，按名称创建请传 `TemplateName`。**
  - `TemplateName`（非空 `*string`）preview 可传普通名称或带构建标签的名称，按受管模板公开名选档需要模板读取权限。0.0.1 省略规格时按指定 Team 中的模板名称创建；填写规格时先选择匹配的现有物理模板。
  - `OnTimeout`（非必填，`*string`）两版均接受 `kill`、`pause`、`pause_filesystem`。preview 对 `pause_filesystem` 发送 `autoPause=true` 和 `autoPauseMemory=false`，与显式要求保存内存冲突；0.0.1 原样提交到期动作字符串，由服务判定。
  - **`AutoResume`（非必填，`*bool`）两版均按显式值提交。0.0.1 接口约定选择 `pause_filesystem` 时省略或传 false。**

出参

- 删除
  - **`sb.Result.Sandbox.Network.HTTPSPorts`（可缺或空，`Optional[[]int]`）及 `sb.Result.Sandbox.Network.EgressProxy` 下的 `Address`、`Username`（各可缺或空，`Optional[string]`） 在 0.0.1 的响应模型中没有对应属性。**
- 新增
  - `sb.Result.Sandbox.VolumeMounts`（可缺，`[]SandboxVolumeMountInfo`）可读取回执给出的挂载。每项必含卷名 `Name` 和实例内路径 `Path`，均为 `string`。
  - `sb.Result.Sandbox` 可新增
    - `PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
- 调整
  - **`sb.Result.Sandbox.Network.AllowInternetAccess`（可缺）从 `Optional[bool]` 改为 `*bool`。**
  - **`sb.Result.Sandbox.ResourceTags`（可缺）从 `Optional[[]ResourceTagInfo]` 改为 `[]ResourceTagInfo`，目标合同未声明 null。**
  - **`sb.Result.Sandbox.ResourceTags[].TagKey` 从可缺或空的 `Optional[string]` 改为每项必返 `string`。**
  - **`sb.Result.Sandbox.ResourceTags[].TagValue` 从可缺或空的 `Optional[string]` 改为每项必返 `string`。**
  - **`sb.Result.Sandbox.TemplateName`（可缺）从 `Optional[string]` 改为 `*string`，目标合同未声明 null。** 两版均可读取服务提供的名称，preview 已核实多规格来源时返回公开名称。
  - **实际回包的扩展字段从 `ExtraFields` 改为类型化字段。** 在 `sb.Result.Sandbox` 上使用 `Alias`、`ClientID`、`EnvdVersion`、`AccountID`、`UserID`、`MemoryMB`（原 `memoryMB`）、`DiskSizeMB`（原 `diskSizeMB`）、`SandboxIdleTimeoutInSeconds`、`Secure`。这些可空字段通过 `Get()` 和 `IsNull()` 区分有值、缺失与 null。
  - **`sb.Result.Sandbox.TemplateID`（可缺，`*string`）preview 从已核实的多规格模板创建时返回默认档真实 ID，其他创建回执可能返回模板名。0.0.1 返回服务提供的模板 ID。**
  - 返回 `*Sandbox`。
  - 目标回执携带有效 EnvdVersion 时直接使用。版本缺失或无法识别时可提供实际版本，或由 SDK 用可信地址和实例令牌读取版本，最长 5 秒，同时受更短的请求超时与 context 期限约束。
  - **无法取得版本时 Create、Connect 仍能返回实例，调用 Commands、Files、PTY、IsRunning、DownloadURL、UploadURL 时才返回 `ErrDataUnavailable`。**
  - **目标回执须含 `AccessToken` 和 `Domain`（`*string`）；空字符串不能用于要求实例令牌或实例域名的数据调用。** preview 已确认关闭 envd 认证的实例允许省略令牌。
  - 已确认域名时仍可调用 `GetHost`。
  - `TeamID`、`State`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - `OnTimeout` 两版均保留服务返回的到期动作字符串；变化是 preview 可缺，0.0.1 必返。
  - `sb.Result` 的 `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-secret-fill" name="sdk-secret-fill"></a><code>sandbox.Secret.Fill</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `name`（`string`，必填）。

出参

- 删除
  - **`(string, error)`，用于引用密钥的占位符。**

0.0.1 没有对应的占位符生成方法。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-secret-iam-token" name="sdk-secret-iam-token"></a><code>sandbox.Secret.IAMToken</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `audience`（`string`，必填）。
  - `tokenType`（`string`，必填）。

出参

- 删除
  - **`SandboxIAMToken`。**
  - `Audience`（`string`，必返）。
  - `TokenType`（`string`，必返）。

0.0.1 的实例创建接口不再接收具名令牌定义。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-connect" name="sdk-sandbox-connect"></a><a href="sandbox.md#sandboxconnect"><code>client.Sandbox.Connect</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `Memory`（非必填，`*bool`）两版均提交显式值。preview 网关可拒绝 false 并返回请求 ID；目标 POP 在实例支持时可从已保存的文件系统恢复。
  - `Timeout`（非必填，`*int`）两版均传原秒数，省略由服务决定。目标 POP 的有效时长还须大于实例已有的空闲时限。

出参

- 删除
  - **`sb.Result.Sandbox.Network.HTTPSPorts`（可缺或空，`Optional[[]int]`）及 `sb.Result.Sandbox.Network.EgressProxy` 下的 `Address`、`Username`（各可缺或空，`Optional[string]`） 在 0.0.1 的响应模型中没有对应属性。**
- 新增
  - `sb.Result.Sandbox.VolumeMounts`（可缺，`[]SandboxVolumeMountInfo`）可读取回执给出的挂载。每项必含卷名 `Name` 和实例内路径 `Path`，均为 `string`。
  - `sb.Result.Sandbox` 可新增
    - `PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
- 调整
  - **`sb.Result.Sandbox.Network.AllowInternetAccess`（可缺）从 `Optional[bool]` 改为 `*bool`。**
  - **`sb.Result.Sandbox.ResourceTags`（可缺）从 `Optional[[]ResourceTagInfo]` 改为 `[]ResourceTagInfo`，目标合同未声明 null。**
  - **`sb.Result.Sandbox.ResourceTags[].TagKey` 从可缺或空的 `Optional[string]` 改为每项必返 `string`。**
  - **`sb.Result.Sandbox.ResourceTags[].TagValue` 从可缺或空的 `Optional[string]` 改为每项必返 `string`。**
  - **`sb.Result.Sandbox.TemplateName`（可缺）从 `Optional[string]` 改为 `*string`，目标合同未声明 null。** 两版均可读取服务提供的名称，preview 已核实多规格来源时返回公开名称。
  - **实际回包的扩展字段从 `ExtraFields` 改为类型化字段。** 在 `sb.Result.Sandbox` 上使用 `Alias`、`ClientID`、`EnvdVersion`、`AccountID`、`UserID`、`MemoryMB`（原 `memoryMB`）、`DiskSizeMB`（原 `diskSizeMB`）、`SandboxIdleTimeoutInSeconds`、`Secure`。这些可空字段通过 `Get()` 和 `IsNull()` 区分有值、缺失与 null。
  - 返回 `*Sandbox`。
  - 目标回执携带有效 EnvdVersion 时直接使用。版本缺失或无法识别时可提供实际版本，或由 SDK 用可信地址和实例令牌读取版本，最长 5 秒，同时受更短的请求超时与 context 期限约束。
  - **无法取得版本时 Create、Connect 仍能返回实例，调用 Commands、Files、PTY、IsRunning、DownloadURL、UploadURL 时才返回 `ErrDataUnavailable`。**
  - **目标回执须含 `AccessToken` 和 `Domain`（`*string`）；空字符串不能用于要求实例令牌或实例域名的数据调用。** preview 已确认关闭 envd 认证的实例允许省略令牌。
  - 已确认域名时仍可调用 `GetHost`。
  - `TeamID`、`State`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`TemplateID`（可缺，`*string`）返回模板 ID，preview 有时返回名称。**
  - `OnTimeout` 两版均保留服务返回的到期动作字符串；变化是 preview 可缺，0.0.1 必返。
  - `sb.Result` 的 `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-constructor" name="sdk-sandbox-constructor"></a><code>client.Sandbox.FromConnection</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `data.Version`（`string`）手动绑定时填写实例实际版本。preview 可从 `connection.Sandbox.ExtraFields["envdVersion"]` 取值。0.0.1 在服务提供该字段时用 `connection.Sandbox.EnvdVersion.Get()` 读取，服务省略时须从实例取得。在 `Create` 和 `Connect` 中，preview 要求显式传入的 `Connection.Version` 与回执一致。0.0.1 优先使用回执中的有效版本，仅在版本缺失或无法识别时采用调用者提供的版本。

出参

- 调整
  - `sb.TeamID`（`string`）取自已有回执。preview 手动绑定的稀疏回执可能不含 Team ID，此时要按 ID 调用资源并提供 Team。0.0.1 的成功连接回执要求提供 Team ID。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-get-info" name="sdk-sandbox-get-info"></a><a href="sandbox.md#sandboxgetinfo"><code>client.Sandbox.GetInfo</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 删除
  - **`result.SandboxDomain`（可缺或空，`Optional[string]`）、`result.Network.HTTPSPorts`（可缺或空，`Optional[[]int]`）和 `result.Network.EgressProxy` 中的 `Address`、`Username` 是 preview 的详情字段。0.0.1 的实例详情模型未声明这些字段。**

- 新增
  - 可新增
    - `PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
  - 通过 `ResponseMetadata.EnvelopeFields` 可读必返字符串 `code`、`message`、`requestId`。
- 调整
  - **`result.Network.AllowInternetAccess`（可缺）从 `Optional[bool]` 改为 `*bool`。**
  - **`result.ResourceTags`（可缺）从 `Optional[[]ResourceTagInfo]` 改为 `[]ResourceTagInfo`，目标合同未声明 null。**
  - **`result.ResourceTags[].TagKey` 从可缺或空的 `Optional[string]` 改为每项必返 `string`。**
  - **`result.ResourceTags[].TagValue` 从可缺或空的 `Optional[string]` 改为每项必返 `string`。**
  - **`result.TemplateName`（可缺）从 `Optional[string]` 改为 `*string`，目标合同未声明 null。** 两版均可读取服务提供的名称，preview 已核实多规格来源时返回公开名称。
  - `result.EnvdAccessToken`（可缺，`Optional[string]`）读取该实例的 envd 令牌。可从 `result.Network.Rules` 读取实际规则。
  - `result.VolumeMounts`（可缺，`[]SandboxVolumeMountInfo`）读取本次返回的挂载，每项提供 `Name` 和 `Path`。
  - **实际回包的扩展字段从 `ExtraFields` 改为类型化字段。** 在 `result` 上使用 `Alias`、`ClientID`、`EnvdVersion`、`AccountID`、`UserID`、`MemoryMB`（原 `memoryMB`）、`DiskSizeMB`（原 `diskSizeMB`）、`SandboxIdleTimeoutInSeconds`、`Secure`。这些可空字段通过 `Get()` 和 `IsNull()` 区分有值、缺失与 null。
  - `State`（必返，`*string`）**与 preview 的实例网关相比，0.0.1 将恢复中从 `running` 细分为 `resuming`，将暂停中、暂停失败、恢复失败从 `paused` 细分为 `pausing`、`pause_fail`、`resume_fail`。** SDK 也可返回后续新增的状态字符串。
  - **preview 查询已终止实例时返回 `*APIError`（404）。0.0.1 对仍可见的终止记录返回 `*result.State == "terminated"`。** 已清除或不可见的实例仍返回 404。
  - `TeamID`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`TemplateID`（可缺，`*string`）返回模板 ID，preview 有时返回名称。**
  - `OnTimeout` 两版均保留服务返回的到期动作字符串；变化是 preview 可缺，0.0.1 必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-list" name="sdk-sandbox-list"></a><a href="sandbox.md#sandboxlist"><code>client.Sandbox.List</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`Order`（原非必填，`*string`，取 `asc` 或 `desc`）与 `StartedAfter`（原非必填，`*string`，ISO 8601）在 preview 的实例网关查询中提交。杭州网关接受两项，实测未改变排序或排除早于给定时间的实例。0.0.1 列表未定义这两项。**
  - **`Metadata`（原非必填，`map[string]string`）**。0.0.1 的列表合同按模板、状态和资源标签筛选。
  - **`TemplateName`（原非必填，`*string`）在 0.0.1 移除。** 按模板筛选实例时请使用 `TemplateID`。
- 调整
  - **`TemplateID`（非必填，`*string`）在 0.0.1 直接按单个实际 ID 查询。** preview 单传 ID 会先读取模板，普通模板或 `TemplateNotFound` 的历史模板按原 ID 查询，多规格模板通过区域 POP 合并各档。迁移后如需所有规格，请逐个查询各档 ID。
  - **`ResourceTags`（非必填，`[]ResourceTag`）的每项在 0.0.1 要求同时提供 `TagKey` 和 `TagValue`（字符串）。** preview 可只按键筛选，非空元数据不能与模板或非空标签同查。
  - `State`（非必填，`[]string`）省略时由服务决定。preview 实例网关与区域 POP 的默认结果可以不同。0.0.1 合同包含仍可见的 `terminated` 记录。只需活跃实例时请显式选择 `running`、`paused`。
  - `NextToken`（非必填，`Optional[string]`）跨版本从第一页开始。0.0.1 续页时原样传回服务返回的游标。

出参

- 删除
  - **`item.SandboxDomain`（可缺或空，`Optional[string]`）、`item.Network.HTTPSPorts`（可缺或空，`Optional[[]int]`）及 `item.Network.EgressProxy` 中的 `Address` 和 `Username` 在 preview 按实际响应提供。0.0.1 实例列表项未声明这些字段。**

- 新增
  - `item.EnvdAccessToken`（可缺，`Optional[string]`）服务返回的实例令牌。
  - 每个实例可新增
    - `PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
- 调整
  - **`item.Network.AllowInternetAccess`（可缺）从 `Optional[bool]` 改为 `*bool`。**
  - **`item.ResourceTags`（可缺）从 `Optional[[]ResourceTagInfo]` 改为 `[]ResourceTagInfo`，目标合同未声明 null。**
  - **`item.ResourceTags[].TagKey` 从可缺或空的 `Optional[string]` 改为每项必返 `string`。**
  - **`item.ResourceTags[].TagValue` 从可缺或空的 `Optional[string]` 改为每项必返 `string`。**
  - **`item.TemplateName`（可缺）从 `Optional[string]` 改为 `*string`，目标合同未声明 null。** 两版均可读取服务提供的名称，preview 已核实多规格来源时返回公开名称。
  - `item.CreatedAt`、`item.UpdatedAt`（可缺，`*string`）在 preview 的区域 POP 返回这些字段时可读，0.0.1 直接读取目标 POP 的响应。
  - `item.VolumeMounts`（可缺，`[]SandboxVolumeMountInfo`）读取本次返回的挂载，每项提供 `Name` 和 `Path`。
  - **实际回包的扩展字段从 `ExtraFields` 改为类型化字段。** 在 `item` 上使用 `Alias`、`ClientID`、`EnvdVersion`、`AccountID`、`UserID`、`MemoryMB`（原 `memoryMB`）、`DiskSizeMB`（原 `diskSizeMB`）、`SandboxIdleTimeoutInSeconds`、`Secure`。这些可空字段通过 `Get()` 和 `IsNull()` 区分有值、缺失与 null。
  - `MaxResults`（必返，`*int32`） 在 0.0.1 由服务返回。preview 可能不提供。
  - 页的 `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - `State`（必返，`*string`）**与 preview 的实例网关相比，0.0.1 将恢复中从 `running` 细分为 `resuming`，将暂停中、暂停失败、恢复失败从 `paused` 细分为 `pausing`、`pause_fail`、`resume_fail`。** SDK 也可返回后续新增的状态字符串。
  - `TeamID`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`TemplateID`（可缺，`*string`）在 preview 按多规格模板 ID 筛选并核实来源后返回默认档真实 ID，其余查询可能返回模板名。0.0.1 返回服务提供的模板 ID。**
  - `OnTimeout` 两版均保留服务返回的到期动作字符串；变化是 preview 可缺，0.0.1 必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-update" name="sdk-sandbox-update"></a><a href="sandbox.md#sandboxupdate"><code>client.Sandbox.Update</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`Network.EgressProxy`（原非必填，`Optional[SandboxEgressProxyConfig]`）中的 `Address`、`Username`、`Password`（各为非必填 `*string`） 在 0.0.1 的实例网络输入中没有对应字段。**
  - **`Network.HTTPSPorts`（原非必填，`[]int`）在 preview 可递交到运行中实例的网络更新接口。0.0.1 的网络更新对象未定义此项。**

- 新增
  - `IdleTimeout`（非必填，`Optional[int64]`）至少 1 秒且小于总时长，传 `Null[int64]()` 清除。
  - `VolumeMounts`（非必填，`[]SandboxVolumeMount`），须提供含原有项的完整有序列表，1–50 项。
  - 每项必填当前 Team 的非空 `Name` 和唯一的绝对 `Path`。新项追加到末尾，路径不得是根目录、系统保留或隐藏目录。
- 调整
  - **`Network.Rules[host][].Transform` 由非必填的 `*HTTPHeaderTransform` 改为每条规则必填的 `HTTPHeaderTransform`。**
  - **`Network.Rules`（非必填）从 `Optional[map[string][]HTTPHeaderRule]` 改为 `map[string][]HTTPHeaderRule`，nil 省略，空 map 发送空对象。**
  - 0.0.1 以完整有序的挂载列表更新。preview 的独立追加方法只提交本次新增的命名卷或内联挂载。
  - `SandboxID`（必填，`string`）**0.0.1 仅允许更新当前 Team 中由 POP 创建的运行中实例。可见且未终止的实例若由 E2B 接口创建，或创建来源缺失、未知，更新时返回 403。二代实例也受此限制。** 符合来源要求的暂停实例更新 `Timeout` 时，**preview 可返回 404，0.0.1 返回 409。** 已终止或不可见的实例返回 404。
  - `Timeout`（非必填，`*int`）两版均提交原秒数。目标与空闲时限同传时，按 POP 合同计算的有效总时长须更大。
  - `Network`（非必填，`*SandboxNetworkUpdate`）可与其他字段同传，整体替换出站配置。

出参

- 调整
  - **`result.Network.AllowInternetAccess`（可缺）从 `Optional[bool]` 改为 `*bool`。**
  - **`result.ResourceTags`（可缺）从 `Optional[[]ResourceTagInfo]` 改为 `[]ResourceTagInfo`，目标合同未声明 null。**
  - **`result.ResourceTags[].TagKey` 从可缺或空的 `Optional[string]` 改为每项必返 `string`。**
  - **`result.ResourceTags[].TagValue` 从可缺或空的 `Optional[string]` 改为每项必返 `string`。**
  - **`result.TemplateName`（可缺）从 `Optional[string]` 改为 `*string`，目标合同未声明 null。** 两版均可读取服务提供的名称，preview 已核实多规格来源时返回公开名称。
- 删除
  - **`result.SandboxDomain`（可缺或空，`Optional[string]`）、`result.Network.HTTPSPorts`（可缺或空，`Optional[[]int]`）及 `result.Network.EgressProxy` 下的 `Address`、`Username`（各可缺或空，`Optional[string]`） 在 0.0.1 的响应模型中没有对应属性。**
- 新增
  - 实例详情 `result` 还可读取 `VolumeMounts`（`[]SandboxVolumeMountInfo`，每项的 `Name`、`Path` 为必返字符串）、`Network.Rules`（`Optional[map[string][]map[string]any]`）、`Alias`、`ClientID`、`EnvdVersion`、`AccountID`、`UserID`（`Optional[string]`）、`MemoryMB`、`DiskSizeMB`、`SandboxIdleTimeoutInSeconds`（`Optional[int]`）和 `Secure`（`Optional[bool]`），均可缺省。
  - `result.EnvdAccessToken`（可缺，`Optional[string]`）服务返回的实例令牌。
  - 返回的 `SandboxInfo` 现含必返 `SandboxID`、`TeamID`、`State`、`OnTimeout`、`AutoResume`。
  - 可含 `TemplateID`、`CPU`、`MemorySize`、`DiskSize`、`StartedAt`、`EndAt`、`Metadata` 和 `Network`（`AllowPublicTraffic`、`MaskRequestHost`、`AllowInternetAccess`、`AllowOut`、`DenyOut`）。
  - 可新增
    - `SnapshotID`、`PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
  - 通过 `ResponseMetadata.EnvelopeFields` 可读必返字符串 `code`、`message`、`requestId`。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-append-mounts" name="sdk-sandbox-append-mounts"></a><code>client.Sandbox.AppendMounts</code><br><code>sb.AppendMounts</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `SandboxID`（`string`，资源方法必填，实例句柄自动提供）。
  - `TeamID`（`string`，资源方法必填，实例句柄自动提供）。
  - `NamedVolumeMounts`（`[]SandboxVolumeMount`，非必填）。
  - `NamedVolumeMounts[].Name`（`string`，每项必填）。
  - `NamedVolumeMounts[].Path`（`string`，每项必填）。
  - `InlineVolumeMounts`（`*InlineVolumeMounts`，非必填）。
  - `InlineVolumeMounts.OSS`（`*InlineOSSMounts`，非必填）。
  - `InlineVolumeMounts.OSS.MountPoints`（`[]InlineOSSPoint`，非必填）。
  - `InlineVolumeMounts.OSS.MountPoints[].BucketName`（`*string`，非必填）。
  - `InlineVolumeMounts.OSS.MountPoints[].BucketPath`（`*string`，非必填）。
  - `InlineVolumeMounts.OSS.MountPoints[].Endpoint`（`*string`，非必填）。
  - `InlineVolumeMounts.OSS.MountPoints[].MountDir`（`*string`，非必填）。
  - `InlineVolumeMounts.OSS.MountPoints[].ReadOnly`（`*bool`，非必填）。
  - `InlineVolumeMounts.AgenticFS`（`*InlineAgenticFSMounts`，非必填）。
  - `InlineVolumeMounts.AgenticFS.UserID`（`*int`，非必填）。
  - `InlineVolumeMounts.AgenticFS.GroupID`（`*int`，非必填）。
  - `InlineVolumeMounts.AgenticFS.MountPoints`（`[]InlineAgenticFSPoint`，非必填）。
  - `InlineVolumeMounts.AgenticFS.MountPoints[].ServerAddr`（`*string`，非必填）。
  - `InlineVolumeMounts.AgenticFS.MountPoints[].MountDir`（`*string`，非必填）。
  - `InlineVolumeMounts.AgenticBucket`（`*InlineAgenticBucketMounts`，非必填）。
  - `InlineVolumeMounts.AgenticBucket.MountPoints`（`[]InlineAgenticBucketPoint`，非必填）。
  - `InlineVolumeMounts.AgenticBucket.MountPoints[].AgenticBucket`（`*string`，非必填）。
  - `InlineVolumeMounts.AgenticBucket.MountPoints[].BucketName`（`*string`，非必填）。
  - `InlineVolumeMounts.AgenticBucket.MountPoints[].BucketPath`（`*string`，非必填）。
  - `InlineVolumeMounts.AgenticBucket.MountPoints[].Endpoint`（`*string`，非必填）。
  - `InlineVolumeMounts.AgenticBucket.MountPoints[].MountDir`（`*string`，非必填）。
  - `InlineVolumeMounts.AgenticBucket.MountPoints[].ReadOnly`（`*bool`，非必填）。
  - `InlineVolumeMounts.JuiceFS`（`*InlineJuiceFSMounts`，非必填）。
  - `InlineVolumeMounts.JuiceFS.Envs`（`map[string]string`，非必填）。
  - `InlineVolumeMounts.JuiceFS.MountPoints`（`[]InlineJuiceFSPoint`，非必填）。
  - `InlineVolumeMounts.JuiceFS.MountPoints[].VolumeName`（`*string`，非必填）。
  - `InlineVolumeMounts.JuiceFS.MountPoints[].MountDir`（`*string`，非必填）。
  - `InlineVolumeMounts.JuiceFS.MountPoints[].RemoteDir`（`*string`，非必填）。
  - `InlineVolumeMounts.JuiceFS.MountPoints[].Token`（`*string`，非必填）。
  - `InlineVolumeMounts.JuiceFS.MountPoints[].Args`（`[]string`，非必填）。

出参

- 删除
  - **`*OperationSuccessResult`。**
  - `result.Code`（`*string`，可缺）。
  - `result.Message`（`*string`，可缺）。
  - `result.RequestID`（`*string`，可缺）。
  - `result.ExtraFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata.StatusCode`（`int`，必返）。
  - `result.ResponseMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.ResponseMetadata.Headers`（`http.Header`，可空）。
  - `result.ResponseMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。

已注册卷改用 `Sandbox.Update` 的 `VolumeMounts`，提交完整的有序挂载列表，保留原有项和顺序，将新项加在末尾。0.0.1 未提供运行中追加内联挂载的接口。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-pause" name="sdk-sandbox-pause"></a><a href="sandbox.md#sandboxpause"><code>client.Sandbox.Pause</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `Memory`（非必填，`*bool`）两版均提交显式值。杭州 preview 对二代实例的 `Memory: Ptr(false)` 请求返回过 204，0.0.1 合同也允许此值。具体保存和恢复结果取决于实例与服务。

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-kill" name="sdk-sandbox-kill"></a><a href="sandbox.md#sandboxkill"><code>client.Sandbox.Kill</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-allocate-l4-endpoint" name="sdk-sandbox-allocate-l4-endpoint"></a><a href="sandbox.md#sandboxallocatel4endpoint"><code>client.Sandbox.AllocateL4Endpoint</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`SandboxID`（必填，`string`）的授权由 Team Key 改为对实例有分配端口权限的 RAM 身份。**

出参

- 新增
  - 通过 `ResponseMetadata.EnvelopeFields` 可读必返字符串 `code`、`message`、`requestId`。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-create" name="sdk-template-create"></a><a href="template.md#templatecreate"><code>client.Template.Create</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **Layer 模板的 `BuildConfig` 仅保留 `Image`、`RegistryConfig.AuthConfig` 和 `VPCConfig`。** 不再接收 `RegistryConfig.CertConfig.Insecure`（`*bool`）、`OSType`、`StartCommand`、`ReadyCommand`（`*string`）、`Steps`（`[]TemplateBuildStep`）或 `InstallStorageClients`（`*bool`）。传 VPC 配置时，`VPCID`、`VSwitchID` 和 `SecurityGroupID`（均为 `*string`）改为必填。
  - **`RuntimeConfig.CPU`（非必填，`*float64`）、`RuntimeConfig.MemorySize`（非必填，`*int32`，MB） 在 0.0.1 指定单个模板的规格。** preview 可按这两个参数和 `AGENT_SANDBOX_TEMPLATE_PROFILES` 创建多档。0.0.1 不读取该变量。需要多个规格时，为每个规格指定不同名称，分别创建并保存各自的模板 ID。

- 新增
  - `QoS`（非必填，`Optional[string]`）当前服务合同仅为 Layer 声明空值，创建普通模板时应省略。SDK 将显式值交给服务端判定。
  - `ClientToken`（非必填，非空 `*string`）是创建请求的去重标识。服务支持时，同一账号和 Team 内有效期为首次受理后 24 小时。
- 删除
  - **`RuntimeConfig.SandboxConfig.Generation`（原非必填，`*int32`）是 preview 的运行代际写入参数。按 0.0.1 接口约定，创建普通模板时固定使用二代，Layer 使用独立的创建规则。**
  - **`BuildConfig.EnvdInject.Enabled`（原非必填，`*bool`）是 preview 的 envd 注入开关。0.0.1 的创建和更新合同均省略此输入。**
  - **`BuildConfig.RegistryType`（原非必填，`*string`）0.0.1 的源镜像配置移除此字段。**
  - **`BuildConfig.ACRInstanceID`（原非必填，`*string`）0.0.1 移除指定源 ACR 企业版实例 ID 的参数。**
  - **`BuildConfig.Copy`（原非必填，`*TemplateImageCopyConfig`）0.0.1 移除镜像复制目标配置。**
  - **`BuildConfig.Copy.Enabled`（原非必填，`*bool`）随复制配置移除。是否启用复制。**
  - **`BuildConfig.Copy.Image`（原非必填，`*string`）随复制配置移除。目标镜像地址。**
  - **`BuildConfig.Copy.RegistryType`（原非必填，`*string`）随复制配置移除。目标仓库类型。**
  - **`BuildConfig.Copy.ACRInstanceID`（原非必填，`*string`）随复制配置移除。目标 ACR 企业版实例 ID。**
  - **`BuildConfig.Copy.RegistryConfig`（原非必填，`*TemplateCopyRegistryConfig`）随复制配置移除。** 原可选子项为  `AuthConfig.UserName`、`AuthConfig.Password`（`*string`），`CertConfig.Insecure`（`*bool`），`NetworkConfig.VPCID`、`NetworkConfig.VSwitchID`、`NetworkConfig.SecurityGroupID`（`*string`）。
- 调整
  - **普通模板 `BuildConfig.Steps` 的步骤在 preview 可独立省略 `Type`、`Args`，也可传空步骤。0.0.1 每个步骤须提供 `Type`（`*string` → `string`）和 `Args`（`[]string`），并按 USER、WORKDIR、ENV、RUN 的各自格式填写。非空步骤适用于 linux-amd64，归一化步骤总长度最多 16 KiB。**
  - **`BuildConfig` 及其中的 `Image` 在 preview 可省略，动作与源镜像字段可单独提交。0.0.1 创建普通或 Layer 模板时两项均必填。Layer 的构建仅接受源镜像、仓库和 VPC 配置，运行配置 `RuntimeConfig` 只能省略或显式置空。**
  - **`TeamID`（`*string` → `string`）从普通模板的选填项改为必填。preview 单次创建只需 `sandbox:CreateTemplate`，多规格创建还需 `sandbox:ListTemplates`。0.0.1 按指定 Team 创建一个模板，需 `sandbox:CreateTemplate`。**

出参

- 删除
  - **`result.Template.Profiles`（原可缺，`[]TemplateProfile`）不再汇总各规格成员。** 每项原有 `CPU`（`float64`）、`MemorySize`（`int32`，MB）、`CloudName`、`TemplateID`（`string`），可含 `Status`（`*PublicTemplateStatusInfo`）。其中的 `State`、`FinishedAt`、`Reason.Message` 和 `Reason.Step` 均为可缺的 `*string`。
- 新增
  - `result.Template` 新增必返 `TeamID`、`ResourceTags`（每项含 `TagKey`、`TagValue`）、`Status`（`State` 必返，可含 `FinishedAt`、`Reason.Message`、`Reason.Step`）。
  - `result.Template.QoS`（`*string`）普通模板必返，Layer 模板省略。
  - `result.Template.TemplateType`（`*string`）preview 的写入回执可能只有模板 ID，类型为 `nil`。0.0.1 返回完整模板，普通模板为 `"default"`，Layer 模板为 `"layer"`。
  - 还可返回 `TeamName`、`ResourceGroupID`、`CreatedTime`、`RuntimeConfig`、`BuildConfig`。
  - `RuntimeConfig` 可含 `CPU`、`MemorySize`、`DiskSize`、`AllowInternetAccess`、`AllowedVPCs`、`EgressVPCConfig`（`VPCID`、`VSwitchIDs`、`SecurityGroupID`、`Role`）和 `LogConfig`（`Project`、`Logstore`）。
  - `BuildConfig` 可含 `Image`、`OSType`、`StartCommand`、`ReadyCommand`、`Steps`（`Type`、`Args`）、`InstallStorageClients`、`NetworkConfig`（`VPCID`、`VSwitchID`、`SecurityGroupID`）。
- 调整
  - **`result.Template.Status.State`、`result.Template.ResourceTags[].TagKey` 和 `TagValue` 从可缺的 `*string` 改为必返的 `string`。**
  - **从 preview 多规格回执的 `result.ResponseMetadata.TemplateWrites` 可读取每档的操作、模板 ID、服务请求 ID 和 HTTP 状态。0.0.1 每次处理一个模板，其写请求 ID 在 `result.ResponseMetadata.RequestID`。**
  - 服务在模板回包附加这些字段时，可从 `result.Template` 读取 `RuntimeConfig.SandboxConfig.Generation`、`BuildConfig.EnvdInject.Enabled`、`BuildConfig.ACRInstanceID`、`BuildConfig.Copy`。复制配置含 `Enabled`、`Image`、`RegistryType`、`ACRInstanceID`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - `result.Template.Name`（必返，`*string`）在 preview 的多规格模板回执中返回公开名称。0.0.1 的普通模板和 Layer 模板回执均返回名称。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-get-info" name="sdk-template-get-info"></a><a href="template.md#templategetinfo"><code>client.Template.GetInfo</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `TemplateID`（必填，`string`）在 preview 查询普通模板需 `sandbox:GetTemplate`，查询多规格模板还需 `sandbox:ListTemplates`。0.0.1 用 `sandbox:GetTemplate` 查询指定 ID。按接口约定，可查询二代普通模板及 Layer。**查询一代或代际无法确认的普通模板时返回 404。**

出参

- 删除
  - **`result.Template.Profiles`（原可缺，`[]TemplateProfile`）不再汇总各规格成员。** 每项原有 `CPU`（`float64`）、`MemorySize`（`int32`，MB）、`CloudName`、`TemplateID`（`string`），可含 `Status`（`*PublicTemplateStatusInfo`）。其中的 `State`、`FinishedAt`、`Reason.Message` 和 `Reason.Step` 均为可缺的 `*string`。
- 调整
  - **`result.Template.Status.State`、`result.Template.ResourceTags[].TagKey` 和 `TagValue` 从可缺的 `*string` 改为必返的 `string`。**
  - 服务在模板回包附加这些字段时，可从 `result.Template` 读取 `RuntimeConfig.SandboxConfig.Generation`、`BuildConfig.EnvdInject.Enabled`、`BuildConfig.ACRInstanceID`、`BuildConfig.Copy`。复制配置含 `Enabled`、`Image`、`RegistryType`、`ACRInstanceID`。
  - 普通模板新增必返 `QoS`（`*string`，`economy`、`default`、`performance`）。
  - `Name`、`ResourceTags`、`Status` 改为必返。
  - `RuntimeConfig`、`BuildConfig` 可包含最近一次已受理的更新。
  - preview 的普通模板回执返回传入的 ID。用任一成员 ID 查询多规格模板时，回执返回默认档真实 ID。**0.0.1 的历史模板缺少 ID 时，`TemplateID` 可返回模板名称。**
  - `TemplateType`（`*string`）两版均原样保留非空类型。服务省略该字段或返回空字符串时，SDK 返回 `"default"`。
  - **`Status.State="error"` 也可能表示删除失败。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-list" name="sdk-template-list"></a><a href="template.md#templatelist"><code>client.Template.List</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `Prefix`（非必填，`*string`）仍可按名称前缀区分大小写筛选。0.0.1 在读取每页后按服务返回的模板名筛选，并保留服务游标。preview 多规格按创建时的公开名称筛选。省略或传空字符串时保留其他筛选条件。续页沿用首次传入的前缀。
  - **翻页时使用 0.0.1 为同一查询返回的 `NextToken`（可选，`Optional[string]`）。**

出参

- 删除
  - **`item.Profiles`（原可缺，`[]TemplateProfile`）不再汇总各规格成员。** 每项原有 `CPU`（`float64`）、`MemorySize`（`int32`，MB）、`CloudName`、`TemplateID`（`string`），可含 `Status`（`*PublicTemplateStatusInfo`）。其中的 `State`、`FinishedAt`、`Reason.Message` 和 `Reason.Step` 均为可缺的 `*string`。
- 调整
  - **`item.Status.State`、`item.ResourceTags[].TagKey` 和 `TagValue` 从可缺的 `*string` 改为必返的 `string`。**
  - `page.Templates`（必返，`[]TemplateInfo`）**按 0.0.1 接口约定，列表只包含有权查看的二代普通模板和 Layer。一代及代际无法确认的普通模板不在列表中。**
  - 服务在模板回包附加这些字段时，可从 `item` 读取 `RuntimeConfig.SandboxConfig.Generation`、`BuildConfig.EnvdInject.Enabled`、`BuildConfig.ACRInstanceID`、`BuildConfig.Copy`。复制配置含 `Enabled`、`Image`、`RegistryType`、`ACRInstanceID`。
  - 从 `page.ResponseMetadata.RequestID` 读取本页请求 ID。当本页没有前缀匹配项且服务返回游标时，可以继续读取下一页。
  - 普通模板新增必返 `QoS`（`*string`，`economy`、`default`、`performance`）。
  - `Name`、`ResourceTags`、`Status` 改为必返。
  - `RuntimeConfig`、`BuildConfig` 可包含最近一次已受理的更新。
  - **历史模板缺少 ID 时 `TemplateID` 可返回模板名称。**
  - `TemplateType`（`*string`）两版均原样保留非空类型。服务省略该字段或返回空字符串时，SDK 返回 `"default"`。
  - **`Status.State="error"` 也可能表示删除失败。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-update" name="sdk-template-update"></a><a href="template.md#templateupdate"><code>client.Template.Update</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`RuntimeConfig.SandboxConfig.Generation`（原非必填，`*int32`）是 preview 的运行代际写入参数。0.0.1 的创建和更新合同均省略此输入。**
  - **`BuildConfig.EnvdInject.Enabled`（原非必填，`*bool`）是 preview 的 envd 注入开关。0.0.1 的创建和更新合同均省略此输入。**
  - **`BuildConfig.RegistryType`（原非必填，`*string`）0.0.1 的源镜像配置移除此字段。**
  - **`BuildConfig.ACRInstanceID`（原非必填，`*string`）0.0.1 移除指定源 ACR 企业版实例 ID 的参数。**
  - **`BuildConfig.Copy`（原非必填，`*TemplateImageCopyUpdateConfig`）0.0.1 移除镜像复制目标配置。**
  - **`BuildConfig.Copy.Enabled`（原非必填，`*bool`）随复制配置移除。是否启用复制。**
  - **`BuildConfig.Copy.Image`（原非必填，`*string`）随复制配置移除。目标镜像地址。**
  - **`BuildConfig.Copy.RegistryType`（原非必填，`*string`）随复制配置移除。目标仓库类型。**
  - **`BuildConfig.Copy.ACRInstanceID`（原非必填，`*string`）随复制配置移除。目标 ACR 企业版实例 ID。**
  - **`BuildConfig.Copy.RegistryConfig`（原非必填，`*TemplateCopyRegistryConfig`）随复制配置移除。** 原可选子项为  `AuthConfig.UserName`、`AuthConfig.Password`（`*string`），`CertConfig.Insecure`（`*bool`），`NetworkConfig.VPCID`、`NetworkConfig.VSwitchID`、`NetworkConfig.SecurityGroupID`（`*string`）。
  - **`BuildConfig.OSType`（原非必填，`*string`）0.0.1 只在创建时接受操作系统类型。**
- 调整
  - **普通模板 `BuildConfig.Steps` 的步骤在 preview 可独立省略 `Type`、`Args`，也可传空步骤。0.0.1 每个步骤须提供 `Type`（`*string` → `string`）和 `Args`（`[]string`），并按 USER、WORKDIR、ENV、RUN 的各自格式填写。非空步骤适用于 linux-amd64，归一化步骤总长度最多 16 KiB。**
  - **`QoS`（非必填，`*string` → `Optional[string]`）preview 可传 `eco`、`std`、`pro`，可与运行或构建配置同时更新。0.0.1 普通模板单独更新该字段，取 `economy`、`default` 或 `performance`，传 `Null[string]()` 恢复继承 Team 套餐。**
  - `TemplateID`（必填，`string`）在 preview 需要 `sandbox:GetTemplate` 和 `sandbox:UpdateTemplate`，操作多规格模板还需 `sandbox:ListTemplates`。0.0.1 只需 `sandbox:UpdateTemplate`，按传入的 ID 更新单个模板。**按 0.0.1 接口约定，仅可更新符合条件的二代普通模板。对一代、代际无法确认的普通模板或 Layer，即使只改 `QoS` 也会返回 400。**
  - `RuntimeConfig`（`Optional[TemplateRuntimeUpdateConfig]`）可传 null 恢复默认，也可单独清除其 `CPU`（可提交小数，服务判断规格）、`MemorySize`、`DiskSize`（至少 1 MB）、`AllowInternetAccess`、`AllowedVPCs`、`EgressVPCConfig` 及其 `VPCID`、`VSwitchIDs`、`SecurityGroupID`、`Role`，或 `LogConfig` 及其 `Project`、`Logstore`。
  - `BuildConfig`（`Optional[TemplateBuildUpdateConfig]`）可传 null 清除整组覆盖，保留操作系统类型。也可单独清除 `Image`、`StartCommand`、`ReadyCommand`、`Steps`、`InstallStorageClients`、`NetworkConfig` 及其 `VPCID`、`VSwitchID`、`SecurityGroupID`，或 `RegistryConfig` 及其 `AuthConfig.UserName`、`AuthConfig.Password`、`CertConfig.Insecure`。

出参

- 删除
  - **`result.Template.Profiles`（原可缺，`[]TemplateProfile`）不再汇总各规格成员。** 每项原有 `CPU`（`float64`）、`MemorySize`（`int32`，MB）、`CloudName`、`TemplateID`（`string`），可含 `Status`（`*PublicTemplateStatusInfo`）。其中的 `State`、`FinishedAt`、`Reason.Message` 和 `Reason.Step` 均为可缺的 `*string`。
- 新增
  - `result.Template` 新增必返 `TeamID`、`ResourceTags`（每项含 `TagKey`、`TagValue`）、`Status`（`State` 必返，可含 `FinishedAt`、`Reason.Message`、`Reason.Step`）。
  - `result.Template.QoS`（必返，`*string`）模板套餐，取 `economy`、`default` 或 `performance`。
  - `result.Template.TemplateType`（`*string`）preview 的写入回执可能只有模板 ID，类型为 `nil`。按 0.0.1 接口约定，更新成功时返回 `"default"`。
  - 还可返回 `TeamName`、`ResourceGroupID`、`CreatedTime`、`RuntimeConfig`、`BuildConfig`。
  - `RuntimeConfig` 可含 `CPU`、`MemorySize`、`DiskSize`、`AllowInternetAccess`、`AllowedVPCs`、`EgressVPCConfig`（`VPCID`、`VSwitchIDs`、`SecurityGroupID`、`Role`）和 `LogConfig`（`Project`、`Logstore`）。
  - `BuildConfig` 可含 `Image`、`OSType`、`StartCommand`、`ReadyCommand`、`Steps`（`Type`、`Args`）、`InstallStorageClients`、`NetworkConfig`（`VPCID`、`VSwitchID`、`SecurityGroupID`）。
- 调整
  - **`result.Template.Status.State`、`result.Template.ResourceTags[].TagKey` 和 `TagValue` 从可缺的 `*string` 改为必返的 `string`。**
  - **从 preview 多规格回执的 `result.ResponseMetadata.TemplateWrites` 可读取每档的操作、模板 ID、服务请求 ID 和 HTTP 状态。0.0.1 每次处理一个模板，其写请求 ID 在 `result.ResponseMetadata.RequestID`。**
  - 服务在模板回包附加这些字段时，可从 `result.Template` 读取 `RuntimeConfig.SandboxConfig.Generation`、`BuildConfig.EnvdInject.Enabled`、`BuildConfig.ACRInstanceID`、`BuildConfig.Copy`。复制配置含 `Enabled`、`Image`、`RegistryType`、`ACRInstanceID`。
  - preview 的普通模板回执返回传入的 ID。用任一成员 ID 更新多规格模板时，回执返回默认档真实 ID。**0.0.1 的历史模板缺少 ID 时，返回的 `TemplateID` 可以是名称。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - `result.Template.Name`（必返，`*string`）在 preview 的多规格模板回执中返回公开名称。0.0.1 更新成功时返回普通模板名称。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-delete" name="sdk-template-delete"></a><a href="template.md#templatedelete"><code>client.Template.Delete</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `TemplateID`（必填，`string`）在 preview 需要 `sandbox:GetTemplate` 和 `sandbox:DeleteTemplate`，操作多规格模板还需 `sandbox:ListTemplates`。0.0.1 只需 `sandbox:DeleteTemplate`，按传入的 ID 删除单个模板。按接口约定，删除 Layer 须通过权限和引用检查。**删除一代或代际无法确认的普通模板时返回 404。**

出参

- 调整
  - **从 preview 多规格回执的 `result.ResponseMetadata.TemplateWrites` 可读取每档的操作、模板 ID、服务请求 ID 和 HTTP 状态。0.0.1 每次处理一个模板，其写请求 ID 在 `result.ResponseMetadata.RequestID`。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-operation-error" name="sdk-template-operation-error"></a><code>TemplateOperationError</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 删除
  - **多规格操作异常及其逐档结果。**
  - `TemplateID`（`string`，异常属性）。
  - `FailedTemplateID`（`string`，异常属性）。
  - `RemainingTemplateIDs`（`[]string`，异常属性）。
  - `MissingSizes`（`[]TemplateSize`，异常属性）。
  - `CreationMarker`（`string`，异常属性）。
  - `Cause`（`error`，异常属性）。
  - `TemplateWrites`（`[]TemplateWriteReceipt`，异常属性）。
  - `RequestIDs`（`[]string`，异常属性）。

0.0.1 每次只操作一个模板。服务拒绝时从 `APIError.RequestID` 读取请求 ID。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-list-available" name="sdk-template-list-available"></a><code>client.Template.ListAvailable</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `TeamID`（`string`，必填）。
  - `Limit`（`*int`，非必填）。
  - `NextToken`（`*string`，非必填）。

出参

- 删除
  - **`*AvailableResourcePage`。**
  - `result.Items`（`[]map[string]any`，必返）。
  - `result.NextToken`（`*string`，可缺）。
  - `result.ResponseMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata.StatusCode`（`int`，必返）。
  - `result.ResponseMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.ResponseMetadata.Headers`（`http.Header`，可空）。
  - `result.ResponseMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。

用 [Template 列表](template.md#templatelist) 查询 Team 中可见的云模板。原网关目录中的别名、构建历史和统计信息没有完整对应字段。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-exists" name="sdk-template-exists"></a><code>client.Template.Exists</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `TeamID`（`string`，必填）。
  - `Name`（`string`，必填）。

出参

- 删除
  - **`bool`，存在性判断结果。**

按实际模板 ID 查询详情。若只有名称，可遍历模板列表并逐个核对完整名称。没有别名存在性接口。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-alias-exists" name="sdk-template-alias-exists"></a><code>client.Template.AliasExists</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `TeamID`（`string`，必填）。
  - `Alias`（`string`，必填）。

出参

- 删除
  - **`bool`，存在性判断结果。**

目标接口只提供云模板名和 ID。不要将查无同名模板视作别名可用。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-build" name="sdk-template-build"></a><code>client.Template.Build</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `TeamID`（`string`，必填）。
  - `Template`（`TemplateBuildConfig`，必填）。
  - `Name`（`*string`，非必填）。
  - `Alias`（`*string`，非必填）。
  - `Tags`（`[]string`，非必填）。
  - `CPUCount`（`*float64`，非必填）。
  - `MemoryMB`（`*int`，非必填）。
  - `MinFreeDiskMB`（`*int`，非必填）。
  - `SkipCache`（`bool`，非必填）。
  - `OnBuildLogs`（`func(slog.Record)`，非必填）。

出参

- 删除
  - **`*TemplateBuildResult`。**
  - `result.TemplateID`（`string`，必返）。
  - `result.BuildID`（`string`，必返）。
  - `result.Name`（`string`，必返）。
  - `result.Alias`（`string`，必返）。
  - `result.Tags`（`[]string`，必返）。
  - `result.ExtraFields`（`map[string]any`，可空）。
  - `result.RequestMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata.StatusCode`（`int`，必返）。
  - `result.ResponseMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.ResponseMetadata.Headers`（`http.Header`，可空）。
  - `result.ResponseMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。
  - `result.RequestMetadata.StatusCode`（`int`，必返）。
  - `result.RequestMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.RequestMetadata.Headers`（`http.Header`，可空）。
  - `result.RequestMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.RequestMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。

- 删除
  - **`*TemplateBuildError`，原用于构建申请成功后的错误。**
  - `TemplateID`（`string`，错误字段）。
  - `BuildID`（`string`，错误字段）。
  - `RequestMetadata`（`ResponseMetadata`，错误字段）。
  - `ResponseMetadata`（`ResponseMetadata`，错误字段）。
  - `Err`（`error`，错误字段）。

改用 [创建模板](template.md#templatecreate) 提交镜像和构建步骤，再按模板 ID 查询状态。创建成功仅表示已受理。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-build-in-background" name="sdk-template-build-in-background"></a><code>client.Template.BuildInBackground</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `TeamID`（`string`，必填）。
  - `Template`（`TemplateBuildConfig`，必填）。
  - `Name`（`*string`，非必填）。
  - `Alias`（`*string`，非必填）。
  - `Tags`（`[]string`，非必填）。
  - `CPUCount`（`*float64`，非必填）。
  - `MemoryMB`（`*int`，非必填）。
  - `MinFreeDiskMB`（`*int`，非必填）。
  - `SkipCache`（`bool`，非必填）。
  - `OnBuildLogs`（`func(slog.Record)`，非必填）。

出参

- 删除
  - **`*TemplateBuildResult`。**
  - `result.TemplateID`（`string`，必返）。
  - `result.BuildID`（`string`，必返）。
  - `result.Name`（`string`，必返）。
  - `result.Alias`（`string`，必返）。
  - `result.Tags`（`[]string`，必返）。
  - `result.ExtraFields`（`map[string]any`，可空）。
  - `result.RequestMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata.StatusCode`（`int`，必返）。
  - `result.ResponseMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.ResponseMetadata.Headers`（`http.Header`，可空）。
  - `result.ResponseMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。
  - `result.RequestMetadata.StatusCode`（`int`，必返）。
  - `result.RequestMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.RequestMetadata.Headers`（`http.Header`，可空）。
  - `result.RequestMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.RequestMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。

- 删除
  - **`*TemplateBuildError`，原用于构建申请成功后的错误。**
  - `TemplateID`（`string`，错误字段）。
  - `BuildID`（`string`，错误字段）。
  - `RequestMetadata`（`ResponseMetadata`，错误字段）。
  - `ResponseMetadata`（`ResponseMetadata`，错误字段）。
  - `Err`（`error`，错误字段）。

目标创建请求受理后会返回模板信息。保存模板 ID，后续按该 ID 查询构建状态。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-get-build-status" name="sdk-template-get-build-status"></a><code>client.Template.GetBuildStatus</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `TeamID`（`string`，必填）。
  - `TemplateID`（`string`，必填）。
  - `BuildID`（`string`，必填）。
  - `LogsOffset`（`*int`，非必填）。

出参

- 删除
  - **`*TemplateBuildStatusResult`。**
  - `result.TemplateID`（`string`，必返）。
  - `result.BuildID`（`string`，必返）。
  - `result.Status`（`string`，必返）。
  - `result.Logs`（`[]string`，必返）。
  - `result.LogEntries`（`[]map[string]any`，必返）。
  - `result.Reason`（`Optional[map[string]any]`，可缺）。
  - `result.ExtraFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata.StatusCode`（`int`，必返）。
  - `result.ResponseMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.ResponseMetadata.Headers`（`http.Header`，可空）。
  - `result.ResponseMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。

用模板详情中的 `result.Template.Status.State` 查看当前状态。目标接口没有按构建 ID 查询某次日志的等价方法。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-build-logger" name="sdk-template-build-logger"></a><code>sandbox.DefaultBuildLogger</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `minLevel`（`*slog.Level`，非必填）。

出参

- 删除
  - **`func(slog.Record)`，构建日志回调。**

0.0.1 不再按构建 ID 读取日志。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-get-tags" name="sdk-template-get-tags"></a><code>client.Template.GetTags</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `TeamID`（`string`，必填）。
  - `TemplateID`（`string`，必填）。

出参

- 删除
  - **`*TemplateTagsResult`。**
  - `result.Items`（`[]map[string]any`，必返）。
  - `result.Items[i]["tag"]`（`string`，必返）。
  - `result.Items[i]["buildID"]`（`string`，必返）。
  - `result.Items[i]["createdAt"]`（`string`，必返）。
  - `result.ResponseMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata.StatusCode`（`int`，必返）。
  - `result.ResponseMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.ResponseMetadata.Headers`（`http.Header`，可空）。
  - `result.ResponseMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。

构建标签与资源标签用途不同。资源标签无法还原某次构建的别名。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-assign-tags" name="sdk-template-assign-tags"></a><code>client.Template.AssignTags</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `TeamID`（`string`，必填）。
  - `TargetName`（`string`，必填）。
  - `Tags`（`[]string`，必填）。

出参

- 删除
  - **`*AssignedTemplateTags`。**
  - `result.BuildID`（`string`，必返）。
  - `result.Tags`（`[]string`，必返）。
  - `result.ExtraFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata.StatusCode`（`int`，必返）。
  - `result.ResponseMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.ResponseMetadata.Headers`（`http.Header`，可空）。
  - `result.ResponseMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。

需要固定版本时保存实际的模板 ID。资源标签不指向构建 ID。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-remove-tags" name="sdk-template-remove-tags"></a><code>client.Template.RemoveTags</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `TeamID`（`string`，必填）。
  - `Name`（`string`，必填）。
  - `Tags`（`[]string`，必填）。

出参

- 删除
  - **`*OperationSuccessResult`。**
  - `result.Code`（`*string`，可缺）。
  - `result.Message`（`*string`，可缺）。
  - `result.RequestID`（`*string`，可缺）。
  - `result.ExtraFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata.StatusCode`（`int`，必返）。
  - `result.ResponseMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.ResponseMetadata.Headers`（`http.Header`，可空）。
  - `result.ResponseMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。

目标接口没有移除构建别名的操作。不要用删除模板来代替。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-builder" name="sdk-recipe-builder"></a><code>sandbox.NewTemplateRecipe(...)</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `options`（`*RecipeOptions`，可传 nil）。
  - `options.FileContextPath`（`string`，非必填）。
  - `options.FileIgnorePatterns`（`[]string`，非必填）。

出参

- 删除
  - **`*RecipeBuilder`。**

改用 `cfg, err := sandbox.FromImage(image)`。下列构建器方法改用同名包函数，参数与用法见[镜像配方](recipes.md)。

  - `builder.FromImage` → `sandbox.FromImage`。
  - `builder.FromDebianImage` → `sandbox.FromDebianImage`。
  - `builder.FromUbuntuImage` → `sandbox.FromUbuntuImage`。
  - `builder.FromFedoraImage` → `sandbox.FromFedoraImage`。
  - `builder.FromAlpineImage` → `sandbox.FromAlpineImage`。
  - `builder.FromArchImage` → `sandbox.FromArchImage`。
  - `builder.FromNodeImage` → `sandbox.FromNodeImage`。
  - `builder.FromBunImage` → `sandbox.FromBunImage`。
  - `builder.FromPythonImage` → `sandbox.FromPythonImage`。
  - `builder.FromBaseImage` → `sandbox.FromBaseImage`。

普通模板和 Layer 均要求镜像。以下两个 Go 助手已移除，直接填写 `TemplateBuildConfig.Image`。

  - `sandbox.EmptyTemplateBuildConfig()` 无入参，原返回 `TemplateBuildConfig`。
  - `cfg.WithImage(image string)` 要求填写镜像字符串，原返回 `TemplateBuildConfig`。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-from-template" name="sdk-recipe-from-template"></a><code>builder.FromTemplate</code><br><code>sandbox.FromTemplate</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `template`（`string`，必填）。

出参

- 删除
  - **`(TemplateBuildConfig, error)`，以另一模板为基础的配方。**

先在构建环境中生成目标地域可拉取的镜像，随后按[镜像配方](recipes.md)创建模板。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-from-dockerfile" name="sdk-recipe-from-dockerfile"></a><code>builder.FromDockerfile</code><br><code>sandbox.FromDockerfile</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `contentOrPath`（`string`，必填）。

出参

- 删除
  - **`(TemplateBuildConfig, error)`，从 Dockerfile 解析的配方。**

先在构建环境中生成目标地域可拉取的镜像，随后按[镜像配方](recipes.md)创建模板。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-from-aws" name="sdk-recipe-from-aws"></a><code>builder.FromAWSRegistry</code><br><code>sandbox.FromAWSRegistry</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `image`（`string`，必填）。
  - `accessKeyID`（`string`，必填）。
  - `secretAccessKey`（`string`，必填）。
  - `region`（`string`，必填）。

出参

- 删除
  - **`(TemplateBuildConfig, error)`，含 AWS 仓库配置的配方。**

先在构建环境中生成目标地域可拉取的镜像，随后按[镜像配方](recipes.md)创建模板。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-from-gcp" name="sdk-recipe-from-gcp"></a><code>builder.FromGCPRegistry</code><br><code>sandbox.FromGCPRegistry</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `image`（`string`，必填）。
  - `serviceAccountJSON`（`any`，必填，接受文件路径 `string` 或服务账号对象 `map[string]any`、`map[string]string`）。

出参

- 删除
  - **`(TemplateBuildConfig, error)`，含 GCP 仓库配置的配方。**

先在构建环境中生成目标地域可拉取的镜像，随后按[镜像配方](recipes.md)创建模板。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-builder-skip-cache" name="sdk-recipe-builder-skip-cache"></a><code>builder.SkipCache</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - 无入参。

出参

- 删除
  - **`*RecipeBuilder`，带缓存设置的构建器。**

目标创建请求没有跳过缓存的字段。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-skip-cache" name="sdk-recipe-skip-cache"></a><code>cfg.SkipCache</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - 无入参。

出参

- 删除
  - **`(TemplateBuildConfig, error)`，带缓存设置的配方。**

目标创建请求没有逐步骤的缓存开关。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-copy" name="sdk-recipe-copy"></a><code>cfg.CopyFiles</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `src`（`any`，必填，接受 `string` 或 `[]string`）。
  - `dest`（`string`，必填）。
  - `options`（`...RecipeCopyOptions`，非必填）。
  - `options.ForceUpload`（`*bool`，非必填）。
  - `options.User`（`string`，非必填）。
  - `options.Mode`（`*int`，非必填）。
  - `options.ResolveSymlinks`（`*bool`，非必填）。
  - `options.Gzip`（`*bool`，非必填）。

出参

- 删除
  - **`(TemplateBuildConfig, error)`，本机文件 COPY 步骤。**

先在构建环境中生成目标地域可拉取的镜像，随后按[镜像配方](recipes.md)创建模板。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-copy-items" name="sdk-recipe-copy-items"></a><code>cfg.CopyItems</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `items`（`[]RecipeCopyItem`，必填）。
  - `items[].Src`（`any`，必填，接受 `string` 或 `[]string`）。
  - `items[].Dest`（`string`，必填）。
  - `items[].ForceUpload`（`*bool`，非必填）。
  - `items[].User`（`string`，非必填）。
  - `items[].Mode`（`*int`，非必填）。
  - `items[].ResolveSymlinks`（`*bool`，非必填）。
  - `items[].Gzip`（`*bool`，非必填）。

出参

- 删除
  - **`(TemplateBuildConfig, error)`，批量 COPY 步骤。**

先在构建环境中生成目标地域可拉取的镜像，随后按[镜像配方](recipes.md)创建模板。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-to-json" name="sdk-recipe-to-json"></a><code>cfg.ToJSON</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - 无入参。

出参

- 删除
  - **`(string, error)`，网关配方的 JSON 文本。**

可在应用中保存创建模板用的镜像和步骤。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-recipe-to-dockerfile" name="sdk-recipe-to-dockerfile"></a><code>cfg.ToDockerfile</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - 无入参。

出参

- 删除
  - **`(string, error)`，Dockerfile 文本。**

需要 Dockerfile 时请维护原始构建文件。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-create" name="sdk-team-create"></a><a href="team.md#teamcreate"><code>client.Team.Create</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`QoS`（非必填，`*string`）preview 接受 `eco`、`std`、`pro`、`ent`。0.0.1 使用 `economy`、`default`、`performance`，升级时按目标套餐选值。**


出参

- 新增
  - `result.Team.Plan`（可缺，`*string`）可单独读取服务返回的套餐字段，和 `result.Team.QoS` 分别取值。
- 调整
  - `Team.QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-get-info" name="sdk-team-get-info"></a><a href="team.md#teamgetinfo"><code>client.Team.GetInfo</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 新增
  - `result.Team.Plan`（可缺，`*string`）可单独读取服务返回的套餐字段，和 `result.Team.QoS` 分别取值。
  - `ExtraFields` 与 `Team.ExtraFields`（`map[string]any`）可分别包含服务在结果或团队对象上额外返回的字段。
- 调整
  - `Team.QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-list" name="sdk-team-list"></a><a href="team.md#teamlist"><code>client.Team.List</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`PageNumber`（原非必填，`*int32`）是 preview 的独立页码参数，与 `NextToken` 互斥。**

- 调整
  - `NextToken`（非必填，`Optional[string]`）两版查询首页时均可省略，用 `page.NextPage(ctx)` 续页，直至返回 `io.EOF`。**preview 将上一页给出的页码字符串（如 `"2"`）作为 `pageNumber` 发送。0.0.1 手动续页时须原样传回本版同一查询返回的游标。**
  - **`QoS`（非必填，`*string`）preview 接受 `eco`、`std`、`pro`、`ent`。0.0.1 使用 `economy`、`default`、`performance`，升级时按目标套餐选值。**

出参

- 新增
  - `item.Plan`（可缺，`*string`）可单独读取服务返回的套餐字段，和 `item.QoS` 分别取值。
- 删除
  - **`page.ResponseMetadata.EnvelopeFields` 不再含 `pageNumber`、`pageSize`、`total`。**
- 调整
  - `page.NextToken`（可缺，`*string`）preview 返回下一页的页号字符串，如 `"2"`。0.0.1 返回服务游标。指针为 `nil` 或指向空字符串表示没有下一页。
  - **`page.Total`、`page.MaxResults` 可缺。**
  - **缺少 `Teams` 的页返回带本页的 `*PaginationError`。**
  - 项目的 `QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-update" name="sdk-team-update"></a><a href="team.md#teamupdate"><code>client.Team.Update</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`QoS`（非必填，`*string`）preview 接受 `eco`、`std`、`pro`、`ent`。0.0.1 使用 `economy`、`default`、`performance`，升级时按目标套餐选值。**


出参

- 新增
  - `result.Team.Plan`（可缺，`*string`）可单独读取服务返回的套餐字段，和 `result.Team.QoS` 分别取值。
- 调整
  - `Team.QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-delete" name="sdk-team-delete"></a><a href="team.md#teamdelete"><code>client.Team.Delete</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-create" name="sdk-apikey-create"></a><a href="api-key.md#apikeycreate"><code>client.APIKey.Create</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（`*string` → `string`）从可省略改为必填，用于目标 POP 路径。**

出参

- 新增
  - `result.APIKey.TeamPlan`（可缺，`*string`）可单独读取服务返回的套餐字段，和 `result.APIKey.TeamQoS` 分别取值。
- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-get-info" name="sdk-apikey-get-info"></a><a href="api-key.md#apikeygetinfo"><code>client.APIKey.GetInfo</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（`*string` → `string`）从可省略改为必填，用于目标 POP 路径。**

出参

- 新增
  - `result.APIKey.TeamPlan`（可缺，`*string`）可单独读取服务返回的套餐字段，和 `result.APIKey.TeamQoS` 分别取值。
- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-list" name="sdk-apikey-list"></a><a href="api-key.md#apikeylist"><code>client.APIKey.List</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`PageNumber`（原非必填，`*int32`）是 preview 的独立页码参数，与 `NextToken` 互斥。**

- 调整
  - `NextToken`（非必填，`Optional[string]`）两版查询首页时均可省略，用 `page.NextPage(ctx)` 续页，直至返回 `io.EOF`。**preview 将上一页给出的页码字符串（如 `"2"`）作为 `pageNumber` 发送。0.0.1 手动续页时须原样传回本版同一查询返回的游标。**
  - **`TeamID`（`*string` → `string`）从可省略改为必填，用于目标 POP 路径。**

出参

- 新增
  - `item.TeamPlan`（可缺，`*string`）可单独读取服务返回的套餐字段，和 `item.TeamQoS` 分别取值。
- 删除
  - **`page.ResponseMetadata.EnvelopeFields` 不再含 `pageNumber`、`pageSize`、`total`。**
- 调整
  - `page.NextToken`（可缺，`*string`）preview 返回下一页的页号字符串，如 `"2"`。0.0.1 返回服务游标。指针为 `nil` 或指向空字符串表示没有下一页。
  - **`page.MaxResults`（`*int32`）由必返改为可缺。**
  - **缺少 `APIKeys` 的页返回带本页的 `*PaginationError`。**
  - 项目的 `TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-update" name="sdk-apikey-update"></a><a href="api-key.md#apikeyupdate"><code>client.APIKey.Update</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（`*string` → `string`）从可省略改为必填，用于目标 POP 路径。**
  - `APIKeyID`（必填，`string`）两版都需要 `sandbox:UpdateApiKey`。preview 另传 `TeamID` 时还需 `sandbox:DescribeApiKey`。0.0.1 由服务按路径校验归属。

出参

- 新增
  - `result.APIKey.TeamPlan`（可缺，`*string`）可单独读取服务返回的套餐字段，和 `result.APIKey.TeamQoS` 分别取值。
- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-reset" name="sdk-apikey-reset"></a><a href="api-key.md#apikeyreset"><code>client.APIKey.Reset</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（`*string` → `string`）从可省略改为必填，用于目标 POP 路径。**
  - `APIKeyID`（必填，`string`）两版都需要 `sandbox:ResetApiKey`。preview 另传 `TeamID` 时还需 `sandbox:DescribeApiKey`。0.0.1 由服务按路径校验归属。

出参

- 新增
  - `result.APIKey.TeamPlan`（可缺，`*string`）可单独读取服务返回的套餐字段，和 `result.APIKey.TeamQoS` 分别取值。
- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-delete" name="sdk-apikey-delete"></a><a href="api-key.md#apikeydelete"><code>client.APIKey.Delete</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（`*string` → `string`）从可省略改为必填，用于目标 POP 路径。**
  - `APIKeyID`（必填，`string`）两版都需要 `sandbox:DeleteApiKey`。preview 另传 `TeamID` 时还需 `sandbox:DescribeApiKey`。0.0.1 由服务按路径校验归属。

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-quota-get-info" name="sdk-quota-get-info"></a><a href="quota.md#quotagetinfo"><code>client.Quota.GetInfo</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - **`Usage.MemorySize`（可缺，MB）从 `*float64` 改为 `*int32`。**
  - `Quota.CPU`（可缺）**`*int32` → `*float64`**。
  - `Quota` 的 **`MemorySize`（可缺，MB）从 `*int64` 改为 `*int32`，可返回 1537 这样的整 MB 值。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-quota-list" name="sdk-quota-list"></a><a href="quota.md#quotalist"><code>client.Quota.List</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - `Quotas[].CPU`（可缺）**`*int32` → `*float64`**。
  - 每项配额的 **`MemorySize`（可缺，MB）从 `*int64` 改为 `*int32`，可返回 1537 这样的整 MB 值。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-quota-update" name="sdk-quota-update"></a><a href="quota.md#quotaupdate"><code>client.Quota.Update</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`CPU`（非必填）`*int32` → `*float64`**。服务决定可用的核数。
  - **四项并发参数从 `Optional[int32]` 改为 `*int32`，nil 表示省略，分别是 `CreateSnapshotConcurrency`、`PauseConcurrency`、`CreateSandboxConcurrency`、`ResumeConcurrency`。**
  - **`MemorySize`（非必填，MB）从 `*int64` 改为 `*int32`。** preview 要求正值可换算为整 GB。0.0.1 以 MB 提交，由服务判断可用范围。
  - 0 的取值不变，传 -1 时须同时传 `CPU=-1`。

出参

- 调整
  - **`Usage` 从可缺的 `*QuotaUsageInfo` 改为必返的 `QuotaUsageInfo`。**
  - **`Usage.MemorySize`（可缺，MB）从 `*float64` 改为 `*int32`。**
  - `Quota.CPU`（可缺）**`*int32` → `*float64`**。
  - `Quota` 的 **`MemorySize`（可缺，MB）从 `*int64` 改为 `*int32`，可返回 1537 这样的整 MB 值。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-quota-delete" name="sdk-quota-delete"></a><a href="quota.md#quotadelete"><code>client.Quota.Delete</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-create" name="sdk-volume-create"></a><a href="volume.md#volumecreate"><code>client.Volume.Create</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **传入 `VPCConfig` 后，其中的 `VPCID`、`SecurityGroupID` 从非必填的 `*string` 改为必填的 `string`。`VSwitchIDs`（`[]string`）也改为必填。**
  - **选用相应存储时，`OSSVolumeConfig.BucketName`、`AgenticBucketVolumeConfig.AgenticBucket`、`AgenticBucketVolumeConfig.BucketName` 和 `AgenticFSVolumeConfig.ServerAddr` 均从非必填的 `*string` 改为必填的 `string`。**
  - **`JuiceFSVolumeConfig`（非必填）在 preview 可传空对象，或只传五个字段中的任意几项。0.0.1 选用 JuiceFS 后，`Name`、`BaseURL`、`Token`（`string`）均为必填。`RemoteDir`（`*string`）和 `Args`（`[]string`）仍为选填。**
  - `OSSVolumeConfig.Endpoint`（`*string` → `string`）**选用 OSS 时由可省略改为必填。** 填写 OSS 服务地址。
  - `AgenticBucketVolumeConfig.Endpoint`（`*string` → `string`）**选用 Agentic Bucket 时由可省略改为必填。** 填写该存储服务的地址。

出参

- 删除
  - **`result.Volume.Token`、`result.Volume.Domain`（原可缺或空，`Optional[string]`）是 preview 在服务实际返回时提供的卷内容服务令牌和域名，独立于 JuiceFS 挂载配置。0.0.1 卷响应未声明这两个顶层字段。**
  - **`result.Volume.JuiceFSVolumeConfig.Token`（原可缺，`*string`）在 preview 可读取服务返回的 JuiceFS 挂载令牌。0.0.1 将此字段声明为只写，未提供响应读取入口。**

- 调整
  - 返回 OSS 配置时，**`OSSVolumeConfig.BucketName` 从可缺的 `*string` 改为必返的 `string`**，`OSSVolumeConfig.Endpoint`（`*string`）也改为必返。
  - 返回 Agentic Bucket 配置时，`AgenticBucketVolumeConfig.AgenticBucket`、`BucketName`、`Endpoint`（`*string`）改为必返。
  - 返回 JuiceFS 配置时，`JuiceFSVolumeConfig.Name`、`BaseURL`（`*string`）改为必返。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-get-info" name="sdk-volume-get-info"></a><a href="volume.md#volumegetinfo"><code>client.Volume.GetInfo</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 删除
  - **`result.Volume.Token`、`result.Volume.Domain`（原可缺或空，`Optional[string]`）是 preview 在服务实际返回时提供的卷内容服务令牌和域名，独立于 JuiceFS 挂载配置。0.0.1 卷响应未声明这两个顶层字段。**
  - **`result.Volume.JuiceFSVolumeConfig.Token`（原可缺，`*string`）在 preview 可读取服务返回的 JuiceFS 挂载令牌。0.0.1 将此字段声明为只写，未提供响应读取入口。**

- 调整
  - 返回 OSS 配置时，**`OSSVolumeConfig.BucketName` 从可缺的 `*string` 改为必返的 `string`**，`OSSVolumeConfig.Endpoint`（`*string`）也改为必返。
  - 返回 Agentic Bucket 配置时，`AgenticBucketVolumeConfig.AgenticBucket`、`BucketName`、`Endpoint`（`*string`）改为必返。
  - 返回 JuiceFS 配置时，`JuiceFSVolumeConfig.Name`、`BaseURL`（`*string`）改为必返。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-list" name="sdk-volume-list"></a><a href="volume.md#volumelist"><code>client.Volume.List</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（`*string` → `string`）从可省略改为必填，用于目标 POP 路径。**

出参

- 删除
  - **`item.Token`、`item.Domain`（原可缺或空，`Optional[string]`）是 preview 在服务实际返回时提供的卷内容服务令牌和域名，独立于 JuiceFS 挂载配置。0.0.1 卷响应未声明这两个顶层字段。**
  - **`item.JuiceFSVolumeConfig.Token`（原可缺，`*string`）在 preview 可读取服务返回的 JuiceFS 挂载令牌。0.0.1 将此字段声明为只写，未提供响应读取入口。**

- 调整
  - 返回 OSS 配置时，**`OSSVolumeConfig.BucketName` 从可缺的 `*string` 改为必返的 `string`**，`OSSVolumeConfig.Endpoint`（`*string`）也改为必返。
  - 返回 Agentic Bucket 配置时，`AgenticBucketVolumeConfig.AgenticBucket`、`BucketName`、`Endpoint`（`*string`）改为必返。
  - 返回 JuiceFS 配置时，`JuiceFSVolumeConfig.Name`、`BaseURL`（`*string`）改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-update" name="sdk-volume-update"></a><a href="volume.md#volumeupdate"><code>client.Volume.Update</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **选用相应存储时，`OSSVolumeConfig.BucketName`、`AgenticBucketVolumeConfig.AgenticBucket`、`AgenticBucketVolumeConfig.BucketName` 和 `AgenticFSVolumeConfig.ServerAddr` 均从非必填的 `*string` 改为必填的 `string`。**
  - **`JuiceFSVolumeConfig`（非必填）在 preview 可传空对象，或只传五个字段中的任意几项。0.0.1 选用 JuiceFS 后，`Name`、`BaseURL`、`Token`（`string`）均为必填。`RemoteDir`（`*string`）和 `Args`（`[]string`）仍为选填。**
  - `OSSVolumeConfig.Endpoint`（`*string` → `string`）**选用 OSS 时由可省略改为必填。** 填写 OSS 服务地址。
  - `AgenticBucketVolumeConfig.Endpoint`（`*string` → `string`）**选用 Agentic Bucket 时由可省略改为必填。** 填写该存储服务的地址。
  - **`VPCConfig` 从 `*UpdateVolumeVPCConfig` 改为 `Optional[UpdateVolumeVPCConfig]`。** 省略保留，传 `sandbox.Null[sandbox.UpdateVolumeVPCConfig]()` 清除。传新配置时整体替换，`VPCID`、`SecurityGroupID` 从非必填的 `*string` 改为必填的 `string`。`VSwitchIDs`（`[]string`）改为必填。可单独传入 `Role`（`Optional[string]`），用 `sandbox.Null[string]()` 清除。

出参

- 删除
  - **`result.Volume.Token`、`result.Volume.Domain`（原可缺或空，`Optional[string]`）是 preview 在服务实际返回时提供的卷内容服务令牌和域名，独立于 JuiceFS 挂载配置。0.0.1 卷响应未声明这两个顶层字段。**
  - **`result.Volume.JuiceFSVolumeConfig.Token`（原可缺，`*string`）在 preview 可读取服务返回的 JuiceFS 挂载令牌。0.0.1 将此字段声明为只写，未提供响应读取入口。**

- 调整
  - 返回 OSS 配置时，**`OSSVolumeConfig.BucketName` 从可缺的 `*string` 改为必返的 `string`**，`OSSVolumeConfig.Endpoint`（`*string`）也改为必返。
  - 返回 Agentic Bucket 配置时，`AgenticBucketVolumeConfig.AgenticBucket`、`BucketName`、`Endpoint`（`*string`）改为必返。
  - 返回 JuiceFS 配置时，`JuiceFSVolumeConfig.Name`、`BaseURL`（`*string`）改为必返。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-delete" name="sdk-volume-delete"></a><a href="volume.md#volumedelete"><code>client.Volume.Delete</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-list-available" name="sdk-volume-list-available"></a><code>client.Volume.ListAvailable</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - `TeamID`（`string`，必填）。

出参

- 删除
  - **`*AvailableResourcePage`。**
  - `result.Items`（`[]map[string]any`，必返）。
  - `result.NextToken`（`*string`，可缺）。
  - `result.ResponseMetadata`（`ResponseMetadata`，必返）。
  - `result.ResponseMetadata.StatusCode`（`int`，必返）。
  - `result.ResponseMetadata.RequestID`（`string`，缺失时为空字符串）。
  - `result.ResponseMetadata.Headers`（`http.Header`，可空）。
  - `result.ResponseMetadata.EnvelopeFields`（`map[string]any`，可空）。
  - `result.ResponseMetadata.TemplateWrites`（`[]TemplateWriteReceipt`，可空）。

用 [Volume 列表](volume.md#volumelist) 按 Team 查询已注册的卷。它使用 RAM 签名，返回结构和可见范围与网关目录不同。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-snapshot-create" name="sdk-snapshot-create"></a><a href="snapshot.md#snapshotcreate"><code>client.Snapshot.Create</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 新增
  - `SnapshotRetention`（非必填，`*int64`，秒）为保留时长，省略用服务默认值。
  - `ClientToken`（非必填，非空 `*string`）是创建请求的去重标识。服务支持时，同一账号和 Team 内有效期为首次受理后 24 小时。
- 调整
  - `SandboxID`（必填，`string`）preview 接受由 `client.Sandbox.Create` 创建的二代实例 ID。**0.0.1 要求源实例属于当前 Team、由 POP 创建且当前身份有权访问。按接口约定，创建来源为 E2B、缺失或未知的可见实例返回 403。**

出参

- 删除
  - **`result.Snapshot.Names`（原可缺或空，`Optional[[]string]`）在 preview 可读取服务返回的完整名称数组。0.0.1 的快照模型只声明单个名称 `Name`。**

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-snapshot-get-info" name="sdk-snapshot-get-info"></a><a href="snapshot.md#snapshotgetinfo"><code>client.Snapshot.GetInfo</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 删除
  - **`result.Snapshot.Names`（原可缺或空，`Optional[[]string]`）在 preview 可读取服务返回的完整名称数组。0.0.1 的快照模型只声明单个名称 `Name`。**

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-snapshot-list" name="sdk-snapshot-list"></a><a href="snapshot.md#snapshotlist"><code>client.Snapshot.List</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（`*string` → `string`）从可省略改为必填，用于目标 POP 路径。**
  - **翻页时使用 0.0.1 为同一查询返回的 `NextToken`（可选，`Optional[string]`）。**
  - `MaxResults`（非必填，`*int32`）默认 20，两版接受 int32，实际每页数量由服务决定。

出参

- 删除
  - **`item.Names`（原可缺或空，`Optional[[]string]`）在 preview 可读取服务返回的完整名称数组。0.0.1 的快照模型只声明单个名称 `Name`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-snapshot-delete" name="sdk-snapshot-delete"></a><a href="snapshot.md#snapshotdelete"><code>client.Snapshot.Delete</code></a><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`SnapshotID`（必填，`string`）指向已过期但仍有记录的快照时，原可删除，0.0.1 约定返回 `*APIError`（404）。**

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**

</td>
</tr>
</tbody>
</table>
