# 使用 Agent Sandbox Go SDK 预览版

使用 Go 1.25 或更高版本。在模块目录运行 `go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@main`，导入名为 `sandbox`。

| 想做什么 | 从哪里开始 |
| --- | --- |
| 查一个方法的入参、出参和调用示例 | [逐方法手册](control.md) · [读取请求 ID 和响应信息](control.md#读取请求-id-和公共响应信息) |
| 配置 RAM 凭据或已有的 Team API Key | [凭据与权限](configuration.md) |
| 用一个模板创建不同 CPU 和内存的实例 | [多规格模板](template-profiles.md) |
| 运行命令、读写文件或打开终端 | [命令、文件与终端](data.md) |
| 查询暂停、恢复或终止状态 | [Sandbox 状态](sandbox-states.md) |
| 运行完整示例 | [示例与运行命令](../examples/README.md) |

## 创建实例、运行命令与清理

运行前，设置目标 Team 的 ID（`SANDBOX_TEAM_ID`）和该 Team 中已就绪的 Linux 模板 ID（`SANDBOX_TEMPLATE_ID`）。Team ID 可以向管理员获取，也可以用 `client.Team.List` 查询。已有这个 Team 的 API Key 时，通过运行环境设置 `SANDBOX_API_KEY`。

本例按模板 ID 启动并省略 CPU 和内存，不需要模板读取权限。仅配置 RAM 时，在 Team 中查找已有 Key 需要 `sandbox:ListApiKeys` 和 `sandbox:DescribeApiKey`。SDK 会尝试使用唯一有效且能读取完整值的 Key。找不到、找到多个或只能读到掩码时，请配置所选的 Key。[配置 Team API Key](configuration.md)

```go
teamID := os.Getenv("SANDBOX_TEAM_ID")
config := sandbox.Config{Endpoint: "sandbox.cn-hangzhou.aliyuncs.com"}
if key := os.Getenv("SANDBOX_API_KEY"); key != "" {
    config.APIKey = key
    config.APIKeyTeamID = teamID
}
client, err := sandbox.NewClient(config)
if err != nil { return err }
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, TemplateID: sandbox.Ptr(os.Getenv("SANDBOX_TEMPLATE_ID")),
    Timeout: sandbox.Ptr(int32(120)),
})
if err != nil { return err }
defer sb.Kill(context.Background())
result, err := sb.Commands.Run(ctx, "printf ready", nil)
if err != nil { return err }
fmt.Println(sb.SandboxID)
fmt.Print(result.Stdout)
```

程序打印实例 ID 和 `ready`，最后释放实例。使用标准地域地址时，`Create` 和 `Connect` 返回的实例可以直接执行命令、读写文件和使用终端。[命令、终端和文件](data.md)

支持完整暂停的实例可以用 `sb.Pause(ctx, nil)` 暂停，用 `client.Sandbox.Connect` 恢复。恢复后可以继续读取原来的文件。[Sandbox 状态](sandbox-states.md)

要用同一个镜像准备多个 CPU 和内存组合，可以在创建模板时设置默认规格，并在启动实例时选档。[创建多规格模板](template-profiles.md)

## 从快照恢复文件

此例需要仍在运行且支持快照的 MicroSandbox 实例 `sb`。`marker` 填新的快照名，`teamName` 填实例所属团队的名称。本例随后读取快照详情，使用具备 `sandbox:CreateSnapshot` 和 `sandbox:GetSnapshot` 权限的 RAM 身份。仅使用 Team Key 时也可以创建快照、在清单中查找并按 ID 恢复。

```go
_, err = sb.Files.Write(ctx, "/tmp/sdk-gen2-roundtrip", "hello from the snapshot\n", nil)
if err != nil { return err }
snap, err := client.Snapshot.Create(ctx, sandbox.CreateSnapshotRequest{
    TeamID: teamID, SandboxID: sb.SandboxID, Name: sandbox.Ptr(marker),
})
if err != nil { return err }
snapshotID := snap.Snapshot.SnapshotID
```

用快照 ID 查询当前状态。

```go
info, err := client.Snapshot.GetInfo(ctx, sandbox.GetSnapshotRequest{
    TeamID: teamID, SnapshotID: snapshotID,
})
if err != nil { return err }
if info.Snapshot.Status != nil { fmt.Println(*info.Snapshot.Status) }
```

状态为 `Available` 后，可以分别按快照 ID 或名称恢复。按 ID 时传 `SnapshotID: sandbox.Ptr(snapshotID)`，按名称时传 `SnapshotName: sandbox.Ptr(teamName + "/" + marker)`。创建时只传其中一项。下例使用名称。

```go
copy, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, SnapshotName: sandbox.Ptr(teamName + "/" + marker),
    Timeout: sandbox.Ptr(int32(480)),
})
if err != nil { return err }
defer copy.Kill(context.Background())
data, err := copy.Files.Read(ctx, "/tmp/sdk-gen2-roundtrip", &sandbox.ReadOptions{Format: sandbox.ReadBinary})
if err != nil { return err }
fmt.Println(copy.SandboxID != sb.SandboxID)
fmt.Printf("%q\n", data.Bytes)
```

释放源实例请调用 `sb.Kill`。快照可单独保留，需要删除时调用 `client.Snapshot.Delete`。

## 查询云资源

查询团队列表需要目标地域的 `sandbox:ListTeams` 权限。SDK 会读取已配置的角色、STS 临时凭据或访问密钥。下面以杭州为例。[阿里云凭据配置](configuration.md)

```go
client, err := sandbox.NewClient(sandbox.Config{Endpoint: "sandbox.cn-hangzhou.aliyuncs.com"})
if err != nil { return err }
page, err := client.Team.List(ctx, sandbox.ListTeamsRequest{MaxResults: sandbox.Ptr(int32(10))})
for ; err != io.EOF; page, err = page.NextPage(ctx) {
    if err != nil { return err }
    for _, team := range page.Teams {
        if team.TeamID != nil && team.Name != nil {
            fmt.Println(*team.TeamID, *team.Name)
        }
    }
}
```

每行输出一个同时返回了 ID 和名称的 Team。当前页为空时没有记录输出。空页也可能带下一页游标，不能把空页当成全部为空。

Team 和 API Key 最多可查询 10000 页。如果最后一页仍有未读记录，`NextPage` 返回该页和 `*sandbox.PaginationError`，可从 `LastResult` 读取该页记录。

## 控制参数与错误

`Team`、`Quota` 和 `APIKey` 用于管理团队、配额和凭据。要创建卷或快照，用 `Volume` 或 `Snapshot`。可用 CustomDomain 管理自定义域名，ResourceGroup 变更 Team 的资源组，Metrics 和 ResourceUsage 查询监控与用量。资源标签操作使用阿里云原生 POP。[原生 POP 操作](configuration.md#原生-pop-操作)

Go 请求结构字段使用大驼峰。创建 Team 使用 `Name`，按模板 ID 创建 Sandbox 使用 `TemplateID`，每页条数使用 `MaxResults`。用户自定义的环境变量、请求头和元数据键保留原样。每个方法当前可用的参数见[方法手册](control.md)。

参数表标明每个入参是否必填。可选标量用 `sandbox.Ptr(value)`；`sandbox.Optional[T]` 的零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。

传入的 `ctx` 可为整次调用设置截止时间，包括调用中的所有请求。需要附加控制请求头时，使用 `client.WithAPIHeaders(headers)` 返回的新客户端。[实例内命令和文件的超时](data.md)

调用失败时，用 `errors.As` 识别 `*sandbox.APIError`，读取 `Code`、`RequestID`、`StatusCode` 和 `Headers`。只读查询遇到 `Retry-After` 时可按提示稍后重试。SDK 不会自动重试写操作。[错误类型](control.md#错误类型)

创建卷或快照超时，或没有拿到 ID 时，先按唯一的卷名，或按源实例和快照名查询。查到已创建的资源即可继续使用，避免重复创建。创建实例回执无法完整解码但已确认 `SandboxID` 时，可用 `*sandbox.ContractError` 的 `SandboxID` 核对实例。

## 上传本地文件

下面的 `sb` 是已连接到 envd 的实例。`localPath` 指向本机文件，`remotePath` 指向实例内有写权限的位置。`os.Open` 打开文件，上传完成后关闭。

```go
func uploadFile(ctx context.Context, sb *sandbox.Sandbox, localPath, remotePath string) (sandbox.WriteInfo, error) {
    f, err := os.Open(localPath)
    if err != nil { return sandbox.WriteInfo{}, err }
    defer f.Close()
    return sb.Files.Write(ctx, remotePath, f, nil)
}
```

`sb.Files.Write(ctx, remotePath, "report.pdf", nil)` 会写入文本 `report.pdf`。已有标准 Base64 内容时，可用 `sandbox.FileContent.FromBase64(encoded)` 解码后写入。

沙箱内的版本控制见 [Git 方法](git.md)。要配置连接、请求头、Cookie 或借用 HTTP 客户端，请看[客户端选项](client-options.md)。
