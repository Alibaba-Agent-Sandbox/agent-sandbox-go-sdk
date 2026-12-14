# 查询 Sandbox 状态

用 `sb.GetInfo(ctx)` 读取已连接实例的状态。只有实例 ID 时，调用 `client.Sandbox.GetInfo` 并传入 `TeamID` 和 `SandboxID`。

| `state` | 含义 |
| --- | --- |
| `running` | 实例在运行。 |
| `resuming` | 正在恢复。 |
| `pausing` | 正在暂停。 |
| `paused` | 实例已暂停。 |
| `pause_fail` | 暂停失败或等待暂停超时。 |
| `resume_fail` | 恢复失败或等待恢复超时。 |
| `snapshotting` | 正在为这个实例创建快照。 |
| `snapshot_failed` | 为该实例创建快照失败。 |
| `terminated` | 实例已终止，例如已到期、被删除或被驱逐。 |

服务可能返回新的状态字符串。业务程序可先保留原值，并按需查询[实例详情](sandbox.md)。

## 停止跟踪一个实例

在该地域和 Team 中查询实例时，状态为 `terminated` 表示已终止，详情返回 404 表示当前无法查到该实例。下面的函数遇到这两种情况就停止轮询，其他错误会返回给调用方。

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

## 按状态列出实例

省略状态时，由服务决定返回的范围，可能包含仍可见的 `terminated` 记录。只查询运行中和已暂停的实例时，传 `State: []string{"running", "paused"}`。

```go
page, err := client.Sandbox.List(ctx, sandbox.ListSandboxesRequest{TeamID: teamID, State: []string{"pausing", "paused", "pause_fail"}})
for ; err != io.EOF; page, err = page.NextPage(ctx) {
    if err != nil { return err }
    for _, item := range page.Sandboxes {
        if item.SandboxID != nil && item.State != nil {
            fmt.Println(*item.SandboxID, *item.State)
        }
    }
}
```

`NextPage(ctx)` 读取一页，读完返回 `io.EOF`。[查询的参数和返回示例](control.md#sandboxlist)

若只查询终止记录，传 `State: []string{"terminated"}`。详情和列表可能在不同时间反映同一次变化。

[分页读取全部结果](pagination.md)

## 检查能否执行命令

`sb.IsRunning(ctx)` 检查实例内的命令和文件服务。HTTP 502 返回 `false`，认证或请求超时返回错误。要检查自己的 Web 服务，请访问其业务端口。[命令、终端和文件](data.md)

实例处于运行状态、envd 可达和应用已就绪是三项独立的判断。需要确认命令执行权限时，可用一个简短命令验证返回值。应用有自己的健康检查路径时，还应按应用要求提交认证信息。
