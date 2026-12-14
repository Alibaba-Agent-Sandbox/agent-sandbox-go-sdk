# 读取列表结果和续页

模板、沙箱、团队等资源的列表都可分页。阅读当前页的条目及请求 ID 后，再按返回的分页信息继续读取。最后一页由分页状态或游标决定，一页为空时也应检查是否还有下一页。[模板列表](template.md#templatelist) · [实例列表](sandbox.md#sandboxlist)

## 分页器

Team、ApiKey、Template、Sandbox、Volume 和 Snapshot 列表都可以用 `MaxResults` 指定每页条数，用 `NextToken` 续读。手动续读时保留原来的地域、Team、筛选条件和每页条数，原样传回上一页的非空游标。不要解析游标或在不同接口之间复用。Team 和 ApiKey 也支持从指定页码开始，页码与游标二选一。CustomDomain 另支持按页码和每页条数查询。

Go 的 `List(ctx, req)` 直接返回首页。用当前页的 `NextPage(ctx)` 读取后续页，读完会收到 `io.EOF`。

<a id="pager"></a>

### 分页续读

查询实例时，同时传 `TemplateID` 和 `TemplateName` 会直接使用区域 POP 的游标。手动续页时保留这两个原始值。省略状态时，服务可能返回已终止的实例。

汇总多规格模板时，区域 POP 的一页可能只有其他模板的实例。此时当前页为空。继续调用 `page.NextPage(ctx)`，直到收到 `io.EOF`。如果已有按多规格 ID 查询时取得的实例网关游标，请从首页重新查询。

#### page.NextPage

资源的 `List(ctx, req)` 返回对应的类型化首页。后续页沿用最初的筛选条件，每一页保留自己的响应信息。

| 方法 | 返回值 |
| --- | --- |
| `page.NextPage(ctx, headers...)` | `(*T, error)`。读完最后一页后返回 `io.EOF`。可用 context 设置单页期限，可选的 `http.Header` 只影响该次读取。传输失败保留游标。分页契约错误返回该页和 `*sandbox.PaginationError`（`Action`、`Reason`、`RequestID`、`LastResult`）。 |

页码和每页条数按传入值提交，服务决定可用范围。Team 和 API Key 的分页器根据服务响应中的 `pageNumber`、`pageSize` 和 `total` 计算续页标记。
