# Agent Sandbox Go SDK

使用 Go 在阿里云 Agent Sandbox 中创建实例、运行命令、读写文件，也可以管理模板、Team、配额和存储资源。[English](README.en.md)

在已有 Go 模块中按 `0.0.1` 分支安装，Go 会将所选提交记录在 `go.mod`。

```sh
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@0.0.1
```

## 在沙箱运行 Python

需要 Go 1.25 或更高版本、支持 Sandbox/2026-12-15 的地域、一份已就绪且安装 Python 的模板，以及具有实例创建和释放权限的 RAM 身份。

从仓库的 `0.0.1` 分支运行示例。将 `SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID` 和 `SANDBOX_TEMPLATE_ID` 设为地域端点、Team ID 和真实模板 ID，并配置阿里云 Go 默认凭据链。[客户端配置与权限](docs/configuration.md)

```sh
go run ./examples/quickstart
```

示例用以下请求创建实例，在实例内写入并运行一个打印 `Hello from the sandbox!` 的 Python 文件，退出时释放实例。

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID:     teamID,
    TemplateID: sandbox.Ptr(templateID),
})
```

`client.Sandbox.Create` 和 `client.Sandbox.Connect` 均返回 `*sandbox.Sandbox`。使用 `sb.Commands`、`sb.Files` 或 `sb.PTY` 操作实例。[完整示例](examples/quickstart/main.go) · [控制方法及参数](docs/control.md) · [实例内操作](docs/data.md) · [从 preview 升级](docs/versions.md)

钉钉群「Agent Sandbox 开发者工具交流群」的群号为 `213605001586`。[加入开发者群](https://qr.dingtalk.com/action/joingroup?code=v1,k1,LSusypYdoGm4U0xoz1p1QSlgoBHeoi/kgpsl4uQ8qus=&_dt_no_comment=1&origin=1) · [入群二维码](docs/assets/dingtalk-group.jpg)

项目使用 Apache License 2.0。[贡献指南](CONTRIBUTING.md) · [许可证](LICENSE)
