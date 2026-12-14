# 使用 Agent Sandbox Go SDK 0.0.1

使用 Go 1.25 或更高版本，在支持 Sandbox `2026-12-15` API 的地域运行此分支。[安装步骤](../README.md#从候选源码安装)

| 想做什么 | 从哪里开始 |
| --- | --- |
| 从已就绪的模板创建实例、运行命令并释放 | [创建实例](#从模板创建实例写文件和执行命令) |
| 从镜像开始，等待构建、启动并清理 | [完整示例](template-to-sandbox.md) · [模板](template.md) · [配方](recipes.md) · [沙箱](sandbox.md) |
| 管理数据与磁盘 | [快照](snapshot.md) · [存储卷](volume.md) |
| 管理团队与访问凭据 | [Team](team.md) · [API Key](api-key.md) · [配额](quota.md) |
| 配置域名、调整资源组 | [自定义域名](custom-domain.md) · [资源组](resource-group.md) |
| 了解团队的资源消耗 | [监控指标](metrics.md) · [资源用量](resource-usage.md) |
| 设置请求超时、代理和调试选项 | [客户端选项](client-options.md) |
| 分页读取列表，保存进度后继续 | [分页](pagination.md) |
| 配置 RAM 身份、了解方法所需权限 | [配置与权限](configuration.md) |
| 查一个控制方法的入参、出参或请求 ID | [控制方法手册](control.md) |
| 在已有实例中运行命令、操作文件或使用终端 | [命令、文件与终端](data.md) · [逐方法调用与返回](data-examples.md) |
| 判断暂停、恢复或终止状态 | [实例状态](sandbox-states.md) |
| 从 preview 迁移 | [逐方法变更](versions.md) |

如果尚未确认服务版本，可先[只读查询一次 Team](#判断地域是否提供此版本)。本版由 RAM 身份管理实例。平台给实例签发的 envd 令牌由 SDK 自动使用，无需向实例传递云账号的凭据。

## 从模板创建实例、写文件和执行命令

示例中的 `client` 使用地域端点和 RAM 身份，`ctx` 是 `context.Context`。将 `teamID` 和 `templateID` 换成同一 Team 的 ID 和已就绪的 Linux 模板 ID。[配置 RAM 凭据](configuration.md)

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, TemplateID: sandbox.Ptr(templateID), Timeout: sandbox.Ptr(int32(120)),
})
if err != nil { return err }
defer func() {
    if _, err := sb.Kill(context.Background()); err != nil {
        fmt.Println("cleanup failed", sb.SandboxID, err)
    }
}()
if _, err := sb.Files.Write(ctx, "/tmp/message.txt", "ready\n", nil); err != nil { return err }
result, err := sb.Commands.Run(ctx, "cat /tmp/message.txt", nil)
if err != nil { return err }
fmt.Print(result.Stdout)
```

命令成功时打印 `ready`。已有实例可通过 `client.Sandbox.Connect(ctx, sandbox.ConnectSandboxRequest{TeamID: teamID, SandboxID: sandboxID})` 重连。[完整程序](../examples/quickstart/main.go)

## 查询团队

使用有 `sandbox:ListTeams` 权限的 RAM 身份。每页取出响应元数据和条目，直到 `NextPage` 返回 `io.EOF`。

```go
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{MaxResults: sandbox.Ptr(int32(10))})
for ; err != io.EOF; page, err = page.NextPage(ctx) {
    if err != nil { return err }
    fmt.Println(page.ResponseMetadata.RequestID)
    for _, team := range page.Teams {
        if team.TeamID != nil && team.Name != nil { fmt.Println(*team.TeamID, *team.Name) }
    }
}
```

### 判断地域是否提供此版本

云端返回 HTTP 400、错误码 `InvalidVersion`，表示该端点尚未开放请求的 API 版本。用服务错误的 `RequestID` 定位该次请求。

```go
_, err := client.Team.List(ctx, sandbox.ListTeamsRequest{MaxResults: sandbox.Ptr(int32(1))})
var apiErr *sandbox.APIError
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.RequestID)
}
```

## 参数与错误

请求使用对应方法的类型化结构。可选指针留为 `nil`，允许 JSON null 的字段使用 `sandbox.Null[T]()`。用配置项 `RequestTimeout` 设置默认期限，用 `sandbox.WithRequestTimeout` 覆盖一次请求。服务错误使用 `errors.As` 读取，写入超时后先查资源状态。[参数、结果与请求 ID](control.md)

## 上传本地文件

`sb.Files.Write` 接受文本、字节或 `io.Reader`。上传文件时先打开本机路径，完成后关闭流。

```go
source, err := os.Open(localPath)
if err != nil { return err }
defer source.Close()
_, err = sb.Files.Write(ctx, remotePath, source, nil)
return err
```

可用 `sandbox.FileContent.FromPath` 将文件读成字节，`sandbox.FileContent.FromBase64` 接收编码后的文件内容。

沙箱内的版本控制见 [Git 方法](git.md)。要配置连接、请求头、Cookie 或借用 HTTP 客户端，请看[客户端选项](client-options.md)。
