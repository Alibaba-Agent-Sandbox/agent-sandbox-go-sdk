# Agent Sandbox Go SDK 移植设计

同一产品版本的 Go 和 Python 提供相同的操作、字段语义、默认值、鉴权、结果和错误条件。Go 的公开标识符、并发调用、流和错误按本语言的惯例表达。已运行的检查另见工程记录。初版移植的对照输入为 Python preview 的 e88cedb、十二月候选的 5bf55d4，以及 SHA-256 为 `975a5c6fc57a4cb2681defcb11b06ea3768c1d6189b1ac3184aa0f51dd9cd170` 的 OpenAPI 原件。原件的公开投影可以独立取得。[preview 基线](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/tree/e88cedb8aef49f66cf444c38732d7c4c494ef46b) · [目标合同](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/5bf55d4f37742e3748a2b1ffd42f615871d4d5a4/specs/control-2026-12-15.json)

## 实施顺序

1. 从合同生成 Go 的九个资源、每个方法的入参、嵌套结构、返回类型。对同一个 wire 字段实行同一个命名规则。
2. 在 preview 连接现行服务，独立适配 38 个 RAM 操作和 8 个使用 Team Key 的实例操作。模板、预热池等需要身份、状态或实际资源的检查逐项迁移。
3. 按 E2B 的数据协议自行实现文件、命令和终端操作。直接从创建或连接的回执绑定实例，生成 Go 消息类型，复用标准 HTTP、Protobuf 和 Connect RPC 传输。
4. 在目标版本中使用同一批业务类型，所有控制请求改由 RAM 签名。单独测试目标服务可用性，当前服务的成功记录只计入 preview。
5. 独立审查输入输出、权限、并发和取消，使用 Go 模块在独立应用中编译、执行例子。按方法分别记录真服结果、协议测试、未通过或未执行项。

## Go 的公开接口

| 决策 | 调用效果和依据 |
| --- | --- |
| 模块和包 | 模块路径为 github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk，根包名 sandbox。公开类型使用 MixedCaps，包名小写。v0 发布使用 v0.0.1-preview、v0.0.1 等合法 Go 标签。提交或分支可以先用于测试。 |
| 资源入口 | 通过 client.Template.Create、client.Sandbox.Create、client.Team.List 等方法调用云服务。Create 和 Connect 返回同一种 Sandbox，实例内以 sb.Commands、sb.Files、sb.PTY 操作。没有额外解释器入口。 |
| 字段名 | 只改变 Go 拼写。templateId → TemplateID，teamId → TeamID，name → Name，memorySize → MemorySize，cpu → CPU。JSON、路径和查询仍用各操作声明的原名。旧服务所用 teamID、teamName 等只出现在私有适配中。用户 metadata/envVars 的键是数据，保留大小写。 |
| 缺省和零值 | 必填标量使用具体类型；可选标量通过指针区分未传、false、0、空字符串。对既可省略又可清除的字段，还须区分显式 null。对列表区分省略、null 与空数组；API 并非允许每个字段取这三种状态。 |
| 执行和并发 | 每个网络调用首先接收 context.Context。阻塞方法可直接用于 goroutine；无需复制 Python 同步、异步两棵方法树。连接池可复用。请求取消停止本地等待，云端可能已完成写入。 |
| 错误 | 用 (T, error) 返回。用 errors.As 检查服务错误的状态、错误码、请求 ID；用 errors.Is 判断取消/截止时间。命令非零退出应保留 stdout、stderr 与退出码。服务返回身份或必填字段错误要能与服务拒绝区分。 |
| 关闭、等待与释放 | 文件流的 io.ReadCloser 由调用方 Close；命令流断开与终止远端进程是两个操作。释放实例使用实例 ID。不能把连接关闭、调用超时或本地垃圾回收解释为远端删除。 |

