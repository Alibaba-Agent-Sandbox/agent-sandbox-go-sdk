# Go SDK 从 0.0.1-preview 到 0.0.1 的变化

## 逐方法入参和出参

字段名使用 Go 写法。列表的“项目”指当前页的一项。表中“必返”指成功响应一定有值，两版沿用相同的 Go 字段类型。“新增”也包括 preview 已有、到 0.0.1 才能使用或返回的参数/字段。0.0.1 使用地域的 `2026-12-15` 接口。[Python 方法和类型对照](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/0.0.1/docs/versions.md)

<table>
<thead><tr><th align="left">方法</th><th align="left">变化</th></tr></thead>
<tbody>
<tr>
<td valign="top"><a id="sdk-new-client" name="sdk-new-client"></a><code>NewClient(Config)</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`APIKey`（原选填，`string`）0.0.1 的 Sandbox 管控调用改用 RAM 签名。** 实例指标 `GetMetrics` 仍使用 Team API Key，可在调用时传 `GetMetricsOptions.APIParams.APIKey` 或为对应的指标地址配置 `E2B_API_KEY`。
  - **`APIKeyTeamID`（原选填，`string`）原用于绑定 Team API Key 所属的 Team。** 各方法要求的 `TeamID` 仍需填写。
  - **`CreateAPIKeyIfMissing`（原选填，`bool`）preview 仅在明确开启且没有有效 Key 时尝试创建。0.0.1 管控调用无需查找或创建 Team Key。**
  - **`SandboxEndpoint`（原选填，`string`）preview 的 Team Key 网关地址。**
  - **`Domain`（原选填，`string`）preview 的 Team Key 网关基础域名。**
  - **`SandboxURL`（原选填，`string`）preview 的默认 envd 地址。** 0.0.1 可按实例设置 `DataConnection.URL` 和 `DataConnection.DirectURL`。
  - **`Debug`（原选填，`bool`）preview 用于开启 HTTP 诊断。**
- 调整
  - `Endpoint` 或 `APIURL`（`string`，至少填一项）两版均可使用同一个标准公网地域 POP 地址，如 `sandbox.cn-hangzhou.aliyuncs.com`。preview 据此选择同地域的 Team Key 网关，0.0.1 直接向 POP 发送管控请求。
  - `Credential`（选填，`CredentialProvider`）两版均可传入同一个 RAM 凭据提供者，省略时使用阿里云默认凭据链。
  - **`Retries`（选填）从 `*int` 改为 `int`，默认 `0`。0.0.1 的限流重试适用于重连和实例指标查询，不再覆盖普通 GET 请求。**
  - preview 仅配置 RAM 凭据时，SDK 按需通过 `sandbox:ListApiKeys` 和 `sandbox:DescribeApiKey` 查找指定 Team 中的 Key。有效 Key 须恰好有一把，且能读取明文。**0.0.1 要求调用者的 RAM 身份具备对应的 Sandbox 操作权限。仅有查找 Key 的权限不足以管理实例。**

出参

- 删除
  - **0.0.1 不再提供 `client.WithOptions(...)` 和 `sb.WithOptions(...)`。** 如需切换 RAM 身份或地域地址，使用对应的 `Credential` 和 `Endpoint` 或 `APIURL` 创建客户端。
  - **移除自动查找 Team Key 时返回的 `TeamKeyError`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-create" name="sdk-sandbox-create"></a><code>client.Sandbox.Create</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`MCP`（原选填，`map[string]any`）原样提交 MCP 服务配置，包含显式空对象。0.0.1 创建请求未定义该参数。**
  - **`IAM.Tokens`（原选填，按名称索引的 `SandboxIAMToken`）的每项包含字符串 `Audience` 和 `TokenType`。0.0.1 仅保留托管身份配置。**
  - **`Network.HTTPSPorts`（原选填，`[]int`）在 preview 可提交端口列表。0.0.1 创建请求未定义该字段。**
  - **`AutoPauseMemory`（原选填，`*bool`）可在 preview 区分省略、显式 true 和 false。0.0.1 使用 `OnTimeout` 选择到期动作。**
  - **`Secure`（原选填，`*bool`）和 `IAM.ManagedIdentity.OAuth.Jwt`（原选填，`*string`）。** 目标创建合同要求返回实例访问令牌，用户断言改用 `UserAssertionRef` 引用。
  - **preview 专用的存储和角色 metadata** 使用对应的卷、网络或身份结构迁移。创建时两版均可用 `LayerTemplateMounts` 挂载 Layer。
- 新增
  - `IAM.ManagedIdentity.OAuth.UserAssertionRef`（选填，`*string`）及提供商的 `CredentialRef`（选填，`*string`）可传凭据引用。用户委托提供商还可填 `Scopes` 和 `CustomParameters`。
  - `ClientToken`（选填，非空 `*string`）是创建请求的去重标识。服务支持时，同一账号和 Team 内有效期为首次受理后 24 小时。
  - `IdleTimeout`、`PausedRetention`（选填，`*int64`，秒）分别为空闲时限和暂停保留时间。空闲时限至少为 1 且小于总时长，1–59 秒的总时长按 60 秒计算。
  - `ResourceTags`（选填，`[]ResourceTag`），每项必填非空 `TagKey` 和可为空字符串的 `TagValue`。
- 调整
  - 两版均须从 `TemplateID`、`TemplateName`、`SnapshotID`、`SnapshotName` 中选择一项（非空 `*string`）。**preview 省略规格时可将模板别名传给 `TemplateID`。0.0.1 按模板 ID 定位，按名称创建请传 `TemplateName`。**
  - `TemplateName`（非空 `*string`）preview 可传普通名称或带构建标签的名称，按受管模板公开名选档需要模板读取权限。0.0.1 按指定 Team 中的模板名称创建。
  - `OnTimeout`（选填，`*string`）两版均接受 `kill`、`pause`、`pause_filesystem`。preview 对 `pause_filesystem` 发送 `autoPause=true` 和 `autoPauseMemory=false`，与显式要求保存内存冲突。
  - **`AutoResume`（选填，`*bool`）设置为 true 时，preview 要求显式选用暂停类到期动作。0.0.1 允许 `kill` 或 `pause`，对 `pause_filesystem` 要求省略或传 false。**

出参

