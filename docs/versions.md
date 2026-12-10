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
  - **移除 `APIKey`、`APIKeyTeamID`、`SandboxEndpoint`（均为 `string`）和 `CreateAPIKeyIfMissing`（`bool`）。**
- 调整
  - 地域使用 `Endpoint`（必填，`string`）。
  - `Credential`（选填，`CredentialProvider`）或默认 RAM 凭据链可沿用。
  - **所有 Sandbox 控制操作均须给 RAM 身份授予对应权限。**
  - **只有查找 Key 权限的身份需要补充授权。**

出参

- 删除
  - **移除自动查找 Team Key 时返回的 `TeamKeyError`。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-create" name="sdk-sandbox-create"></a><code>client.Sandbox.Create</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 新增
  - 新增按 `SnapshotID`（快照 UUID，`*string`）恢复。
  - `TemplateID`、`TemplateName`、`SnapshotID`、`SnapshotName` 必选且仅选一项。
  - `ClientToken`（选填，非空 `*string`）是创建请求的去重标识。服务支持时，同一账号和 Team 内有效期为首次受理后 24 小时。
  - `IdleTimeout`、`PausedRetention`（选填，`*int64`，秒）分别为空闲时限和暂停保留时间。空闲时限至少为 1 且小于总时长，1–59 秒的总时长按 60 秒计算。
  - `ResourceTags`（选填，`[]ResourceTag`），每项必填非空 `TagKey` 和可为空字符串的 `TagValue`。
  - `LayerTemplateMounts`（选填，`[]LayerTemplateMount`），每项必填绝对路径 `MountDir` 和恰好一项的 `LayerTemplates`，该项须有非空 `LayerTemplateID`。
  - `IAM.ManagedIdentity.OAuth`（选填，`*OAuthConfiguration`），身份 `Name` 必填。
  - `M2m`、`UserFederation`（`[]OAuthProvider`）每项必填非空 `Provider`，可选 `Scopes`（`[]string`，元素非空）、`CredentialRef`（非空 `*string`）、`CustomParameters`（`map[string]any`）。
  - 非空 `UserAssertionRef` 和 `UserID` 最多传一项。
  - `AuthorizationState` 与 `CallbackURL` 须成对提供，后者为 URI。
- 调整
  - **`TemplateID` 只按 ID 查找，可传真实 UUID。原来把 `"base"` 等名称填在此处的代码改用 `TemplateName`（非空 `*string`）。按名称创建不再需要 ListTemplates 权限，名称不存在时错误来自服务（`*APIError`）。**
  - `SnapshotName` 取 `TeamName/name[:tag]`。**0.0.1 移除了 `UnsupportedError`。**
  - **快照名无效或与 `EnvVars`、`VolumeMounts`、`IngressVPCConfig`、`EgressVPCConfig`、`IAM` 的组合不受支持时，服务可返回 `*APIError`。**
  - `OnTimeout`（选填，`*string`）除 `kill`、`pause` 外增加 `pause_filesystem`。
  - `AutoResume`（选填，`*bool`）为 true 时可搭配 `kill` 或 `pause`，不可搭配 `pause_filesystem`。

出参

- 新增
  - `sb.Result.Sandbox` 可新增
    - `PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `ResourceTags`（`[]ResourceTagInfo`，每项必含字符串 `TagKey`、`TagValue`）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
- 删除
  - **`ExtraFields` 不再返回 `alias`、`clientID`、`envdVersion`、`memoryMB`、`diskSizeMB`。**
- 调整
  - `sb.Result.Sandbox.TemplateName`（可缺，`*string`）在 preview 从已核实的多规格模板创建时返回公开名称。0.0.1 使用服务回执提供的名称。
  - 返回 `*Sandbox`。
  - 标准地域端点使用实例域名和令牌读取 envd 版本，最长 5 秒，同时受更短的请求超时与 context 期限约束。
  - **无法取得版本时 Create、Connect 仍能返回实例，调用 Commands、Files、PTY、IsRunning、DownloadURL、UploadURL 时才返回 `ErrDataUnavailable`。**
  - **`Domain` 或 `AccessToken`（`*string`）允许为空字符串。**
  - 已确认域名时仍可调用 `GetHost`。
  - `TeamID`、`State`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`TemplateID`（可缺，`*string`）在 preview 从已核实的多规格模板创建时返回默认档真实 ID，其他创建回执可能返回模板名。0.0.1 返回服务提供的模板 ID。**
  - **`CPU`（可缺，`*float64`）可返回小数。**
  - **`OnTimeout` 可返回 `pause_filesystem`。**
  - `MemorySize`、`DiskSize`（可缺，`*int32`）单位为 MB，preview 仅在原始值能精确换算成整数 MB 时返回。
  - `sb.Result` 的 `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-connect" name="sdk-sandbox-connect"></a><code>client.Sandbox.Connect</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `Memory`（选填，`*bool`）增加 false，可从保存的文件系统启动。
  - `Timeout`（选填，`*int`）为 1–604740 秒，1–59 按 60 秒计算。显式值须大于已有的空闲时限。

