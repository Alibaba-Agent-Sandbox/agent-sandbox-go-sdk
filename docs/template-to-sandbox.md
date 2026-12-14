# 从镜像创建模板并启动沙箱

用 Go 在沙箱里运行 Python，计算 10、20 和 12 的总和。已有就绪模板时，直接用[示例一](#用已有模板启动沙箱)。需要从自己的镜像创建模板时，使用[示例二](#从镜像创建临时模板并启动沙箱)。两段程序各自完整，都会释放创建的实例。运行会消耗云资源。

新建 Go 项目时，在空目录中执行 `go mod init example.com/sandbox-demo`，然后[安装 SDK](../README.md#从源码安装)。已有 Go 模块可直接安装。

## 选择地域、Team 和凭据

在 [Agent Sandbox 控制台](https://console.aliyun.com/sandbox)选择极速版、地域和 Team，复制 **Team ID**。也可[用 SDK 查询 Team](team.md#查询云资源)。以下示例使用 Bash，环境变量由示例程序读取。换地域时请同时更换端点、Team 和模板。

```bash
export SANDBOX_ENDPOINT=sandbox.cn-hangzhou.aliyuncs.com
export SANDBOX_TEAM_ID='替换为目标 Team ID'
```

| 已有条件 | 配置方式 | 适用任务 |
| --- | --- | --- |
| 有该 Team 的 API Key | 在该 Team 的 API Key 管理页取得已有 Key 的明文，通过密钥管理工具注入 `SANDBOX_API_KEY`。掩码不能用于调用 | 用真实模板 ID 启动、执行、释放。示例一显式使用这把 Key，不会用 RAM 查询 Key |
| RAM 用户或角色有模板创建、读取、删除权限，并可读取已有 Key | 让 SDK 读取默认凭据链，保持 `SANDBOX_API_KEY` 未设置。Team 必须恰好有一把有效且可读取明文的 Key | 示范创建模板、查询构建、启动和清理的示例二 |
| 有模板管理权限，另有指定 Team Key | 同时配置 RAM 凭据和 `SANDBOX_API_KEY` | 示例二用 RAM 管模板，用指定的 Key 启动实例，无需读取其他 Key |

使用 RAM 时可通过运行平台绑定角色，或由安全配置注入 `ALIBABA_CLOUD_ACCESS_KEY_ID` 和 `ALIBABA_CLOUD_ACCESS_KEY_SECRET`。使用 STS 临时凭据时还需同一组的 `ALIBABA_CLOUD_SECURITY_TOKEN`。请勿把凭据写入代码、镜像或沙箱。两个程序都不会创建或重置 Key。[配置凭据与权限](configuration.md)

| 地址 | 在示例中如何填写 |
| --- | --- |
| POP 管理地址 | `Endpoint` 填主机名，或用 `APIURL` 填完整地址，如 `https://sandbox.cn-hangzhou.aliyuncs.com`。任选一个。示例一会在主机名前加 `https://` |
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
		APIURL: "https://" + os.Getenv("SANDBOX_ENDPOINT"),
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

## 出错或中断后如何处理

| 现象 | 建议操作 |
| --- | --- |
| 创建模板或读取 Key 报 403 | 先看失败的是哪个调用，再检查实际 RAM 身份、地域和上表对应的 Action。显式 Key 访问网关报 401 或 403 时，核对所属 Team、状态和访问限制 |
| 拿到模板 ID 后构建失败 | 用打印的模板名、ID 和请求 ID 定位构建，确认镜像地址、版本及拉取权限。构建排查期间如需保留模板，运行前先去掉删除步骤 |
| 已返回实例 ID，数据连接却失败 | 用打印的实例 ID [查详情或重连](sandbox.md)，无需再创建。用完后按该 ID 释放。若只拿到请求 ID，先核对控制台和该请求的结果 |
| 程序被中断或清理失败 | 在同一地域和 Team 按打印的 ID 检查并释放本次实例，再按 ID 核实并删除临时模板。保留已有模板、镜像和 Key |

查看[服务异常和请求 ID](control.md#读取请求-id-和公共响应信息)、[实例状态](sandbox.md#sandbox-状态)和[多规格选档](template.md#用同一个模板启动不同规格的实例)。
