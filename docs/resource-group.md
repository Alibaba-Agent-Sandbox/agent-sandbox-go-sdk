# ResourceGroup

[控制方法与请求 ID](control.md) · [配置与权限](configuration.md) · [分页](pagination.md)

使用所选地域的 `2026-08-20` 接口。表中业务取值和范围由服务端判定，嵌套字段的必填条件在填写父对象时生效。示例中的 ID 和资源名称请换成自己的值。未附实际输出的示例仅展示调用和取值方式。

## ResourceGroup.Change

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ResourceType` | `string` | 必填 | 资源类型 |
| `ResourceID` | `string` | 必填 | 资源 ID |
| `NewResourceGroupID` | `string` | 必填 | 新资源组Id |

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
fmt.Println(result.ResponseMetadata.RequestID)
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```