出参

- 新增
  - `sb.Result.Sandbox` 可新增
    - `TemplateName`、`PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `ResourceTags`（`[]ResourceTagInfo`，每项必含字符串 `TagKey`、`TagValue`）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
- 删除
  - **`ExtraFields` 不再返回 `alias`、`clientID`、`envdVersion`、`memoryMB`、`diskSizeMB`。**
- 调整
  - 返回 `*Sandbox`。
  - 标准地域端点使用实例域名和令牌读取 envd 版本，最长 5 秒，同时受更短的请求超时与 context 期限约束。
  - **无法取得版本时 Create、Connect 仍能返回实例，调用 Commands、Files、PTY、IsRunning、DownloadURL、UploadURL 时才返回 `ErrDataUnavailable`。**
  - **`Domain` 或 `AccessToken`（`*string`）允许为空字符串。**
  - 已确认域名时仍可调用 `GetHost`。
  - `TeamID`、`State`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`TemplateID`（可缺，`*string`）返回模板 ID，preview 有时返回名称。**
  - **`CPU`（可缺，`*float64`）可返回小数。**
  - **`OnTimeout` 可返回 `pause_filesystem`。**
  - `MemorySize`、`DiskSize`（可缺，`*int32`）单位为 MB，preview 仅在原始值能精确换算成整数 MB 时返回。
  - `sb.Result` 的 `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-bind-data" name="sdk-sandbox-bind-data"></a><code>sb.BindData</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - 显式绑定时，两版都要向 `DataConnection.Version`（必填，`string`）提供真实实例的 envd 版本。
  - **原先从 `sb.Result.Sandbox.ExtraFields["envdVersion"]` 取值的代码需要另行取得版本。**
  - **回执未提供版本时，preview 允许在同一句柄上用另一有效的 `DataConnection.Version` 重新绑定。0.0.1 要求它与该句柄已绑定的版本一致。需要更正显式版本时，可用原始回执重新调用 `client.Sandbox.FromConnection`。**

出参

- 调整
  - **显式绑定有效实例域名和 API 地址时，如果回执缺少可用的实例令牌，preview 的 `EnvdAPIURL()` 可返回该地址，0.0.1 返回 `ErrDataUnavailable`。两版发送数据请求都需要有效令牌。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-get-info" name="sdk-sandbox-get-info"></a><code>client.Sandbox.GetInfo</code><br><strong>【可能不兼容变更】</strong></td>
<td>

出参

- 新增
  - 可新增
    - `TemplateName`、`PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `ResourceTags`（`[]ResourceTagInfo`，每项必含字符串 `TagKey`、`TagValue`）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
  - 通过 `ResponseMetadata.EnvelopeFields` 可读必返字符串 `code`、`message`、`requestId`。
- 删除
  - **`ExtraFields` 不再返回 `alias`、`clientID`、`envdVersion`、`memoryMB`、`diskSizeMB`。**
  - **`result.VolumeMounts`（原可缺，`[]SandboxVolumeMountInfo`）从 0.0.1 的实例查询结果中移除。preview 每项 `Name` 和 `Path` 均为必返 `string`。**
- 调整
  - **原先显示为 `running` 或 `paused` 的状态可分别返回 `resuming` 或 `pausing`、`pause_fail`、`resume_fail`。**
  - **仍可见的终止记录可成功返回 `State == "terminated"`。**
  - **不可见或已清除的记录仍可返回 `*APIError`（404）。**
  - `TeamID`、`State`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`TemplateID`（可缺，`*string`）返回模板 ID，preview 有时返回名称。**
  - **`CPU`（可缺，`*float64`）可返回小数。**
  - **`OnTimeout` 可返回 `pause_filesystem`。**
  - `MemorySize`、`DiskSize`（可缺，`*int32`）单位为 MB，preview 仅在原始值能精确换算成整数 MB 时返回。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-list" name="sdk-sandbox-list"></a><code>client.Sandbox.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 新增
  - `ResourceTags`（选填，`[]ResourceTag`，每项必填 `TagKey`、`TagValue`）用于筛选。
- 调整
  - `TemplateID`（选填，非空 `*string`）两版都可按模板 ID 筛选。preview 用 Team API Key 读取一页实例，并用 RAM 的 `sandbox:GetTemplate` 核对来源。传多规格模板成员 ID 时还需 `sandbox:ListTemplates`，可匹配同一模板其他档创建的实例。0.0.1 使用有权列出该 Team 实例的 RAM 身份调用 `ListSandboxes`，按传入的模板 ID 过滤。
  - **翻页时使用 0.0.1 为同一查询返回的 `NextToken`（可选，`Optional[string]`）。**
  - `State`（选填，`[]string`）增加 `resuming`、`pausing`、`pause_fail`、`resume_fail`，空切片表示不限状态。

出参

- 新增
  - 每个实例可新增
    - `PauseMode`（`*string`，暂停方式为 `full` 或 `filesystem`）
    - `CreatedAt`、`UpdatedAt`（`*string`，RFC 3339）
    - `ResourceTags`（`[]ResourceTagInfo`，每项必含字符串 `TagKey`、`TagValue`）
    - `Timeout`、`IdleTimeout`、`PausedRetention`（`*int64`，秒）。
- 删除
  - **`ExtraFields` 不再返回 `alias`、`clientID`、`envdVersion`、`memoryMB`、`diskSizeMB`。**
  - **`item.VolumeMounts`（原可缺，`[]SandboxVolumeMountInfo`）从 0.0.1 的实例查询结果中移除。preview 每项 `Name` 和 `Path` 均为必返 `string`。**
- 调整
  - 页的 `MaxResults`（`*int32`）为每页条数上限，1–100，默认 20。
  - preview 按模板 ID 筛选时返回，0.0.1 每页必返。
  - 列表项的 `TemplateName`（可缺，`*string`）在 preview 按模板 ID 筛选并核实来源后可返回公开名称。0.0.1 未指定模板 ID 时也可返回服务提供的名称。
  - 页的 `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **原先显示为 `running` 或 `paused` 的状态可分别返回 `resuming` 或 `pausing`、`pause_fail`、`resume_fail`。**
  - `TeamID`、`State`、`OnTimeout`（`*string`）与 `AutoResume`（`*bool`）均必返。
  - **`TemplateID`（可缺，`*string`）在 preview 按多规格模板 ID 筛选并核实来源后返回默认档真实 ID，其余查询可能返回模板名。0.0.1 返回服务提供的模板 ID。**
  - **`CPU`（可缺，`*float64`）可返回小数。**
  - **`OnTimeout` 可返回 `pause_filesystem`。**
  - `MemorySize`、`DiskSize`（可缺，`*int32`）单位为 MB，preview 仅在原始值能精确换算成整数 MB 时返回。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-sandbox-update" name="sdk-sandbox-update"></a><code>client.Sandbox.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 新增
  - `IdleTimeout`（选填，`Optional[int64]`）至少 1 秒且小于总时长，传 `Null[int64]()` 清除。
  - `VolumeMounts`（选填，`[]SandboxVolumeMount`），须提供含原有项的完整有序列表，1–50 项。
  - 每项必填当前 Team 的非空 `Name` 和唯一的绝对 `Path`。新项追加到末尾，路径不得是根目录、系统保留或隐藏目录。
