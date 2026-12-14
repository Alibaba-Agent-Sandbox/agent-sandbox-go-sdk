# 分页读取列表

首次查询可以省略续页标记。**不要用本页记录数判断是否结束。** 一页的条目数可能少于请求值，甚至可以是零。Team 和 API Key 列表也使用服务游标，不能沿用 preview 的页码。切换版本时请从第一页开始。

## 读取每一页

调用 `List` 会发出首页请求。后续调用 `NextPage(ctx)` 返回下一页，读完后返回 `io.EOF`。每页的 `ResponseMetadata` 提供该次列表请求的响应信息。

```go
req := sandbox.ListTemplatesRequest{
    TeamID: teamID, Prefix: sandbox.Ptr("demo-"), MaxResults: sandbox.Ptr(int32(10)),
}
page, err := client.Template.List(ctx, req)
for err == nil {
    fmt.Println(page.ResponseMetadata.RequestID, len(page.Templates))
    for _, item := range page.Templates {
        if item.Name != nil { fmt.Println(item.TemplateID, *item.Name) }
    }
    page, err = page.NextPage(ctx)
}
if !errors.Is(err, io.EOF) { return err }
```

当服务没有后续游标时，`page.NextToken` 可能为 `nil` 或指向空字符串。如果服务重复返回同一游标，使用 `errors.As` 获取 `*sandbox.PaginationError`，并检查其 `RequestID` 和 `LastResult`。

## 保存进度后继续

处理完一页后，若 `page.NextToken != nil`，可保存 `*page.NextToken`。仅当保存的是非空字符串时，使用相同地域、Team、筛选条件和每页条数继续查询。

```go
if savedToken != "" {
    req.NextToken = sandbox.Some(savedToken)
    page, err := client.Template.List(ctx, req)
    if err != nil { return err }
    fmt.Println(page.ResponseMetadata.RequestID, len(page.Templates))
}
```

请原样传回复制的游标。不要解析、加一或跨接口复用。自定义域名列表还支持数字分页，服务只返回页码信息时，即使没有游标也可能有下一页。完整遍历时请沿用同一个分页器。

## 按模板筛选时的查询范围

- [模板列表](template.md)的前缀匹配区分大小写。SDK 在每页返回的模板名上筛选，不额外读取下一页补足条数。完整遍历可能要读取 Team 中所有符合其他条件的模板。
- [沙箱列表](sandbox.md)按模板 ID 查询时直接向服务提交该 ID。按名称筛选时，SDK 先列出当前 Team 的模板以查找唯一同名普通模板，再用真实 ID 查询实例。模板不存在、不可见或名称匹配多个 ID 时，不能据此查到历史实例。已有真实 ID 时可直接按 ID 查询。
- 按模板名称新建分页器继续查询时，SDK 会读取模板详情核对原模板 ID。需要 `sandbox:GetTemplate` 权限。初次按名称查找时还需要 `sandbox:ListTemplates`。[权限范围](configuration.md#按方法授予权限)
