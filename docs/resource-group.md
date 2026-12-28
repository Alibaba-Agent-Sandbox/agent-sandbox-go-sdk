# 变更团队所属的资源组

需要调整团队的资源组时，准备 Team ID、目标资源组 ID 和对应的 RAM 权限。完成迁移后可以查询团队详情核对新的资源组。[查询团队详情](team.md) · [凭据与权限](configuration.md)

[安装当前源码](../README.md#安装当前源码)。以下调用示例中的资源标识已替换为占位值。

[初始化客户端](control.md#如何调用资源方法) · [读取请求 ID](control.md#读取请求-id-和公共响应信息)

## ResourceGroup

### ResourceGroup.Change

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ResourceType` | `string` | 必填 | 迁移 Team 时传 `"Team"` |
| `ResourceID` | `string` | 必填 | 要迁移的 Team ID |
| `NewResourceGroupID` | `string` | 必填 | 目标资源组 ID |

**出参**

返回 `*sandbox.ResourceGroupChangeResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.ResourceGroup.Change(ctx, sandbox.ChangeResourceGroupRequest{
    ResourceType: "Team",
    ResourceID: teamID,
    NewResourceGroupID: resourceGroupID,
})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID != "")
```

同一次杭州 Go 调用的输出如下。随后调用 `client.Team.GetInfo`，读回的 `Team.ResourceGroupID` 与提交的 `NewResourceGroupID` 相同。

```text
200 true
```