- 调整
  - **`SandboxID`（必填，`string`）须为当前 Team 通过新版控制接口创建的运行中实例。**
  - **旧接口创建的实例按服务约定可返回 403。**
  - **暂停实例修改时长可返回 409。**
  - `Timeout`（选填，`*int`）与空闲时限同传时须更大。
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
<td valign="top"><a id="sdk-sandbox-pause" name="sdk-sandbox-pause"></a><code>client.Sandbox.Pause</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `Memory`（选填，`*bool`）原可省略或传 true。
  - 支持的实例现可传 false，仅保存文件系统。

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
  - **`BuildConfig.RegistryType`（原选填，`*string`）0.0.1 的源镜像配置移除此字段。**
  - **`BuildConfig.ACRInstanceID`（原选填，`*string`）0.0.1 移除指定源 ACR 企业版实例 ID 的参数。**
  - **`BuildConfig.Copy`（原选填，`*TemplateImageCopyConfig`）0.0.1 移除镜像复制目标配置。**
  - **`BuildConfig.Copy.Enabled`（原必填，`bool`）随复制配置移除。是否启用复制。**
  - **`BuildConfig.Copy.Image`（原选填，`*string`）随复制配置移除。目标镜像地址。**
  - **`BuildConfig.Copy.RegistryType`（原选填，`*string`）随复制配置移除。目标仓库类型。**
  - **`BuildConfig.Copy.ACRInstanceID`（原选填，`*string`）随复制配置移除。目标 ACR 企业版实例 ID。**
  - **`BuildConfig.Copy.RegistryConfig`（原选填，`*TemplateCopyRegistryConfig`）随复制配置移除。目标认证、TLS 和 VPC 配置。**

出参

- 新增
  - `result.Template` 新增必返 `TeamID`、`ResourceTags`（每项含 `TagKey`、`TagValue`）、`Status`（`State` 必返，可含 `FinishedAt`、`Reason.Message`、`Reason.Step`）。
  - 普通模板必返 `QoS`，可省略 `TemplateType`。
  - Layer 模板必返 `TemplateType="layer"` 并省略 `QoS`。
  - 还可返回 `TeamName`、`ResourceGroupID`、`CreatedTime`、`RuntimeConfig`、`BuildConfig`。
  - `RuntimeConfig` 可含 `CPU`、`MemorySize`、`DiskSize`、`AllowInternetAccess`、`AllowedVPCs`、`EgressVPCConfig`（`VPCID`、`VSwitchIDs`、`SecurityGroupID`、`Role`）和 `LogConfig`（`Project`、`Logstore`）。
  - `BuildConfig` 可含 `Image`、`OSType`、`StartCommand`、`ReadyCommand`、`Steps`（`Type`、`Args`）、`InstallStorageClients`、`NetworkConfig`（`VPCID`、`VSwitchID`、`SecurityGroupID`）。
