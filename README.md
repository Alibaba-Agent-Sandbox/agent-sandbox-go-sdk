# Agent Sandbox Go SDK

使用 Go 在阿里云 Agent Sandbox 中创建实例、运行命令、读写文件，也可以管理模板、Team、配额和存储资源。[English](README.en.md)

`0.0.1` 候选版使用阿里云 Sandbox `2026-12-15` 控制 API。在返回 `InvalidVersion` 的地域可使用 [preview](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/tree/main)。

已使用 preview 的应用，先看[迁移清单](docs/versions.md)。实例创建和重连使用 RAM 凭据。实例内的命令和文件请求使用连接回执中的实例令牌。

## 从候选源码安装

在已有 Go 模块中按 `0.0.1` 分支安装，Go 会将所选提交记录在 `go.mod`。

```sh
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@0.0.1
```

Go 会一并下载阿里云凭据库 `credentials-go`，无需单独安装。

## 从模板创建 Sandbox 并运行命令

需要 Go 1.25 或更高版本、支持 Sandbox/2026-12-15 的地域、一份已就绪且安装 Python 的模板，以及具有实例创建和释放权限的 RAM 身份。

将 `SANDBOX_ENDPOINT`、`SANDBOX_TEAM_ID` 和 `SANDBOX_TEMPLATE_ID` 分别设为地域 POP 地址、Team ID 和真实模板 ID。示例使用阿里云 Go 默认凭据链。如已在应用中取得 AK/SK，可[构造凭据并传入 `Credential: cred`](docs/configuration.md#配置-ram-凭据)，无需设置凭据环境变量。

```sh
go run github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/examples/quickstart
```

示例用以下请求创建实例，在实例内写入并运行一个打印 `Hello from the sandbox!` 的 Python 文件，退出时释放实例。

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID:     teamID,
    TemplateID: sandbox.Ptr(templateID),
    Timeout:    sandbox.Ptr(int32(180)),
})
if err != nil { return err }
```

`client.Sandbox.Create` 和 `client.Sandbox.Connect` 均返回 `*sandbox.Sandbox`。使用 `sb.Commands`、`sb.Files` 或 `sb.PTY` 操作实例。[完整示例](examples/quickstart/main.go) · [控制方法及参数](docs/control.md) · [实例内操作](docs/data.md) · [从 preview 升级](docs/versions.md)

## 文档与贡献

- [从镜像创建模板并启动实例](docs/template-to-sandbox.md) · [模板](docs/template.md) · [沙箱](docs/sandbox.md) · [快照](docs/snapshot.md) · [存储卷](docs/volume.md)
- [团队](docs/team.md) · [API Key](docs/api-key.md) · [配额](docs/quota.md) · [自定义域名](docs/custom-domain.md) · [资源组](docs/resource-group.md)
- [监控指标](docs/metrics.md) · [资源用量](docs/resource-usage.md) · [客户端选项](docs/client-options.md) · [分页](docs/pagination.md) · [Git](docs/git.md)
- [SDK 使用指南](docs/README.md) · [RAM 凭据与权限](docs/configuration.md)
- [控制方法、参数与返回值](docs/control.md) · [逐方法迁移](docs/versions.md)
- [命令、文件和终端](docs/data.md) · [判断实例状态](docs/sandbox-states.md)
- [反馈问题](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues) · [贡献指南](CONTRIBUTING.md)

钉钉群「Agent Sandbox 开发者工具交流群」的群号为 `213605001586`。[加入开发者群](https://qr.dingtalk.com/action/joingroup?code=v1,k1,LSusypYdoGm4U0xoz1p1QSlgoBHeoi/kgpsl4uQ8qus=&_dt_no_comment=1&origin=1) · [入群二维码](docs/assets/dingtalk-group.jpg)

## 许可证

项目使用 [Apache License 2.0](LICENSE)。
