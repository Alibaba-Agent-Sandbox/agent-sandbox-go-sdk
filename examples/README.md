# 运行 Go 示例

在仓库根目录运行以下命令。示例使用阿里云 RAM 凭据或 Team API Key，默认地域为杭州。

| 任务 | 命令 | 结果 |
| --- | --- | --- |
| 在沙箱运行 Python 并释放 | `go run ./examples/quickstart` | 新建实例，写入并运行一个 Python 文件，打印 `Hello from the sandbox!`，最后释放实例。 |
| 查看模板的默认档和各档规格 | `go run ./examples/template-profiles` | 读取已有模板，打印默认档 ID 和各档的 CPU、内存、真实 ID 与构建状态。 |

快速开始用 `SANDBOX_TEAM_ID` 指定团队，`SANDBOX_TEMPLATE_ID` 指定已就绪的 Linux 模板（省略时用 `base`）。已有该 Team 的 API Key 时通过 `SANDBOX_API_KEY` 提供；只配置 RAM 凭据时，SDK 可复用该 Team 中唯一有效且能读取明文的 Key。[配置 Team API Key](../docs/configuration.md#配置-team-api-key)

多规格示例需要 `SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID` 和 `SANDBOX_TEMPLATE_ID`，使用有权读取该模板的 RAM 身份。[多规格模板](../docs/template-profiles.md)

其他地域设置 `SANDBOX_ENDPOINT`。两个示例都在结束时释放自己创建的实例。[命令、终端与文件接口](../docs/data.md)