- 调整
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
  - `TemplateID`（必填，`string`）在 preview 查询普通模板需 `sandbox:GetTemplate`，查询多规格模板还需 `sandbox:ListTemplates`。0.0.1 用 `sandbox:GetTemplate` 查询指定 ID。

出参

- 删除
  - **`result.Template.BuildConfig.ACRInstanceID`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供源 ACR 企业版实例 ID。**
- 调整
  - 普通模板新增必返 `QoS`（`*string`，`economy`、`default`、`performance`）。
  - `Name`、`ResourceTags`、`Status` 改为必返。
  - `RuntimeConfig`、`BuildConfig` 可包含最近一次已受理的更新。
  - preview 的普通模板回执返回传入的 ID。用任一成员 ID 查询多规格模板时，回执返回默认档真实 ID。**0.0.1 的历史模板缺少 ID 时，`TemplateID` 可返回模板名称。**
  - **普通模板的 `TemplateType` 可为空。**
  - **`Status.State="error"` 也可能表示删除失败。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-list" name="sdk-template-list"></a><code>client.Template.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 删除
  - **`Prefix`（原选填，`*string`）在 preview 可按公开名称前缀筛选，区分大小写。0.0.1 移除此字段，可以逐页按服务返回的模板名自行筛选。原 preview 多规格模板各档在服务中的名称可能与创建时的公开名称不同。**
- 调整
  - **翻页时使用 0.0.1 为同一查询返回的 `NextToken`（可选，`Optional[string]`）。**

出参

- 删除
  - **`page.Templates[i].BuildConfig.ACRInstanceID`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供源 ACR 企业版实例 ID。**
- 调整
  - 列表项目。
  - 普通模板新增必返 `QoS`（`*string`，`economy`、`default`、`performance`）。
  - `Name`、`ResourceTags`、`Status` 改为必返。
  - `RuntimeConfig`、`BuildConfig` 可包含最近一次已受理的更新。
  - **历史模板缺少 ID 时 `TemplateID` 可返回模板名称。**
  - **普通模板的 `TemplateType` 可为空。**
  - **`Status.State="error"` 也可能表示删除失败。**
  - **`MaxResults`（`*int32`）由必返改为可能缺失。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-update" name="sdk-template-update"></a><code>client.Template.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 新增
  - `QoS`（选填，`Optional[string]`）仅普通模板可传，须单独更新。取 `economy`、`default`、`performance`，`Null[string]()` 恢复 Team 套餐。
- 删除
  - **`BuildConfig.RegistryType`（原选填，`*string`）0.0.1 的源镜像配置移除此字段。**
  - **`BuildConfig.ACRInstanceID`（原选填，`*string`）0.0.1 移除指定源 ACR 企业版实例 ID 的参数。**
  - **`BuildConfig.Copy`（原选填，`*TemplateImageCopyUpdateConfig`）0.0.1 移除镜像复制目标配置。**
  - **`BuildConfig.Copy.Enabled`（原选填，`*bool`）随复制配置移除。是否启用复制。**
  - **`BuildConfig.Copy.Image`（原选填，`*string`）随复制配置移除。目标镜像地址。**
  - **`BuildConfig.Copy.RegistryType`（原选填，`*string`）随复制配置移除。目标仓库类型。**
  - **`BuildConfig.Copy.ACRInstanceID`（原选填，`*string`）随复制配置移除。目标 ACR 企业版实例 ID。**
  - **`BuildConfig.Copy.RegistryConfig`（原选填，`*TemplateCopyRegistryConfig`）随复制配置移除。目标认证、TLS 和 VPC 配置。**
  - **`BuildConfig.OSType`（原选填，`*string`）0.0.1 只在创建时接受操作系统类型。**
  - **`Plan`（原选填，`*string`）0.0.1 移除此订阅计划字段。使用 QoS 时按目标接口选择取值。**
- 调整
  - `TemplateID`（必填，`string`）在 preview 需要 `sandbox:GetTemplate` 和 `sandbox:UpdateTemplate`，操作多规格模板还需 `sandbox:ListTemplates`。0.0.1 只需 `sandbox:UpdateTemplate`，按传入的 ID 更新单个模板。
  - **更新 Layer 失败时返回 `*APIError`。**
  - `RuntimeConfig`（`Optional[TemplateRuntimeUpdateConfig]`）可传 null 恢复默认，也可单独清除其 `CPU`（有值时为正整数）、`MemorySize`、`DiskSize`（至少 1 MB）、`AllowInternetAccess`、`AllowedVPCs`、`EgressVPCConfig` 及其 `VPCID`、`VSwitchIDs`、`SecurityGroupID`、`Role`，或 `LogConfig` 及其 `Project`、`Logstore`。
  - `BuildConfig`（`Optional[TemplateBuildUpdateConfig]`）可传 null 清除整组覆盖，保留操作系统类型。也可单独清除 `Image`、`StartCommand`、`ReadyCommand`、`Steps`、`InstallStorageClients`、`NetworkConfig` 及其 `VPCID`、`VSwitchID`、`SecurityGroupID`，或 `RegistryConfig` 及其 `AuthConfig.UserName`、`AuthConfig.Password`、`CertConfig.Insecure`。

