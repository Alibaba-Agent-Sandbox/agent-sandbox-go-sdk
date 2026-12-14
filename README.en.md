# Agent Sandbox Go SDK

Create Alibaba Cloud sandboxes, run commands, read or write files, and manage templates, teams, quotas and storage from Go. [中文](README.md)

The `0.0.1` candidate uses Alibaba Cloud Sandbox control API `2026-12-15`. Use the [preview on main](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/tree/main) in regions that return `InvalidVersion`.

Upgrading from preview? Check the [migration guide](docs/versions.md). Use RAM credentials to create or reconnect to a sandbox. Commands and files use the instance token from the connection response.

## Install the candidate from source

Add the SDK to your Go module by resolving the `0.0.1` branch to a commit.

```sh
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@0.0.1
```

Go also resolves the Alibaba Cloud `credentials-go` dependency. No separate install is needed.

## Create a sandbox from a template and run a command

Use Go 1.25 or later, a region that supports Sandbox/2026-12-15, a ready template with Python installed, and a RAM identity with permission to create and release a sandbox.

Set `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID` and `SANDBOX_TEMPLATE_ID` to the regional POP endpoint, team ID and template ID. The example uses Alibaba Cloud's default Go credential chain. If your app already has an AccessKey pair, [create a credential and pass `Credential: cred` (Chinese)](docs/configuration.md#配置-ram-凭据) without setting credential environment variables.

```sh
go run github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/examples/quickstart
```

The example creates a sandbox, writes a file that prints `Hello from the sandbox!`, runs Python and releases the instance.

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
    TeamID:     teamID,
    TemplateID: sandbox.Ptr(templateID),
    Timeout:    sandbox.Ptr(int32(180)),
})
if err != nil { return err }
```

Both `client.Sandbox.Create` and `client.Sandbox.Connect` return a `*sandbox.Sandbox`. Access files, commands and terminals through `sb.Files`, `sb.Commands` and `sb.PTY`. [Runnable example](examples/quickstart/main.go) · [Control methods](docs/control.md) · [Working inside an instance](docs/data.md) · [Changes since preview](docs/versions.md)

## Documentation and contributing

- [Build a template and start an instance](docs/template-to-sandbox.md) · [Templates](docs/template.md) · [Sandboxes](docs/sandbox.md) · [Snapshots](docs/snapshot.md) · [Volumes](docs/volume.md)
- [Teams](docs/team.md) · [API keys](docs/api-key.md) · [Quotas](docs/quota.md) · [Custom domains](docs/custom-domain.md) · [Resource groups](docs/resource-group.md)
- [Metrics](docs/metrics.md) · [Usage](docs/resource-usage.md) · [Client options](docs/client-options.md) · [Pagination](docs/pagination.md) · [Git](docs/git.md)
- [SDK user guide](docs/README.md) · [RAM credentials and permissions](docs/configuration.md)
- [Control methods and return values](docs/control.md) · [Migration by method](docs/versions.md)
- [Commands, files and terminals](docs/data.md) · [Instance states](docs/sandbox-states.md)
- [Report an issue](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues) · [Contributing](CONTRIBUTING.md)

The developer DingTalk group number is `213605001586`. [Join the group](https://qr.dingtalk.com/action/joingroup?code=v1,k1,LSusypYdoGm4U0xoz1p1QSlgoBHeoi/kgpsl4uQ8qus=&_dt_no_comment=1&origin=1) · [QR code](docs/assets/dingtalk-group.jpg)

## License

Licensed under [Apache-2.0](LICENSE).
