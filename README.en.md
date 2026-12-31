# Agent Sandbox Go SDK

[简体中文](README.md)

Create an Alibaba Cloud Agent Sandbox Express instance from a template, then run commands, work with files, or open a terminal inside it from Go.

Start with the [quickstart](#create-a-sandbox-from-a-template-and-run-python), or open the [Template guide](docs/template.md) or [Sandbox guide](docs/sandbox.md) for method parameters and examples. The linked SDK guides are in Chinese.

<a id="install"></a>

[Configure AccessKey, STS, or a Team API key (Chinese)](docs/configuration.md) · [Build a template and run a sandbox (Chinese)](docs/template-to-sandbox.md)

## Install from source

Use Go 1.25 or later. In the directory containing your project's `go.mod`, install the fixed `v0.0.1-preview.3` tag. For a new project, first run `go mod init example.com/sandbox-app`.

```bash
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@v0.0.1-preview.3
go list -m github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk
```

The second command should show module version `v0.0.1-preview.3`. Go also resolves the Alibaba Cloud `credentials-go` dependency. No separate install is needed.

<a id="install-the-current-source"></a>

[Connect through PrivateLink (Chinese)](docs/configuration.md#通过-privatelink-从-vpc-访问实例) · [Handle sandbox creation timeouts (Chinese)](docs/sandbox.md#创建超时或断连后查找实例) · [Configure a pre-stop hook (Chinese)](docs/template.md#配置销毁前的钩子) · [All guides (Chinese)](docs/README.md)

## Create a sandbox from a template and run Python

For a first run, follow the [credential setup guide (Chinese)](docs/configuration.md) to obtain a Team ID, configure credentials, and make a read-only check. Creating a template from an image with `Template.Create` requires RAM credentials; starting an instance from an existing template can use that Team’s API key directly.

Set `SANDBOX_TEAM_ID` to your Hangzhou team ID. Set `SANDBOX_TEMPLATE_ID` to the ID of a ready Linux template in that team that includes Python 3, or leave it unset to use `base`. You can also create your own template. [Create a template in Go (Chinese)](docs/template.md#templatecreate) · [Console instructions](https://help.aliyun.com/en/agent-sandbox/console-management-custom-templates)

If you have a Team API key, set `SANDBOX_API_KEY` to its value. You can also use a RAM identity with permission to find and read an active, unexpired key on the team. If your app already has an AccessKey pair, [create a credential and pass `Credential: cred` (Chinese)](docs/configuration.md#配置-ram-凭据) without setting credential environment variables.

The example uses Hangzhou by default. Set `SANDBOX_ENDPOINT` to the regional POP endpoint to change regions.

Run the example from your Go module.

```bash
go run github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/examples/quickstart
```

This excerpt creates the instance, writes and runs a Python file, and releases the instance when the function returns. [Complete program](examples/quickstart/main.go)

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

Output from a Hangzhou instance

```text
Hello from the sandbox!
```

## Upgrade from Preview.1

- Set `CreateSandboxRequest.IdempotencyKey` for each eligible `Sandbox.Create` call. Remove `Idempotency-Key` from client defaults and general request options. Without an idempotency key or on a gateway without idempotent deduplication enabled, repeated submissions can create multiple instances. [Creation timeouts and idempotent retries (Chinese)](docs/sandbox.md#创建超时或断连后查找实例)
- When querying metrics by sandbox ID, use a Team API key for the selected gateway. If you use `E2B_API_KEY`, set `E2B_API_URL` or `E2B_DOMAIN` to match that gateway. An existing sandbox handle can reuse credentials from creation or connection. [Instance metrics configuration (Chinese)](docs/client-options.md#实例指标)
- `CreateSandboxRequest`, `TemplateRuntimeConfig`, `TemplateRuntimeUpdateConfig`, `Resources`, and `APIError` have new fields. Use named fields in composite literals for these types.

## Documentation and contributing

[Browse all SDK guides](docs/README.md) · [Run the examples](examples/README.md)

| Task | Guide |
| --- | --- |
| Create a template, check its build, or choose CPU and memory | [Templates](docs/template.md) · [Multi-size templates](docs/template.md#用同一个模板启动不同规格的实例) |
| Start, reconnect to, pause, or release an instance | [Sandboxes](docs/sandbox.md) · [States](docs/sandbox.md#sandbox-状态) · [Snapshots](docs/snapshot.md) |
| Work inside an instance | [Commands](docs/commands.md) · [Files](docs/files.md) · [Interactive terminals](docs/pty.md) · [Git](docs/git.md) |
| Create or connect to an instance from a VPC | [PrivateLink access](docs/configuration.md#通过-privatelink-从-vpc-访问实例) |
| Handle a creation timeout or retry | [Find an instance after a timeout](docs/sandbox.md#创建超时或断连后查找实例) · [Retry on an idempotency-enabled gateway](docs/sandbox.md#使用幂等键安全重试创建) |
| Manage teams and API keys, or query quotas and metrics | [Team administration](docs/README.md#团队与管理) |
| Set up access or investigate a failed call | [Credentials and RAM permissions](docs/configuration.md) · [Client options](docs/client-options.md) · [Request IDs](docs/control.md#读取请求-id-和公共响应信息) |

[Report an issue](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues) · [Contributing](CONTRIBUTING.md)

The Agent Sandbox developer tools group on DingTalk uses group number `213605001586`. [Join the group](https://qr.dingtalk.com/action/joingroup?code=v1,k1,LSusypYdoGm4U0xoz1p1QSlgoBHeoi/kgpsl4uQ8qus=&_dt_no_comment=1&origin=1) · [Group QR code](docs/assets/dingtalk-group.jpg)

## License

This project is licensed under the [Apache License 2.0](LICENSE).
