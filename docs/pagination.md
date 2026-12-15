# 读取列表结果和续页

用 `MaxResults` 指定每页条数。当前页为空也可能还有下一页。手动续页时请保留地域、Team、筛选条件和每页条数，原样传回上页的非空游标。不同列表的游标不能混用。

## 分页器

用 `client.Team.List(ctx, req)` 等方法读取首页，用 `page.NextPage(ctx)` 继续读取，收到 `io.EOF` 时结束。每一页的[请求 ID](control.md#读取请求-id-和公共响应信息)可从 `page.ResponseMetadata.RequestID` 获取。

- Team 和 API Key 列表使用页码。首次查询可指定 `PageNumber` 或 `NextToken`，两者只能选一项。都省略时，请求不带 `pageNumber`，由服务决定起始页。传入 `NextToken` 字符串时，SDK 将原值作为 `pageNumber` 发送，由服务判断格式和范围。SDK 根据服务返回的页码、每页条数和总数判断是否有下一页。有下一页时，`*page.NextToken` 是下一页的页码字符串，例如 `"2"`。末页的 `page.NextToken` 为 `nil`。
- 自定义域名列表支持游标和数字分页。服务只返回数字分页信息时，`page.NextToken` 可能为 `nil`，此时仍用 `page.NextPage(ctx)` 读取后续页。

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
| [`Team.List`](team.md#teamlist) | `*sandbox.TeamPage` |
| [`APIKey.List`](api-key.md#apikeylist) | `*sandbox.APIKeyPage` |
| [`Quota.List`](quota.md#quotalist) | `*sandbox.QuotaPage` |
| [`Volume.List`](volume.md#volumelist) | `*sandbox.VolumePage` |
| [`Snapshot.List`](snapshot.md#snapshotlist) | `*sandbox.SnapshotPage` |
| [`CustomDomain.List`](custom-domain.md#customdomainlist) | `*sandbox.CustomDomainPage` |

自定义域名列表若返回 `PageNumber`、`PageSize` 和 `Total`，`NextPage` 按服务给出的页码和页长继续读取，不再携带首次请求的 `MaxResults` 和 `NextToken`。服务末页省略 `NextToken`、返回空字符串或 `null` 都表示没有游标；域名数字分页仍按服务回传的总数判断。

若后续域名响应给出非空 `NextToken`，下一次请求使用该游标，不再发送旧的 `PageNumber` 和 `PageSize`。首次请求仍按你显式填写的参数发送。
