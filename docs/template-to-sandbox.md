# 从镜像创建模板并启动沙箱

这段程序在指定 Team 创建一个临时模板，等构建就绪后用返回的模板 ID 启动一个沙箱，在里面写入并运行 Python 文件。运行会消耗云资源。已有就绪模板时，可直接[从模板创建实例](README.md#从模板创建实例写文件和执行命令)，无需新建模板。

## 选择地域、Team 和凭据

先[安装 SDK](../README.md#从候选源码安装)，再[确认地域提供本版 API](README.md#判断地域是否提供此版本)。从 [Agent Sandbox 控制台](https://console.aliyun.com/sandbox)复制该地域的 Team ID。选用该地域的构建服务能拉取且装有 Python 3 的 Linux 镜像，填写带版本标签的完整镜像地址。下面三项由示例程序读取。

```bash
export SANDBOX_ENDPOINT='sandbox.<region>.aliyuncs.com'
export SANDBOX_TEAM_ID='<Team ID>'
export SANDBOX_IMAGE='<registry>/<namespace>/<image>:<tag>'
```

`Endpoint` 填主机名，或改用 `APIURL: "https://sandbox.<region>.aliyuncs.com"`，替换地域占位符。两者都指向 POP。命令与文件使用实例自己的地址和令牌。在标准地域可省略自定义数据地址。[私网和自定义连接](data.md#手动指定已有实例的连接信息)

请用具备以下权限的 RAM 身份运行程序。优先使用运行环境绑定的 RAM 角色，也可在启动程序前配置阿里云默认凭据链所需的环境变量。使用 STS 时需同时提供该次签发的安全令牌。[配置 RAM 身份和授予权限](configuration.md)

| 任务 | 需授予的权限 | 资源 |
| --- | --- | --- |
| 创建临时模板 | `sandbox:CreateTemplate` | 所选 Team 下的新模板 |
| 等待就绪并清理 | `sandbox:GetTemplate`、`sandbox:DeleteTemplate` | 本次创建的模板 |
| 创建和释放实例 | 所选地域提供的实例创建和删除权限 | 同一 Team 及本次实例 |

程序不会创建或重置 Team API Key。`RequestTimeout` 设置单次请求时限为 20 秒，程序最多等待约 10 分钟让模板构建完成，实例的运行时限单独设为 120 秒。创建模板时设置的 2 核、4096 MB 对应该模板自身的配置，启动实例时直接用模板 ID。

## 从镜像创建临时模板并启动沙箱

在已安装 SDK 的 Go 模块中将以下程序保存为 `demo.go`，运行 `go run demo.go`。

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
	team, image := os.Getenv("SANDBOX_TEAM_ID"), os.Getenv("SANDBOX_IMAGE")
	endpoint := os.Getenv("SANDBOX_ENDPOINT")
	if team == "" || image == "" || endpoint == "" {
		return errors.New("set SANDBOX_TEAM_ID, SANDBOX_IMAGE and SANDBOX_ENDPOINT")
	}
	client, err := sandbox.NewClient(sandbox.Config{
		Endpoint: endpoint, RequestTimeout: sandbox.Ptr(20 * time.Second),
	})
	if err != nil {
		return err
	}

	name := fmt.Sprintf("demo-%d", time.Now().UnixNano())
	fmt.Println("template name", name)
	created, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
		TeamID: team, Name: name,
		BuildConfig: sandbox.TemplateBuildConfig{Image: image},
		RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{
			CPU: sandbox.Ptr(2.0), MemorySize: sandbox.Ptr(int32(4096)),
		}),
	})
	if err != nil {
		return err
	}
	id := created.Template.TemplateID
	fmt.Println("template", id, created.ResponseMetadata.RequestID)
	defer func() {
		_, e := client.Template.Delete(context.Background(), sandbox.DeleteTemplateRequest{
			TeamID: team, TemplateID: id,
		})
		err = errors.Join(err, e)
	}()

	deadline := time.Now().Add(10 * time.Minute)
	for {
		if time.Now().After(deadline) {
			return errors.New("template is not ready")
		}
		info, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{
			TeamID: team, TemplateID: id,
		})
		if err != nil {
			return err
		}
		if status := info.Template.Status; status != nil {
			if status.State == "ready" {
				break
			}
			if status.State == "error" || status.State == "updateFailed" {
				return fmt.Errorf("build %s, request %s", status.State, info.ResponseMetadata.RequestID)
			}
		}
		time.Sleep(3 * time.Second)
	}

	sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
		TeamID: team, TemplateID: &id, Timeout: sandbox.Ptr(int32(120)),
		Network: &sandbox.SandboxNetworkCreate{AllowPublicTraffic: sandbox.Ptr(false)},
	})
	if err != nil {
		return err
	}
	defer func() {
		_, e := sb.Kill(context.Background())
		err = errors.Join(err, e)
	}()
	fmt.Println("sandbox", sb.SandboxID, sb.Result.ResponseMetadata.RequestID)
	_, err = sb.Files.Write(ctx, "/tmp/demo.py", "print(sum([10, 20, 12]))\n", nil)
	if err != nil {
		return err
	}
	result, err := sb.Commands.Run(ctx, "python3 /tmp/demo.py", nil)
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

