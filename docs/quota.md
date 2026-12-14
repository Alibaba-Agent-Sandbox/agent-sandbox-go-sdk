# Quota

[控制方法与请求 ID](control.md) · [配置与权限](configuration.md) · [分页](pagination.md)

使用所选地域的 `2026-12-15` 接口。表中业务取值和范围由服务端判定，嵌套字段的必填条件在填写父对象时生效。示例中的 ID 和资源名称请换成自己的值。未附实际输出的示例仅展示调用和取值方式。

## Quota.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `MaxResults` | `*int32` | 非必填 | 每页最多返回的条数。服务默认 `20`，格式 `int32` |
| `NextToken` | `Optional[string]` | 非必填 | 上一页返回的续页游标，首次查询时省略。服务默认 `null` |

**出参**

返回 `*sandbox.QuotaPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quotas` | `[]QuotaInfo` | 必返 | 本页条目列表，可以为空 |
| `Quotas[].TagValue` | `*string` | 可缺 | 标签值 |
| `Quotas[].CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Quotas[].MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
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
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.Quota.List(ctx, sandbox.ListQuotaRequest{
    MaxResults: sandbox.Ptr(int32(10)),
})
if err != nil { return err }
fmt.Println(len(page.Quotas))
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID)
```

## Quota.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |

**出参**

返回 `*sandbox.QuotaGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quota` | `QuotaInfo` | 必返 | 团队配额信息 |
| `Quota.TagValue` | `*string` | 可缺 | 标签值 |
| `Quota.CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Quota.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Quota.InstanceCount` | `*int32` | 可缺 | 实例数配额 |
| `Quota.ScalingCPUPerMinute` | `*int64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Quota.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Quota.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Quota.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Quota.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `Usage` | `QuotaUsageInfo` | 必返 | 当前已占用的额度 |
| `Usage.CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Usage.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Usage.InstanceCount` | `*int64` | 可缺 | 实例数配额 |
| `Usage.ScalingCPUPerMinute` | `*float64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Usage.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Usage.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Usage.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Usage.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Quota.GetInfo(ctx, sandbox.GetTeamQuotaRequest{
    TeamID: teamID,
})
if err != nil { return err }
if result.Quota.CPU != nil { fmt.Println(*result.Quota.CPU) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Quota.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |
| `CPU` | `*float64` | 非必填 | 单位 vCPU。与 memory_size 同时传 -1 可清除两项配额。≥ `-1`，格式 `float`，须为 `1` 的整数倍 |
| `MemorySize` | `*int32` | 非必填 | 单位 MB。≥ `-1`，格式 `int32` |
| `InstanceCount` | `*int32` | 非必填 | 团队的实例数配额。格式 `int32` |
| `ScalingCPUPerMinute` | `Optional[int64]` | 非必填 | 每分钟可新增的 vCPU 核数。0 禁止增加，-1 使用账号共享额度，省略或传 null 保留。格式 `int64` |
| `CreateSnapshotConcurrency` | `*int32` | 非必填 | 并发创建快照的配额。格式 `int32` |
| `PauseConcurrency` | `*int32` | 非必填 | 并发暂停实例的配额。格式 `int32` |
| `ResumeConcurrency` | `*int32` | 非必填 | 并发恢复实例的配额。格式 `int32` |
| `CreateSandboxConcurrency` | `*int32` | 非必填 | 并发创建实例的配额。格式 `int32` |

**出参**

返回 `*sandbox.QuotaUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Quota` | `QuotaInfo` | 必返 | 团队配额信息 |
| `Quota.TagValue` | `*string` | 可缺 | 标签值 |
| `Quota.CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Quota.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Quota.InstanceCount` | `*int32` | 可缺 | 实例数配额 |
| `Quota.ScalingCPUPerMinute` | `*int64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Quota.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Quota.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Quota.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Quota.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `Usage` | `QuotaUsageInfo` | 必返 | 当前已占用的额度 |
| `Usage.CPU` | `*float64` | 可缺 | vCPU 核数 |
| `Usage.MemorySize` | `*int32` | 可缺 | 内存容量（MB） |
| `Usage.InstanceCount` | `*int64` | 可缺 | 实例数配额 |
| `Usage.ScalingCPUPerMinute` | `*float64` | 可缺 | 每分钟可分配的 vCPU 核数 |
| `Usage.CreateSnapshotConcurrency` | `*int32` | 可缺 | 创建快照的并发数上限 |
| `Usage.PauseConcurrency` | `*int32` | 可缺 | 暂停实例的并发数上限 |
| `Usage.ResumeConcurrency` | `*int32` | 可缺 | 恢复实例的并发数上限 |
| `Usage.CreateSandboxConcurrency` | `*int32` | 可缺 | 从快照创建实例的并发数上限 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Quota.Update(ctx, sandbox.UpdateTeamQuotaRequest{
    TeamID: teamID,
    CPU: sandbox.Ptr(float64(2)),
    MemorySize: sandbox.Ptr(int32(4096)),
    InstanceCount: sandbox.Ptr(int32(0)),
})
if err != nil { return err }
if result.Quota.CPU != nil { fmt.Println(*result.Quota.CPU) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```

## Quota.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | 所属 Team 的 ID。最少字符 `1` |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 必返 | 业务结果码 |
| `Message` | `*string` | 必返 | 结果说明 |
| `RequestID` | `*string` | 必返 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Quota.Delete(ctx, sandbox.DeleteTeamQuotaRequest{
    TeamID: teamID,
})
if err != nil { return err }
if result.Message != nil { fmt.Println(*result.Message) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```