[Go 命名与初首字母缩写](https://go.dev/wiki/CodeReviewComments#initialisms) · [context 约定](https://pkg.go.dev/context) · [Go 模块版本](https://go.dev/doc/modules/version-numbers)

## 同一个调用在两个语言中的写法

| 同一项能力 | Python | Go | 核对内容 |
| --- | --- | --- | --- |
| 按模板 ID 创建 | `client.Sandbox.create(team_id=t, template_id=v)` | `client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{TeamID:t, TemplateID:&v})` | 两者创建一个实例，身份来自服务回执，可以直接使用命令、文件和终端。 |
| 查一个 Team | `client.Team.get_info(team_id=t)` | `client.Team.GetInfo(ctx, sandbox.GetTeamRequest{TeamID:t})` | 使用同一个 Team ID 和 RAM 权限，返回中的 Team 与请求相符。 |
| 表示可空字段 | 省略、`None`、空列表 | 零值 `Optional`、`Null[T]()`、`Some([]T{})` | 仅当该字段允许时才发送 `null` 或空列表。请求 JSON、路径和查询分别比对。 |
| 读取文件 | `sb.files.read(path)` 或指定格式 | `sb.Files.Read(ctx,path,nil)`、`ReadBytes`、`ReadStream` | 文本、字节、流各有对应的 Go 返回类型。本地路径必须显式打开；向 Write 传字符串表示正文。 |
| 执行命令 | `sb.commands.run(cmd)`；后台传 `background=True` | `sb.Commands.Run(ctx,cmd,nil)`；后台用 `Start` | 保留前台的输出和退出码；后台返回可等待、断开和按 PID 管理的句柄。 |
| 并行调用 | `await client.AsyncSandbox... ` | goroutine 调用同一组 Go 方法 | 同一操作不会因为语言支持协程而计作两个云 API。 |
| 失败、暂停和删除 | 捕获服务异常；空成功回执可为 `{}` | 用 `errors.As` 读取服务错误，空成功对象的选填字段为 nil | 404 保留不可见语义；空回执不补造状态、请求 ID 或资源 ID。 |
| 翻页 | 分页对象的 `next_items()` | `Pages(req)`、`NextPage(ctx)`，直到 `io.EOF` | 尊重服务返回的游标，空页和翻页结束分开。 |

Go 的 `Start`、`ReadBytes` 等方法是为固定返回类型而分出的调用形式。覆盖审查按一项业务能力对应的一组 Go 方法、参数及验证结果计数。公开 Go 标识符数量与 Python 同步/异步名称总数并无一对一关系。

## 控制接口与边界

源文件含 57 个操作，6 个标记不公开，5 个属于用户排除的自定义域名操作。46 个公开操作合计 194 处顶层业务参数，含 66 个 path、40 个 query、88 个 JSON 字段。详见同仓的控制参考。原生自定义域名、资源组管理、标签管理、指标、资源用量不另建独立 SDK 资源。保留模板和实例标签、资源组筛选、配额的用量、镜像仓库证书等确实属于公开模型的字段。

| 资源 | 方法数 | 适配时须核实 |
| --- | ---: | --- |
| Sandbox | 8 | 创建的四种来源按版本校验。现行兼容服务用真实 ID、精确模板名称或限定快照名；拒绝会误选模板的快照 ID。状态过滤、空页、204 空体和不可见的 404 分开处理。 |
| Template | 5 | 现行 POP 已支持普通模板 CRUD；列表需保留游标并筛选代际。按 ID 更新/删除先核实 Team、模板和类型。创建只返回 ID 时保留这次回执。CPU 与内存属于 runtimeConfig，在本基线启动参数中没有同名字段。 |
| Team | 5 | 创建使用 Name。旧接口的套餐不可猜测成新枚举。页码转换必须绑定原查询。 |
| ApiKey | 6 | 保留创建、明文读取、掩码、重置和停用的区别。旧版按 ID 变更前必须确认归属；已停用 Key 仍可管理，却不能访问实例。 |
| Quota | 4 | 读配额与用量，修改时注意原服务的整数 GB 和对外的 MB；不能整除就提示调用方；0、-1、缺项按合同处理。 |
| Volume | 5 | 存储配置保持类型与嵌套，现行卷挂载修改需保留角色和 VPC 范围，避免丢失原配置。 |
| Snapshot | 4 | 按源实例创建与从已有快照恢复分开。目标合同限制部分源实例的创建来源，未获得目标云端正向样本前保留为合同要求。 |
| TemplateCache / WarmPool | 4 / 5 | 模板缓存、预热池各自关联物理模板。预热池删除已受理和真正查不到资源是两个观察点；空观测、零容量和未返回的字段分别处理。 |

Go 的每个请求均按 path、query、JSON 根写入正确位置。普通字符串和资源标识在 URI 中按一个段编码，state 数组按同名查询键重复，resourceTags 是单个 JSON 查询值。返回只保留真实资源字段；空回执可从响应头读取请求 ID。分页器对仍有下一页的空页继续翻页，遇到重复游标报错。普通调用以结果和 error 判断成功，有有效资源回执的 200/201 各自接受，202 受理、204 空体按具体方法处理。

## 凭据与实例连接

- POP 使用阿里云官方凭据链和 ACS3 签名。AK/SK、STS、角色可作为凭据来源。每次请求获取可刷新的凭据；每个操作仍需相应 RAM 授权。
- preview 可以显式指定 Team Key 与 Team ID。仅提供 RAM 时，遍历目标 Team 的有效 Key，确认唯一且可读；掩码、多把或未知结果不能代替明文。显式允许且确无有效 Key 才能签发长期 Key。并发或响应丢失不能触发盲目重复签发。这不构成跨进程的幂等保证。
- envd 令牌用于一个实例的命令、PTY、文件；业务端口使用单独的 traffic token。标准地域路由须与创建/重连的实例及地域匹配。调用者配置的 POP、Team、实例地址各有独立用途。携带凭据的请求禁止自动跳转到其他地址。
- preview 从创建或连接回执读取 envdVersion。目标接口标准端点可经同实例已认证的健康查询取得已知版本；探测失败应允许继续取得控制句柄。未知版本不能伪装成已支持更高版本的实例。
- SDK 不在本机保存模板、云端进度或任何长期凭据。云端选择目标与 Go 客户端这一次持有的实例连接信息分开。外部传入的官方凭据提供者按其本身的生命周期管理。

## 实例数据与上游 Go 选型

E2B 上游仓库的基础 SDK 为 Python 与 TypeScript。阿里云函数计算团队维护另一个 Go 兼容库。该库当前提交的模块路径已经可以直接解析，但实例构造在包内；通过它公开的 Create/Connect 得到实例会额外调用控制服务。直接包装这两个调用会改变实例创建或重连的行为。Go 仓库保留协议的许可及来源，在本仓生成消息类型并自行实现客户端。运行依赖中排除 E2B SDK、E2B 的 Go 模块以及 Python 或 CLI 桥接。读取最新文件与固定基线是两类证据。[E2B 仓库](https://github.com/e2b-dev/E2B/tree/9577e02ec2bd0ef5f438a151f812a7d04bbc36e3/packages) · [FC Go 客户端](https://github.com/aliyun-fc/e2b-go-sdk/tree/4fa1c1de081c42ab3d1222a8ae5e01d67c69792d) · [阿里云 Go 接入说明](https://help.aliyun.com/zh/agent-sandbox/e2b-sdk-java-and-go)

| Python 基线 | Go 需要覆盖的行为 |
| --- | --- |
| 文件 10 项 | 文本、字节和已打开的流可读写。显式打开本地文件或解码 Base64。传字符串时保留内容原义。批量写入一项失败后，其他项可能已落盘。监听的新增选项由 envd 版本决定。 |
| 命令 6 项与 PTY 5 项 | 前台等待、后台 PID、连接已有进程、列举、发送输入、关闭标准输入及结束进程。命令输出与 PTY 字节流分开。命令句柄与 PTY 句柄的输入能力不同。读取首事件和等待进程结束分别有自己的超时条件。 |
| 通用 4 项 | 获取业务端口域名、健康查询、上传和下载 URL。受保护 URL 单独使用可能被拒，要单独验证签名、实例访问令牌及上传数据。 |
| 辅助能力 21 项 | Python 的 9 个句柄/流操作、分页器和 11 个本地方法是覆盖基线。Go 用类型、方法或标准库 io/os/encoding/base64 实现等价业务效果；close/aclose 等语言差异不重复计数。 |

## Preview 多规格模板

`Template.Create` 创建普通模板时，`RuntimeConfig.CPU` 和 `RuntimeConfig.MemorySize` 同时提供即指定默认规格。SDK 加入 2/4096、4/8192、8/16384，以及规格文件中的组合，再按 CPU 和内存去重。`Sandbox.Create` 的可选 `CPU`、`MemorySize` 负责选一个已就绪的档位。本次对照 Python preview 提交 `4521069`，两种语言使用相同的云模板名称、默认 ID、成员 ID 和恢复规则。[Python 多规格设计](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/4521069def0327d7c5f118a2d282db9cfb4b3ae8/.agents/design/多规格模板与批量操作设计.md)

| 操作 | 云访问与并发 |
| --- | --- |
| 创建、更新和删除模板 | 应用通过 `Config.TemplateProfileStore` 指定已有云记录。先按账号、地域和 Team 登记操作，每档用条件更新取得写入权。删除优先处理非默认档。取得原 ID 后继续查询构建，全部 `ready` 才可启动。物理写入回执丢失时保留不确定状态。 |
| 实例启动与重连 | 提交前按原 ID 读取并检查已登记的各档，启动一台实例。实例创建成功后单独保存不可覆盖的来源，按实例 ID 查回默认模板 ID。创建回执不明时不会重复提交，也不会阻塞之后的模板管理。 |
| 列表 | 模板以默认物理项为索引，自定义标签须为各档共有。实例列表从云端逐页读取来源。表格存储按页批量查询，其他存储可以实现 `ReadMany` 或使用逐条读。 |
| 故障 | 单档明确被拒、构建错误和物理写入结果不明均可分别识别。中断后可从另一个进程查询和续办。存储与 Sandbox 服务之间没有共同的事务，无法判断结果的物理写入不会重放。 |

一个账号的客户端须连接同一个可信存储。Team 行保存模板配置和操作，实例来源分别保存。使用表格存储时，每个 Team 的模板记录受单字符串 2 MB 限制，实例数不占此行。服务端确认、适配器单元测试和实际云测试分别见本仓验证记录。

## 验收与风险

独立应用从固定 Go 提交安装。运行 gofmt、go vet、go test、go test -race、合同重复生成检查，验证 go.sum 和最小支持的 Go 版本。测试需从导入包的应用覆盖零值/清空、Team 隔离、真实模板 ID、两种分页、网络超时、失败后资源身份，以及打开的流能否关闭。手册按方法记录入参、出参、正常结果或观察到的错误。

云测试分为 Go 在工作站与地域内两种运行位置。逐方法保留调用、输入、结果类型、精简且脱敏的同次输出。只有实际写入、独立查询并核对效果的操作可标为云端通过。普通模板 CRUD、恢复快照并读回文件、预热池容量、终端回显、网络连接和删除后的独立确认均要分别验收。长期 Key 写入需独立授权。目标版本未部署、账号未开通 L4、Layer 权限不足、版本较低、长流超时记录实际结果。Python 的历史成功项不计入 Go 的通过数。