成功时，程序依次打印模板名、模板 ID 和创建请求 ID、实例 ID 和创建请求 ID。最后一行预期为 `42`。程序按先实例、后模板的顺序尝试清理。

## 按已有模板规格创建实例

已有模板时，可同时填写 `CPU` 和 `MemorySize`，选择已存在的规格。下例使用上文的 `client`、`ctx`、`team` 和 `id`，选择 2 核、4096 MB。对于多规格模板，`id` 可以是其中任一存活成员的真实 ID；只有同组中已存在且可唯一确认的匹配档会被使用。按 ID 选档需要模板详情权限，跨档或按名称选择还需要模板列表权限；候选缺少规格时会补读详情。需要按名称选档时将 `TemplateID: &id` 替换为 `TemplateName: sandbox.Ptr("你的模板名")`。

```go
sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
	TeamID: team, TemplateID: &id,
	CPU: sandbox.Ptr(2.0), MemorySize: sandbox.Ptr(int32(4096)),
	Timeout: sandbox.Ptr(int32(120)),
})
if err != nil {
	return err
}
fmt.Println("sandbox", sb.SandboxID)
if sb.Result.Sandbox.TemplateID != nil {
	fmt.Println("physical template", *sb.Result.Sandbox.TemplateID)
}
fmt.Println("request", sb.Result.ResponseMetadata.RequestID)
_, err = sb.Kill(ctx)
if err != nil {
	return err
}
```

SDK 只把选中的物理模板 ID 交给创建接口，CPU 和内存不作为实例创建字段发送；创建结果保留服务返回的物理 ID。此操作不创建新规格。省略两个选项时直接按原始来源创建。`Template.Create` 仍按本版 API 创建单个物理模板，不会因这个选档调用读取 `AGENT_SANDBOX_TEMPLATE_PROFILES` 或自动扩展模板。

## 处理失败和清理资源

| 现象 | 下一步 |
| --- | --- |
| 收到 `InvalidVersion` | 检查地域和 API 版本。如需切回 preview，请先核对[凭据与参数差异](versions.md) |
| 请求被拒绝 | 记录操作、错误码和请求 ID。核对当前 RAM 身份对该 Team、模板或实例的权限 |
| 取得模板 ID 后构建失败 | 查询 `Template.GetInfo` 的 `info.Template.Status.Reason.Message`（若有），核对镜像地址和拉取权限。需要保留现场时，请在运行前移除模板删除步骤，排查完按 ID 删除 |
| 等待超时或程序被中断 | 停止等待不会取消云端操作。根据输出的模板名、资源 ID 和请求 ID 在同一地域、Team 核实状态，避免重复创建 |
| 连接数据服务或清理失败 | 若实例仍存在，先按 ID 重连或释放，再核实并删除本次模板。请保留其他应用的实例和模板 |