- 新增
  - `sb.Result.Sandbox` 可新增
    - `PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `ResourceTags`（`[]ResourceTagInfo`，每项必含字符串 `TagKey`、`TagValue`）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
- 调整
  - **实际回包的扩展字段从 `ExtraFields` 改为类型化字段。** 在 `sb.Result.Sandbox` 上使用 `Alias`、`ClientID`、`EnvdVersion`、`AccountID`、`UserID`、`MemoryMB`（原 `memoryMB`）、`DiskSizeMB`（原 `diskSizeMB`）、`SandboxIdleTimeoutInSeconds`、`Secure`。这些可空字段通过 `Get()` 和 `IsNull()` 区分有值、缺失与 null。
  - **`sb.Result.Sandbox.TemplateID`（可缺，`*string`）preview 从已核实的多规格模板创建时返回默认档真实 ID，其他创建回执可能返回模板名。0.0.1 返回服务提供的模板 ID。**
  - `sb.Result.Sandbox.TemplateName`（可缺，`*string`）在 preview 从已核实的多规格模板创建时返回公开名称。0.0.1 使用服务回执提供的名称。
  - 返回 `*Sandbox`。
  - 目标回执携带有效 EnvdVersion 时直接使用。缺少版本时，标准地域端点使用实例域名和令牌读取版本，最长 5 秒，同时受更短的请求超时与 context 期限约束。
  - **无法取得版本时 Create、Connect 仍能返回实例，调用 Commands、Files、PTY、IsRunning、DownloadURL、UploadURL 时才返回 `ErrDataUnavailable`。**
  - **目标回执须含 `AccessToken` 和 `Domain`（`*string`）；空字符串不能用于要求实例令牌或实例域名的数据调用。** preview 已确认关闭 envd 认证的实例允许省略令牌。
  - 已确认域名时仍可调用 `GetHost`。
  - `TeamID`、`State`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`CPU`（可缺，`*float64`）可返回小数。**
  - **`OnTimeout` 可返回 `pause_filesystem`。**
  - `MemorySize`（可缺，`*int32`）两版均以 MB 表示内存规格。preview 直接读取实例网关的 `memoryMB` 数值。
  - `DiskSize`（可缺，`*int32`）两版均以 MB 表示磁盘规格。preview 直接读取实例网关的 `diskSizeMB` 数值。
  - `sb.Result` 的 `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-connect" name="sdk-sandbox-connect"></a><code>client.Sandbox.Connect</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `Memory`（选填，`*bool`）两版均提交显式值。preview 网关可拒绝 false 并返回请求 ID；目标 POP 在实例支持时可从已保存的文件系统恢复。
  - `Timeout`（选填，`*int`）两版均传原秒数，省略由服务决定。目标 POP 的有效时长还须大于实例已有的空闲时限。

出参

- 新增
  - `sb.Result.Sandbox` 可新增
    - `TemplateName`、`PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `ResourceTags`（`[]ResourceTagInfo`，每项必含字符串 `TagKey`、`TagValue`）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
- 调整
  - **实际回包的扩展字段从 `ExtraFields` 改为类型化字段。** 在 `sb.Result.Sandbox` 上使用 `Alias`、`ClientID`、`EnvdVersion`、`AccountID`、`UserID`、`MemoryMB`（原 `memoryMB`）、`DiskSizeMB`（原 `diskSizeMB`）、`SandboxIdleTimeoutInSeconds`、`Secure`。这些可空字段通过 `Get()` 和 `IsNull()` 区分有值、缺失与 null。
  - 返回 `*Sandbox`。
  - 目标回执携带有效 EnvdVersion 时直接使用。缺少版本时，标准地域端点使用实例域名和令牌读取版本，最长 5 秒，同时受更短的请求超时与 context 期限约束。
  - **无法取得版本时 Create、Connect 仍能返回实例，调用 Commands、Files、PTY、IsRunning、DownloadURL、UploadURL 时才返回 `ErrDataUnavailable`。**
  - **目标回执须含 `AccessToken` 和 `Domain`（`*string`）；空字符串不能用于要求实例令牌或实例域名的数据调用。** preview 已确认关闭 envd 认证的实例允许省略令牌。
  - 已确认域名时仍可调用 `GetHost`。
  - `TeamID`、`State`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`TemplateID`（可缺，`*string`）返回模板 ID，preview 有时返回名称。**
  - **`CPU`（可缺，`*float64`）可返回小数。**
  - **`OnTimeout` 可返回 `pause_filesystem`。**
  - `MemorySize`（可缺，`*int32`）两版均以 MB 表示内存规格。preview 直接读取实例网关的 `memoryMB` 数值。
  - `DiskSize`（可缺，`*int32`）两版均以 MB 表示磁盘规格。preview 直接读取实例网关的 `diskSizeMB` 数值。
  - `sb.Result` 的 `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-constructor" name="sdk-sandbox-constructor"></a><code>client.Sandbox.FromConnection</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `data.Version`（`string`）手动绑定时填写实例实际版本。preview 可从 `connection.Sandbox.ExtraFields["envdVersion"]` 取值。0.0.1 在服务提供该字段时用 `connection.Sandbox.EnvdVersion.Get()` 读取，服务省略时须从实例取得。两版的 `Create` 和 `Connect` 也可在请求的 `Connection` 中设置 `Version`。

出参

- 调整
  - `sb.TeamID`（`string`）取自已有回执。preview 手动绑定的稀疏回执可能不含 Team ID，此时要按 ID 调用资源并提供 Team。0.0.1 的成功连接回执要求提供 Team ID。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-get-info" name="sdk-sandbox-get-info"></a><code>client.Sandbox.GetInfo</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 删除
  - **`result.SandboxDomain`（可缺或空，`Optional[string]`）、`result.Network.HTTPSPorts`（可缺或空，`Optional[[]int]`）和 `result.Network.EgressProxy` 中的 `Address`、`Username` 是 preview 的详情字段。0.0.1 的实例详情模型未声明这些字段。**

