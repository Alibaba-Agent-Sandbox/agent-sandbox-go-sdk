# Sandbox 状态

用 `sb.GetInfo(ctx)` 查询已连接实例的状态。只有实例 ID 时，调用 `client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{TeamID: teamID, SandboxID: sandboxID})`。

| 想知道什么 | 查询结果 |
| --- | --- |
| 实例是否在运行 | `running` 包括正在恢复的实例。恢复期间也可能暂时显示 `paused`。 |
| 实例是否已暂停 | `paused` 也可能表示正在暂停，或之前的暂停、恢复失败。 |
| 实例是否正在拍快照 | `snapshotting` 表示正在创建快照，`snapshot_failed` 表示这次操作失败。要使用某个快照，请另查该快照自身的状态。 |
| 实例是否已经终止 | 终止后的详情通常返回 404。列表仍可能包含 `State == "terminated"` 的记录。 |

## 停止跟踪一个实例

对同一地域和 Team 中的实例，读到 `terminated` 表示已终止，收到 404 表示当前身份查不到该实例。下面的函数遇到这两种情况就停止轮询，其他错误会返回给调用方。

```go
func shouldStopPolling(ctx context.Context, client *sandbox.Client, teamID, sandboxID string) (bool, error) {
    info, err := client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{TeamID: teamID, SandboxID: sandboxID})
    if err != nil {
        var apiErr *sandbox.APIError
        if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
            return true, nil
        }
        return false, err
    }
    return info.State != nil && *info.State == "terminated", nil
}
```

## 列出终止记录

省略 `State` 时，列表包含仍可见的终止记录。只查看已终止的实例时，传 `State: []string{"terminated"}` 并逐页读取。新删除的实例可能过一段时间才出现在列表里。实例到期时，服务会按照创建时的配置暂停或终止它。

```go
pages, err := client.Sandbox.Pages(sandbox.ListSandboxesRequest{TeamID: teamID, State: []string{"terminated"}})
if err != nil { return err }
for {
    page, err := pages.NextPage(ctx)
    if err == io.EOF { break }
    if err != nil { return err }
    for _, item := range page.Sandboxes {
        fmt.Println(item.SandboxID, item.State)
    }
}
```

`NextPage(ctx)` 读取一页，读完返回 `io.EOF`。[查询的参数和返回示例](control.md#sandboxlist)

## 检查实例是否可用

`sb.IsRunning(ctx)` 检查实例内的文件与命令服务。网关返回 502 时得到 `false`，认证失败或请求超时返回错误。如果要确认自己的 Web 服务已就绪，请访问该服务监听的端口。[命令、终端和文件](data.md)
