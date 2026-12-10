# Agent Sandbox Go SDK

使用 Go 在阿里云 Agent Sandbox 极速版创建实例、执行命令、读写文件，也可以管理模板、Team、配额和存储资源。[English](README.en.md)

## 在沙箱运行 Python

准备 Go 1.25 或更高版本、地域端点、Team ID 和该 Team 可用的模板 ID。将已有 Team API Key 放入环境变量 `SANDBOX_API_KEY`。使用 RAM 凭据查找已有 Key 的配置见[认证指南](docs/configuration.md)。

```bash
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@main
```

下面是一个返回 `error` 的 Go 函数片段。包导入为 `sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"`，`ctx` 为调用方的 `context.Context`。

```go
teamID := os.Getenv("SANDBOX_TEAM_ID")
client, err := sandbox.NewClient(sandbox.Config{
    Endpoint:     "sandbox.cn-hangzhou.aliyuncs.com",
    APIKey:       os.Getenv("SANDBOX_API_KEY"),
    APIKeyTeamID: teamID,
})
if err != nil { return err }

sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID: teamID, TemplateID: sandbox.Ptr(os.Getenv("SANDBOX_TEMPLATE_ID")),
})
if err != nil { return err }
defer func() {
    cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()
    if _, err := sb.Kill(cleanup); err != nil { log.Printf("release %s: %v", sb.SandboxID, err) }
}()

_, err = sb.Files.Write(ctx, "/tmp/hello.py", "print('Hello from the sandbox!')\n", nil)
if err != nil { return err }
result, err := sb.Commands.Run(ctx, "python3 /tmp/hello.py", nil)
if err != nil { return err }
fmt.Print(result.Stdout)
return nil
```

杭州实例的实际输出：

```text
Hello from the sandbox!
```

可直接在本仓库运行 `go run ./examples/quickstart`。这个示例会释放自己创建的实例，并将释放错误返回给调用方。[完整示例](examples/quickstart/main.go)

| 任务 | 用法 |
| --- | --- |
| 上手 SDK、运行示例 | [使用指南](docs/README.md) |
| 配置地域、Team API Key、RAM 权限或超时 | [客户端配置](docs/configuration.md) |
| 创建模板、管理沙箱、配额、Key、卷与快照 | [参数和返回值](docs/control.md) |
| 创建多规格模板并按 CPU、内存启动实例 | [多规格模板](docs/template-profiles.md) |
| 执行命令、操作文件、使用终端和业务端口 | [实例内操作](docs/data.md) |
| 判断实例是否已终止或可以执行命令 | [Sandbox 状态](docs/sandbox-states.md) |

## 交流与贡献

钉钉群「Agent Sandbox 开发者工具交流群」的群号为 `213605001586`。[加入开发者群](https://qr.dingtalk.com/action/joingroup?code=v1,k1,LSusypYdoGm4U0xoz1p1QSlgoBHeoi/kgpsl4uQ8qus=&_dt_no_comment=1&origin=1) · [入群二维码](docs/assets/dingtalk-group.jpg)

项目使用 Apache License 2.0。[贡献指南](CONTRIBUTING.md) · [许可证](LICENSE)
