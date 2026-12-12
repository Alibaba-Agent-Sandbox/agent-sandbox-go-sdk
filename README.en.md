# Agent Sandbox Go SDK

[简体中文](README.md)

Create an Alibaba Cloud Agent Sandbox Express instance from a template, then run commands, work with files, or open a terminal inside it from Go.

<a id="install"></a>

## Install from source

Use Go 1.25 or later. In the directory containing your project's `go.mod`, install the SDK.

```bash
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@main
```

## Create a sandbox from a template and run Python

Set `SANDBOX_TEAM_ID` to your Hangzhou team ID. Set `SANDBOX_TEMPLATE_ID` to the ID of a ready Linux template in that team that includes Python 3, or leave it unset to use `base`. You can also create your own template. [Create a template in Go (Chinese)](docs/control.md#templatecreate) · [Console instructions](https://help.aliyun.com/en/agent-sandbox/console-management-custom-templates)

If you have a Team API key, set `SANDBOX_API_KEY` to its value. You can also use a RAM identity with permission to find and retrieve the team's single active, unexpired key. The example uses Hangzhou by default. Set `SANDBOX_ENDPOINT` to use another region. [Credential setup (Chinese)](docs/configuration.md#配置-team-api-key)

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

Set defaults for the whole client or override timeouts, proxies, diagnostics, credentials and retry limits for a single call. [Client configuration guide (Chinese)](docs/client-options.md#设置客户端默认值和单次覆盖)

## Documentation and contributing

- [SDK user guide (Chinese)](docs/README.md)
- [Methods, parameters, and actual results (Chinese)](docs/control.md)
- [Credentials and RAM permissions (Chinese)](docs/configuration.md)
- [Create a multi-size template and choose CPU and memory (Chinese)](docs/template-profiles.md)
- [Commands, files, and terminals (Chinese)](docs/data.md)
- [Check whether a sandbox has stopped or can run commands (Chinese)](docs/sandbox-states.md)
- [Runnable examples (Chinese)](examples/README.md)
- [Report an issue](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues) · [Contributing guide](CONTRIBUTING.md)

The Agent Sandbox developer tools group on DingTalk uses group number `213605001586`. [Join the group](https://qr.dingtalk.com/action/joingroup?code=v1,k1,LSusypYdoGm4U0xoz1p1QSlgoBHeoi/kgpsl4uQ8qus=&_dt_no_comment=1&origin=1) · [Group QR code](docs/assets/dingtalk-group.jpg)

## License

This project is licensed under the [Apache License 2.0](LICENSE).
