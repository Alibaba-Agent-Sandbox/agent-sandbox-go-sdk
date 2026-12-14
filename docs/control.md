# 0.0.1-preview 方法手册与返回示例

Go 模块 `0.0.1-preview` 的云资源方法通过 `client.Sandbox`、`client.Template` 等对象调用。传入 Go 结构体，先检查 `err`，再从返回对象读取字段。创建或连接实例后，用 `sb.Commands`、`sb.Files` 和 `sb.PTY` 操作该实例。示例输出中，尖括号代替资源标识等私有值。

[SDK 使用指南](README.md) · [配置客户端](client-options.md) · [在实例内使用 Git](git.md)

## 按任务查找方法

### 管理云资源

| 任务 | 方法与示例 |
| --- | --- |
| [创建、连接和释放沙箱](sandbox.md) | <a id="sandbox"></a>[Sandbox](sandbox.md#sandbox) · <a id="sandboxcreate"></a>[Sandbox.Create](sandbox.md#sandboxcreate) · <a id="sandboxlist"></a>[Sandbox.List](sandbox.md#sandboxlist) · <a id="sandboxgetinfo"></a>[Sandbox.GetInfo](sandbox.md#sandboxgetinfo) · <a id="sandboxupdate"></a>[Sandbox.Update](sandbox.md#sandboxupdate) |
|  | <a id="sandboxappendmounts"></a>[Sandbox.AppendMounts](sandbox.md#sandboxappendmounts) · <a id="sandboxpause"></a>[Sandbox.Pause](sandbox.md#sandboxpause) · <a id="sandboxconnect"></a>[Sandbox.Connect](sandbox.md#sandboxconnect) · <a id="sandboxkill"></a>[Sandbox.Kill](sandbox.md#sandboxkill) · <a id="sandboxallocatel4endpoint"></a>[Sandbox.AllocateL4Endpoint](sandbox.md#sandboxallocatel4endpoint) |
|  | <a id="sandbox-数据方法"></a>[实例健康和访问地址](sandbox.md#sandbox-数据方法) · <a id="参数和返回对象"></a>[参数和返回对象](sandbox.md#参数和返回对象) · <a id="健康检查端口和文件链接"></a><a id="isrunning"></a>[IsRunning](sandbox.md#isrunning) · <a id="downloadurl"></a>[DownloadURL](sandbox.md#downloadurl) · <a id="uploadurl"></a>[UploadURL](sandbox.md#uploadurl) |
|  | <a id="gethost"></a>[GetHost](sandbox.md#gethost) · <a id="已有实例的连接信息"></a>[已有实例的连接信息](sandbox.md#已有实例的连接信息) · <a id="secretfill--secretiamtoken"></a>[Secret.Fill / Secret.IAMToken](sandbox.md#secretfill--secretiamtoken) · <a id="mcp-网关实例指标和本地辅助方法"></a>[实例指标与 MCP 网关](sandbox.md#实例指标与-mcp-网关) · <a id="sbgetmcpurl"></a>[sb.GetMCPURL](sandbox.md#sbgetmcpurl) |
|  | <a id="sbgetmcptoken"></a>[sb.GetMCPToken](sandbox.md#sbgetmcptoken) · <a id="sbgetmetrics"></a>[sb.GetMetrics](sandbox.md#sbgetmetrics) |
| [创建、构建和管理模板](template.md) | <a id="template"></a>[Template](template.md#template) · <a id="templatelistavailable"></a>[Template.ListAvailable](template.md#templatelistavailable) · <a id="templateexists"></a>[Template.Exists](template.md#templateexists) · <a id="templatealiasexists"></a>[Template.AliasExists](template.md#templatealiasexists) · <a id="templategettags"></a>[Template.GetTags](template.md#templategettags) |
|  | <a id="templategetbuildstatus"></a>[Template.GetBuildStatus](template.md#templategetbuildstatus) · <a id="templateassigntags"></a>[Template.AssignTags](template.md#templateassigntags) · <a id="templateremovetags"></a>[Template.RemoveTags](template.md#templateremovetags) · <a id="templatebuild"></a>[Template.Build](template.md#templatebuild) · <a id="templatebuildinbackground"></a>[Template.BuildInBackground](template.md#templatebuildinbackground) |
|  | <a id="templatecreate"></a>[Template.Create](template.md#templatecreate) · <a id="templatelist"></a>[Template.List](template.md#templatelist) · <a id="templategetinfo"></a>[Template.GetInfo](template.md#templategetinfo) · <a id="templateupdate"></a>[Template.Update](template.md#templateupdate) · <a id="templatedelete"></a>[Template.Delete](template.md#templatedelete) |
|  | <a id="templatebuildconfig"></a><a id="模板构建配方"></a>[模板构建配方](template.md#模板构建配方) · <a id="镜像构建步骤与配方导出"></a>[镜像、构建步骤与配方导出](template.md#镜像构建步骤与配方导出) · <a id="sandboxfromimage"></a>[sandbox.FromImage](template.md#sandboxfromimage) · <a id="templatebuildconfigruncmd"></a>[TemplateBuildConfig.RunCmd](template.md#templatebuildconfigruncmd) · <a id="templatebuildconfigsetuser"></a>[TemplateBuildConfig.SetUser](template.md#templatebuildconfigsetuser) |
|  | <a id="templatebuildconfigsetworkdir"></a>[TemplateBuildConfig.SetWorkdir](template.md#templatebuildconfigsetworkdir) · <a id="templatebuildconfigsetenvs"></a>[TemplateBuildConfig.SetEnvs](template.md#templatebuildconfigsetenvs) · <a id="templatebuildconfigsetstartcmd"></a>[TemplateBuildConfig.SetStartCmd](template.md#templatebuildconfigsetstartcmd) · <a id="templatebuildconfigsetreadycmd"></a>[TemplateBuildConfig.SetReadyCmd](template.md#templatebuildconfigsetreadycmd) |
| [查询和管理团队](team.md) | <a id="team"></a>[Team](team.md#team) · <a id="teamcreate"></a>[Team.Create](team.md#teamcreate) · <a id="teamlist"></a>[Team.List](team.md#teamlist) · <a id="teamgetinfo"></a>[Team.GetInfo](team.md#teamgetinfo) · <a id="teamupdate"></a>[Team.Update](team.md#teamupdate) |
|  | <a id="teamdelete"></a>[Team.Delete](team.md#teamdelete) |
| [管理 Team API Key](api-key.md) | <a id="apikey"></a>[APIKey](api-key.md#apikey) · <a id="apikeycreate"></a>[APIKey.Create](api-key.md#apikeycreate) · <a id="apikeylist"></a>[APIKey.List](api-key.md#apikeylist) · <a id="apikeygetinfo"></a>[APIKey.GetInfo](api-key.md#apikeygetinfo) · <a id="apikeyupdate"></a>[APIKey.Update](api-key.md#apikeyupdate) |
|  | <a id="apikeyreset"></a>[APIKey.Reset](api-key.md#apikeyreset) · <a id="apikeydelete"></a>[APIKey.Delete](api-key.md#apikeydelete) |
| [查看和调整团队配额](quota.md) | <a id="quota"></a>[Quota](quota.md#quota) · <a id="quotalist"></a>[Quota.List](quota.md#quotalist) · <a id="quotagetinfo"></a>[Quota.GetInfo](quota.md#quotagetinfo) · <a id="quotaupdate"></a>[Quota.Update](quota.md#quotaupdate) · <a id="quotadelete"></a>[Quota.Delete](quota.md#quotadelete) |
| [创建和管理存储卷](volume.md) | <a id="volume"></a>[Volume](volume.md#volume) · <a id="volumelistavailable"></a>[Volume.ListAvailable](volume.md#volumelistavailable) · <a id="volumecreate"></a>[Volume.Create](volume.md#volumecreate) · <a id="volumelist"></a>[Volume.List](volume.md#volumelist) · <a id="volumegetinfo"></a>[Volume.GetInfo](volume.md#volumegetinfo) |
|  | <a id="volumeupdate"></a>[Volume.Update](volume.md#volumeupdate) · <a id="volumedelete"></a>[Volume.Delete](volume.md#volumedelete) |
| [保存快照和恢复实例](snapshot.md) | <a id="snapshot"></a>[Snapshot](snapshot.md#snapshot) · <a id="snapshotcreate"></a>[Snapshot.Create](snapshot.md#snapshotcreate) · <a id="snapshotlist"></a>[Snapshot.List](snapshot.md#snapshotlist) · <a id="snapshotgetinfo"></a>[Snapshot.GetInfo](snapshot.md#snapshotgetinfo) · <a id="snapshotdelete"></a>[Snapshot.Delete](snapshot.md#snapshotdelete) |
| [绑定和管理自定义域名](custom-domain.md) | <a id="customdomain"></a>[CustomDomain](custom-domain.md#customdomain) · <a id="customdomaincreate"></a>[CustomDomain.Create](custom-domain.md#customdomaincreate) · <a id="customdomainlist"></a>[CustomDomain.List](custom-domain.md#customdomainlist) · <a id="customdomaingetinfo"></a>[CustomDomain.GetInfo](custom-domain.md#customdomaingetinfo) · <a id="customdomainupdate"></a>[CustomDomain.Update](custom-domain.md#customdomainupdate) |
|  | <a id="customdomaindelete"></a>[CustomDomain.Delete](custom-domain.md#customdomaindelete) |
| [变更团队所属的资源组](resource-group.md) | <a id="resourcegroup"></a>[ResourceGroup](resource-group.md#resourcegroup) · <a id="resourcegroupchange"></a>[ResourceGroup.Change](resource-group.md#resourcegroupchange) |
| [查询云监控指标](metrics.md) | <a id="metrics"></a>[Metrics](metrics.md#metrics) · <a id="metricsgetinfo"></a>[Metrics.GetInfo](metrics.md#metricsgetinfo) |
| [查询团队资源用量](resource-usage.md) | <a id="resourceusage"></a>[ResourceUsage](resource-usage.md#resourceusage) · <a id="resourceusagegetinfo"></a>[ResourceUsage.GetInfo](resource-usage.md#resourceusagegetinfo) |

### 在实例中执行任务

| 任务 | 方法与示例 |
| --- | --- |
| [运行命令和管理后台进程](commands.md) | <a id="命令"></a><a id="commandslist"></a>[Commands.List](commands.md#commandslist) · <a id="commandskill"></a>[Commands.Kill](commands.md#commandskill) · <a id="commandssendstdin"></a>[Commands.SendStdin](commands.md#commandssendstdin) · <a id="commandsclosestdin"></a>[Commands.CloseStdin](commands.md#commandsclosestdin) · <a id="commandsrun"></a>[Commands.Run](commands.md#commandsrun) |
|  | <a id="后台运行"></a>[后台运行](commands.md#后台运行) · <a id="commandsconnect"></a>[Commands.Connect](commands.md#commandsconnect) · <a id="commandhandle"></a><a id="命令句柄"></a>[命令句柄](commands.md#命令句柄) · <a id="commandhandleprogress"></a>[CommandHandle.Progress](commands.md#commandhandleprogress) · <a id="commandhandledisconnect"></a>[CommandHandle.Disconnect](commands.md#commandhandledisconnect) |
|  | <a id="commandhandlewait"></a>[CommandHandle.Wait](commands.md#commandhandlewait) · <a id="commandhandlekill"></a>[CommandHandle.Kill](commands.md#commandhandlekill) · <a id="commandhandlesendstdin"></a>[CommandHandle.SendStdin](commands.md#commandhandlesendstdin) · <a id="commandhandleclosestdin"></a>[CommandHandle.CloseStdin](commands.md#commandhandleclosestdin) |
| [打开和操作交互终端](pty.md) | <a id="交互终端"></a><a id="ptykill"></a>[PTY.Kill](pty.md#ptykill) · <a id="ptysendstdin"></a>[PTY.SendStdin](pty.md#ptysendstdin) · <a id="ptycreate"></a>[PTY.Create](pty.md#ptycreate) · <a id="ptyconnect"></a>[PTY.Connect](pty.md#ptyconnect) · <a id="ptyresize"></a>[PTY.Resize](pty.md#ptyresize) |
| [读写文件和监听目录](files.md) | <a id="文件"></a><a id="filesread"></a>[Files.Read](files.md#filesread) · <a id="读取字节"></a>[读取字节](files.md#读取字节) · <a id="流式读取"></a>[流式读取](files.md#流式读取) · <a id="fileswrite"></a>[Files.Write](files.md#fileswrite) · <a id="fileswritefiles"></a>[Files.WriteFiles](files.md#fileswritefiles) |
|  | <a id="fileslist"></a>[Files.List](files.md#fileslist) · <a id="filesexists"></a>[Files.Exists](files.md#filesexists) · <a id="filesgetinfo"></a>[Files.GetInfo](files.md#filesgetinfo) · <a id="filesremove"></a>[Files.Remove](files.md#filesremove) · <a id="filesrename"></a>[Files.Rename](files.md#filesrename) |
|  | <a id="filesmakedir"></a>[Files.MakeDir](files.md#filesmakedir) · <a id="fileswatchdir"></a>[Files.WatchDir](files.md#fileswatchdir) · <a id="数据对象分页与本地辅助方法"></a>[文件、监听与本地输入](files.md#句柄和本地方法) · <a id="watchhandle"></a><a id="目录监听句柄"></a>[目录监听句柄](files.md#目录监听句柄) · <a id="watchhandlestop"></a>[WatchHandle.Stop](files.md#watchhandlestop) |
|  | <a id="watchhandlegetnewevents"></a>[WatchHandle.GetNewEvents](files.md#watchhandlegetnewevents) · <a id="filestreamreader"></a><a id="文件读取流"></a>[文件读取流](files.md#文件读取流) · <a id="ioreadcloserclose"></a>[io.ReadCloser.Close](files.md#ioreadcloserclose) · <a id="上传回执"></a>[上传回执](files.md#上传回执) · <a id="sandboxwriteinfofrommap"></a>[sandbox.WriteInfoFromMap](files.md#sandboxwriteinfofrommap) |
|  | <a id="从本地路径或-base64-取得内容"></a>[从本地路径或 Base64 取得内容](files.md#从本地路径或-base64-取得内容) · <a id="filecontentfrompath"></a>[FileContent.FromPath](files.md#filecontentfrompath) · <a id="filecontentfrombase64"></a>[FileContent.FromBase64](files.md#filecontentfrombase64) · <a id="filecontentopen"></a>[FileContent.Open](files.md#filecontentopen) · <a id="文件详情与就绪命令"></a>[文件详情与就绪命令](files.md#文件详情与就绪命令) |

### 处理返回对象和本地输入

| 任务 | 方法与示例 |
| --- | --- |
| [读取列表结果和续页](pagination.md) | <a id="pager"></a><a id="分页续读"></a>[分页续读](pagination.md#分页续读) · <a id="pagenextpage"></a>[page.NextPage](pagination.md#pagenextpage) |

## 控制参数与错误

Go 请求结构字段使用大驼峰。创建 Team 使用 `Name`，按模板 ID 创建 Sandbox 使用 `TemplateID`，每页条数使用 `MaxResults`。用户自定义的环境变量、请求头和元数据键保留原样。各项方法的可用参数见[资源目录](README.md)。

参数表标明每个入参是否必填。可选标量用 `sandbox.Ptr(value)`；`sandbox.Optional[T]` 的零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。

传入的 `ctx` 可为整次调用设置截止时间，包括调用中的所有请求。需要附加控制请求头时，使用 `client.WithAPIHeaders(headers)` 返回的新客户端。[实例内命令和文件的超时](data.md)

调用失败时，用 `errors.As` 识别 `*sandbox.APIError`，读取 `Code`、`RequestID`、`StatusCode` 和 `Headers`。只读查询遇到 `Retry-After` 时可按提示稍后重试。SDK 不会自动重试写操作。[错误类型](#错误类型)

创建卷或快照超时，或没有拿到 ID 时，先按唯一的卷名，或按源实例和快照名查询。查到已创建的资源即可继续使用，避免重复创建。创建实例回执无法完整解码但已确认 `SandboxID` 时，可用 `*sandbox.ContractError` 的 `SandboxID` 核对实例。

## 如何调用资源方法

示例以 `sandbox` 导入 Go 包 `github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk`。

```go
client, err := sandbox.NewClient(sandbox.Config{
    Endpoint: "sandbox.cn-hangzhou.aliyuncs.com",
})
if err != nil { return err }
```

创建和连接实例使用所属 Team 的 API Key。你可以直接配置已有 Key，也可以让获授权的 RAM 身份查询该 Team 唯一有效且能读到完整值的 Key。管理 Team、创建云模板等操作使用 RAM 凭据签名。按模板筛选实例、用 Team Key 提交构建时，请查看对应方法的权限要求。[各操作需要的凭据与权限](configuration.md)

以下片段放在返回 `error` 的 Go 函数中，`ctx` 是调用者传入的 `context.Context`。资源 ID、名称、标签和镜像地址使用自己的值。自定义控制请求头可用 `client.WithAPIHeaders(headers)`。

可选标量用 `sandbox.Ptr(value)`。对于 `sandbox.Optional[T]`，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 显式传 JSON null。切片和映射的零值表示省略，空切片或空映射表示显式传空。

出参表中的「可缺」表示服务可以省略字段。指针、切片和映射缺省时为 `nil`。「始终为 nil」表示当前服务不返回该字段。对 `Optional[T]`，用 `IsSet()` 判断字段是否出现，用 `IsNull()` 判断是否为 JSON null。嵌套字段列在所属方法的表中，例如 `RuntimeConfig.CPU` 对应 `req.RuntimeConfig` 中的 CPU。嵌套项标为「必填」时，提供父对象才须填写。字段路径中的 `[]` 表示列表中的一项。

### 读取请求 ID 和公共响应信息

| 调用返回值 | 请求 ID | 同次响应的其他信息 |
| --- | --- | --- |
| `client.Team.GetInfo` 等方法的结果 `result` | `result.ResponseMetadata.RequestID` | `result.ResponseMetadata.StatusCode` 是 HTTP 状态码，`result.ResponseMetadata.Headers` 是 SDK 保留的响应头。业务字段在 `result.Team` 等具体对象上 |
| `client.Sandbox.Create`、`Connect` 返回的实例 `sb` | `sb.Result.ResponseMetadata.RequestID` | `sb.Result` 保存创建或连接的回执，`sb.SandboxID` 是实例 ID。后续 `sb.GetInfo(ctx)` 等调用各自返回本次结果 |
| `List`、`NextPage` 返回的页 `page` | `page.ResponseMetadata.RequestID` | `page.ResponseMetadata.StatusCode` 属于该页，条目在 `page.Teams`、`page.Templates` 等字段中 |
| 云服务错误 `apiErr`（`*sandbox.APIError`） | `apiErr.RequestID` | 可读 `apiErr.StatusCode`、`apiErr.Code`、`apiErr.Message` 和 `apiErr.Headers` |

服务返回的业务码可从 `apiErr.Code` 读取字符串形式。从 `apiErr.RawCode` 可区分 JSON 字符串（`string`）和数字（`json.Number`）。服务省略业务码时这两个字段分别为 `""` 和 `nil`。HTTP 状态码单独从 `apiErr.StatusCode` 读取。

`ResponseMetadata.RequestID` 是字符串。SDK 优先取正文中的 `requestId` 或 `RequestId`，也能从 `x-acs-request-id`、`x-request-id` 响应头读取。服务未给出时得到空字符串。出参表中另列有 `RequestID *string` 的结果，也可以直接读 `result.RequestID`，先判断指针是否为 `nil`。业务结果码 `Code`、说明 `Message` 可能缺省。空正文的成功响应仍携带 HTTP 状态码和服务提供的请求 ID。

```go
result, err := client.Team.GetInfo(ctx, sandbox.GetTeamRequest{TeamID: teamID})
if err != nil {
    var apiErr *sandbox.APIError
    if errors.As(err, &apiErr) {
        fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.RequestID)
    }
    return err
}
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID)
if result.Team.Name != nil {
    fmt.Println(*result.Team.Name)
}
```

本例输出

```text
200 <请求 ID>
<Team 名称>
```

响应头类型为 `http.Header`，可用 `result.ResponseMetadata.Headers.Get("Content-Type")` 取值。`ResponseMetadata.EnvelopeFields` 保存额外的响应外层字段，例如部分服务列表的计数。`ExtraFields` 保存结果对象中额外的服务字段，例如连接回执 `sb.Result.Sandbox.ExtraFields["envdVersion"]`。各数据方法按各自的返回类型取值，例如 `sb.Commands.Run` 返回 `RunResult`，前台可直接读 `Stdout` 和 `ExitCode`，后台从 `Handle` 获取命令句柄。

### 读取多页结果

从 `client.WithAPIHeaders(headers)` 返回的客户端调用 `List`，设置的请求头适用于每一页。用 `page.NextPage(ctx, overrides)` 覆盖本页的同名请求头，其他请求头继续发送。再调用 `NextPage(ctx)` 时沿用该客户端的设置。

用 `List(ctx, req)` 读取首页，从该页调用 `NextPage(ctx)` 继续读取。读完后返回 `io.EOF`。空页也可能带下一页游标。Team 和 API Key 的续页标记按服务返回的页码、每页条数和总数计算。

本例用同一前缀读完模板列表。第一列是每一页的 HTTP 状态码，第二列是该页匹配的模板数。

```go
page, err := client.Template.List(ctx, sandbox.ListTemplatesRequest{
    TeamID: teamID, Prefix: sandbox.Ptr("e2"), MaxResults: sandbox.Ptr(int32(1)),
})
for ; err != io.EOF; page, err = page.NextPage(ctx) {
    if err != nil { return err }
    fmt.Println(page.ResponseMetadata.StatusCode, len(page.Templates))
}
```

输出

```text
200 1
200 0
```

### 错误类型

调用失败时检查返回的 error，可用 `errors.As` 识别具体类型：

| 错误类型 | 含义 | 可读取的字段 |
| --- | --- | --- |
| `*sandbox.APIError` | 云服务返回的错误 | `StatusCode`、`Code`、`RawCode`、`Message`、`RequestID`、`Headers`、`Details`、`AccessDeniedDetail` |
| `*sandbox.UnsupportedError` | 当前 preview 无法执行所传选项 | `Action`、`Reason` |
| `*sandbox.ControlValidationError` | 请求参数或返回字段不符合方法约定 | `Operation`、`Direction`、`Field`。请求阶段报错时尚未产生云端请求 ID |
| `*sandbox.TemplateOperationError` | 多规格模板操作未完成 | 普通错误表示整次操作失败。需要核对云资源时读取 `TemplateID`（已知默认档）、`RemainingTemplateIDs`、`FailedTemplateID`、`MissingSizes`、`CreationMarker` 和 `RequestIDs`。可用 `errors.As` 检查 `Cause` 中保留的服务错误 |
| `*sandbox.TeamKeyError` | 无法为 Team 选取可用的 API Key | `Reason` |
| `*sandbox.ContractError` | 服务响应不符合约定 | `Action`、`Field`、`StatusCode`、`RequestID`、`SandboxID` 和 `TemplateID`。创建回执无法完整解码时，用已确认的 `SandboxID` 核对实例。`TemplateID` 可能是别名或空字符串 |
| `*sandbox.PaginationError` | 分页契约错误 | `Action`、`Reason`、`RequestID`、`LastResult`（服务返回的该页）。原因包括缺少条目列表、游标不是字符串、游标重复、域名列表的页码不符或服务提示有下一页却没有可用的续页信息 |
| `*sandbox.CommandExitError` | 命令以非零状态退出 | `Result`（同一份输出和退出码） |
| `*sandbox.EnvdVersionError` | 实例 envd 不支持所请求功能 | `Option`、`Required`、`Actual` |

未显式设置 `Retries` 时，模板详情、模板列表，以及按模板筛选时通过 Team Key 读取的实例列表，遇到 429、502、503、504 或临时网络故障时，每个读请求最多尝试三次。通过区域 POP 读取实例列表时不采用这项默认重试。显式设置后，仅在服务返回 429 且给出有效 `Retry-After` 时，按指定次数重试。权限或参数错误、证书错误和取消会直接返回。SDK 只提交一次模板写请求。写入结果未知时，先按资源 ID 核实，再决定是否重试。

从本次结果的 `ResponseMetadata.EnvelopeFields` 读取服务实际返回的 `success`、`httpStatusCode`，以及 API Key 回包顶层的 `ipWhitelist` 和 `ipBlacklist`。实际 HTTP 状态在 `ResponseMetadata.StatusCode`。

## 嵌套输入字段

| 需要配置的内容 | 所属方法的入参表 |
| --- | --- |
| 实例的网络、身份、VPC 和卷挂载 | [Sandbox.Create](sandbox.md#sandboxcreate)、[Sandbox.Update](sandbox.md#sandboxupdate) |
| 模板的 CPU、内存、镜像、镜像仓库凭据和构建步骤 | [Template.Create](template.md#templatecreate)、[Template.Update](template.md#templateupdate) |
| API Key 的 IP 白名单、黑名单与来源 VPC | [APIKey.Create](api-key.md#apikeycreate)、[APIKey.Update](api-key.md#apikeyupdate) |
| OSS、Agentic Bucket、JuiceFS、Agentic FS 与挂载网络 | [Volume.Create](volume.md#volumecreate)、[Volume.Update](volume.md#volumeupdate) |
| 模板和快照的资源标签 | [Template.Create](template.md#templatecreate)、[Template.List](template.md#templatelist)、[Snapshot.Create](snapshot.md#snapshotcreate)、[Snapshot.List](snapshot.md#snapshotlist) |
| 命令和终端的输入、输出、超时和窗口大小 | [Commands.Run](commands.md#commandsrun)、[Commands.Connect](commands.md#commandsconnect)、[PTY.Create](pty.md#ptycreate)、[PTY.Connect](pty.md#ptyconnect) |
| 文件内容、流式下载、目录监听和签名链接 | [Files.Write](files.md#fileswrite)、[Files.WriteFiles](files.md#fileswritefiles)、[Files.Read](files.md#filesread)、[Files.WatchDir](files.md#fileswatchdir)、[DownloadURL](sandbox.md#downloadurl) |
