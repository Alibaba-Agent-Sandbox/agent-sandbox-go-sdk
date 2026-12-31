# Agent Sandbox Go SDK

[English](README.en.md)

用 Go 从模板创建阿里云 Agent Sandbox 极速版实例，在沙箱中运行命令、读写文件或使用终端。

[快速开始](#从模板创建沙箱并运行-python) · [模板方法](docs/template.md) · [沙箱方法](docs/sandbox.md) · [全部使用指南](docs/README.md)

<a id="安装"></a>

[配置 AK/SK、STS 或 API Key](docs/configuration.md) · [从镜像创建模板并启动沙箱](docs/template-to-sandbox.md)

## 从源码安装

需要 Go 1.25 或更高版本。在项目的 `go.mod` 所在目录安装固定标签 `v0.0.1-preview.3`。新项目可先运行 `go mod init example.com/sandbox-app`。

```bash
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@v0.0.1-preview.3
go list -m github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk
```

第二条命令应显示模块版本 `v0.0.1-preview.3`。Go 会一并下载阿里云凭据库 `credentials-go`，无需单独安装。

<a id="安装当前源码"></a>

[接入 PrivateLink 私网](docs/configuration.md#通过-privatelink-从-vpc-访问实例) · [处理创建超时](docs/sandbox.md#创建超时或断连后查找实例) · [配置销毁前的钩子](docs/template.md#配置销毁前的钩子) · [全部使用指南](docs/README.md)

## 从模板创建沙箱并运行 Python

首次使用，先按[凭据配置指南](docs/configuration.md)取得 Team ID、配置凭据并执行只读检查，再运行下方示例。用 `Template.Create` 从镜像创建模板需要 RAM 凭据；用已有模板启动实例可以直接使用该 Team 的 API Key。

将杭州 Team 的 ID 设为 `SANDBOX_TEAM_ID`。将该 Team 已就绪且带有 Python 3 的 Linux 模板 ID 设为 `SANDBOX_TEMPLATE_ID`，省略时示例使用 `base`。也可以先创建自己的模板。[用 Go 创建模板](docs/template.md#templatecreate) · [控制台创建模板](https://help.aliyun.com/zh/agent-sandbox/console-management-custom-templates)

已有 Team API Key 时，将其设为 `SANDBOX_API_KEY`。也可以配置有权查询并读取该 Team 有效 Key 的 RAM 身份。如已在应用中取得 AK/SK，可[构造凭据并传入 `Credential: cred`](docs/configuration.md#配置-ram-凭据)，无需设置凭据环境变量。

示例默认访问杭州，其他地域用 `SANDBOX_ENDPOINT` 指定地域 POP 地址。

安装后可直接运行完整示例。

```bash
go run github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/examples/quickstart
```

下面是示例中创建实例、写入并运行 Python 文件、释放实例的代码。[完整程序](examples/quickstart/main.go)

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
	TeamID: teamID, TemplateID: &template, Timeout: sandbox.Ptr(int32(180)),
})
if err != nil {
	return err
}
defer func() {
	cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, e := sb.Kill(cleanup); e != nil {
		err = errors.Join(err, fmt.Errorf("release sandbox %s: %w", sb.SandboxID, e))
	}
}()
_, err = sb.Files.Write(ctx, "/tmp/hello.py", strings.NewReader("print('Hello from the sandbox!')\n"), nil)
if err != nil {
	return err
}
command, err := sb.Commands.Run(ctx, "python3 /tmp/hello.py", nil)
if err != nil {
	return err
}
fmt.Print(command.Stdout)
```

杭州实例的实际输出

```text
Hello from the sandbox!
```

## 从 Preview.1 升级

- 在调用 `Sandbox.Create` 时，通过 `CreateSandboxRequest.IdempotencyKey` 提供单次请求的键。删除客户端或通用请求选项中的 `Idempotency-Key`。未携带幂等键或网关未启用幂等去重时，重复提交可能创建多个实例。[创建超时与幂等重试](docs/sandbox.md#创建超时或断连后查找实例)
- 按实例 ID 查询指标时，请使用所选网关的 Key。沿用环境中的 `E2B_API_KEY` 时，`E2B_API_URL` 或 `E2B_DOMAIN` 必须匹配所选网关。已有实例句柄可沿用创建或连接时的凭据。[实例指标配置](docs/client-options.md#实例指标)
- 新字段加入了 `CreateSandboxRequest`、`TemplateRuntimeConfig`、`TemplateRuntimeUpdateConfig`、`Resources` 和 `APIError`。这些类型的结构体字面量请使用字段名。

## 文档与贡献

[按任务查找全部指南](docs/README.md) · [运行完整示例](examples/README.md)

| 想做什么 | 使用指南 |
| --- | --- |
| 创建模板、查看构建状态、选择 CPU 和内存 | [模板](docs/template.md) · [多规格模板](docs/template.md#用同一个模板启动不同规格的实例) |
| 启动实例、重连、暂停、释放或从快照恢复 | [沙箱](docs/sandbox.md) · [实例状态](docs/sandbox.md#sandbox-状态) · [快照](docs/snapshot.md) |
| 在实例内运行程序、读写文件和使用版本控制 | [命令](docs/commands.md) · [文件](docs/files.md) · [交互终端](docs/pty.md) · [Git](docs/git.md) |
| 从 VPC 创建或连接实例 | [PrivateLink 接入](docs/configuration.md#通过-privatelink-从-vpc-访问实例) |
| 处理创建超时或重试 | [查找已创建的实例](docs/sandbox.md#创建超时或断连后查找实例) · [已开启幂等的网关](docs/sandbox.md#使用幂等键安全重试创建) |
| 管理团队和 API Key、查看配额和监控数据 | [团队与管理](docs/README.md#团队与管理) |
| 配置访问权限、调整请求选项或排查失败 | [凭据与 RAM 权限](docs/configuration.md) · [客户端选项](docs/client-options.md) · [查询请求 ID](docs/control.md#读取请求-id-和公共响应信息) |

[提交问题](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues) · [贡献指南](CONTRIBUTING.md)

钉钉「Agent Sandbox 开发者工具交流群」群号为 `213605001586`。[加入开发者群](https://qr.dingtalk.com/action/joingroup?code=v1,k1,LSusypYdoGm4U0xoz1p1QSlgoBHeoi/kgpsl4uQ8qus=&_dt_no_comment=1&origin=1) · [入群二维码](docs/assets/dingtalk-group.jpg)

## 许可证

本项目采用 [Apache License 2.0](LICENSE)。