- 新增
  - 可新增
    - `TemplateName`、`PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `ResourceTags`（`[]ResourceTagInfo`，每项必含字符串 `TagKey`、`TagValue`）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
  - 通过 `ResponseMetadata.EnvelopeFields` 可读必返字符串 `code`、`message`、`requestId`。
- 调整
  - `result.EnvdAccessToken`（可缺，`Optional[string]`）读取该实例的 envd 令牌。可从 `result.Network.Rules` 读取实际规则。
  - `result.VolumeMounts`（可缺，`[]SandboxVolumeMountInfo`）读取本次返回的挂载，每项提供 `Name` 和 `Path`。
  - **实际回包的扩展字段从 `ExtraFields` 改为类型化字段。** 在 `result` 上使用 `Alias`、`ClientID`、`EnvdVersion`、`AccountID`、`UserID`、`MemoryMB`（原 `memoryMB`）、`DiskSizeMB`（原 `diskSizeMB`）、`SandboxIdleTimeoutInSeconds`、`Secure`。这些可空字段通过 `Get()` 和 `IsNull()` 区分有值、缺失与 null。
  - `State`（必返，`*string`）**与 preview 的实例网关相比，0.0.1 将恢复中从 `running` 细分为 `resuming`，将暂停中、暂停失败、恢复失败从 `paused` 细分为 `pausing`、`pause_fail`、`resume_fail`。** SDK 也可返回后续新增的状态字符串。
  - **preview 查询已终止实例时返回 `*APIError`（404）。0.0.1 对仍可见的终止记录返回 `*result.State == "terminated"`。** 已清除或不可见的实例仍返回 404。
  - `TeamID`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`TemplateID`（可缺，`*string`）返回模板 ID，preview 有时返回名称。**
  - **`CPU`（可缺，`*float64`）可返回小数。**
  - **`OnTimeout` 可返回 `pause_filesystem`。**
  - `MemorySize`（可缺，`*int32`）两版均以 MB 表示内存规格。preview 直接读取实例网关的 `memoryMB` 数值。
  - `DiskSize`（可缺，`*int32`）两版均以 MB 表示磁盘规格。preview 直接读取实例网关的 `diskSizeMB` 数值。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-list" name="sdk-sandbox-list"></a><code>client.Sandbox.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`Order`（原选填，`*string`，取 `asc` 或 `desc`）与 `StartedAfter`（原选填，`*string`，ISO 8601）在 preview 随每页提交。杭州网关接受两项，实测未改变排序或排除早于给定时间的实例。0.0.1 列表未定义这两项。**
  - **`Metadata`（原选填，`map[string]string`）**。0.0.1 的列表合同按模板、状态和资源标签筛选。
- 调整
  - **`TemplateName`（选填，非空 `*string`）在 preview 中，未按 `Metadata` 筛选时，可按云模板名精确查询历史实例。若首页为空且没有后续页，可凭模板读取权限按受管模板公开名查找各档。按非空 `Metadata` 筛选时，模板须在当前 Team 可见。0.0.1 需要 `sandbox:ListTemplates` 权限，先在当前 Team 中查找同名普通模板，再按返回的模板标识查询实例。无匹配或匹配到多个不同的标识时会报错。另起分页器按名称续查时还需 `sandbox:GetTemplate` 权限。两版都与 `TemplateID` 互斥。**
  - `ResourceTags`（选填，`[]ResourceTag`）两版都可按标签键值筛选，也可与模板名称同传。preview 的非空标签使用 RAM 签名的区域 POP，不能与非空的实例元数据筛选同时使用。0.0.1 将标签直接传给目标 POP。
  - `TemplateID`（选填，非空 `*string`）preview 首次查询需要 `sandbox:GetTemplate` 权限。省略 `Metadata` 或传空映射时，普通模板和返回 `TemplateNotFound` 的历史模板都用 RAM 直接按原 ID 查询。多规格模板按成员 ID 匹配，带资源标签时使用 RAM，否则使用 Team Key。**0.0.1 按传入的模板 ID 查询，不再合并其他规格。**
  - **翻页时使用 0.0.1 为同一查询返回的 `NextToken`（可选，`Optional[string]`）。**
  - `State`（选填，`[]string`）省略时，preview 的 POP 查询默认取 `running` 和 `paused`，实例网关使用服务默认范围。**0.0.1 默认包括仍可见的 `terminated` 记录。** 只查运行中和已暂停的实例时，两版均可传 `State: []string{"running", "paused"}`。

出参

- 删除
  - **`item.SandboxDomain`（可缺或空，`Optional[string]`）、`item.Network.HTTPSPorts`（可缺或空，`Optional[[]int]`）及 `item.Network.EgressProxy` 中的 `Address` 和 `Username` 在 preview 按实际响应提供。0.0.1 实例列表项未声明这些字段。**

- 新增
  - 每个实例可新增
    - `PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
