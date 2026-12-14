# ResourceUsage

[控制方法与请求 ID](control.md) · [配置与权限](configuration.md) · [分页](pagination.md)

使用所选地域的 `2026-08-20` 接口。表中业务取值和范围由服务端判定，嵌套字段的必填条件在填写父对象时生效。示例中的 ID 和资源名称请换成自己的值。未附实际输出的示例仅展示调用和取值方式。

## ResourceUsage.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 按 Team 查询时填写。省略时查询当前账号 |
| `TemplateID` | `*string` | 非必填 | 要查询的模板 ID。请同时填写模板所属的 teamID |
| `SnapshotID` | `*string` | 非必填 | 指定要查询历史用量的快照 ID |
| `SandboxPlan` | `*string` | 非必填 | 要查询的沙箱版本，可选 eco、std、pro、ent |
| `GroupBy` | `[]string` | 非必填 | 可按 teamID、templateID、snapshotID、sandboxPlan 的任意组合分组，各键只填一次。不填时按整个查询范围汇总。按 snapshotID 分组时，仅返回关联到快照的用量 |
| `UsageNames` | `[]string` | 必填 | 每次请求指定 1～8 个不同的用量项名称。可选用量项见资源用量指标目录 |
| `StartTime` | `string` | 必填 | 查询的开始时间，包含此时刻。请填写 UTC 整点，例如 00:00 UTC |
| `EndTime` | `string` | 必填 | 查询的结束时间，区间不含此时刻。请填写 UTC 整点，最晚可填当前小时的起点。一次可查询最多 7 天，结束时间须晚于开始时间 |
| `Granularity` | `string` | 必填 | 选 All 可查看整个查询区间的累计用量。选 Hour 按小时查看。选 Day 从 startTime 起每 24 小时汇总，最后一段可不足 24 小时 |
| `QoS` | `*string` | 非必填 | `SandboxPlan` 的同义参数。二选一，同时提供时取值须一致 |

**出参**

返回 `*sandbox.ResourceUsageGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `ResourceUsage` | `*RegionalResourceUsageInfo` | 可缺 | 查询区间及各组的用量结果 |
| `ResourceUsage.StartTime` | `string` | 必返 | 请求区间的起点，包含该时刻 |
| `ResourceUsage.EndTime` | `string` | 必返 | 请求区间的终点，不包含该时刻 |
| `ResourceUsage.Granularity` | `string` | 必返 | 本次查询使用的汇总粒度，取值为 All、Hour 或 Day |
| `ResourceUsage.GroupBy` | `[]string` | 必返 | 本次查询使用的分组键。不分组时为空数组 |
| `ResourceUsage.Groups` | `[]RegionalResourceUsageInfoGroupsItem` | 必返 | 各分组的用量。不分组时汇总整个查询范围。没有匹配分组时返回空数组 |
| `ResourceUsage.Groups[].Dimensions` | `map[string]string` | 必返 | 本组用量对应的 Team、模板、快照或沙箱版本 |
| `ResourceUsage.Groups[].Items` | `[]RegionalResourceUsageInfoGroupsItemItemsItem` | 必返 | 每个请求用量项在本组中的查询结果 |
| `ResourceUsage.Groups[].Items[].UsageName` | `string` | 必返 | 请求中指定的用量项名称 |
| `ResourceUsage.Groups[].Items[].Unit` | `string` | 必返 | 用量单位。CPU 为 CoreSecond（核秒），内存和磁盘为 GiBSecond（GiB 秒） |
| `ResourceUsage.Groups[].Items[].Total` | `*float64` | 可缺 | 整个查询区间的累计用量，可省略。零表示累计用量为零 |
| `ResourceUsage.Groups[].Items[].Buckets` | `[]RegionalResourceUsageInfoGroupsItemItemsItemBucketsItem` | 可缺 | 按时间顺序返回有用量数据的小时或日分段。无可用分段时返回空数组。granularity 为 All 时省略 |
| `ResourceUsage.Groups[].Items[].Buckets[].StartTime` | `string` | 必返 | 这段用量统计的开始时间，包含此时刻 |
| `ResourceUsage.Groups[].Items[].Buckets[].EndTime` | `string` | 必返 | 这段用量统计的结束时间，区间不含此时刻 |
| `ResourceUsage.Groups[].Items[].Buckets[].Quantity` | `float64` | 必返 | 这段时间内的累计用量，单位见 unit |
| `Success` | `*bool` | 可缺 | 服务返回的操作结果 |
| `HTTPStatusCode` | `*int` | 可缺 | 服务正文记录的 HTTP 状态码 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.ResourceUsage.GetInfo(ctx, sandbox.GetResourceUsageRequest{
    TeamID: sandbox.Ptr(teamID),
    UsageNames: []string{"activeVCPU"},
    StartTime: startTime,
    EndTime: endTime,
    Granularity: "Hour",
})
if err != nil { return err }
if result.ResourceUsage != nil { fmt.Println(len(result.ResourceUsage.Groups)) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```


本操作的业务成功码为字符串 `"200"`。服务在 HTTP 200 正文中返回其他非空字符串业务码时，会返回 `*sandbox.APIError`，可读取 `StatusCode`、`Code` 和 `RequestID`。

**实际输出**

在杭州按一个 Team 查询最近两个已结束的 UTC 整点小时，指定 `activeVCPU` 和 `Hour` 时，调用返回 HTTP 200。该时段有 0 个用量分组，请求 ID 有值。
