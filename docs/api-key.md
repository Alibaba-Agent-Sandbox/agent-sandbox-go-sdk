# APIKey

[控制方法与请求 ID](control.md) · [配置与权限](configuration.md) · [分页](pagination.md)

使用所选地域的 `2026-12-15` 接口。表中业务取值和范围由服务端判定，嵌套字段的必填条件在填写父对象时生效。示例中的 ID 和资源名称请换成自己的值。未附实际输出的示例仅展示调用和取值方式。

## APIKey.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `Name` | `*string` | 非必填 | 名称 |
| `ExpireTime` | `*string` | 非必填 | 到期时间 |
| `IPWhitelist` | `[]IPConfig` | 非必填 | 允许访问的来源 IP 规则 |
| `IPWhitelist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPWhitelist[].Description` | `*string` | 非必填 | 说明 |
| `IPBlacklist` | `[]IPConfig` | 非必填 | 禁止访问的来源 IP 规则 |
| `IPBlacklist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPBlacklist[].Description` | `*string` | 非必填 | 说明 |
| `AllowedVPCs` | `Optional[[]string]` | 非必填 | 省略、传 null 或 [] 均允许从任意 VPC 使用 |

**出参**

返回 `*sandbox.APIKeyCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `APIKey.TeamPlan` | `*string` | 可缺 | 所属 Team 的套餐 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.APIKey.Create(ctx, sandbox.CreateAPIKeyRequest{
    TeamID: teamID,
    Name: sandbox.Ptr("demo"),
    IPWhitelist: []sandbox.IPConfig{sandbox.IPConfig{IPAddress: sandbox.Ptr("192.0.2.4/32"), Description: sandbox.Ptr("office")}},
})
if err != nil { return err }
if result.APIKey.APIKeyID != nil { fmt.Println(*result.APIKey.APIKeyID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## APIKey.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 状态 |
| `MaxResults` | `*int32` | 非必填 | 每页最多返回的条数。服务默认 `20`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 上一页返回的续页游标，首次查询时省略。服务默认 `null` |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `UserID` | `*string` | 非必填 | 团队所属用户 ID |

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
| `APIKeys[].UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKeys[].Username` | `*string` | 可缺 | 用户名 |
| `APIKeys[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKeys[].ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKeys[].LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKeys[].TeamID` | `*string` | 可缺 | Team ID |
| `APIKeys[].TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `APIKeys[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKeys[].Status` | `*string` | 可缺 | 状态 |
| `APIKeys[].TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
| `APIKeys[].Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKeys[].IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKeys[].IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKeys[].IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKeys[].IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKeys[].IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKeys[].IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKeys[].AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `APIKeys[].TeamPlan` | `*string` | 可缺 | 所属 Team 的套餐 |
| `APIKeys[].LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.APIKey.List(ctx, sandbox.ListAPIKeysRequest{
    TeamID: teamID,
    MaxResults: sandbox.Ptr(int32(10)),
})
if err != nil { return err }
fmt.Println(len(page.APIKeys))
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID)
```

## APIKey.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |

**出参**

返回 `*sandbox.APIKeyGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `APIKey.TeamPlan` | `*string` | 可缺 | 所属 Team 的套餐 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.APIKey.GetInfo(ctx, sandbox.DescribeAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
if err != nil { return err }
if result.APIKey.APIKeyID != nil { fmt.Println(*result.APIKey.APIKeyID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## APIKey.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 状态 |
| `ExpireTime` | `*string` | 非必填 | 到期时间 |
| `IPWhitelist` | `Optional[[]IPConfig]` | 非必填 | 与黑名单不能同时非空。传列表时，未填或为 null 的黑名单会清空 |
| `IPWhitelist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPWhitelist[].Description` | `*string` | 非必填 | 说明 |
| `IPBlacklist` | `Optional[[]IPConfig]` | 非必填 | 传列表时，未填或为 null 的白名单会清空。两份名单都未传列表时保留原值 |
| `IPBlacklist[].IPAddress` | `*string` | 非必填 | IPv4 地址或 IPv4 CIDR 网段 |
| `IPBlacklist[].Description` | `*string` | 非必填 | 说明 |
| `AllowedVPCs` | `Optional[[]string]` | 非必填 | 省略或传 null 保留，[] 清空 |

省略所有更新字段时不发请求体。要清空全部来源限制，将 `IPWhitelist` 和 `IPBlacklist` 都设为 `sandbox.Some([]sandbox.IPConfig{})`，将 `AllowedVPCs` 设为 `sandbox.Some([]string{})`。

**出参**

返回 `*sandbox.APIKeyUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `APIKey.TeamPlan` | `*string` | 可缺 | 所属 Team 的套餐 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.APIKey.Update(ctx, sandbox.UpdateAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
    Name: sandbox.Ptr("reports-reader"),
})
if err != nil { return err }
if result.APIKey.APIKeyID != nil { fmt.Println(*result.APIKey.APIKeyID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## APIKey.Reset

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |

**出参**

返回 `*sandbox.APIKeyResetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `APIKey` | `APIKeyInfo` | 必返 | Team API Key信息 |
| `APIKey.APIKeyID` | `*string` | 必返 | API Key ID |
| `APIKey.APIKeyValue` | `*string` | 可缺 | 凭据明文，请妥善保管 |
| `APIKey.APIKeyMask` | `*string` | 可缺 | 用于显示的掩码，无法用它鉴权 |
| `APIKey.Name` | `*string` | 可缺 | 名称 |
| `APIKey.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `APIKey.Username` | `*string` | 可缺 | 用户名 |
| `APIKey.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `APIKey.ExpireTime` | `*string` | 可缺 | 到期时间 |
| `APIKey.LastUsedTime` | `*string` | 可缺 | 最近使用时间 |
| `APIKey.TeamID` | `*string` | 可缺 | Team ID |
| `APIKey.TeamName` | `*string` | 可缺 | 模板所属的 Team 名称 |
| `APIKey.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `APIKey.Status` | `*string` | 可缺 | 状态 |
| `APIKey.TeamQoS` | `*string` | 可缺 | 所属团队的套餐。可识别的值为 `economy`、`default`、`performance` |
| `APIKey.Source` | `*string` | 可缺 | 凭据来源，如 `generated`（生成）或 `custom`（导入） |
| `APIKey.IPWhitelist` | `[]IPConfigInfo` | 可缺 | 允许访问的来源 IP 规则 |
| `APIKey.IPWhitelist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPWhitelist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.IPBlacklist` | `[]IPConfigInfo` | 可缺 | 禁止访问的来源 IP 规则 |
| `APIKey.IPBlacklist[].IPAddress` | `*string` | 可缺 | IPv4 地址或 IPv4 CIDR 网段 |
| `APIKey.IPBlacklist[].Description` | `*string` | 可缺 | 说明 |
| `APIKey.AllowedVPCs` | `[]string` | 可缺 | 允许的入站来源 VPC ID |
| `APIKey.TeamPlan` | `*string` | 可缺 | 所属 Team 的套餐 |
| `APIKey.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.APIKey.Reset(ctx, sandbox.ResetAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
if err != nil { return err }
if result.APIKey.APIKeyID != nil { fmt.Println(*result.APIKey.APIKeyID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## APIKey.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `APIKeyID` | `string` | 必填 | API Key ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.APIKey.Delete(ctx, sandbox.DeleteAPIKeyRequest{
    TeamID: teamID,
    APIKeyID: apiKeyID,
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```