- 调整
  - `item.ResourceTags`（可缺，`[]ResourceTagInfo`）以及 `item.CreatedAt`、`item.UpdatedAt`（可缺，`*string`）在 preview 的区域 POP 返回这些字段时可读，0.0.1 直接读取目标 POP 的响应。
  - `item.VolumeMounts`（可缺，`[]SandboxVolumeMountInfo`）读取本次返回的挂载，每项提供 `Name` 和 `Path`。
  - **实际回包的扩展字段从 `ExtraFields` 改为类型化字段。** 在 `item` 上使用 `Alias`、`ClientID`、`EnvdVersion`、`AccountID`、`UserID`、`MemoryMB`（原 `memoryMB`）、`DiskSizeMB`（原 `diskSizeMB`）、`SandboxIdleTimeoutInSeconds`、`Secure`。这些可空字段通过 `Get()` 和 `IsNull()` 区分有值、缺失与 null。
  - 页的 `MaxResults`（`*int32`）在 preview 的原生名或标签查询中可读到服务返回的页大小。0.0.1 每页返回，范围 1–100，默认 20。
  - 列表项的 `TemplateName`（可缺，`*string`）在 preview 原生名称查询中可读到真实云模板名，多规格按成员核实后可返回公开名称。0.0.1 未指定模板 ID 时也可返回服务提供的名称。
  - 页的 `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - `State`（必返，`*string`）**与 preview 的实例网关相比，0.0.1 将恢复中从 `running` 细分为 `resuming`，将暂停中、暂停失败、恢复失败从 `paused` 细分为 `pausing`、`pause_fail`、`resume_fail`。** SDK 也可返回后续新增的状态字符串。
  - `TeamID`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`TemplateID`（可缺，`*string`）在 preview 按多规格模板 ID 筛选并核实来源后返回默认档真实 ID，其余查询可能返回模板名。0.0.1 返回服务提供的模板 ID。**
  - **`CPU`（可缺，`*float64`）可返回小数。**
  - **`OnTimeout` 可返回 `pause_filesystem`。**
  - `MemorySize`（可缺，`*int32`）两版均以 MB 表示内存规格。preview 直接读取实例网关或 POP 返回的数值。
  - `DiskSize`（可缺，`*int32`）两版均以 MB 表示磁盘规格。preview 直接读取实例网关或 POP 返回的数值。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-update" name="sdk-sandbox-update"></a><code>client.Sandbox.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`Network.HTTPSPorts`（原选填，`[]int`）在 preview 可递交到运行中实例的网络更新接口。0.0.1 的网络更新对象未定义此项。**

- 新增
  - `IdleTimeout`（选填，`Optional[int64]`）至少 1 秒且小于总时长，传 `Null[int64]()` 清除。
  - `VolumeMounts`（选填，`[]SandboxVolumeMount`），须提供含原有项的完整有序列表，1–50 项。
  - 每项必填当前 Team 的非空 `Name` 和唯一的绝对 `Path`。新项追加到末尾，路径不得是根目录、系统保留或隐藏目录。
- 调整
  - 0.0.1 以完整有序的挂载列表更新。preview 的独立追加方法只提交本次新增的命名卷或内联挂载。
  - `SandboxID`（必填，`string`）**0.0.1 仅允许更新当前 Team 中由 POP 创建的运行中实例。可见且未终止的实例若由 E2B 接口创建，或创建来源缺失、未知，更新时返回 403。二代实例也受此限制。** 符合来源要求的暂停实例更新 `Timeout` 时，**preview 可返回 404，0.0.1 返回 409。** 已终止或不可见的实例返回 404。
  - `Timeout`（选填，`*int`）两版均提交原秒数。目标与空闲时限同传时，按 POP 合同计算的有效总时长须更大。
  - `Network`（选填，`*SandboxNetworkUpdate`）可与其他字段同传，整体替换出站配置。

出参

- 新增
  - 返回的 `SandboxInfo` 现含必返 `SandboxID`、`TeamID`、`State`、`OnTimeout`、`AutoResume`。
  - 可含 `TemplateID`、`CPU`、`MemorySize`、`DiskSize`、`StartedAt`、`EndAt`、`Metadata` 和 `Network`（`AllowPublicTraffic`、`MaskRequestHost`、`AllowInternetAccess`、`AllowOut`、`DenyOut`）。
  - 可新增
    - `TemplateName`、`SnapshotID`、`PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `ResourceTags`（`[]ResourceTagInfo`，每项必含字符串 `TagKey`、`TagValue`）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
  - 通过 `ResponseMetadata.EnvelopeFields` 可读必返字符串 `code`、`message`、`requestId`。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-append-mounts" name="sdk-sandbox-append-mounts"></a><code>client.Sandbox.AppendMounts</code><br>【可能不兼容变更】</td>
<td>

- 删除
  - **preview 独立追加方法及其本次追加回执**。按需接收 `NamedVolumeMounts`（`[]SandboxVolumeMount`）与 `InlineVolumeMounts`（`*InlineVolumeMounts`）。成功的空正文可以取得追加请求自己的 HTTP 状态和请求 ID。
  - 迁移已注册卷时使用 `Sandbox.Update` 的 `VolumeMounts`，传入完整的有序目标列表，原有挂载需保留为前缀。目标合同没有 OSS、AgenticFS、AgenticBucket、JuiceFS 的独立运行时内联追加入口。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-pause" name="sdk-sandbox-pause"></a><code>client.Sandbox.Pause</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `Memory`（选填，`*bool`）两版均提交显式值。杭州 preview 对二代实例的 `Memory: Ptr(false)` 请求返回过 204，0.0.1 合同也允许此值。具体保存和恢复结果取决于实例与服务。

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-kill" name="sdk-sandbox-kill"></a><code>client.Sandbox.Kill</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-allocate-l4-endpoint" name="sdk-sandbox-allocate-l4-endpoint"></a><code>client.Sandbox.AllocateL4Endpoint</code><br><strong>【可能不兼容变更】</strong></td>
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
<td valign="top"><a id="sdk-template-create" name="sdk-template-create"></a><code>client.Template.Create</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 新增
  - `ClientToken`（选填，非空 `*string`）是创建请求的去重标识。服务支持时，同一账号和 Team 内有效期为首次受理后 24 小时。
- 删除
  - **`RuntimeConfig.SandboxConfig.Generation`（原选填，`*int32`）是 preview 的运行代际写入参数。按 0.0.1 接口约定，创建普通模板时固定使用二代，Layer 使用独立的创建规则。**
  - **`BuildConfig.EnvdInject.Enabled`（传入注入配置时必填，`bool`）是 preview 的 envd 注入开关。0.0.1 的创建和更新合同均省略此输入。**
  - **`BuildConfig.RegistryType`（原选填，`*string`）0.0.1 的源镜像配置移除此字段。**
  - **`BuildConfig.ACRInstanceID`（原选填，`*string`）0.0.1 移除指定源 ACR 企业版实例 ID 的参数。**
  - **`BuildConfig.Copy`（原选填，`*TemplateImageCopyConfig`）0.0.1 移除镜像复制目标配置。**
  - **`BuildConfig.Copy.Enabled`（原必填，`bool`）随复制配置移除。是否启用复制。**
  - **`BuildConfig.Copy.Image`（原选填，`*string`）随复制配置移除。目标镜像地址。**
  - **`BuildConfig.Copy.RegistryType`（原选填，`*string`）随复制配置移除。目标仓库类型。**
  - **`BuildConfig.Copy.ACRInstanceID`（原选填，`*string`）随复制配置移除。目标 ACR 企业版实例 ID。**
  - **`BuildConfig.Copy.RegistryConfig`（原选填，`*TemplateCopyRegistryConfig`）随复制配置移除。目标认证、TLS 和 VPC 配置。**
- 调整
  - **普通模板 `BuildConfig.Steps` 的步骤在 preview 可独立省略 `Type`、`Args`，也可传空步骤。0.0.1 每个步骤须提供类型和字符串参数数组，并按 USER、WORKDIR、ENV、RUN 的各自格式填写。非空步骤适用于 linux-amd64，归一化步骤总长度最多 16 KiB。**
  - **`BuildConfig` 及其中的 `Image` 在 preview 可省略，动作与源镜像字段可单独提交。0.0.1 创建普通或 Layer 模板时两项均必填。Layer 的构建仅接受源镜像、仓库和 VPC 配置，运行配置 `RuntimeConfig` 只能省略或显式置空。**
  - **`TeamID`（`*string` → `string`）从普通模板的选填项改为必填。preview 单次创建只需 `sandbox:CreateTemplate`，多规格创建还需 `sandbox:ListTemplates`。0.0.1 按指定 Team 创建一个模板，需 `sandbox:CreateTemplate`。**

出参

