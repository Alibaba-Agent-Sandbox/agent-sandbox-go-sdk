# 运行 Go 示例

先按[安装指南](../README.md#从源码安装)安装 `v0.0.1-preview`，再获取同一标签的示例源码：

```bash
git clone --branch v0.0.1-preview --single-branch https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk.git
cd agent-sandbox-go-sdk
```

## 运行前准备

先完成[凭据配置及只读验证](../docs/configuration.md)，再选择下表中的任务。

| 输入 | 如何取得、在哪些示例中使用 |
| --- | --- |
| `SANDBOX_ENDPOINT` | 所用地域的 POP 主机名，例如 `sandbox.cn-hangzhou.aliyuncs.com` |
| `SANDBOX_TEAM_ID` | 同地域控制台中的 Team ID，或用有权限的 RAM 身份查询 Team 列表 |
| `SANDBOX_API_KEY` | 可选；由目标 Team 管理员提供的完整 Key。省略时，实例操作需要 RAM 身份有权读取该 Team 唯一有效的已有 Key |
| `ALIBABA_CLOUD_ACCESS_KEY_ID`、`ALIBABA_CLOUD_ACCESS_KEY_SECRET` | 使用 RAM 用户 AccessKey 时，在启动程序前设置；使用默认角色凭据时按凭据指南配置 |
| `ALIBABA_CLOUD_SECURITY_TOKEN` | 使用 STS 时与同次签发的临时 AK/SK 配套；长期 AK/SK 不设置此变量 |
| `SANDBOX_TEMPLATE_ID` | 已就绪模板的真实 ID；从已有模板启动时使用 |
| `SANDBOX_TEMPLATE_IMAGE` | 地域服务可以拉取的镜像地址和版本；只有新建模板的示例需要 |

`SANDBOX_*` 由示例代码读取并传入 SDK。SDK 不会自动加载当前目录的 `.env` 文件。不要把凭据提交到仓库。

创建模板的例子会产生模板和实例；从已有模板启动的例子只创建实例。程序的清理范围和异常后按 ID 清理步骤见[完整案例](../docs/template-to-sandbox.md)。读取列表的例子不会创建资源。管理 Key 的方法及其影响见 [API Key 指南](../docs/api-key.md)。

## 选择示例

在仓库根目录运行以下命令。

| 任务 | 命令 | 结果 |
| --- | --- | --- |
| [从镜像创建模板并运行沙箱](../docs/template-to-sandbox.md) | `go run ./examples/template-to-sandbox` | 设置 `SANDBOX_TEAM_ID`、`SANDBOX_TEMPLATE_IMAGE` 并配置 RAM 凭据。等待模板就绪，运行 Python 打印 `42`，释放实例并删除新模板。 |
| 在沙箱中运行 Python | `go run ./examples/quickstart` | 创建实例，写入并运行 Python 文件，打印 `Hello from the sandbox!`，最后释放本次创建的实例。 |
| 查看已有模板的规格 | `go run ./examples/template-profiles` | 打印默认档的模板 ID 和各档的 CPU、内存、模板 ID 与构建状态。这是只读查询。 |

快速开始需要 `SANDBOX_TEAM_ID`。用 `SANDBOX_TEMPLATE_ID` 指定 Team 中已就绪且包含 Python 3 的 Linux 模板，省略时使用 `base`。已有该 Team 的 API Key 时，设置 `SANDBOX_API_KEY`。仅使用 RAM 凭据时，身份需要查询并读取该 Team 中唯一有效的 Key。按真实模板 ID 启动且省略规格时，可直接使用该 ID。示例默认访问杭州，其他地域设置 `SANDBOX_ENDPOINT`。[配置 Team API Key](../docs/configuration.md#配置-team-api-key)

查询模板规格时须设置 `SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID` 和要查询的真实模板 ID `SANDBOX_TEMPLATE_ID`，并配置 RAM 凭据。[各类模板的读取权限](../docs/template.md#ram-权限)

以下任务的 Go 调用代码可在使用指南和方法手册中查看。

- [查询 Team、逐页读取结果](../docs/team.md#查询云资源) · [查询模板](../docs/template.md#templatelist) · [查看 Team 配额](../docs/quota.md#quotagetinfo)
- [创建多规格模板、选择规格并创建实例](../docs/template.md#创建模板)
- [上传本地文件并读回内容](../docs/data.md#将本地二进制文件上传并读回) · [批量写入文件](../docs/files.md#fileswritefiles)
- [操作终端](../docs/pty.md#交互终端) · [监听目录变化](../docs/files.md#fileswatchdir)
- [创建和管理 Team API Key](../docs/api-key.md#apikey) · [从快照恢复文件](../docs/snapshot.md#从快照恢复文件)
