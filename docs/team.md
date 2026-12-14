# Team

[控制方法与请求 ID](control.md) · [配置与权限](configuration.md) · [分页](pagination.md)

使用所选地域的 `2026-12-15` 接口。表中业务取值和范围由服务端判定，嵌套字段的必填条件在填写父对象时生效。示例中的 ID 和资源名称请换成自己的值。未附实际输出的示例仅展示调用和取值方式。

## Team.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `Description` | `*string` | 非必填 | 说明 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 服务套餐。可选 `economy`、`default`、`performance` |

**出参**

返回 `*sandbox.TeamCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Team` | `TeamInfo` | 必返 | 团队信息 |
| `Team.TeamID` | `*string` | 必返 | Team ID |
| `Team.Name` | `*string` | 可缺 | 名称 |
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 服务套餐 |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Team.Plan` | `*string` | 可缺 | 套餐 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Team.Create(ctx, sandbox.CreateTeamRequest{
    Name: sandbox.Ptr("acceptance"),
    Description: sandbox.Ptr("test group"),
    QoS: sandbox.Ptr("economy"),
})
if err != nil { return err }
if result.Team.TeamID != nil { fmt.Println(*result.Team.TeamID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Team.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 每页最多返回的条数。服务默认 `20`，≥ `1`，≤ `100`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 上一页返回的续页游标，首次查询时省略。服务默认 `null`，最少字符 `1` |
| `QoS` | `*string` | 非必填 | 服务套餐。可选 `economy`、`default`、`performance` |

**出参**

返回 `*sandbox.TeamPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `Teams` | `[]TeamInfo` | 必返 | 本页条目列表，可以为空 |
| `Teams[].TeamID` | `*string` | 可缺 | Team ID |
| `Teams[].Name` | `*string` | 可缺 | 名称 |
| `Teams[].UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Teams[].Description` | `*string` | 可缺 | 说明 |
| `Teams[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Teams[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Teams[].AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Teams[].Status` | `*string` | 可缺 | 状态 |
| `Teams[].QoS` | `*string` | 可缺 | 服务套餐 |
| `Teams[].ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Teams[].Plan` | `*string` | 可缺 | 套餐 |
| `Teams[].LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `Total` | `*int32` | 可缺 | 匹配查询的团队总数 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{
    MaxResults: sandbox.Ptr(int32(10)),
})
if err != nil { return err }
fmt.Println(len(page.Teams))
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID)
```

## Team.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

**出参**

返回 `*sandbox.TeamGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Team` | `TeamInfo` | 必返 | 团队信息 |
| `Team.TeamID` | `*string` | 必返 | Team ID |
| `Team.Name` | `*string` | 可缺 | 名称 |
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 服务套餐 |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Team.Plan` | `*string` | 可缺 | 套餐 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{
    TeamID: teamID,
})
if err != nil { return err }
if result.Team.TeamID != nil { fmt.Println(*result.Team.TeamID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Team.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Description` | `*string` | 非必填 | 说明 |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 服务套餐。可选 `economy`、`default`、`performance` |

**出参**

返回 `*sandbox.TeamUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Team` | `TeamInfo` | 必返 | 团队信息 |
| `Team.TeamID` | `*string` | 必返 | Team ID |
| `Team.Name` | `*string` | 可缺 | 名称 |
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 服务套餐 |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `Team.Plan` | `*string` | 可缺 | 套餐 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 最后修改时间 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Team.Update(ctx, sandbox.UpdateTeamRequest{
    TeamID: teamID,
    Description: sandbox.Ptr("updated group"),
    Name: sandbox.Ptr("updated"),
    QoS: sandbox.Ptr("default"),
})
if err != nil { return err }
if result.Team.TeamID != nil { fmt.Println(*result.Team.TeamID) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Team.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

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
result, err := client.Team.Delete(ctx, sandbox.DeleteTeamRequest{
    TeamID: teamID,
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```