出参

- 新增
  - `result.Template` 新增必返 `TeamID`、`ResourceTags`（每项含 `TagKey`、`TagValue`）、`Status`（`State` 必返，可含 `FinishedAt`、`Reason.Message`、`Reason.Step`）。
  - 普通模板必返 `QoS`，可省略 `TemplateType`。
  - Layer 模板必返 `TemplateType="layer"` 并省略 `QoS`。
  - 还可返回 `TeamName`、`ResourceGroupID`、`CreatedTime`、`RuntimeConfig`、`BuildConfig`。
  - `RuntimeConfig` 可含 `CPU`、`MemorySize`、`DiskSize`、`AllowInternetAccess`、`AllowedVPCs`、`EgressVPCConfig`（`VPCID`、`VSwitchIDs`、`SecurityGroupID`、`Role`）和 `LogConfig`（`Project`、`Logstore`）。
  - `BuildConfig` 可含 `Image`、`OSType`、`StartCommand`、`ReadyCommand`、`Steps`（`Type`、`Args`）、`InstallStorageClients`、`NetworkConfig`（`VPCID`、`VSwitchID`、`SecurityGroupID`）。
- 调整
  - preview 的普通模板回执返回传入的 ID。用任一成员 ID 更新多规格模板时，回执返回默认档真实 ID。**0.0.1 的历史模板缺少 ID 时，返回的 `TemplateID` 可以是名称。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**
  - `result.Template.Name`（必返，`*string`）在 preview 的多规格模板回执中返回公开名称。0.0.1 的普通模板和 Layer 模板回执均返回名称。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-template-delete" name="sdk-template-delete"></a><code>client.Template.Delete</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `TemplateID`（必填，`string`）在 preview 需要 `sandbox:GetTemplate` 和 `sandbox:DeleteTemplate`，操作多规格模板还需 `sandbox:ListTemplates`。0.0.1 只需 `sandbox:DeleteTemplate`，按传入的 ID 删除单个模板。

出参

- 调整
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **用 `json.Marshal` 编码可能原为 `{}` 的回执，现在始终包含 `code`、`message`、`requestId`。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-create" name="sdk-team-create"></a><code>client.Team.Create</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 新增
  - `QoS`（选填，`*string`），取 `economy`、`default`、`performance`。
- 删除
  - **`Plan`（原选填，`*string`）0.0.1 移除 eco、std、pro、ent 的订阅计划参数。迁移时按目标合同选择 QoS 值。**

出参

- 删除
  - **`result.Team.Plan`（原可缺，`*string`）0.0.1 的团队对象移除原始订阅计划。**
- 调整
  - `Team.QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 遇到无法对应的旧套餐时省略。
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
- 删除
  - **`result.Team.Plan`（原可缺，`*string`）0.0.1 的团队对象移除原始订阅计划。**
- 调整
  - `Team.QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 遇到无法对应的旧套餐时省略。
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-list" name="sdk-team-list"></a><code>client.Team.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 新增
  - `QoS`（选填，`*string`），取 `economy`、`default`、`performance`。
- 删除
  - **`Plan`（原选填，`*string`）0.0.1 移除 eco、std、pro、ent 的订阅计划参数。迁移时按目标合同选择 QoS 值。**
- 调整
  - **翻页时使用 0.0.1 为同一查询返回的 `NextToken`（可选，`Optional[string]`）。**

出参

- 删除
  - **`page.ResponseMetadata.EnvelopeFields` 不再含 `pageNumber`、`pageSize`、`total`。**
  - **`page.Teams[i].Plan`（原可缺，`*string`）0.0.1 的团队对象移除原始订阅计划。**
- 调整
  - **`page.Total`、`page.MaxResults` 可缺。**
  - **缺少 `Teams` 的页返回带本页的 `*PaginationError`。**
  - 项目的 `QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 遇到无法对应的旧套餐时省略。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-team-update" name="sdk-team-update"></a><code>client.Team.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 新增
  - `QoS`（选填，`*string`），取 `economy`、`default`、`performance`。
- 删除
  - **`Plan`（原选填，`*string`）0.0.1 移除 eco、std、pro、ent 的订阅计划参数。迁移时按目标合同选择 QoS 值。**

出参

- 删除
  - **`result.Team.Plan`（原可缺，`*string`）0.0.1 的团队对象移除原始订阅计划。**
- 调整
  - `Team.QoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 遇到无法对应的旧套餐时省略。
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

出参

- 删除
  - **`result.APIKey.TeamPlan`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供 Key 所属团队的原始订阅计划。**
- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 遇到无法对应的旧套餐时省略。
  - **`APIKey.TeamID`（`*string`）可以省略。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-get-info" name="sdk-apikey-get-info"></a><code>client.APIKey.GetInfo</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **指定 `TeamID`（必填，`string`）但 Key 属于其他 Team 时，原来读取到不同归属会返回 `*ContractError`。现在由服务返回 `*APIError`。**

