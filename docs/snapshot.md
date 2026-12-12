# 保存快照和恢复实例

在支持快照的沙箱上保存当前状态。快照就绪后，可以用其 ID 或名称创建新实例。快照有单独的生命周期，用完后可按快照 ID 删除。[创建沙箱](sandbox.md) · [查询沙箱状态](sandbox.md#sandbox-状态)

[初始化客户端](control.md#如何调用资源方法) · [读取请求 ID](control.md#读取请求-id-和公共响应信息)

**保存、查询和清理**　[`Create`](#snapshotcreate)、[`List`](#snapshotlist)、[`GetInfo`](#snapshotgetinfo)、[`Delete`](#snapshotdelete)

## 从快照恢复文件

此例使用支持快照的二代 MicroSandbox。先创建或连接一个实例，取得句柄 `sb`，在释放源实例之前创建快照。[创建与连接沙箱](sandbox.md)`marker` 填新的快照名，`teamName` 填实例所属团队的名称。本例随后读取快照详情，使用具备 `sandbox:CreateSnapshot` 和 `sandbox:GetSnapshot` 权限的 RAM 身份。仅使用 Team Key 时也可以创建快照、在清单中查找并按 ID 恢复。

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

## Snapshot

### Snapshot.Create

使用已有 Team API Key 时，填写 `SandboxID`、`TeamID`，可附 `Name`。从 `result.Snapshot.SnapshotID` 和 `result.Snapshot.Names` 读取网关回执。要在创建时加资源标签，请用 RAM 身份。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SandboxID` | `string` | 必填 | 支持快照的 MicroSandbox 实例 ID |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceTags` | `[]CreateSnapshotResourceTagsItem` | 非必填 | 资源标签 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

本版在提交请求前拒绝 `ClientToken`、`SnapshotRetention`。

**出参**

返回 `*sandbox.SnapshotCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Snapshot` | `SnapshotInfo` | 必返 | 快照信息 |
| `Snapshot.SnapshotID` | `string` | 必返 | 快照 ID |
| `Snapshot.Names` | `Optional[[]string]` | 可缺 | 服务本次返回的全部完整名称，保留顺序、空列表及显式 null |
| `Snapshot.Name` | `*string` | 可缺 | 名称 |
| `Snapshot.Tag` | `*string` | 可缺 | 快照的版本标签 |
| `Snapshot.TeamID` | `*string` | 可缺 | Team ID |
| `Snapshot.TeamName` | `*string` | 可缺 | 快照所属的 Team 名称 |
| `Snapshot.UserID` | `*string` | 可缺 | 快照所属用户 ID |
| `Snapshot.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Snapshot.Status` | `*string` | 可缺 | 状态 |
| `Snapshot.CPUCount` | `*float64` | 可缺 | 创建快照时的 vCPU 核数 |
| `Snapshot.MemoryMB` | `*int32` | 可缺 | 内存容量（MB） |
| `Snapshot.SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshot.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshot.ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshot.ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshot.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshot.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

若服务正文带有 `success`（`bool`）或 `httpStatusCode`（`json.Number`），可用 `result.ResponseMetadata.EnvelopeFields` 按原键读取。实际 HTTP 状态在 `result.ResponseMetadata.StatusCode`。

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Snapshot.Create(ctx, sandbox.CreateSnapshotRequest{TeamID: teamID, SandboxID: sandboxID, Name: &snapshotName})
if err != nil { return err }
if result.Snapshot.Status != nil {
    fmt.Println(result.Snapshot.SnapshotID, *result.Snapshot.Status)
}
```

**实际输出**

```text
<快照 ID> Available
```

### Snapshot.List

使用已有 Team API Key 时，可传 `SandboxID`、`Name`、`MaxResults`、`NextToken`。Team 默认为该 Key 绑定的 Team。返回每项的 `SnapshotID` 和 `Names`。资源组或标签筛选需要 RAM 身份。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 省略时查询当前身份有权访问的资源。 按资源组筛选时须提供 Team。 |
| `SandboxID` | `*string` | 非必填 | 实例 ID |
| `Name` | `*string` | 非必填 | 名称 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `MaxResults` | `*int32` | 非必填 | 每页条数，省略时使用服务默认页长，最多 100 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |
| `ResourceTags` | `[]ListSnapshotsResourceTagsItem` | 非必填 | 按资源标签筛选 |
| `ResourceTags[].TagKey` | `*string` | 非必填 | 标签键 |
| `ResourceTags[].TagValue` | `*string` | 非必填 | 标签值 |

**出参**

返回 `*sandbox.SnapshotPage`。每页可从 `page.Query.Name`、`page.Query.SandboxID`、`page.Query.MaxResults` 读取最初传入的参数，即使本页为空也能读取。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Snapshots` | `[]SnapshotInfo` | 必返 | 本页条目列表，可以为空 |
| `Snapshots[].SnapshotID` | `string` | 必返 | 快照 ID |
| `Snapshots[].Names` | `Optional[[]string]` | 可缺 | 服务本次返回的全部完整名称，保留顺序、空列表及显式 null |
| `Snapshots[].Name` | `*string` | 可缺 | 名称 |
| `Snapshots[].Tag` | `*string` | 可缺 | 快照的版本标签 |
| `Snapshots[].TeamID` | `*string` | 可缺 | Team ID |
| `Snapshots[].TeamName` | `*string` | 可缺 | 快照所属的 Team 名称 |
| `Snapshots[].UserID` | `*string` | 可缺 | 快照所属用户 ID |
| `Snapshots[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Snapshots[].Status` | `*string` | 可缺 | 状态 |
| `Snapshots[].CPUCount` | `*float64` | 可缺 | 创建快照时的 vCPU 核数 |
| `Snapshots[].MemoryMB` | `*int32` | 可缺 | 内存容量（MB） |
| `Snapshots[].SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshots[].CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshots[].ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshots[].ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshots[].ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshots[].ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `TotalCount` | `*int64` | 可缺 | 本页响应给出的总数。nil 表示省略，显式返回 0 时指针有值。 |
| `Code` | `*string` | 可缺 | 本页响应正文中的业务码。服务省略时为 `nil`。 |
| `Message` | `*string` | 可缺 | 本页响应正文中的说明。服务省略时为 `nil`。 |
| `RequestID` | `*string` | 可缺 | 本页请求 ID，正文省略时取响应头。 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.Snapshot.List(ctx, sandbox.ListSnapshotsRequest{TeamID: sandbox.Ptr(teamID), SandboxID: &sandboxID, Name: &snapshotName})
if err != nil { return err }
for _, item := range page.Snapshots {
    if item.Status != nil {
        fmt.Println(item.SnapshotID, *item.Status)
    }
}
```

**实际输出**

```text
<快照 ID> Available
```

**读取这次列表响应的计数和请求 ID**

```go
page, err := client.Snapshot.List(ctx, sandbox.ListSnapshotsRequest{
    TeamID: sandbox.Ptr(teamID), MaxResults: sandbox.Ptr(int32(1)),
})
if err != nil { return err }
fmt.Println(page.ResponseMetadata.StatusCode, len(page.Snapshots),
    page.TotalCount != nil, page.RequestID != nil && *page.RequestID != "")
```

**实际输出**

```text
200 0 true true
```

### Snapshot.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SnapshotID` | `string` | 必填 | 快照 ID |

**出参**

返回 `*sandbox.SnapshotGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Snapshot` | `SnapshotInfo` | 必返 | 快照信息 |
| `Snapshot.SnapshotID` | `string` | 必返 | 快照 ID |
| `Snapshot.Names` | `Optional[[]string]` | 可缺 | 服务本次返回的全部完整名称，保留顺序、空列表及显式 null |
| `Snapshot.Name` | `*string` | 可缺 | 名称 |
| `Snapshot.Tag` | `*string` | 可缺 | 快照的版本标签 |
| `Snapshot.TeamID` | `*string` | 可缺 | Team ID |
| `Snapshot.TeamName` | `*string` | 可缺 | 快照所属的 Team 名称 |
| `Snapshot.UserID` | `*string` | 可缺 | 快照所属用户 ID |
| `Snapshot.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Snapshot.Status` | `*string` | 可缺 | 状态 |
| `Snapshot.CPUCount` | `*float64` | 可缺 | 创建快照时的 vCPU 核数 |
| `Snapshot.MemoryMB` | `*int32` | 可缺 | 内存容量（MB） |
| `Snapshot.SourceSandboxID` | `*string` | 可缺 | 源实例 ID |
| `Snapshot.CreatedTime` | `*string` | 可缺 | 创建时间 |
| `Snapshot.ExpiredTime` | `*string` | 可缺 | 快照到期时间 |
| `Snapshot.ResourceTags` | `[]SnapshotInfoResourceTagsItem` | 可缺 | 资源标签 |
| `Snapshot.ResourceTags[].TagKey` | `*string` | 可缺 | 标签键 |
| `Snapshot.ResourceTags[].TagValue` | `*string` | 可缺 | 标签值 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

若服务正文带有 `success`（`bool`）或 `httpStatusCode`（`json.Number`），可用 `result.ResponseMetadata.EnvelopeFields` 按原键读取。实际 HTTP 状态在 `result.ResponseMetadata.StatusCode`。

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Snapshot.GetInfo(ctx, sandbox.GetSnapshotRequest{TeamID: teamID, SnapshotID: snapshotID})
if err != nil { return err }
if result.Snapshot.CPUCount != nil && result.Snapshot.MemoryMB != nil {
    fmt.Println(result.Snapshot.SnapshotID, *result.Snapshot.CPUCount, *result.Snapshot.MemoryMB)
}
```

**实际输出**

```text
<快照 ID> 2 2048
```

### Snapshot.Delete

使用已有 Team API Key 时，请传创建或列表返回的快照 ID。SDK 将这个 ID 直接提交给网关。该地址也能删除普通模板，传入普通模板 ID 会删除对应模板。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `SnapshotID` | `string` | 必填 | 快照 ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Snapshot.Delete(ctx, sandbox.DeleteSnapshotRequest{TeamID: teamID, SnapshotID: snapshotID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**实际输出**

```text
200 success
```
