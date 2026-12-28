# 读取列表结果和续页

用 `MaxResults` 指定每页条数。当前页为空也可能还有下一页。手动续页时请保留地域、Team、筛选条件和每页条数，原样传回上页的非空游标。不同列表的游标不能混用。

## 分页器

用 `client.Template.List(ctx, req)` 等方法读取首页，用 `page.NextPage(ctx)` 继续读取，收到 `io.EOF` 时结束。每一页的[请求 ID](control.md#读取请求-id-和公共响应信息)可从 `page.ResponseMetadata.RequestID` 获取。服务未返回 `NextToken`，或其值为空字符串或 `null` 时，表示没有后续游标。

<a id="pager"></a>

### 分页续读

查询实例时，同时传 `TemplateID` 和 `TemplateName` 会直接使用区域 POP 的游标。手动续页时保留这两个原始值。省略状态时，服务可能返回已终止的实例。

汇总多规格模板时，区域 POP 的一页可能只有其他模板的实例。此时当前页为空。继续调用 `page.NextPage(ctx)`，直到收到 `io.EOF`。如果已有按多规格 ID 查询时取得的实例网关游标，请从首页重新查询。

#### page.NextPage

后续页沿用最初的筛选条件，每一页保留自己的响应信息。[按前缀读取多页模板](control.md#读取多页结果)

| 方法 | 返回值 |
| --- | --- |
| `page.NextPage(ctx, headers...)` | `(*T, error)`。读完最后一页后返回 `io.EOF`。可用 context 设置单页期限，可选的 `http.Header` 只影响该次读取。传输失败保留游标。分页契约错误返回该页和 `*sandbox.PaginationError`（`Action`、`Reason`、`RequestID`、`LastResult`）。 |

| 列表方法与返回字段 | 首页和后续页的类型 |
| --- | --- |
| [`Sandbox.List`](sandbox.md#sandboxlist) | `*sandbox.SandboxPage` |
| [`Template.List`](template.md#templatelist) | `*sandbox.TemplatePage` |
| [`Volume.List`](volume.md#volumelist) | `*sandbox.VolumePage` |
| [`Snapshot.List`](snapshot.md#snapshotlist) | `*sandbox.SnapshotPage` |
| [`Team.List`](team.md#teamlist) | `*sandbox.TeamPage` |
| [`APIKey.List`](api-key.md#apikeylist) | `*sandbox.APIKeyPage` |
| [`Quota.List`](quota.md#quotalist) | `*sandbox.QuotaPage` |
