# 查看和调整团队配额

按 Team ID 查询配额，可查看该团队允许使用的资源量。调整前先查当前配额和用量，提交更新后可按同一 Team ID 再查一次。[查找 Team ID](team.md) · [查询历史指标](metrics.md)

[安装当前源码](../README.md#安装当前源码)。以下调用示例中的资源标识已替换为占位值。

[初始化客户端](control.md#如何调用资源方法) · [读取请求 ID](control.md#读取请求-id-和公共响应信息)

**读取与修改**　[`List`](#quotalist)、[`GetInfo`](#quotagetinfo)、[`Update`](#quotaupdate)、[`Delete`](#quotadelete)

## Quota

### Quota.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `MaxResults` | `*int32` | 非必填 | 每页条数，省略时使用服务默认页长 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |

**出参**

返回 `*sandbox.QuotaPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quotas` | `[]QuotaInfo` | 必返 | 本页条目列表，可以为空 |
| `Quotas[].TagValue` | `*string` | 可缺 | 标签值 |
| `Quotas[].CPU` | `*int32` | 可缺 | vCPU 核数 |
| `Quotas[].MemorySize` | `*int64` | 可缺 | 内存容量（MB） |
| `Quotas[].InstanceCount` | `*int32` | 可缺 | 实例数配额 |
| `Quotas[].ScalingCPUPerMinute` | `*int64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Quotas[].CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Quotas[].PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Quotas[].ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Quotas[].CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.Quota.List(ctx, sandbox.ListQuotaRequest{MaxResults: sandbox.Ptr(int32(100))})
if err != nil { return err }
fmt.Println(len(page.Quotas))
```

**实际输出**

```text
0
```

### Quota.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

**出参**

返回 `*sandbox.QuotaGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quota` | `QuotaInfo` | 必返 | 团队配额信息 |
| `Quota.TagValue` | `*string` | 可缺 | 标签值 |
| `Quota.CPU` | `*int32` | 可缺 | vCPU 核数 |
| `Quota.MemorySize` | `*int64` | 可缺 | 内存容量（MB） |
| `Quota.InstanceCount` | `*int32` | 可缺 | 实例数配额 |
| `Quota.ScalingCPUPerMinute` | `*int64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Quota.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Quota.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Quota.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Quota.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `Usage` | `QuotaUsageInfo` | 必返 | 当前已占用的额度 |
| `Usage.CPU` | `*float64` | 可缺 | 当前占用的 vCPU 核数，可有小数 |
| `Usage.MemorySize` | `*float64` | 可缺 | 当前占用的内存，单位 MB |
| `Usage.InstanceCount` | `*int64` | 可缺 | 尚未释放的实例名额数 |
| `Usage.ScalingCPUPerMinute` | `*float64` | 可缺 | 创建实例已消耗、尚未补回的 vCPU 核数，可有小数 |
| `Usage.CreateSnapshotConcurrency` | `*int32` | 可缺 | 已占用的创建快照并发数 |
| `Usage.PauseConcurrency` | `*int32` | 可缺 | 已占用的暂停实例并发数 |
| `Usage.ResumeConcurrency` | `*int32` | 可缺 | 已占用的恢复实例并发数 |
| `Usage.CreateSandboxConcurrency` | `*int32` | 可缺 | 已占用的从快照创建实例并发数 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Quota.GetInfo(ctx, sandbox.GetTeamQuotaRequest{TeamID: teamID})
if err != nil { return err }
if result.Quota.InstanceCount != nil && result.Usage.InstanceCount != nil {
    fmt.Println(*result.Quota.InstanceCount, *result.Usage.InstanceCount)
}
```

**实际输出**

```text
1 0
```

### Quota.Update

**入参**

至少填写一项配额。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `CPU` | `*int32` | 非必填 | vCPU 核数，整数。取消限额时与 `MemorySize` 一起传 `-1` |
| `MemorySize` | `*int64` | 非必填 | MB，按 1024 MB 换算为整数 GB。不能传 `-1024`，换算后会误取消限额。取消限额时与 `CPU` 一起传 `-1` |
| `InstanceCount` | `*int32` | 非必填 | 实例数量配额，可用范围由服务决定 |
| `ScalingCPUPerMinute` | `Optional[int64]` | 非必填 | 每分钟允许扩充的 vCPU 核数，可用范围由服务决定 |
| `CreateSnapshotConcurrency` | `Optional[int32]` | 非必填 | 创建快照并发数 |
| `PauseConcurrency` | `Optional[int32]` | 非必填 | 暂停并发数 |
| `ResumeConcurrency` | `Optional[int32]` | 非必填 | 恢复并发数 |
| `CreateSandboxConcurrency` | `Optional[int32]` | 非必填 | 从快照创建实例的并发数 |

**出参**

返回 `*sandbox.QuotaUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quota` | `QuotaInfo` | 必返 | 团队配额信息 |
| `Quota.TagValue` | `*string` | 可缺 | 标签值 |
| `Quota.CPU` | `*int32` | 可缺 | vCPU 核数 |
| `Quota.MemorySize` | `*int64` | 可缺 | 内存容量（MB） |
| `Quota.InstanceCount` | `*int32` | 可缺 | 实例数配额 |
| `Quota.ScalingCPUPerMinute` | `*int64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Quota.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Quota.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Quota.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Quota.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `Usage` | `*QuotaUsageInfo` | 可缺 | 当前已占用的额度 |
| `Usage.CPU` | `*float64` | 可缺 | 当前占用的 vCPU 核数，可有小数 |
| `Usage.MemorySize` | `*float64` | 可缺 | 当前占用的内存，单位 MB |
| `Usage.InstanceCount` | `*int64` | 可缺 | 尚未释放的实例名额数 |
| `Usage.ScalingCPUPerMinute` | `*float64` | 可缺 | 创建实例已消耗、尚未补回的 vCPU 核数，可有小数 |
| `Usage.CreateSnapshotConcurrency` | `*int32` | 可缺 | 已占用的创建快照并发数 |
| `Usage.PauseConcurrency` | `*int32` | 可缺 | 已占用的暂停实例并发数 |
| `Usage.ResumeConcurrency` | `*int32` | 可缺 | 已占用的恢复实例并发数 |
| `Usage.CreateSandboxConcurrency` | `*int32` | 可缺 | 已占用的从快照创建实例并发数 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Quota.Update(ctx, sandbox.UpdateTeamQuotaRequest{TeamID: teamID, InstanceCount: sandbox.Ptr(int32(1))})
if err != nil { return err }
if result.Quota.InstanceCount != nil {
    fmt.Println(*result.Quota.InstanceCount)
}
```

**实际输出**

```text
1
```

### Quota.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |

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
result, err := client.Quota.Delete(ctx, sandbox.DeleteTeamQuotaRequest{TeamID: teamID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**实际输出**

```text
200 success
```
