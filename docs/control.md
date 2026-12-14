# 控制方法、参数与返回值

## 按任务查找方法

方法都接受 `context.Context` 和一个请求结构。模块导入名为 `sandbox`。示例中的 ID、镜像地址 image、OSS 域名 ossEndpoint、存储桶 bucketName 和角色 roleARN 请替换为自己的值。

域名、资源组变更、指标和资源用量使用所在地域的 Sandbox/2026-08-20 接口。

| 入口 | 用途 | 方法 |
| --- | --- | --- |
| `client.Sandbox` | 运行实例 | [Create](sandbox.md#sandboxcreate), [List](sandbox.md#sandboxlist), [GetInfo](sandbox.md#sandboxgetinfo), [Update](sandbox.md#sandboxupdate), [Pause](sandbox.md#sandboxpause), [Connect](sandbox.md#sandboxconnect), [Kill](sandbox.md#sandboxkill), [AllocateL4Endpoint](sandbox.md#sandboxallocatel4endpoint) |
| `client.Template` | 模板 | [Create](template.md#templatecreate), [List](template.md#templatelist), [GetInfo](template.md#templategetinfo), [Update](template.md#templateupdate), [Delete](template.md#templatedelete) |
| `client.Team` | 团队 | [Create](team.md#teamcreate), [List](team.md#teamlist), [GetInfo](team.md#teamgetinfo), [Update](team.md#teamupdate), [Delete](team.md#teamdelete) |
| `client.APIKey` | 团队凭据 | [Create](api-key.md#apikeycreate), [List](api-key.md#apikeylist), [GetInfo](api-key.md#apikeygetinfo), [Update](api-key.md#apikeyupdate), [Reset](api-key.md#apikeyreset), [Delete](api-key.md#apikeydelete) |
| `client.Quota` | 团队配额 | [List](quota.md#quotalist), [GetInfo](quota.md#quotagetinfo), [Update](quota.md#quotaupdate), [Delete](quota.md#quotadelete) |
| `client.Volume` | 挂载卷 | [Create](volume.md#volumecreate), [List](volume.md#volumelist), [GetInfo](volume.md#volumegetinfo), [Update](volume.md#volumeupdate), [Delete](volume.md#volumedelete) |
| `client.Snapshot` | 实例快照 | [Create](snapshot.md#snapshotcreate), [List](snapshot.md#snapshotlist), [GetInfo](snapshot.md#snapshotgetinfo), [Delete](snapshot.md#snapshotdelete) |
| `client.CustomDomain` | 自定义域名 | [Create](custom-domain.md#customdomaincreate), [List](custom-domain.md#customdomainlist), [GetInfo](custom-domain.md#customdomaingetinfo), [Update](custom-domain.md#customdomainupdate), [Delete](custom-domain.md#customdomaindelete) |
| `client.ResourceGroup` | 移动团队资源组 | [Change](resource-group.md#resourcegroupchange) |
| `client.Metrics` | 监控指标 | [GetInfo](metrics.md#metricsgetinfo) |
| `client.ResourceUsage` | 资源用量 | [GetInfo](resource-usage.md#resourceusagegetinfo) |

## 如何调用资源方法

可选标量用 `sandbox.Ptr(value)`。字段类型为 `sandbox.Optional[T]` 时，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。JSON 中，切片和映射的零值表示省略，非 nil 的空切片或空映射显式传空。重复的查询参数按元素发送，空切片不产生查询项。

`page, err := resource.List(ctx, req)` 返回首页。继续读取请调用 `page.NextPage(ctx)`，读完后返回 `io.EOF`。空页也可能带下一页游标。每一页可用 context 设置期限。从 `client.WithAPIHeaders(headers)` 返回的客户端调用 `List`，设置的请求头适用于每一页。用 `page.NextPage(ctx, overrides)` 覆盖本页的同名请求头，其他请求头继续发送。再调用 `NextPage(ctx)` 时沿用该客户端的设置。

调用失败时检查返回的 error。每个结果对象的 `ResponseMetadata` 包含 `StatusCode int`、`RequestID string`、`Headers http.Header` 和 `EnvelopeFields map[string]any`。服务返回的其他允许字段保存在 `ExtraFields map[string]any`。表中的嵌套字段以父对象有值为前提，`[]` 表示列表中的一项。

Team、ApiKey、Template、Sandbox、Volume 和 Snapshot 列表都可以用 `MaxResults` 指定每页条数，用 `NextToken` 续读。手动续读时保留原来的地域、Team、筛选条件和每页条数，原样传回上一页的非空游标。不要解析游标或在不同接口之间复用。CustomDomain 另支持按页码和每页条数查询。

### 读取请求 ID 和公共响应信息

创建或连接实例后读 `sb.Result.ResponseMetadata`。其他成功响应读 `result.ResponseMetadata`，列表首页和续页读 `page.ResponseMetadata`。每次成功响应的 `StatusCode`、`RequestID` 都对应这次 HTTP 请求。

```go
var apiErr *sandbox.APIError
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.RequestID)
}
```

服务返回的业务码可从 `apiErr.Code` 读取字符串形式。从 `apiErr.RawCode` 可区分 JSON 字符串（`string`）和数字（`json.Number`）。服务省略业务码时这两个字段分别为 `""` 和 `nil`。HTTP 状态码单独从 `apiErr.StatusCode` 读取。

服务已响应但缺少必须字段时，`*sandbox.ContractError` 提供有问题的 `Field` 和收到的 `RequestID`。在发送前发现输入错误时没有云端请求 ID。实例内命令、文件和终端的错误使用相应的数据接口。[实例方法](data-examples.md)


## Sandbox

<a id="sandboxcreate"></a>
- [`Sandbox.Create`](sandbox.md#sandboxcreate)

<a id="sandboxlist"></a>
- [`Sandbox.List`](sandbox.md#sandboxlist)

<a id="sandboxgetinfo"></a>
- [`Sandbox.GetInfo`](sandbox.md#sandboxgetinfo)

<a id="sandboxupdate"></a>
- [`Sandbox.Update`](sandbox.md#sandboxupdate)

<a id="sandboxpause"></a>
- [`Sandbox.Pause`](sandbox.md#sandboxpause)

<a id="sandboxconnect"></a>
- [`Sandbox.Connect`](sandbox.md#sandboxconnect)

<a id="sandboxkill"></a>
- [`Sandbox.Kill`](sandbox.md#sandboxkill)

<a id="sandboxallocatel4endpoint"></a>
- [`Sandbox.AllocateL4Endpoint`](sandbox.md#sandboxallocatel4endpoint)


## Template

<a id="templatecreate"></a>
- [`Template.Create`](template.md#templatecreate)

<a id="templatelist"></a>
- [`Template.List`](template.md#templatelist)

<a id="templategetinfo"></a>
- [`Template.GetInfo`](template.md#templategetinfo)

<a id="templateupdate"></a>
- [`Template.Update`](template.md#templateupdate)

<a id="templatedelete"></a>
- [`Template.Delete`](template.md#templatedelete)


## Team

<a id="teamcreate"></a>
- [`Team.Create`](team.md#teamcreate)

<a id="teamlist"></a>
- [`Team.List`](team.md#teamlist)

<a id="teamgetinfo"></a>
- [`Team.GetInfo`](team.md#teamgetinfo)

<a id="teamupdate"></a>
- [`Team.Update`](team.md#teamupdate)

<a id="teamdelete"></a>
- [`Team.Delete`](team.md#teamdelete)


## APIKey

<a id="apikeycreate"></a>
- [`APIKey.Create`](api-key.md#apikeycreate)

<a id="apikeylist"></a>
- [`APIKey.List`](api-key.md#apikeylist)

<a id="apikeygetinfo"></a>
- [`APIKey.GetInfo`](api-key.md#apikeygetinfo)

<a id="apikeyupdate"></a>
- [`APIKey.Update`](api-key.md#apikeyupdate)

<a id="apikeyreset"></a>
- [`APIKey.Reset`](api-key.md#apikeyreset)

<a id="apikeydelete"></a>
- [`APIKey.Delete`](api-key.md#apikeydelete)


## Quota

<a id="quotalist"></a>
- [`Quota.List`](quota.md#quotalist)

<a id="quotagetinfo"></a>
- [`Quota.GetInfo`](quota.md#quotagetinfo)

<a id="quotaupdate"></a>
- [`Quota.Update`](quota.md#quotaupdate)

<a id="quotadelete"></a>
- [`Quota.Delete`](quota.md#quotadelete)


## Volume

<a id="volumecreate"></a>
- [`Volume.Create`](volume.md#volumecreate)

<a id="volumelist"></a>
- [`Volume.List`](volume.md#volumelist)

<a id="volumegetinfo"></a>
- [`Volume.GetInfo`](volume.md#volumegetinfo)

<a id="volumeupdate"></a>
- [`Volume.Update`](volume.md#volumeupdate)

<a id="volumedelete"></a>
- [`Volume.Delete`](volume.md#volumedelete)


## Snapshot

<a id="snapshotcreate"></a>
- [`Snapshot.Create`](snapshot.md#snapshotcreate)

<a id="snapshotlist"></a>
- [`Snapshot.List`](snapshot.md#snapshotlist)

<a id="snapshotgetinfo"></a>
- [`Snapshot.GetInfo`](snapshot.md#snapshotgetinfo)

<a id="snapshotdelete"></a>
- [`Snapshot.Delete`](snapshot.md#snapshotdelete)


## CustomDomain

<a id="customdomaincreate"></a>
- [`CustomDomain.Create`](custom-domain.md#customdomaincreate)

<a id="customdomainlist"></a>
- [`CustomDomain.List`](custom-domain.md#customdomainlist)

<a id="customdomaingetinfo"></a>
- [`CustomDomain.GetInfo`](custom-domain.md#customdomaingetinfo)

<a id="customdomainupdate"></a>
- [`CustomDomain.Update`](custom-domain.md#customdomainupdate)

<a id="customdomaindelete"></a>
- [`CustomDomain.Delete`](custom-domain.md#customdomaindelete)


## ResourceGroup

<a id="resourcegroupchange"></a>
- [`ResourceGroup.Change`](resource-group.md#resourcegroupchange)


## Metrics

<a id="metricsgetinfo"></a>
- [`Metrics.GetInfo`](metrics.md#metricsgetinfo)


## ResourceUsage

<a id="resourceusagegetinfo"></a>
- [`ResourceUsage.GetInfo`](resource-usage.md#resourceusagegetinfo)