- 新增
  - `result.Template` 新增必返 `TeamID`、`ResourceTags`（每项含 `TagKey`、`TagValue`）、`Status`（`State` 必返，可含 `FinishedAt`、`Reason.Message`、`Reason.Step`）。
  - `result.Template.QoS`（`*string`）普通模板必返，Layer 模板省略。
  - `result.Template.TemplateType`（`*string`）preview 的写入回执可能只有模板 ID，类型为 `nil`。0.0.1 返回完整模板，普通模板为 `"default"`，Layer 模板为 `"layer"`。
  - 还可返回 `TeamName`、`ResourceGroupID`、`CreatedTime`、`RuntimeConfig`、`BuildConfig`。
  - `RuntimeConfig` 可含 `CPU`、`MemorySize`、`DiskSize`、`AllowInternetAccess`、`AllowedVPCs`、`EgressVPCConfig`（`VPCID`、`VSwitchIDs`、`SecurityGroupID`、`Role`）和 `LogConfig`（`Project`、`Logstore`）。
  - `BuildConfig` 可含 `Image`、`OSType`、`StartCommand`、`ReadyCommand`、`Steps`（`Type`、`Args`）、`InstallStorageClients`、`NetworkConfig`（`VPCID`、`VSwitchID`、`SecurityGroupID`）。
- 调整
  - **从 preview 多规格回执的 `result.ResponseMetadata.TemplateWrites` 可读取每档的操作、模板 ID、服务请求 ID 和 HTTP 状态。0.0.1 每次处理一个模板，其写请求 ID 在 `result.ResponseMetadata.RequestID`。**
  - 服务在模板回包附加这些字段时，可从 `result.Template` 读取 `RuntimeConfig.SandboxConfig.Generation`、`BuildConfig.EnvdInject.Enabled`、`BuildConfig.ACRInstanceID`、`BuildConfig.Copy`。复制配置含 `Enabled`、`Image`、`RegistryType`、`ACRInstanceID`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**
  - `result.Template.Name`（必返，`*string`）在 preview 的多规格模板回执中返回公开名称。0.0.1 的普通模板和 Layer 模板回执均返回名称。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-get-info" name="sdk-template-get-info"></a><code>client.Template.GetInfo</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `TemplateID`（必填，`string`）在 preview 查询普通模板需 `sandbox:GetTemplate`，查询多规格模板还需 `sandbox:ListTemplates`。0.0.1 用 `sandbox:GetTemplate` 查询指定 ID。按接口约定，可查询二代普通模板及 Layer。**查询一代或代际无法确认的普通模板时返回 404。**

出参

- 调整
  - 服务在模板回包附加这些字段时，可从 `result.Template` 读取 `RuntimeConfig.SandboxConfig.Generation`、`BuildConfig.EnvdInject.Enabled`、`BuildConfig.ACRInstanceID`、`BuildConfig.Copy`。复制配置含 `Enabled`、`Image`、`RegistryType`、`ACRInstanceID`。
  - 普通模板新增必返 `QoS`（`*string`，`economy`、`default`、`performance`）。
  - `Name`、`ResourceTags`、`Status` 改为必返。
  - `RuntimeConfig`、`BuildConfig` 可包含最近一次已受理的更新。
  - preview 的普通模板回执返回传入的 ID。用任一成员 ID 查询多规格模板时，回执返回默认档真实 ID。**0.0.1 的历史模板缺少 ID 时，`TemplateID` 可返回模板名称。**
  - `TemplateType`（`*string`）两版都保留服务返回的类型。旧模板记录省略类型时，SDK 返回 `"default"`。
  - **`Status.State="error"` 也可能表示删除失败。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-list" name="sdk-template-list"></a><code>client.Template.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `Prefix`（选填，`*string`）仍可按名称前缀区分大小写筛选。0.0.1 在读取每页后按服务返回的模板名筛选，并保留服务游标。preview 多规格按创建时的公开名称筛选。省略或传空字符串时保留其他筛选条件。续页沿用首次传入的前缀。
  - **翻页时使用 0.0.1 为同一查询返回的 `NextToken`（可选，`Optional[string]`）。**

出参

- 调整
  - `page.Templates`（必返，`[]TemplateInfo`）**按 0.0.1 接口约定，列表只包含有权查看的二代普通模板和 Layer。一代及代际无法确认的普通模板不在列表中。**
  - 服务在模板回包附加这些字段时，可从 `item` 读取 `RuntimeConfig.SandboxConfig.Generation`、`BuildConfig.EnvdInject.Enabled`、`BuildConfig.ACRInstanceID`、`BuildConfig.Copy`。复制配置含 `Enabled`、`Image`、`RegistryType`、`ACRInstanceID`。
  - 从 `page.ResponseMetadata.RequestID` 读取本页请求 ID。当本页没有前缀匹配项且服务返回游标时，可以继续读取下一页。
  - 普通模板新增必返 `QoS`（`*string`，`economy`、`default`、`performance`）。
  - `Name`、`ResourceTags`、`Status` 改为必返。
  - `RuntimeConfig`、`BuildConfig` 可包含最近一次已受理的更新。
  - **历史模板缺少 ID 时 `TemplateID` 可返回模板名称。**
  - `TemplateType`（`*string`）两版都保留服务返回的类型。旧模板记录省略类型时，SDK 返回 `"default"`。
  - **`Status.State="error"` 也可能表示删除失败。**
  - **`MaxResults`（`*int32`）由必返改为可能缺失。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-update" name="sdk-template-update"></a><code>client.Template.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`PhysicalOnly`（preview 选填，`bool`）在 0.0.1 移除。0.0.1 直接向传入的物理模板 ID 发出写请求。**
  - **`RuntimeConfig.SandboxConfig.Generation`（原选填，`*int32`）是 preview 的运行代际写入参数。0.0.1 的创建和更新合同均省略此输入。**
  - **`BuildConfig.EnvdInject.Enabled`（原选填，`*bool`）是 preview 的 envd 注入开关。0.0.1 的创建和更新合同均省略此输入。**
  - **`BuildConfig.RegistryType`（原选填，`*string`）0.0.1 的源镜像配置移除此字段。**
  - **`BuildConfig.ACRInstanceID`（原选填，`*string`）0.0.1 移除指定源 ACR 企业版实例 ID 的参数。**
  - **`BuildConfig.Copy`（原选填，`*TemplateImageCopyUpdateConfig`）0.0.1 移除镜像复制目标配置。**
  - **`BuildConfig.Copy.Enabled`（原选填，`*bool`）随复制配置移除。是否启用复制。**
  - **`BuildConfig.Copy.Image`（原选填，`*string`）随复制配置移除。目标镜像地址。**
  - **`BuildConfig.Copy.RegistryType`（原选填，`*string`）随复制配置移除。目标仓库类型。**
  - **`BuildConfig.Copy.ACRInstanceID`（原选填，`*string`）随复制配置移除。目标 ACR 企业版实例 ID。**
  - **`BuildConfig.Copy.RegistryConfig`（原选填，`*TemplateCopyRegistryConfig`）随复制配置移除。目标认证、TLS 和 VPC 配置。**
  - **`BuildConfig.OSType`（原选填，`*string`）0.0.1 只在创建时接受操作系统类型。**
