# 查询云监控指标

指定查询范围、指标名和时间段，读取服务返回的时间序列、采样值及单位。需要查看某一台实例的 CPU、内存等历史采样时，使用实例指标方法。[实例指标](sandbox.md#实例指标与-mcp-网关) · [查询资源用量](resource-usage.md)

[初始化客户端](control.md#如何调用资源方法) · [读取请求 ID](control.md#读取请求-id-和公共响应信息)

## Metrics

### Metrics.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 按 Team 查询时填写。省略时查询当前账号。账号配额和 Team 配额须分别查询 |
| `TemplateID` | `*string` | 非必填 | 要查询的模板 ID。请同时填写模板所属的 teamID |
| `QoS` | `*string` | 非必填 | 按沙箱版本查询沙箱数量。仅适用于 sandboxCount，可选 eco、std、pro、ent |
| `SandboxPlan` | `*string` | 非必填 | 与 QoS 同义。两项均填写时取值须一致。 |
| `GroupBy` | `[]string` | 非必填 | 例如，按 teamID 分组可分别查看各 Team 的指标。可组合最多 4 个不同的分组键，可用键因指标而异。不填时返回查询范围的整体结果 |
| `MetricNames` | `[]string` | 必填 | 每次请求指定 1～16 个不同的指标名称。可选指标及适用范围见监控指标目录 |
| `SandboxID` | `*string` | 非必填 | 要查询的沙箱 ID。请同时填写所属的 teamID 和 templateID，并选择支持按沙箱查询的指标 |
| `Period` | `int32` | 必填 | 单点和时序查询均须填写。时序查询中表示相邻数据点的间隔，单位为秒。可选值为 60、300、900、1800、3600、86400 |
| `Time` | `*string` | 非必填 | 单点查询的时刻，填写当前或过去的 UTC 时间，精确到秒。省略 time、startTime 和 endTime 时，查询当前时刻 |
| `StartTime` | `*string` | 非必填 | 时序查询的开始时间，包含此时刻。请按示例填写 UTC 时间，精确到秒，并同时填写 endTime |
| `EndTime` | `*string` | 非必填 | 时序查询的结束时间，区间不含此时刻。使用 UTC 整秒时间，须晚于 startTime。一次最多查询 7 天。区间须包含至少一个按 period 对齐的时间点，且这些时间点不能晚于当前时间 |

**出参**

返回 `*sandbox.MetricsGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `MetricData` | `*RegionalMetricDataInfo` | 可缺 | 各指标的查询结果。以 QuotaRatio 结尾的指标返回 0～100 的百分数（Percent），例如 25 表示 25% |
| `MetricData.Period` | `int32` | 必返 | 本次查询使用的数据点间隔，单位为秒 |
| `MetricData.Time` | `*string` | 可缺 | 查询的时刻。仅单点查询返回 |
| `MetricData.StartTime` | `*string` | 可缺 | 时序查询的开始时间，包含此时刻 |
| `MetricData.EndTime` | `*string` | 可缺 | 时序查询的结束时间，区间不含此时刻 |
| `MetricData.GroupBy` | `[]string` | 必返 | 本次查询使用的分组键。不分组时为空数组 |
| `MetricData.Results` | `[]RegionalMetricDataInfoResultsItem` | 必返 | 每个请求指标对应一条结果 |
| `MetricData.Results[].MetricName` | `string` | 必返 | 对应请求中的指标名称 |
| `MetricData.Results[].Unit` | `string` | 必返 | 指标值的单位，例如 Core 表示 CPU 核 |
| `MetricData.Results[].Series` | `[]RegionalMetricDataInfoResultsItemSeriesItem` | 必返 | 该指标的各条时间序列。没有数据点时返回空数组 |
| `MetricData.Results[].Series[].Dimensions` | `map[string]string` | 必返 | 这条序列对应的 Team、模板或其他分组值 |
| `MetricData.Results[].Series[].Points` | `[]RegionalMetricDataInfoResultsItemSeriesItemPointsItem` | 必返 | 按时间先后排列的数据点，只列出有指标值的时刻 |
| `MetricData.Results[].Series[].Points[].Timestamp` | `string` | 必返 | 指标值对应的时间，使用 UTC 整秒时间 |
| `MetricData.Results[].Series[].Points[].Value` | `float64` | 必返 | 该采样时刻的指标值，单位见同一结果的 `Unit`。 |
| `Success` | `*bool` | 可缺 | 服务返回的操作结果 |
| `HTTPStatusCode` | `*int` | 可缺 | 服务正文记录的 HTTP 状态码 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.Metrics.GetInfo(ctx, sandbox.GetMetricDataRequest{
    TeamID: sandbox.Ptr(teamID),
    MetricNames: []string{"cpuUsedCores"},
    Period: int32(60),
})
if err != nil { return err }
if result.MetricData != nil { fmt.Println(len(result.MetricData.Results)) }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
```


本操作的业务成功码为字符串 `"200"`。服务在 HTTP 200 正文中返回其他非空字符串业务码时，会返回 `*sandbox.APIError`，可读取 `StatusCode`、`Code` 和 `RequestID`。

**实际输出**

在杭州按一个 Team 查询 `cpuUsedCores`、设置 60 秒周期时，调用返回 HTTP 200，包含 1 个指标结果，请求 ID 有值。
