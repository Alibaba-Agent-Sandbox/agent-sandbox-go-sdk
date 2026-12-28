# 查询和管理团队

查询团队可取得 Team ID。创建实例、查询模板和管理 Team API Key 时，都要指定资源所属的团队。管理团队需要所选地域的 RAM 权限。[凭据与权限](configuration.md) · [管理 Team API Key](api-key.md)

[安装当前源码](../README.md#安装当前源码)。以下调用示例中的资源标识已替换为占位值。

[初始化客户端](control.md#如何调用资源方法) · [读取请求 ID](control.md#读取请求-id-和公共响应信息)

**查找和管理团队**　[`List`](#teamlist)、[`GetInfo`](#teamgetinfo)、[`Create`](#teamcreate)、[`Update`](#teamupdate)、[`Delete`](#teamdelete)

## 查询云资源

查询团队列表需要目标地域的 `sandbox:ListTeams` 权限。SDK 会读取已配置的角色、STS 临时凭据或访问密钥。下面以杭州为例。[阿里云凭据配置](configuration.md)

```go
client, err := sandbox.NewClient(sandbox.Config{Endpoint: "sandbox.cn-hangzhou.aliyuncs.com"})
if err != nil { return err }
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{MaxResults: sandbox.Ptr(int32(10))})
for ; err != io.EOF; page, err = page.NextPage(ctx) {
    if err != nil { return err }
    for _, team := range page.Teams {
        if team.TeamID != nil && team.Name != nil {
            fmt.Println(*team.TeamID, *team.Name)
        }
    }
}
```

每行输出一个同时返回了 ID 和名称的 Team。当前页为空时没有记录输出。空页也可能带下一页游标，不能把空页当成全部为空。

Team 和 API Key 的分页器根据服务返回的页码、每页条数和总数计算下一页。可查询的页码和页长由服务决定。服务调整页码时，以回包页码为准。到达末页后不再生成续页标记。

## Team

### Team.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `Description` | `*string` | 非必填 | 说明 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 团队订阅计划，如 `eco`、`std`、`pro`、`ent`。可用值由服务决定。 |

**出参**

返回 `*sandbox.TeamCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Team` | `TeamInfo` | 必返 | 团队信息 |
| `Team.TeamID` | `*string` | 必返 | Team ID |
| `Team.Name` | `*string` | 可缺 | 名称 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 团队套餐，服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Team.Create(ctx, sandbox.CreateTeamRequest{Name: &teamName, Description: &description})
if err != nil { return err }
if result.Team.TeamID != nil && result.Team.Status != nil {
    fmt.Println(*result.Team.TeamID, *result.Team.Status)
}
```

**实际输出**

```text
<Team ID> active
```

### Team.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 请求的每页条数。省略时使用服务默认值，当前为 10 |
| `PageNumber` | `*int32` | 非必填 | 页码，从 1 开始。与 `NextToken` 选填一项 |
| `NextToken` | `Optional[string]` | 非必填 | 续页字符串，如 `sandbox.Some("2")`。以 `pageNumber` 原样发送，服务判断格式和范围。自动翻页时沿用原筛选条件和每页条数 |
| `QoS` | `*string` | 非必填 | 团队订阅计划，如 `eco`、`std`、`pro`、`ent`。可用值由服务决定。连续翻页沿用相同值。 |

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
| `Teams[].LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `Teams[].UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Teams[].Description` | `*string` | 可缺 | 说明 |
| `Teams[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Teams[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Teams[].AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Teams[].Status` | `*string` | 可缺 | 状态 |
| `Teams[].QoS` | `*string` | 可缺 | 团队套餐，服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `Teams[].ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `MaxResults` | `*int32` | 必返 | 服务返回的每页条数 |
| `NextToken` | `*string` | 可缺 | 还有下一页时返回下一页的十进制页码，如 `"2"`。末页为 nil |
| `Total` | `*int32` | 必返 | 匹配查询的团队总数 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{MaxResults: sandbox.Ptr(int32(1))})
if err != nil { return err }
for _, team := range page.Teams {
    if team.Name != nil && team.Status != nil {
        fmt.Println(*team.Name, *team.Status)
    }
}
fmt.Println(page.NextToken != nil && *page.NextToken != "")
```

**实际输出**

```text
<Team 名称> active
true
```

用已有 Team 的套餐筛选，读取返回的第一个团队和本页的请求 ID。

```go
info, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{TeamID: teamID})
if err != nil { return err }
if info.Team.QoS == nil { return errors.New("team did not return a QoS value") }
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{
    QoS: info.Team.QoS, MaxResults: sandbox.Ptr(int32(1)),
})
if err != nil { return err }
match := len(page.Teams) == 1 && page.Teams[0].QoS != nil && *page.Teams[0].QoS == *info.Team.QoS
fmt.Println(page.ResponseMetadata.StatusCode, len(page.Teams), match, page.ResponseMetadata.RequestID != "")
```

```text
200 1 true true
```

### Team.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

**出参**

返回 `*sandbox.TeamGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Team` | `TeamInfo` | 必返 | 团队信息 |
| `Team.TeamID` | `*string` | 必返 | Team ID |
| `Team.Name` | `*string` | 可缺 | 名称 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 团队套餐，服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{TeamID: teamID})
if err != nil { return err }
if result.Team.Name != nil && result.Team.ReadOnly != nil {
    fmt.Println(*result.Team.Name, *result.Team.ReadOnly)
}
```

**实际输出**

```text
<Team 名称> false
```

### Team.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Description` | `*string` | 非必填 | 说明 |
| `Name` | `*string` | 非必填 | 新的团队名称，仅允许改名的团队可修改 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `QoS` | `*string` | 非必填 | 团队订阅计划，如 `eco`、`std`、`pro`、`ent`。可用值由服务决定。 |

**出参**

返回 `*sandbox.TeamUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Team` | `TeamInfo` | 必返 | 团队信息 |
| `Team.TeamID` | `*string` | 必返 | Team ID |
| `Team.Name` | `*string` | 可缺 | 名称 |
| `Team.LastModifiedTime` | `*string` | 可缺 | 本次服务回包中的最后修改时间。 |
| `Team.UserID` | `*string` | 可缺 | 团队所属用户 ID |
| `Team.Description` | `*string` | 可缺 | 说明 |
| `Team.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Team.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Team.AllowUpdateTeamName` | `*bool` | 可缺 | 是否允许修改团队名称 |
| `Team.Status` | `*string` | 可缺 | 状态 |
| `Team.QoS` | `*string` | 可缺 | 团队套餐，服务提供时保留原值，可取 `eco`、`std`、`pro`、`ent` |
| `Team.ReadOnly` | `*bool` | 可缺 | 团队是否只读 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Team.Update(ctx, sandbox.UpdateTeamRequest{TeamID: teamID, Description: &description})
if err != nil { return err }
if result.Team.Description != nil {
    fmt.Println(*result.Team.Description)
}
```

**实际输出**

```text
<Team 说明>
```

### Team.Delete

**入参**

团队仍有资源时，删除可能返回冲突错误。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 要删除的 Team ID，请先清理 Team 下的资源 |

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
result, err := client.Team.Delete(ctx, sandbox.DeleteTeamRequest{TeamID: teamID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**实际输出**

```text
200 success
```