- 调整
  - **普通模板 `BuildConfig.Steps` 的步骤在 preview 可独立省略 `Type`、`Args`，也可传空步骤。0.0.1 每个步骤须提供类型和字符串参数数组，并按 USER、WORKDIR、ENV、RUN 的各自格式填写。非空步骤适用于 linux-amd64，归一化步骤总长度最多 16 KiB。**
  - **`QoS`（选填，`*string` → `Optional[string]`）preview 可传 `eco`、`std`、`pro`，可与运行或构建配置同时更新。0.0.1 普通模板单独更新该字段，取 `economy`、`default` 或 `performance`，传 `Null[string]()` 恢复继承 Team 套餐。**
  - `TemplateID`（必填，`string`）在 preview 默认需要 `sandbox:GetTemplate` 和 `sandbox:UpdateTemplate`，操作多规格模板还需 `sandbox:ListTemplates`。指定 `PhysicalOnly: true` 对单个云模板 ID 写入时只需 `sandbox:UpdateTemplate`。0.0.1 只需 `sandbox:UpdateTemplate`，按传入的 ID 更新单个模板。**按 0.0.1 接口约定，仅可更新符合条件的二代普通模板。对一代、代际无法确认的普通模板或 Layer，即使只改 `QoS` 也会返回 400。**
  - `RuntimeConfig`（`Optional[TemplateRuntimeUpdateConfig]`）可传 null 恢复默认，也可单独清除其 `CPU`（有值时为正整数）、`MemorySize`、`DiskSize`（至少 1 MB）、`AllowInternetAccess`、`AllowedVPCs`、`EgressVPCConfig` 及其 `VPCID`、`VSwitchIDs`、`SecurityGroupID`、`Role`，或 `LogConfig` 及其 `Project`、`Logstore`。
  - `BuildConfig`（`Optional[TemplateBuildUpdateConfig]`）可传 null 清除整组覆盖，保留操作系统类型。也可单独清除 `Image`、`StartCommand`、`ReadyCommand`、`Steps`、`InstallStorageClients`、`NetworkConfig` 及其 `VPCID`、`VSwitchID`、`SecurityGroupID`，或 `RegistryConfig` 及其 `AuthConfig.UserName`、`AuthConfig.Password`、`CertConfig.Insecure`。

出参

- 新增
  - `result.Template` 新增必返 `TeamID`、`ResourceTags`（每项含 `TagKey`、`TagValue`）、`Status`（`State` 必返，可含 `FinishedAt`、`Reason.Message`、`Reason.Step`）。
  - `result.Template.QoS`（必返，`*string`）模板套餐，取 `economy`、`default` 或 `performance`。
  - `result.Template.TemplateType`（`*string`）preview 的写入回执可能只有模板 ID，类型为 `nil`。按 0.0.1 接口约定，更新成功时返回 `"default"`。
  - 还可返回 `TeamName`、`ResourceGroupID`、`CreatedTime`、`RuntimeConfig`、`BuildConfig`。
  - `RuntimeConfig` 可含 `CPU`、`MemorySize`、`DiskSize`、`AllowInternetAccess`、`AllowedVPCs`、`EgressVPCConfig`（`VPCID`、`VSwitchIDs`、`SecurityGroupID`、`Role`）和 `LogConfig`（`Project`、`Logstore`）。
  - `BuildConfig` 可含 `Image`、`OSType`、`StartCommand`、`ReadyCommand`、`Steps`（`Type`、`Args`）、`InstallStorageClients`、`NetworkConfig`（`VPCID`、`VSwitchID`、`SecurityGroupID`）。
- 调整
  - **从 preview 多规格回执的 `result.ResponseMetadata.TemplateWrites` 可读取每档的操作、模板 ID、服务请求 ID 和 HTTP 状态。0.0.1 每次处理一个模板，其写请求 ID 在 `result.ResponseMetadata.RequestID`。**
  - 服务在模板回包附加这些字段时，可从 `result.Template` 读取 `RuntimeConfig.SandboxConfig.Generation`、`BuildConfig.EnvdInject.Enabled`、`BuildConfig.ACRInstanceID`、`BuildConfig.Copy`。复制配置含 `Enabled`、`Image`、`RegistryType`、`ACRInstanceID`。
  - preview 的普通模板回执返回传入的 ID。用任一成员 ID 更新多规格模板时，回执返回默认档真实 ID。**0.0.1 的历史模板缺少 ID 时，返回的 `TemplateID` 可以是名称。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**
  - `result.Template.Name`（必返，`*string`）在 preview 的多规格模板回执中返回公开名称。0.0.1 更新成功时返回普通模板名称。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-delete" name="sdk-template-delete"></a><code>client.Template.Delete</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`PhysicalOnly`（preview 选填，`bool`）在 0.0.1 移除。0.0.1 直接向传入的物理模板 ID 发出写请求。**
- 调整
  - `TemplateID`（必填，`string`）在 preview 默认需要 `sandbox:GetTemplate` 和 `sandbox:DeleteTemplate`，操作多规格模板还需 `sandbox:ListTemplates`。指定 `PhysicalOnly: true` 对单个云模板 ID 写入时只需 `sandbox:DeleteTemplate`。0.0.1 只需 `sandbox:DeleteTemplate`，按传入的 ID 删除单个模板。按接口约定，删除 Layer 须通过权限和引用检查。**删除一代或代际无法确认的普通模板时返回 404。**

出参

- 调整
  - **从 preview 多规格回执的 `result.ResponseMetadata.TemplateWrites` 可读取每档的操作、模板 ID、服务请求 ID 和 HTTP 状态。0.0.1 每次处理一个模板，其写请求 ID 在 `result.ResponseMetadata.RequestID`。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-create" name="sdk-team-create"></a><code>client.Team.Create</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`QoS`（选填，`*string`）preview 接受 `eco`、`std`、`pro`、`ent`。0.0.1 使用 `economy`、`default`、`performance`，升级时按目标套餐选值。**