出参

- 删除
  - **`result.APIKey.TeamPlan`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供 Key 所属团队的原始订阅计划。**
- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 遇到无法对应的旧套餐时省略。
  - **`APIKey.TeamID`（`*string`）可以省略。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-list" name="sdk-apikey-list"></a><code>client.APIKey.List</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **翻页时使用 0.0.1 为同一查询返回的 `NextToken`（可选，`Optional[string]`）。**
  - `MaxResults`（选填，`*int32`）原限制 1–100，新版接受 int32，实际页大小由服务决定。

出参

- 删除
  - **`page.ResponseMetadata.EnvelopeFields` 不再含 `pageNumber`、`pageSize`、`total`。**
  - **`page.APIKeys[i].TeamPlan`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供 Key 所属团队的原始订阅计划。**
- 调整
  - **`page.MaxResults` 和项目的 `TeamID` 可缺。**
  - **缺少 `APIKeys` 的页返回带本页的 `*PaginationError`。**
  - 项目的 `TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 遇到无法对应的旧套餐时省略。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-update" name="sdk-apikey-update"></a><code>client.APIKey.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **指定 `TeamID`（必填，`string`）但 Key 属于其他 Team 时，原来读取到不同归属会返回 `*ContractError`。现在由服务返回 `*APIError`。**
  - `APIKeyID`（必填，`string`）操作不再要求额外的 DescribeApiKey 权限。

出参

- 删除
  - **`result.APIKey.TeamPlan`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供 Key 所属团队的原始订阅计划。**
- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 遇到无法对应的旧套餐时省略。
  - **`APIKey.TeamID`（`*string`）可以省略。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-reset" name="sdk-apikey-reset"></a><code>client.APIKey.Reset</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **指定 `TeamID`（必填，`string`）但 Key 属于其他 Team 时，原来读取到不同归属会返回 `*ContractError`。现在由服务返回 `*APIError`。**
  - `APIKeyID`（必填，`string`）操作不再要求额外的 DescribeApiKey 权限。

出参

- 删除
  - **`result.APIKey.TeamPlan`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供 Key 所属团队的原始订阅计划。**
- 调整
  - `APIKey.TeamQoS` 套餐字段（`*string`）有值时为 `economy`、`default`、`performance`。preview 遇到无法对应的旧套餐时省略。
  - **`APIKey.TeamID`（`*string`）可以省略。**
  - `Code`、`Message`、`RequestID`（各为 `*string`）由可缺改为必返。
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-apikey-delete" name="sdk-apikey-delete"></a><code>client.APIKey.Delete</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - **指定 `TeamID`（必填，`string`）但 Key 属于其他 Team 时，原来读取到不同归属会返回 `*ContractError`。现在由服务返回 `*APIError`。**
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
  - `MemorySize`（选填，`*int32`，MB）的正数可取 1–2147483647 的任意整数。
  - 0 的取值不变，传 -1 时须同时传 `CPU=-1`。

出参

- 调整
  - `Quota` 的 **`MemorySize`（`*int32`，MB）可返回整数 MB，例如 1537，原来正数只可能是 1024 的倍数。**
  - `Usage`（`*QuotaUsageInfo`）改为必返。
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

出参

- 删除
  - **`result.Volume.UserID`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供卷所属用户的 ID。**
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
  - **`result.Volume.UserID`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供卷所属用户的 ID。**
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

出参

- 删除
  - **`page.Volumes[i].UserID`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供卷所属用户的 ID。**
- 调整
  - 以下配置存在时，对应的字符串字段改为必返，包括 `OSSVolumeConfig.Endpoint`。
  - `AgenticBucketVolumeConfig.AgenticBucket`、`BucketName`、`Endpoint`。
  - `JuiceFSVolumeConfig.Name`、`BaseURL`。
  - **项目的 `TeamID`（`*string`）原为必返，现在可能为空指针。**
  - **成功的业务 `Code` 可以是其他字符串。**

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-volume-update" name="sdk-volume-update"></a><code>client.Volume.Update</code><br><strong>【可能不兼容变更】</strong></td>
<td>

入参

- 调整
  - `Role`（`Optional[string]`）和 `VPCConfig`（`Optional[UpdateVolumeVPCConfig]`）从须同时提交改为可分别修改、传 null 清除。
  - 提供 VPC 配置时整体替换，必填 `VPCID`、`SecurityGroupID`（`string`）与至少一个交换机的 `VSwitchIDs`（`[]string`）。

出参

- 删除
  - **`result.Volume.UserID`（原可缺，`*string`）0.0.1 移除此类型化字段。preview 在服务返回时提供卷所属用户的 ID。**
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
  - **`SandboxID`（必填，`string`）须为当前 Team 中由新版控制接口创建、且当前 RAM 身份可访问的实例。**

出参

- 删除
  - **0.0.1 的响应合同移除 preview 可从 `result.ResponseMetadata.EnvelopeFields` 读取的 `success`（可缺，`bool`）和 `httpStatusCode`（可缺，`json.Number`）。实际 HTTP 状态仍在 `result.ResponseMetadata.StatusCode`。**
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
  - **0.0.1 的响应合同移除 preview 可从 `result.ResponseMetadata.EnvelopeFields` 读取的 `success`（可缺，`bool`）和 `httpStatusCode`（可缺，`json.Number`）。实际 HTTP 状态仍在 `result.ResponseMetadata.StatusCode`。**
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
  - **翻页时使用 0.0.1 为同一查询返回的 `NextToken`（可选，`Optional[string]`）。**
  - `MaxResults`（选填，`*int32`）默认 20，两版接受 int32，实际每页数量由服务决定。

出参

- 删除
  - **0.0.1 分页结果移除 `TotalCount`（原可缺，`*int64`）以及 `Code`、`Message`、`RequestID`（原可缺，`*string`）。页请求 ID 仍可从 `page.ResponseMetadata.RequestID` 读取。**
- 调整
  - **项目的 `TeamID`（`*string`）原为必返，现在可能为空指针。**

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
<tr>
<td valign="top"><a id="sdk-templatecache-create" name="sdk-templatecache-create"></a><code>client.TemplateCache.Create</code></td>
<td>

入参

- 新增
  - 新增方法。
  - `TeamID`（必填，`string`）、`TemplateID`（必填，`string`）。

出参

- 新增
  - 返回 `*TemplateCacheCreateResult`。
  - `Code`、`Message`、`RequestID`（各 `*string`）必返。
  - `result.TemplateCache`（`TemplateCacheInfo`）必返，其中 `TeamID`、`TemplateID`（各 `*string`）可缺，`Status`、`StatusReason`、`CreatedTime`、`ImageDigest`、`ReadyTime`（各 `*string`）、`Progress`、`ImageSizeMB`（各 `*int32`）可缺。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-templatecache-list" name="sdk-templatecache-list"></a><code>client.TemplateCache.List</code></td>
<td>

入参

- 新增
  - 新增方法。
  - `TeamID`（必填，`string`）。
  - `TemplateID`、`Status`（各 `*string`）、`MaxResults`（`*int32`，默认 20）、`NextToken`（`Optional[string]`）选填。

出参

- 新增
  - 返回 `*TemplateCachePage`。
  - `Code`、`Message`、`RequestID`、`NextToken`（各 `*string`）、`MaxResults`（`*int32`）、`TemplateCaches`（`[]TemplateCacheInfo`）均可缺。
  - 项目各字段均可缺：`TeamID`、`TemplateID`、`Status`、`StatusReason`、`CreatedTime`、`ImageDigest`、`ReadyTime`（各 `*string`）、`Progress`、`ImageSizeMB`（各 `*int32`）。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-templatecache-get-info" name="sdk-templatecache-get-info"></a><code>client.TemplateCache.GetInfo</code></td>
<td>

入参

- 新增
  - 新增方法。
  - `TeamID`、`TemplateID`（各 `string`）必填。

出参

- 新增
  - 返回 `*TemplateCacheGetResult`。
  - `Code`、`Message`、`RequestID`（各 `*string`）必返。
  - `result.TemplateCache`（`TemplateCacheInfo`）必返，其中 `TeamID`、`TemplateID`（各 `*string`）可缺，`Status`、`StatusReason`、`CreatedTime`、`ImageDigest`、`ReadyTime`（各 `*string`）、`Progress`、`ImageSizeMB`（各 `*int32`）可缺。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-templatecache-delete" name="sdk-templatecache-delete"></a><code>client.TemplateCache.Delete</code></td>
<td>

入参

- 新增
  - 新增方法。
  - `TeamID`、`TemplateID`（各 `string`）必填。

出参

- 新增
  - 返回 `*OperationSuccessResult`。
  - `Code`、`Message`、`RequestID`（各 `*string`）必返，`json.Marshal` 始终包含 `code`、`message`、`requestId`。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-warmpool-create" name="sdk-warmpool-create"></a><code>client.WarmPool.Create</code></td>
<td>

入参

- 新增
  - 新增方法。
  - `TeamID`、`TemplateID`（各 `string`）必填。
  - `CapacityPolicy`（`WarmPoolCapacityPolicyInput`）必填，其中 `MinReadySandboxes`（`int64`）必填，`ScheduledPolicies`（`[]WarmPoolScheduledPolicyInput`）选填，每项 `Name`、`ScheduleExpression`（各 `string`）、`Target`（`int64`）必填，`StartTime`、`EndTime`、`TimeZone`（各 `*string`）选填。

出参

- 新增
  - 返回 `*WarmPoolCreateResult`。
  - `Code`、`Message`、`RequestID`（各 `*string`）必返。
  - `result.WarmPool`（`WarmPoolInfo`）必返：`TeamID`、`TemplateID`（各 `*string`）可缺。
  - `CapacityPolicy`（`*WarmPoolCapacityPolicyInfo`）、`Deleting`、`SourceUnavailable`（各 `*bool`）、`TargetCapacity`（`*int64`）、`Ready`、`Preparing`、`Releasing`（各 `Optional[int64]`）、`CapacityObservedTime`、`CurrentError`（各 `Optional[string]`）可缺，`Optional` 字段可为 null。
  - `CapacityPolicy` 含 `MinReadySandboxes`（`*int64`）、`ScheduledPolicies`（`[]WarmPoolScheduledPolicyInfo`，每项 `Name`、`ScheduleExpression`、`StartTime`、`EndTime`、`TimeZone` 各 `*string`、`Target` `*int64`），均可缺。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-warmpool-list" name="sdk-warmpool-list"></a><code>client.WarmPool.List</code></td>
<td>

入参

- 新增
  - 新增方法。
  - `TeamID`（必填，`string`）；`MaxResults`（`*int32`，默认 20）、`NextToken`（`Optional[string]`）选填。

出参

- 新增
  - 返回 `*WarmPoolPage`。
  - `NextToken`（`Optional[string]`）必返，末页为 null（`IsNull()` 为 true）。
  - `Code`、`Message`、`RequestID`（各 `*string`）、`MaxResults`（`*int32`）、`WarmPools`（`[]WarmPoolConfigInfo`）可缺。
  - 项目各字段均可缺：`TeamID`、`TemplateID`（各 `*string`）、`Deleting`（`*bool`）、`CapacityPolicy`（`*WarmPoolCapacityPolicyInfo`，含 `MinReadySandboxes` `*int64`、`ScheduledPolicies` `[]WarmPoolScheduledPolicyInfo`，每项 `Name`、`ScheduleExpression`、`StartTime`、`EndTime`、`TimeZone` 各 `*string`、`Target` `*int64`）。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-warmpool-get-info" name="sdk-warmpool-get-info"></a><code>client.WarmPool.GetInfo</code></td>
<td>

入参

- 新增
  - 新增方法。
  - `TeamID`、`TemplateID`（各 `string`）必填。

出参

- 新增
  - 返回 `*WarmPoolGetResult`。
  - `Code`、`Message`、`RequestID`（各 `*string`）必返。
  - `result.WarmPool`（`WarmPoolInfo`）必返：`TeamID`、`TemplateID`（各 `*string`）可缺。
  - `CapacityPolicy`（`*WarmPoolCapacityPolicyInfo`）、`Deleting`、`SourceUnavailable`（各 `*bool`）、`TargetCapacity`（`*int64`）、`Ready`、`Preparing`、`Releasing`（各 `Optional[int64]`）、`CapacityObservedTime`、`CurrentError`（各 `Optional[string]`）可缺，`Optional` 字段可为 null。
  - `CapacityPolicy` 含 `MinReadySandboxes`（`*int64`）、`ScheduledPolicies`（`[]WarmPoolScheduledPolicyInfo`，每项 `Name`、`ScheduleExpression`、`StartTime`、`EndTime`、`TimeZone` 各 `*string`、`Target` `*int64`），均可缺。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-warmpool-update" name="sdk-warmpool-update"></a><code>client.WarmPool.Update</code></td>
<td>

入参

- 新增
  - 新增方法。
  - `TeamID`、`TemplateID`（各 `string`）必填。
  - `CapacityPolicy`（`WarmPoolCapacityPolicyInput`）必填，其中 `MinReadySandboxes`（`int64`）必填，`ScheduledPolicies`（`[]WarmPoolScheduledPolicyInput`）选填，每项 `Name`、`ScheduleExpression`（各 `string`）、`Target`（`int64`）必填，`StartTime`、`EndTime`、`TimeZone`（各 `*string`）选填。

出参

- 新增
  - 返回 `*WarmPoolUpdateResult`。
  - `Code`、`Message`、`RequestID`（各 `*string`）必返。
  - `result.WarmPool`（`WarmPoolInfo`）必返：`TeamID`、`TemplateID`（各 `*string`）可缺。
  - `CapacityPolicy`（`*WarmPoolCapacityPolicyInfo`）、`Deleting`、`SourceUnavailable`（各 `*bool`）、`TargetCapacity`（`*int64`）、`Ready`、`Preparing`、`Releasing`（各 `Optional[int64]`）、`CapacityObservedTime`、`CurrentError`（各 `Optional[string]`）可缺，`Optional` 字段可为 null。
  - `CapacityPolicy` 含 `MinReadySandboxes`（`*int64`）、`ScheduledPolicies`（`[]WarmPoolScheduledPolicyInfo`，每项 `Name`、`ScheduleExpression`、`StartTime`、`EndTime`、`TimeZone` 各 `*string`、`Target` `*int64`），均可缺。

</td>
</tr>
<tr>
<td valign="top"><a id="sdk-warmpool-delete" name="sdk-warmpool-delete"></a><code>client.WarmPool.Delete</code></td>
<td>

入参

- 新增
  - 新增方法。
  - `TeamID`、`TemplateID`（各 `string`）必填。

出参

- 新增
  - 返回 `*OperationSuccessResult`。
  - `Code`、`Message`、`RequestID`（各 `*string`）必返，`json.Marshal` 始终包含 `code`、`message`、`requestId`。

</td>
</tr>
</tbody>
</table>
