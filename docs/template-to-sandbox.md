# 从镜像创建模板并启动沙箱

用 Go 在沙箱里运行 Python，计算 10、20 和 12 的总和。已有就绪模板时，直接用[示例一](#用已有模板启动沙箱)。需要从自己的镜像创建模板时，使用[示例二](#从镜像创建临时模板并启动沙箱)。两段程序各自完整，包含释放所创建实例的步骤。运行会消耗云资源。

## 安装并选择运行方式

使用 Go 1.25 或更新版本。在新目录中创建模块并固定使用已发布的 Preview 标签；已有模块只执行 `go get`。

```bash
mkdir sandbox-demo
cd sandbox-demo
go mod init example.com/sandbox-demo
go get github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk@v0.0.1-preview
```

下面两段程序都可单独保存为一个 `.go` 文件执行。一个目录中有多个 `main` 时，按文中用 `go run existing.go` 或 `go run demo.go` 选择单个文件，不要用 `go run .`。也可从[示例目录](../examples/README.md)直接运行同一程序。

## 选择地域、Team 和凭据

在 [Agent Sandbox 控制台](https://console.aliyun.com/sandbox)选择极速版、地域和 Team，复制 **Team ID**。也可[用 SDK 查询 Team](team.md#查询云资源)。以下示例使用 Bash，环境变量由示例程序读取。换地域时请同时更换端点、Team 和模板。

```bash
export SANDBOX_ENDPOINT=sandbox.cn-hangzhou.aliyuncs.com
export SANDBOX_TEAM_ID='替换为目标 Team ID'
```

| 已有条件 | 配置方式 | 适用任务 |
| --- | --- | --- |
| 有该 Team 的 API Key | 使用创建时保存或管理员分发的 Key 明文，通过密钥管理工具注入 `SANDBOX_API_KEY`。掩码不能用于调用 | 用真实模板 ID 启动、执行、释放。示例一显式使用这把 Key，不会用 RAM 查询 Key |
| RAM 用户或角色有模板创建、读取、删除权限，并可读取已有 Key | 让 SDK 读取默认凭据链，保持 `SANDBOX_API_KEY` 未设置。Team 必须恰好有一把有效且可读取明文的 Key | 示范创建模板、查询构建、启动和清理的示例二 |
| 有模板管理权限，另有指定 Team Key | 同时配置 RAM 凭据和 `SANDBOX_API_KEY` | 示例二用 RAM 管模板，用指定的 Key 启动实例，无需读取其他 Key |

使用 RAM 时，可通过运行平台绑定角色，或设置 `ALIBABA_CLOUD_ACCESS_KEY_ID` 和 `ALIBABA_CLOUD_ACCESS_KEY_SECRET`；STS 还需同一组的 `ALIBABA_CLOUD_SECURITY_TOKEN`。已有 Team Key 可通过 `SANDBOX_API_KEY` 交给示例。完整的安全输入命令、显式客户端和只读验证在[凭据配置指南](configuration.md#先选择凭据)，先任选一种完成。

`SANDBOX_*` 是本例读取的环境变量，SDK 不自动读取 `.env`。两个程序都不会创建或重置 Key。请勿把密钥写入代码、镜像或发送进沙箱。

| 地址 | 在示例中如何填写 |
| --- | --- |
| POP 管理地址 | `Endpoint` 填主机名，或用 `APIURL` 填完整地址，如 `https://sandbox.cn-hangzhou.aliyuncs.com`。任选一个。示例使用 `Endpoint` 传入主机名 |
| 实例网关 | 标准地域自动选用同地域网关。杭州对应 `https://api.cn-hangzhou.e2b.fc.aliyuncs.com`。已配置可信自定义网关时才需指定 `SandboxEndpoint` |
| 实例内命令和文件 | 由创建或重连返回的实例路由和 envd 令牌访问。保留 `SandboxURL` 为空即可。业务端口的流量令牌另行使用 |

示例中的 `RequestTimeout` 为 20 秒，控制单次请求的等待时间。创建时的 `Timeout` 为 120 秒，控制实例的运行期限。需要改代理、超时或单次调用地址时，请看[客户端选项](client-options.md)。

## 用已有模板启动沙箱

在所选 Team 的沙箱模板页复制一个状态为就绪、装有 Python 3 的 Linux 模板 ID。按上文设置 `SANDBOX_API_KEY`。程序使用真实 ID 启动实例，写入一个远端脚本并运行，结束时只释放新实例，保留原模板。

```bash
export SANDBOX_TEMPLATE_ID='替换为就绪模板的 ID'
```

将以下代码保存为 `existing.go`，运行 `go run existing.go`。

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func run(ctx context.Context) (err error) {
	team := os.Getenv("SANDBOX_TEAM_ID")
	template := os.Getenv("SANDBOX_TEMPLATE_ID")
	key := os.Getenv("SANDBOX_API_KEY")
	if team == "" || template == "" || key == "" || os.Getenv("SANDBOX_ENDPOINT") == "" {
		return errors.New("set SANDBOX_TEAM_ID, SANDBOX_TEMPLATE_ID, SANDBOX_API_KEY and SANDBOX_ENDPOINT")
	}
	client, err := sandbox.NewClient(sandbox.Config{
		Endpoint: os.Getenv("SANDBOX_ENDPOINT"),
		APIKey: key, APIKeyTeamID: team, RequestTimeout: sandbox.Ptr(20 * time.Second),
	})
	if err != nil {
		return err
	}
	sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
		TeamID: team, TemplateID: &template, Timeout: sandbox.Ptr(int32(120)),
		Secure: sandbox.Ptr(true), Network: &sandbox.SandboxNetworkCreate{AllowPublicTraffic: sandbox.Ptr(false)},
	})
	if err != nil {
		var ce *sandbox.ContractError
		if errors.As(err, &ce) && ce.SandboxID != "" {
			fmt.Println("Check instance", ce.SandboxID, "request", ce.RequestID)
		}
		return err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, e := sb.Kill(cleanup)
		err = errors.Join(err, e)
	}()
	fmt.Println("Sandbox", sb.SandboxID, "request", sb.Result.ResponseMetadata.RequestID)
	_, err = sb.Files.Write(ctx, "/tmp/total.py", "print(sum([10, 20, 12]))\n", nil)
	if err != nil {
		return err
	}
	result, err := sb.Commands.Run(ctx, "python3 /tmp/total.py", nil)
	if err != nil {
		return err
	}
	fmt.Print(result.Stdout)
	return nil
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

杭州实例实际输出，已替换标识符。

```text
Sandbox <sandbox-id> request <request-id>
42
```

## 从镜像创建临时模板并启动沙箱

准备一个该地域可拉取、含 Python 3、符合极速版要求的 Linux AMD64 镜像。填写镜像仓库提供的完整地址和版本。下面用的是平台可以直接拉取的镜像。私有仓库的登录信息、ACR 实例及网络配置见[模板构建参数](template.md#templatecreate)。没有镜像时，可[在控制台使用公共镜像创建模板](https://help.aliyun.com/zh/agent-sandbox/console-management-custom-templates)，然后按示例一运行。

### 使用私有镜像

镜像凭据由镜像仓库提供，不是 Team API Key。下面是在完整程序的 `Template.Create` 请求中替换 `BuildConfig` 的例子，用户名和密码来自运行程序的安全配置。

```go
buildConfig := sandbox.TemplateBuildConfig{
    Image: os.Getenv("SANDBOX_TEMPLATE_IMAGE"),
    RegistryConfig: &sandbox.CreateTemplateRegistryConfig{
        AuthConfig: &sandbox.CreateTemplateRegistryAuthConfig{
            UserName: sandbox.Ptr(os.Getenv("REGISTRY_USERNAME")),
            Password: sandbox.Ptr(os.Getenv("REGISTRY_PASSWORD")),
        },
    },
}
```

把 `buildConfig` 作为 `CreateTemplateRequest.BuildConfig`。按仓库实际类型填写所需的 `RegistryType`、`ACRInstanceID` 或构建 VPC 配置；字段定义见[Template.Create](template.md#templatecreate)。本机 `docker pull` 成功不能证明云端构建器可以访问该镜像。创建回执返回模板 ID 只说明请求已受理，还要查询 `Template.GetInfo` 等待 `ready`。`error` 时读取 `Template.Status.Reason` 或控制台构建日志，按服务返回的具体拉取、复制或注入失败原因处理。

### 授予程序使用的 RAM 身份所需权限

| 本例的操作 | RAM Action | 资源范围 |
| --- | --- | --- |
| 创建一个普通模板 | `sandbox:CreateTemplate` | `*` |
| 轮询该模板的构建状态 | `sandbox:GetTemplate` | `*` |
| 按真实 ID 删除本例新建的模板 | `sandbox:GetTemplate`、`sandbox:DeleteTemplate` | `*` |
| 未显式提供 Team Key 时查找、读取已有 Key | `sandbox:ListApiKeys`、`sandbox:DescribeApiKey` | `*` |

请管理员在 RAM 控制台的权限策略页面创建自定义策略，选用脚本编辑并粘贴下方 JSON。若已提供指定的 Team Key，删除第二条 Statement，保留前三个模板操作。表中的资源范围来自[服务授权定义](https://api.aliyun.com/product/Sandbox)。查询列表获取 Team ID 或使用多规格模板时，还需[相应的读取权限](configuration.md)。

```json
{
  "Version": "1",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["sandbox:CreateTemplate", "sandbox:GetTemplate", "sandbox:DeleteTemplate"],
      "Resource": "*"
    },
    {
      "Effect": "Allow",
      "Action": ["sandbox:ListApiKeys", "sandbox:DescribeApiKey"],
      "Resource": "*"
    }
  ]
}
```

在身份管理中选择程序实际使用的 RAM 用户或[角色](https://help.aliyun.com/zh/ram/user-guide/grant-permissions-to-a-ram-role)，单击“新增授权”，选中上述自定义策略并确认。STS 场景要授权给签发该会话的角色。使用显式 Key 时，确认它属于同一个 Team 且允许实例操作。

### 运行完整程序

在源码仓库根目录运行[示例文件](../examples/template-to-sandbox/main.go)。仅安装了 SDK 时，把下方完整程序保存为 `demo.go`，运行 `go run demo.go`。

```bash
export SANDBOX_TEMPLATE_IMAGE='替换为可拉取的镜像地址和版本'
go run ./examples/template-to-sandbox
```

程序只传镜像，不同时指定 CPU 和内存，因此只创建一个普通模板。拿到模板 ID 后，每 3 秒读取一次状态，最多等约 10 分钟。只有读到 `ready` 才启动实例。停止等待只表示程序已到期限。示例退出时会尝试先释放新实例，再删除新模板。要复用模板，请保留它的 ID，移除示例中的模板删除步骤，只在不再使用时删除。

```go
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"time"

	sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func run(ctx context.Context) (err error) {
	team, image := os.Getenv("SANDBOX_TEAM_ID"), os.Getenv("SANDBOX_TEMPLATE_IMAGE")
	if team == "" || image == "" {
		return errors.New("set SANDBOX_TEAM_ID and SANDBOX_TEMPLATE_IMAGE")
	}
	cfg := sandbox.Config{Endpoint: os.Getenv("SANDBOX_ENDPOINT"), RequestTimeout: sandbox.Ptr(20 * time.Second)}
	if cfg.Endpoint == "" {
		cfg.Endpoint = "sandbox.cn-hangzhou.aliyuncs.com"
	}
	if key := os.Getenv("SANDBOX_API_KEY"); key != "" {
		cfg.APIKey, cfg.APIKeyTeamID = key, team
	}
	client, err := sandbox.NewClient(cfg)
	if err != nil {
		return err
	}
	name := "demo-" + rand.Text()[:12]
	fmt.Println("Creating", name)
	created, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
		TeamID: &team, Name: name, BuildConfig: sandbox.TemplateBuildConfig{Image: image},
	})
	if err != nil {
		return err
	}
	id := created.Template.TemplateID
	fmt.Println("Template", id, "request", created.ResponseMetadata.RequestID)
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, e := client.Template.Delete(cleanup, sandbox.DeleteTemplateRequest{
			TeamID: team, TemplateID: id,
		})
		err = errors.Join(err, e)
	}()

	build, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	for {
		info, err := client.Template.GetInfo(build, sandbox.GetTemplateRequest{TeamID: team, TemplateID: id})
		if err != nil {
			return err
		}
		status := info.Template.Status
		if status != nil && status.State != nil {
			if *status.State == "ready" {
				break
			}
			if *status.State == "error" || *status.State == "updateFailed" {
				return fmt.Errorf("template %s build failed", id)
			}
		}
		select {
		case <-build.Done():
			return build.Err()
		case <-time.After(3 * time.Second):
		}
	}
	sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
		TeamID: team, TemplateID: &id, Timeout: sandbox.Ptr(int32(120)), Secure: sandbox.Ptr(true),
		Network: &sandbox.SandboxNetworkCreate{AllowPublicTraffic: sandbox.Ptr(false)},
	})
	if err != nil {
		var ce *sandbox.ContractError
		if errors.As(err, &ce) && ce.SandboxID != "" {
			fmt.Println("Check instance", ce.SandboxID, "request", ce.RequestID)
		}
		return err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, e := sb.Kill(cleanup)
		err = errors.Join(err, e)
	}()
	fmt.Println("Sandbox", sb.SandboxID, "request", sb.Result.ResponseMetadata.RequestID)
	result, err := sb.Commands.Run(ctx, "python3 -c 'print(sum([10, 20, 12]))'", nil)
	if err != nil {
		return err
	}
	fmt.Print(result.Stdout)
	return nil
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

杭州实例实际输出，已替换随机名称和标识符。

```text
Creating <template-name>
Template <template-id> request <create-template-request-id>
Sandbox <sandbox-id> request <create-sandbox-request-id>
42
```

## 选择 CPU 和内存并核对实例

示例二省略规格，只创建一个普通模板。需要以后用同一模板启动多个规格时，在创建模板的请求中加入 `RuntimeConfig`。例如：

```go
created, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: &team, Name: name,
    BuildConfig: sandbox.TemplateBuildConfig{Image: image},
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{
        CPU: sandbox.Ptr(float64(2)), MemorySize: sandbox.Ptr(int32(4096)),
    }),
})
if err != nil { return err }
```

创建前保持 `AGENT_SANDBOX_TEMPLATE_PROFILES` 未设置时，2 核/4096 MB 是默认档，额外包含 4 核/8192 MB、8 核/16384 MB；相同规格会去重。创建和选档还需要 `sandbox:ListTemplates`，删除这些档位仍按一个公开模板操作。[完整权限和配置规则](template.md#用同一个模板启动不同规格的实例)

| 想启动的规格 | 本例模板的默认规格清单 |
| --- | --- |
| 2 核 / 4096 MB | 已包含，默认档 |
| 4 核 / 8192 MB | 已包含 |
| 8 核 / 16384 MB | 已包含 |
| 1 核 / 2048 MB | 未包含；只有创建模板时将其设为默认档，或在自定义清单中加入后才可选择 |

如只需要本次明确列出的额外规格，可在创建模板前设置：

```bash
export AGENT_SANDBOX_TEMPLATE_PROFILES='[{"cpu":4,"memory_size":8192},{"cpu":8,"memory_size":16384}]'
```

该变量替换内置附加档，保留创建请求的默认档，只影响之后新建的模板。设为 `[]` 时只创建默认档。对已经存在的模板设置变量不会增加规格，SDK 查询云上已有各档后才作选择。

启动前核对目标档是否就绪。用 `Template.GetInfo` 的 `Template.Profiles` 查看每个档的真实 ID、CPU、内存和状态；各档独立构建，不要把默认档的 `ready` 当成目标档已就绪。所需档位未返回或构建失败时，先按该档的回执核对。现有的只读[规格查询示例](../examples/template-profiles/main.go)会逐档打印这些信息。

以下函数在**已有且目标档已就绪**的多规格模板上启动 4 核/8192 MB 实例，然后独立调用 `GetInfo` 检查实际分配。它可放进自己的 Go 程序，传入已配置客户端、同一 Team ID 和模板 ID 后调用。把 `cpu`、`memory` 改为上表其他已存在的组合即可复用；函数会释放自己创建的实例，不删除模板。

```go
package app

import (
    "context"
    "errors"
    "fmt"
    "time"

    sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func runSized(ctx context.Context, client *sandbox.Client, team, templateID string) (err error) {
    cpu, memory := float64(4), int32(8192)
    sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
        TeamID: team, TemplateID: &templateID,
        CPU: &cpu, MemorySize: &memory, Timeout: sandbox.Ptr(int32(120)),
    })
    if err != nil { return err }
    defer func() {
        cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()
        _, e := sb.Kill(cleanup)
        err = errors.Join(err, e)
    }()
    info, err := client.Sandbox.GetInfo(ctx, sandbox.GetSandboxRequest{
        TeamID: team, SandboxID: sb.SandboxID,
    })
    if err != nil { return err }
    if info.CPU == nil || info.MemorySize == nil {
        return fmt.Errorf("sandbox %s did not return its size; request %s", sb.SandboxID, info.ResponseMetadata.RequestID)
    }
    fmt.Printf("Sandbox %s: CPU=%g memory=%d MB request=%s\n",
        sb.SandboxID, *info.CPU, *info.MemorySize, info.ResponseMetadata.RequestID)
    if *info.CPU != cpu || *info.MemorySize != memory {
        return errors.New("the returned sandbox size differs from the requested template size")
    }
    return nil
}
```

这里的 CPU、内存用于从云端模板中选择真实档位，不是给正在运行的实例调整配置。不存在 1 核/2048 MB 档时，SDK 会在读取模板后返回选档错误，不会提交实例创建。`CPU` 与 `MemorySize` 应同时填写或同时省略，未选择档位时直接使用传入模板。

## 按 ID 清理本次资源

示例正常结束时会执行 `defer` 清理；进程被强制停止、网络断开或服务拒绝删除时，仍需核对资源。记录前文打印的实例 ID 和模板 ID，再用同一地域、同一 Team 的客户端执行下面的函数。只传本次创建且不再需要的资源 ID；复用的模板应传空 `templateID` 以保留。

```go
package app

import (
    "context"
    "fmt"

    sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func cleanupOwned(ctx context.Context, client *sandbox.Client, team, sandboxID, templateID string) error {
    if sandboxID != "" {
        result, err := client.Sandbox.Kill(ctx, sandbox.DeleteSandboxRequest{TeamID: team, SandboxID: sandboxID})
        if err != nil { return fmt.Errorf("release sandbox %s: %w", sandboxID, err) }
        fmt.Println("sandbox delete request", result.ResponseMetadata.RequestID)
    }
    if templateID != "" {
        result, err := client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{TeamID: team, TemplateID: templateID})
        if err != nil { return fmt.Errorf("delete template %s: %w", templateID, err) }
        fmt.Println("template delete request", result.ResponseMetadata.RequestID)
    }
    return nil
}
```

为清理调用另建有期限的 `context`，不要复用已经取消的业务 `ctx`。删除后的独立详情查询返回相应资源的 NotFound 才能确认该资源已不存在；401/403 或请求超时不能当作已经删除。多规格模板删除可能部分成功，按错误中保留的档位 ID 核对，见[模板失败与清理](template.md#用同一个模板启动不同规格的实例)。

## 出错或中断后如何处理

| 现象 | 建议操作 |
| --- | --- |
| 创建模板或读取 Key 报 403 | 先看失败的是哪个调用，再检查实际 RAM 身份、地域和上表对应的 Action。显式 Key 访问网关报 401 或 403 时，核对所属 Team、状态和访问限制 |
| 拿到模板 ID 后构建失败 | 用打印的模板名、ID 和请求 ID 定位构建，确认镜像地址、版本及拉取权限。构建排查期间如需保留模板，运行前先去掉删除步骤 |
| 已返回实例 ID，数据连接却失败 | 用打印的实例 ID [查详情或重连](sandbox.md)，无需再创建。用完后按该 ID 释放。若只拿到请求 ID，先核对控制台和该请求的结果 |
| 程序被中断或清理失败 | 在同一地域和 Team 按打印的 ID 检查并释放本次实例，再按 ID 核实并删除临时模板。保留已有模板、镜像和 Key |

查看[服务异常和请求 ID](control.md#读取请求-id-和公共响应信息)、[实例状态](sandbox.md#sandbox-状态)和[多规格选档](template.md#用同一个模板启动不同规格的实例)。