出参

- 调整
  - `Team.QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-get-info" name="sdk-team-get-info"></a><code>client.Team.GetInfo</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 新增
  - `ExtraFields` 与 `Team.ExtraFields`（`map[string]any`）可分别包含服务在结果或团队对象上额外返回的字段。
- 调整
  - `Team.QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-list" name="sdk-team-list"></a><code>client.Team.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`PageNumber`（原选填，`*int32`）是 preview 的独立页码参数，与 `NextToken` 互斥。**

- 调整
  - `NextToken`（选填，`Optional[string]`）两版查询首页时均可省略，用 `page.NextPage(ctx)` 续页，直至返回 `io.EOF`。**preview 接受十进制页号字符串，如 `"2"`。0.0.1 手动续页时须原样传回本版同一查询返回的游标。**
  - **`QoS`（选填，`*string`）preview 接受 `eco`、`std`、`pro`、`ent`。0.0.1 使用 `economy`、`default`、`performance`，升级时按目标套餐选值。**

出参

- 删除
  - **`page.ResponseMetadata.EnvelopeFields` 不再含 `pageNumber`、`pageSize`、`total`。**
- 调整
  - `page.NextToken`（可缺，`*string`）preview 返回下一页的页号字符串，如 `"2"`。0.0.1 返回服务游标。指针为 `nil` 或指向空字符串表示没有下一页。
  - **`page.Total`、`page.MaxResults` 可缺。**
  - **缺少 `Teams` 的页返回带本页的 `*PaginationError`。**
  - 项目的 `QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-update" name="sdk-team-update"></a><code>client.Team.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`QoS`（选填，`*string`）preview 接受 `eco`、`std`、`pro`、`ent`。0.0.1 使用 `economy`、`default`、`performance`，升级时按目标套餐选值。**


出参

- 调整
  - `Team.QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-delete" name="sdk-team-delete"></a><code>client.Team.Delete</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-create" name="sdk-apikey-create"></a><code>client.APIKey.Create</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（*string → string）从可省略改为必填，用于目标 POP 路径。**

出参

- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-get-info" name="sdk-apikey-get-info"></a><code>client.APIKey.GetInfo</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（*string → string）从可省略改为必填，用于目标 POP 路径。**

出参

- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-list" name="sdk-apikey-list"></a><code>client.APIKey.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`PageNumber`（原选填，`*int32`）是 preview 的独立页码参数，与 `NextToken` 互斥。**

- 调整
  - `NextToken`（选填，`Optional[string]`）两版查询首页时均可省略，用 `page.NextPage(ctx)` 续页，直至返回 `io.EOF`。**preview 接受十进制页号字符串，如 `"2"`。0.0.1 手动续页时须原样传回本版同一查询返回的游标。**
  - **`TeamID`（*string → string）从可省略改为必填，用于目标 POP 路径。**

出参

- 删除
  - **`page.ResponseMetadata.EnvelopeFields` 不再含 `pageNumber`、`pageSize`、`total`。**
