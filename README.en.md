# Agent Sandbox Go SDK

Create Alibaba Cloud sandboxes, run commands, read or write files, and manage templates, teams, quotas and storage from Go. [中文](README.md)

Add the SDK to your Go module by resolving the `0.0.1` branch to a commit.

```sh
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@0.0.1
```

## Run Python in a sandbox

Use Go 1.25 or later, a region that supports Sandbox/2026-12-15, a ready template with Python installed, and a RAM identity with permission to create and release a sandbox.

From a checkout of the `0.0.1` branch, set `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID` and `SANDBOX_TEMPLATE_ID` to your regional endpoint, Team ID and actual template ID. Configure Alibaba Cloud's Go credential chain. [Configuration and permissions](docs/configuration.md)

```sh
go run ./examples/quickstart
```

The example creates a sandbox, writes a file that prints `Hello from the sandbox!`, runs Python and releases the instance.

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID:     teamID,
    TemplateID: sandbox.Ptr(templateID),
})
```

Both `client.Sandbox.Create` and `client.Sandbox.Connect` return a `*sandbox.Sandbox`. Access files, commands and terminals through `sb.Files`, `sb.Commands` and `sb.PTY`. [Runnable example](examples/quickstart/main.go) · [Control methods](docs/control.md) · [Working inside an instance](docs/data.md) · [Changes since preview](docs/versions.md)

The developer DingTalk group number is `213605001586`. [Join the group](https://qr.dingtalk.com/action/joingroup?code=v1,k1,LSusypYdoGm4U0xoz1p1QSlgoBHeoi/kgpsl4uQ8qus=&_dt_no_comment=1&origin=1) · [QR code](docs/assets/dingtalk-group.jpg)

Licensed under Apache-2.0. [Contribution guide](CONTRIBUTING.md) · [License](LICENSE)
