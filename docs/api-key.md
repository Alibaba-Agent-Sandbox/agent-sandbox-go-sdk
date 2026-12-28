# 管理 Team API Key

已有 Team API Key 时，可以直接配置它来访问所属团队的实例。要创建、查询、重置或删除 Key，请使用具备相应 RAM 权限的身份。创建或重置后，将取得的明文放进应用的密钥配置。重置后应更新仍在使用原值的应用。[配置 Team API Key](configuration.md#配置-team-api-key)

[安装当前源码](../README.md#安装当前源码)。以下调用示例中的资源标识已替换为占位值。

[初始化客户端](control.md#如何调用资源方法) · [读取请求 ID](control.md#读取请求-id-和公共响应信息)

**查找团队的 Key**　[`List`](#apikeylist)、[`GetInfo`](#apikeygetinfo)

**创建、更新及轮换**　[`Create`](#apikeycreate)、[`Update`](#apikeyupdate)、[`Reset`](#apikeyreset)、[`Delete`](#apikeydelete)

## APIKey

### APIKey.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 省略时使用账号默认 Team。指定 Team 时，回执应能确认 Key 属于该 Team |
| `Name` | `*string` | 非必填 | 名称 |
| `ExpireTime` | `*string` | 非必填 | 过期时间，UTC RFC 3339 |
| `IPWhitelist` | `[]IPConfig` | 非必填 | 与 IPBlacklist 最多填写一个非空列表 |
| `IPWhitelist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPWhitelist[].Description` | `*string` | 非必填 | 说明 |
| `IPBlacklist` | `[]IPConfig` | 非必填 | 与 IPWhitelist 最多填写一个非空列表 |
| `IPBlacklist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPBlacklist[].Description` | `*string` | 非必填 | 说明 |
| `AllowedVPCs` | `Optional[[]string]` | 非必填 | 允许使用此 Key 的来源 VPC ID。省略、`null` 或 `[]` 均表示不限来源 VPC |

**出参**

返回 `*sandbox.APIKeyCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key 信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | 服务返回的 Key 所属 Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
expires := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
result, err := client.APIKey.Create(ctx, sandbox.CreateAPIKeyRequest{
    TeamID: &teamID, Name: &keyName, ExpireTime: &expires,
})
if err != nil { return err }
key := result.APIKey
if key.Status != nil {
    hasValue := key.APIKeyValue != nil && *key.APIKeyValue != ""
    fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID, *key.Status, hasValue)
}
```

**实际输出**

```text
200 <请求 ID> active true
```

### APIKey.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 省略时查询当前身份有权访问的资源。指定 Team 时，每条回执都应能确认 Key 属于该 Team |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 按 Key 状态筛选，如 `active`、`inactive`。可用值由服务决定 |
| `MaxResults` | `*int32` | 非必填 | 请求的每页条数。省略时使用服务默认值，当前为 10 |
| `PageNumber` | `*int32` | 非必填 | 页码，从 1 开始。与 `NextToken` 选填一项 |
| `NextToken` | `Optional[string]` | 非必填 | 续页字符串，如 `sandbox.Some("2")`。以 `pageNumber` 原样发送，服务判断格式和范围。自动翻页时沿用原筛选条件和每页条数 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `UserID` | `*string` | 非必填 | 用户 ID |

**出参**

返回 `*sandbox.APIKeyPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `APIKeys` | `[]APIKeyInfo` | 必返 | 本页条目列表，可以为空 |
| `APIKeys[].APIKeyID` | `*string` | 可缺 | API Key ID |
| `APIKeys[].APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKeys[].APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKeys[].Name` | `*string` | 可缺 | 名称 |
| `APIKeys[].LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `APIKeys[].UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKeys[].Username` | `*string` | 可缺 | 用户名 |
| `APIKeys[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKeys[].ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKeys[].LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKeys[].TeamID` | `*string` | 可缺 | Team ID |
| `APIKeys[].TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKeys[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKeys[].Status` | `*string` | 可缺 | 状态 |
| `APIKeys[].TeamQoS` | `*string` | 可缺 | 所属团队的套餐。服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `APIKeys[].Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKeys[].IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKeys[].IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKeys[].IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKeys[].IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKeys[].IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKeys[].IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKeys[].AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `MaxResults` | `*int32` | 必返 | 服务返回的每页条数 |
| `NextToken` | `*string` | 可缺 | 还有下一页时返回下一页的十进制页码，如 `"2"`。末页为 nil |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.APIKey.List(ctx, sandbox.ListAPIKeysRequest{TeamID: sandbox.Ptr(teamID), MaxResults: sandbox.Ptr(int32(1))})
if err != nil { return err }
for _, key := range page.APIKeys {
    if key.Status != nil {
        fmt.Println(*key.Status, len(key.IPWhitelist), len(key.IPBlacklist))
    }
}
```

**实际输出**

```text
active 0 0
```

### APIKey.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 按 Key ID 查询。指定 Team 时，回执缺少归属或归属不同会返回 `*sandbox.ContractError`。 |
| `APIKeyID` | `string` | 必填 | API Key ID |

**出参**

返回 `*sandbox.APIKeyGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key 信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | 服务返回的 Key 所属 Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.APIKey.GetInfo(ctx, sandbox.DescribeAPIKeyRequest{TeamID: sandbox.Ptr(teamID), APIKeyID: apiKeyID})
if err != nil { return err }
if result.APIKey.Status != nil {
    fmt.Println(*result.APIKey.Status, result.APIKey.APIKeyValue != nil)
}
```

**实际输出**

```text
active true
```

### APIKey.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 提供时先读取 Key 详情，确认它属于该 Team 后才执行写入。省略时直接使用 Key ID。 |
| `APIKeyID` | `string` | 必填 | API Key ID |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | `active` 或 `inactive` |
| `ExpireTime` | `*string` | 非必填 | 过期时间，UTC RFC 3339 |
| `IPWhitelist` | `Optional[[]IPConfig]` | 非必填 | 白名单与黑名单最多一个非空。传列表时，省略或传 null 的黑名单会被清除 |
| `IPWhitelist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPWhitelist[].Description` | `*string` | 非必填 | 说明 |
| `IPBlacklist` | `Optional[[]IPConfig]` | 非必填 | 白名单与黑名单最多一个非空。传列表时，省略或传 null 的白名单会被清除 |
| `IPBlacklist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPBlacklist[].Description` | `*string` | 非必填 | 说明 |
| `AllowedVPCs` | `Optional[[]string]` | 非必填 | 来源 VPC ID 列表。省略或 `null` 保留原设置，`[]` 移除 VPC 限制 |

省略所有更新字段时不发请求体。要清空全部来源限制，将 `IPWhitelist` 和 `IPBlacklist` 都设为 `sandbox.Some([]sandbox.IPConfig{})`，将 `AllowedVPCs` 设为 `sandbox.Some([]string{})`。

**出参**

返回 `*sandbox.APIKeyUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key 信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | 服务返回的 Key 所属 Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.APIKey.Update(ctx, sandbox.UpdateAPIKeyRequest{
    TeamID: &teamID, APIKeyID: apiKeyID, Status: sandbox.Ptr("inactive"),
})
if err != nil { return err }
if result.APIKey.Status != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID, *result.APIKey.Status)
}
```

**实际输出**

```text
200 <请求 ID> inactive
```

### APIKey.Reset

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 提供时先读取 Key 详情，确认它属于该 Team 后才执行写入。省略时直接使用 Key ID。 |
| `APIKeyID` | `string` | 必填 | API Key ID |

**出参**

返回 `*sandbox.APIKeyResetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key 信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | 服务返回的 Key 所属 Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | API Key 所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.APIKey.Reset(ctx, sandbox.ResetAPIKeyRequest{TeamID: &teamID, APIKeyID: apiKeyID})
if err != nil { return err }
key := result.APIKey
if key.APIKeyID != nil {
    hasValue := key.APIKeyValue != nil && *key.APIKeyValue != ""
    fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID, *key.APIKeyID == apiKeyID, hasValue)
}
```

**实际输出**

```text
200 <请求 ID> true true
```

### APIKey.Delete

**入参**

删除前须将状态设为 inactive。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 提供时先读取 Key 详情，确认它属于该 Team 后才执行写入。省略时直接使用 Key ID。 |
| `APIKeyID` | `string` | 必填 | 待删除的 Key ID，Key 必须已设为 `inactive` |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.APIKey.Delete(ctx, sandbox.DeleteAPIKeyRequest{TeamID: &teamID, APIKeyID: apiKeyID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID, *result.Message)
}
```

**实际输出**

```text
200 <请求 ID> success
```