- 调整
  - `page.NextToken`（可缺，`*string`）preview 返回下一页的页号字符串，如 `"2"`。0.0.1 返回服务游标。指针为 `nil` 或指向空字符串表示没有下一页。
  - **`page.MaxResults`（`*int32`）由必返改为可缺。**
  - **缺少 `APIKeys` 的页返回带本页的 `*PaginationError`。**
  - 项目的 `TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-update" name="sdk-apikey-update"></a><code>client.APIKey.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（*string → string）从可省略改为必填，用于目标 POP 路径。**
  - `APIKeyID`（必填，`string`）操作不再要求额外的 DescribeApiKey 权限。

出参

- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-reset" name="sdk-apikey-reset"></a><code>client.APIKey.Reset</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（*string → string）从可省略改为必填，用于目标 POP 路径。**
  - `APIKeyID`（必填，`string`）操作不再要求额外的 DescribeApiKey 权限。

出参

- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 原样返回服务给出的 `eco`、`std`、`pro` 或 `ent`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-delete" name="sdk-apikey-delete"></a><code>client.APIKey.Delete</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（*string → string）从可省略改为必填，用于目标 POP 路径。**
  - `APIKeyID`（必填，`string`）操作不再要求额外的 DescribeApiKey 权限。

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-quota-get-info" name="sdk-quota-get-info"></a><code>client.Quota.GetInfo</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - `Quota` 的 **`MemorySize`（`*int32`，MB）可返回整数 MB，例如 1537，原来正数只可能是 1024 的倍数。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-quota-list" name="sdk-quota-list"></a><code>client.Quota.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - 每项配额的 **`MemorySize`（`*int32`，MB）可返回整数 MB，例如 1537，原来正数只可能是 1024 的倍数。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-quota-update" name="sdk-quota-update"></a><code>client.Quota.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **四项并发的类型从可显式传 null 改为省略或整数，分别是 `CreateSnapshotConcurrency`、`PauseConcurrency`、`CreateSandboxConcurrency`、`ResumeConcurrency`。**
  - `MemorySize`（选填，`*int32`，MB）的正数可取 1–2147483647 的任意整数。
  - 0 的取值不变，传 -1 时须同时传 `CPU=-1`。

出参

- 调整
  - `Quota` 的 **`MemorySize`（`*int32`，MB）可返回整数 MB，例如 1537，原来正数只可能是 1024 的倍数。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-quota-delete" name="sdk-quota-delete"></a><code>client.Quota.Delete</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-create" name="sdk-volume-create"></a><code>client.Volume.Create</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`JuiceFSVolumeConfig`（选填）在 preview 可传空对象，或只传五个字段中的任意几项。0.0.1 选用 JuiceFS 后，`Name`、`BaseURL`、`Token`（`string`）均为必填。`RemoteDir`（`string`）和 `Args`（`[]string`）仍为选填。**
  - `OSSVolumeConfig.Endpoint`（`*string` → `string`）**选用 OSS 时由可省略改为必填。** 填写 OSS 服务地址。
  - `AgenticBucketVolumeConfig.Endpoint`（`*string` → `string`）**选用 Agentic Bucket 时由可省略改为必填。** 填写该存储服务的地址。

出参

- 删除
  - **`result.Volume.Token`、`result.Volume.Domain`（原可缺或空，`Optional[string]`）是 preview 在服务实际返回时提供的卷内容服务令牌和域名，独立于 JuiceFS 挂载配置。0.0.1 卷响应未声明这两个顶层字段。**
  - **`result.Volume.JuiceFSVolumeConfig.Token`（原可缺，`*string`）在 preview 可读取服务返回的 JuiceFS 挂载令牌。0.0.1 将此字段声明为只写，未提供响应读取入口。**

- 调整
  - 以下配置存在时，对应的字符串字段改为必返，包括 `OSSVolumeConfig.Endpoint`。
  - `AgenticBucketVolumeConfig.AgenticBucket`、`BucketName`、`Endpoint`。
  - `JuiceFSVolumeConfig.Name`、`BaseURL`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-get-info" name="sdk-volume-get-info"></a><code>client.Volume.GetInfo</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 删除
  - **`result.Volume.Token`、`result.Volume.Domain`（原可缺或空，`Optional[string]`）是 preview 在服务实际返回时提供的卷内容服务令牌和域名，独立于 JuiceFS 挂载配置。0.0.1 卷响应未声明这两个顶层字段。**
  - **`result.Volume.JuiceFSVolumeConfig.Token`（原可缺，`*string`）在 preview 可读取服务返回的 JuiceFS 挂载令牌。0.0.1 将此字段声明为只写，未提供响应读取入口。**

- 调整
  - 以下配置存在时，对应的字符串字段改为必返，包括 `OSSVolumeConfig.Endpoint`。
  - `AgenticBucketVolumeConfig.AgenticBucket`、`BucketName`、`Endpoint`。
  - `JuiceFSVolumeConfig.Name`、`BaseURL`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-list" name="sdk-volume-list"></a><code>client.Volume.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（*string → string）从可省略改为必填，用于目标 POP 路径。**

出参

- 删除
  - **`item.Token`、`item.Domain`（原可缺或空，`Optional[string]`）是 preview 在服务实际返回时提供的卷内容服务令牌和域名，独立于 JuiceFS 挂载配置。0.0.1 卷响应未声明这两个顶层字段。**
  - **`item.JuiceFSVolumeConfig.Token`（原可缺，`*string`）在 preview 可读取服务返回的 JuiceFS 挂载令牌。0.0.1 将此字段声明为只写，未提供响应读取入口。**

- 调整
  - 以下配置存在时，对应的字符串字段改为必返，包括 `OSSVolumeConfig.Endpoint`。
  - `AgenticBucketVolumeConfig.AgenticBucket`、`BucketName`、`Endpoint`。
  - `JuiceFSVolumeConfig.Name`、`BaseURL`。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-update" name="sdk-volume-update"></a><code>client.Volume.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`JuiceFSVolumeConfig`（选填）在 preview 可传空对象，或只传五个字段中的任意几项。0.0.1 选用 JuiceFS 后，`Name`、`BaseURL`、`Token`（`string`）均为必填。`RemoteDir`（`string`）和 `Args`（`[]string`）仍为选填。**
  - `OSSVolumeConfig.Endpoint`（`*string` → `string`）**选用 OSS 时由可省略改为必填。** 填写 OSS 服务地址。
  - `AgenticBucketVolumeConfig.Endpoint`（`*string` → `string`）**选用 Agentic Bucket 时由可省略改为必填。** 填写该存储服务的地址。
  - 提供 VPC 配置时整体替换，必填 `VPCID`、`SecurityGroupID`（`string`）与至少一个交换机的 `VSwitchIDs`（`[]string`）。

出参

- 删除
  - **`result.Volume.Token`、`result.Volume.Domain`（原可缺或空，`Optional[string]`）是 preview 在服务实际返回时提供的卷内容服务令牌和域名，独立于 JuiceFS 挂载配置。0.0.1 卷响应未声明这两个顶层字段。**
  - **`result.Volume.JuiceFSVolumeConfig.Token`（原可缺，`*string`）在 preview 可读取服务返回的 JuiceFS 挂载令牌。0.0.1 将此字段声明为只写，未提供响应读取入口。**

- 调整
  - 以下配置存在时，对应的字符串字段改为必返，包括 `OSSVolumeConfig.Endpoint`。
  - `AgenticBucketVolumeConfig.AgenticBucket`、`BucketName`、`Endpoint`。
  - `JuiceFSVolumeConfig.Name`、`BaseURL`。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-delete" name="sdk-volume-delete"></a><code>client.Volume.Delete</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-snapshot-create" name="sdk-snapshot-create"></a><code>client.Snapshot.Create</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 新增
  - `SnapshotRetention`（选填，`*int64`，秒）为保留时长，省略用服务默认值。
  - `ClientToken`（选填，非空 `*string`）是创建请求的去重标识。服务支持时，同一账号和 Team 内有效期为首次受理后 24 小时。
- 调整
  - `SandboxID`（必填，`string`）preview 接受由 `client.Sandbox.Create` 创建的二代实例 ID。**0.0.1 要求源实例属于当前 Team、由 POP 创建且当前身份有权访问。按接口约定，创建来源为 E2B、缺失或未知的可见实例返回 403。**

出参

- 删除
  - **`result.Snapshot.Names`（原可缺或空，`Optional[[]string]`）在 preview 可读取服务返回的完整名称数组。0.0.1 的快照模型只声明单个名称 `Name`。**

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-snapshot-get-info" name="sdk-snapshot-get-info"></a><code>client.Snapshot.GetInfo</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 删除
  - **`result.Snapshot.Names`（原可缺或空，`Optional[[]string]`）在 preview 可读取服务返回的完整名称数组。0.0.1 的快照模型只声明单个名称 `Name`。**

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-snapshot-list" name="sdk-snapshot-list"></a><code>client.Snapshot.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`TeamID`（*string → string）从可省略改为必填，用于目标 POP 路径。**
  - **翻页时使用 0.0.1 为同一查询返回的 `NextToken`（可选，`Optional[string]`）。**
  - `MaxResults`（选填，`*int32`）默认 20，两版接受 int32，实际每页数量由服务决定。

出参

- 删除
  - **`item.Names`（原可缺或空，`Optional[[]string]`）在 preview 可读取服务返回的完整名称数组。0.0.1 的快照模型只声明单个名称 `Name`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-snapshot-delete" name="sdk-snapshot-delete"></a><code>client.Snapshot.Delete</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **`SnapshotID`（必填，`string`）指向已过期但仍有记录的快照时，原可删除，0.0.1 约定返回 `*APIError`（404）。**

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
</tbody>
</table>
