# Agent Sandbox Go SDK

Create an Alibaba Cloud Agent Sandbox instance, run commands, read or write files, and manage templates and Team resources from Go. [中文](README.md)

## Run Python in a sandbox

Use Go 1.25 or later. Set `SANDBOX_TEAM_ID` to the Team that owns the template and `SANDBOX_TEMPLATE_ID` to a template that Team can start. The example accepts the Team's API key in `SANDBOX_API_KEY` or resolves an existing key with Alibaba Cloud RAM credentials. The default example endpoint is Hangzhou. [Credentials and regions](docs/configuration.md)

```bash
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@main
```

From the repository checkout, run the example:

```bash
go run ./examples/quickstart
```

The example creates one instance, writes a short Python file, runs it, and releases the instance. Its output on the Hangzhou service was:

```text
Hello from the sandbox!
```

Both `client.Sandbox.Create` and `client.Sandbox.Connect` return a `*sandbox.Sandbox`. Use `sb.Files`, `sb.Commands` and `sb.PTY` directly. Each network operation takes a Go context. [Usage guide](docs/README.md) · [Runnable example](examples/quickstart/main.go) · [Control methods](docs/control.md) · [Working inside an instance](docs/data.md) · [Sandbox states](docs/sandbox-states.md)

Create several sizes of one template and select vCPUs and memory when launching an instance. [Multi-size templates](docs/template-profiles.md) · [Go example](examples/template-profiles/main.go)

The developer DingTalk group number is `213605001586`. [Join the group](https://qr.dingtalk.com/action/joingroup?code=v1,k1,LSusypYdoGm4U0xoz1p1QSlgoBHeoi/kgpsl4uQ8qus=&_dt_no_comment=1&origin=1) · [QR code](docs/assets/dingtalk-group.jpg)

Licensed under Apache-2.0. [Contribution guide](CONTRIBUTING.md) · [License](LICENSE)
