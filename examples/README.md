# 运行 Go 示例

在仓库根目录运行以下命令。

| 任务 | 命令 | 结果 |
| --- | --- | --- |
| 在沙箱中运行 Python | `go run ./examples/quickstart` | 创建实例，写入并运行 Python 文件，打印 `Hello from the sandbox!`，最后释放本次创建的实例。 |
| 查看已有模板的规格 | `go run ./examples/template-profiles` | 打印默认档的模板 ID 和各档的 CPU、内存、模板 ID 与构建状态。这是只读查询。 |

快速开始需要 `SANDBOX_TEAM_ID`。用 `SANDBOX_TEMPLATE_ID` 指定 Team 中已就绪且包含 Python 3 的 Linux 模板，省略时使用 `base`。已有该 Team 的 API Key 时，设置 `SANDBOX_API_KEY`。仅使用 RAM 凭据时，身份需要读取模板，并能在该 Team 中查到唯一有效 Key 的完整值。示例默认访问杭州，其他地域设置 `SANDBOX_ENDPOINT`。[配置 Team API Key](../docs/configuration.md#配置-team-api-key)

查询模板规格时须设置 `SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID` 和要查询的真实模板 ID `SANDBOX_TEMPLATE_ID`，并配置 RAM 凭据。[各类模板的读取权限](../docs/template-profiles.md#ram-权限)

以下任务的 Go 调用代码可在使用指南和方法手册中查看。

- [查询 Team、逐页读取结果](../docs/README.md#查询云资源) · [查询模板](../docs/control.md#templatelist) · [查看 Team 配额](../docs/control.md#quotagetinfo)
- [创建多规格模板、选择规格并创建实例](../docs/template-profiles.md#创建模板)
- [上传本地文件并读回内容](../docs/data.md#将本地二进制文件上传并读回) · [批量写入文件](../docs/control.md#fileswritefiles)
- [操作终端](../docs/control.md#交互终端) · [监听目录变化](../docs/control.md#fileswatchdir)
- [创建和管理 Team API Key](../docs/control.md#apikey) · [从快照恢复文件](../docs/README.md#从快照恢复文件)
