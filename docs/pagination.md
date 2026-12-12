# 读取列表结果和续页

模板、沙箱、团队等资源的列表都可分页。阅读当前页的条目及请求 ID 后，再按返回的分页信息继续读取。最后一页由分页状态或游标决定，一页为空时也应检查是否还有下一页。[模板列表](template.md#templatelist) · [实例列表](sandbox.md#sandboxlist)

## 分页器

Go 的 `List(ctx, req)` 直接返回首页。用当前页的 `NextPage(ctx)` 读取后续页，读完会收到 `io.EOF`。

<a id="pager"></a>

### 分页续读

#### page.NextPage

资源的 `List(ctx, req)` 返回对应的类型化首页。后续页沿用最初的筛选条件，每一页保留自己的响应信息。

| 方法 | 返回值 |
| --- | --- |
| `page.NextPage(ctx, headers...)` | `(*T, error)`。读完最后一页后返回 `io.EOF`。可用 context 设置单页期限，可选的 `http.Header` 只影响该次读取。传输失败保留游标。分页契约错误返回该页和 `*sandbox.PaginationError`（`Action`、`Reason`、`RequestID`、`LastResult`）。 |

空页也可能带下一页游标，不能把空页当成全部为空。Team 和 API Key 最多可查询 10000 页；达到上限仍有未读记录时返回 `*sandbox.PaginationError`。
