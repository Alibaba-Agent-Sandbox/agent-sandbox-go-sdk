# Agent Sandbox Go SDK

[English](README.en.md)

用 Go 从模板创建阿里云 Agent Sandbox 极速版实例，在沙箱中运行命令、读写文件或使用终端。

<a id="安装"></a>

## 从源码安装

需要 Go 1.25 或更高版本。在项目的 `go.mod` 所在目录安装 SDK。

```bash
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@main
```

## 从模板创建沙箱并运行 Python

将杭州 Team 的 ID 设为 `SANDBOX_TEAM_ID`。将该 Team 已就绪且带有 Python 3 的 Linux 模板 ID 设为 `SANDBOX_TEMPLATE_ID`，省略时示例使用 `base`。也可以先创建自己的模板。[用 Go 创建模板](docs/control.md#templatecreate) · [控制台创建模板](https://help.aliyun.com/zh/agent-sandbox/console-management-custom-templates)

已有 Team API Key 时，将其设为 `SANDBOX_API_KEY`。也可以配置有权查询并读取该 Team 唯一有效 Key 的 RAM 身份。示例默认访问杭州，其他地域用 `SANDBOX_ENDPOINT` 指定端点。[凭据配置](docs/configuration.md#配置-team-api-key)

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

需要为一次操作调整代理、超时、重试、诊断或端点时，可从同一个客户端派生独立配置。[客户端默认值和单次覆盖](docs/client-options.md#设置客户端默认值和单次覆盖)

## 文档与贡献

- [SDK 使用指南](docs/README.md)
- [方法、参数与实际返回](docs/control.md)
- [配置凭据和 RAM 权限](docs/configuration.md)
- [创建多规格模板并选择实例的 CPU 和内存](docs/template-profiles.md)
- [命令、文件与终端](docs/data.md)
- [判断实例是否已终止或可以执行命令](docs/sandbox-states.md)
- [可运行示例](examples/README.md)
- [提交问题](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues) · [贡献指南](CONTRIBUTING.md)

钉钉「Agent Sandbox 开发者工具交流群」群号为 `213605001586`。[加入开发者群](https://qr.dingtalk.com/action/joingroup?code=v1,k1,LSusypYdoGm4U0xoz1p1QSlgoBHeoi/kgpsl4uQ8qus=&_dt_no_comment=1&origin=1) · [入群二维码](docs/assets/dingtalk-group.jpg)

## 许可证

本项目采用 [Apache License 2.0](LICENSE)。
