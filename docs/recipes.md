# 用配方定义模板

镜像、构建步骤、启动命令和就绪条件合起来构成一个模板配方。编写配方在本机完成，调用 [Template.Create](template.md#templatecreate) 时才向云端提交。镜像能否拉取、构建步骤能否执行，由所选地域、镜像和授权决定。需要先配置云凭据或清理资源时，见[从镜像创建模板并启动沙箱](template-to-sandbox.md)。

## 构建一个 Python 服务

将下面的程序保存为 `main.go`，在已引入 SDK 的模块中执行 `go run main.go`。它构造配方，并打印容器中将执行的就绪检查，无需发出管理请求。镜像构建时会安装 HTTP 检查需要的 curl 和 grep。

```go
package main

import (
	"fmt"
	"log"

	sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func build() (sandbox.TemplateBuildConfig, error) {
	cfg, err := sandbox.FromPythonImage("3.12-slim")
	if err != nil {
		return cfg, err
	}
	cfg, err = cfg.APTInstall([]string{"curl", "grep"}, sandbox.APTInstallOptions{NoInstallRecommends: true})
	if err != nil {
		return cfg, err
	}
	cfg, err = cfg.MakeDir("/srv/demo", sandbox.RecipeDirectoryOptions{Mode: 0o755})
	if err != nil {
		return cfg, err
	}
	cfg, err = cfg.SetWorkdir("/srv/demo")
	if err != nil {
		return cfg, err
	}
	cfg, err = cfg.RunCmd("printf 'ready' > index.html")
	if err != nil {
		return cfg, err
	}
	ready := sandbox.WaitForURL("http://127.0.0.1:8080/", nil)
	return cfg.SetStartCmd("python -m http.server 8080", ready)
}

func main() {
	cfg, err := build()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*cfg.ReadyCommand)
}
```

输出为 `curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:8080/ | grep -q "200"`。这个检查在沙箱中执行。

在[完整示例](template-to-sandbox.md)中，复制上面的 `build` 函数，使用目标地域的 `client`，移除示例中 `image` 变量及相关环境变量检查。把创建调用改成下面这样。保留后续等待和清理步骤。

```go
cfg, err := build()
if err != nil { return err }
created, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: team, Name: name, BuildConfig: cfg,
})
if err != nil { return err }
```

创建成功返回模板详情和请求 ID，分别读取 `created.Template` 和 `created.ResponseMetadata.RequestID`。构建结果请看模板状态。

## 选择基础镜像

以下函数都返回 `(sandbox.TemplateBuildConfig, error)`。镜像名和标签均为字符串。带 `...` 的标签可省略或指定一个值。

| 方法 | 镜像和入参 |
| --- | --- |
| `sandbox.FromImage(image string, auth ...sandbox.CreateTemplateRegistryAuthConfig)` | 必填完整镜像名。私有仓库可传入一份身份配置，`UserName` 和 `Password`（均为 `*string`）按填写情况提交。Layer 使用仓库认证时应提供两项。请从密钥管理服务读取 |
| `sandbox.FromDebianImage(variant ...string)` | 默认 `debian:stable` |
| `sandbox.FromUbuntuImage(variant ...string)` | 默认 `ubuntu:latest` |
| `sandbox.FromFedoraImage(variant ...string)` | 默认 `fedora:44` |
| `sandbox.FromAlpineImage(variant ...string)` | 默认 `alpine:3.24` |
| `sandbox.FromArchImage(variant ...string)` | 默认 `archlinux:latest` |
| `sandbox.FromPythonImage(version ...string)` | 默认 `python:3` |
| `sandbox.FromNodeImage(variant ...string)` | 默认 `node:lts` |
| `sandbox.FromBunImage(variant ...string)` | 默认 `oven/bun:latest` |
| `sandbox.FromBaseImage()` | 无入参，使用 `e2bdev/base` |

## 添加构建步骤

每个方法都返回 `(sandbox.TemplateBuildConfig, error)`。请接收返回的新配置，再追加下一步。带 `opts ...` 的方法可省略选项或传入一份对应的 `sandbox` 包结构体。路径是镜像中的位置，`path any` 和 `Packages any` 支持 `string` 或 `[]string`。`User string` 是执行该步骤的用户名或 UID，省略时沿用镜像用户。布尔开关默认关闭，另有说明的除外。命令和包名请使用可信内容。

| 方法 | 输入与效果 |
| --- | --- |
| `cfg.RunCmd(value any, user ...string)` | 必填命令字符串或字符串切片。多条命令用 `&&` 连接，可指定一个用户 |
| `cfg.SetWorkdir(path string)` | 必填工作目录，添加 WORKDIR |
| `cfg.SetUser(user string)` | 必填用户，添加 USER |
| `cfg.SetEnvs(values map[string]string)` | 添加 ENV，nil 或空映射不产生步骤 |
| `cfg.Remove(path any, opts ...RecipeRemoveOptions)` | 执行 rm，可选 `Force bool`、`Recursive bool` 和 `User string` |
| `cfg.Rename(src, dest string, opts ...RecipeForceOptions)` | 执行 mv，可选 `Force bool` 和 `User string` |
| `cfg.MakeDir(path any, opts ...RecipeDirectoryOptions)` | 执行 mkdir -p，可选 `Mode int` 和 `User string`。权限示例为 `0o750`，0 省略权限选项 |
| `cfg.MakeSymlink(src, dest string, opts ...RecipeForceOptions)` | 执行 ln -s，可选 `Force bool` 和 `User string` |
| `cfg.PipInstall(opts ...PipInstallOptions)` | 默认以 root 执行 pip install。可选 `Packages any` 和 `Global *bool`，省略包名时安装当前目录。传 `sandbox.Ptr(false)` 时使用 --user |
| `cfg.NPMInstall(opts ...PackageInstallOptions)` | npm install，可选 `Packages any`、`Global bool`、`Dev bool`，可启用全局安装和 --save-dev |
| `cfg.BunInstall(opts ...PackageInstallOptions)` | bun install，可选 `Packages any`、`Global bool`、`Dev bool`，可启用全局安装和 --dev |
| `cfg.APTInstall(packages any, opts ...APTInstallOptions)` | 必填包名字符串或字符串切片，以 root 更新 apt 索引并安装。可选 `NoInstallRecommends bool` 和 `FixMissing bool` |
| `cfg.GitClone(url string, opts ...RecipeGitCloneOptions)` | 必填仓库 URL，可选 `Path string`、`Branch string`、`Depth int`、`User string`。省略空目录、空分支和零深度 |

## 配置 MCP 和开发容器

镜像需要预装对应命令和依赖，构建时需要能够访问软件源。下载 MCP 服务后还需配置网关启动命令。开发容器目录指镜像中的工作区。下表三个方法均返回 `(sandbox.TemplateBuildConfig, error)`。

| 方法 | 输入与结果 |
| --- | --- |
| `cfg.AddMCPServer(servers any)` | 必填服务名字符串或字符串切片。追加 root 用户的 `mcp-gateway pull` 步骤 |
| `cfg.BetaDevContainerPrebuild(directory string)` | 必填工作区路径。追加 root 用户的 `devcontainer build` 步骤 |
| `cfg.BetaSetDevContainerStart(directory string)` | 必填工作区路径。设置 `devcontainer up` 启动命令并检查 `/devcontainer.up`。镜像需要 sudo 及 `/prepare-exec.sh` |

## 设置启动命令和就绪条件

`cfg.SetStartCmd(start string, ready any)` 同时设置启动命令和就绪条件。`cfg.SetReadyCmd(ready any)` 只设置就绪条件。两者都返回 `(sandbox.TemplateBuildConfig, error)`，应把返回的新配置传给 `BuildConfig`。可直接传入检查命令字符串，也可以使用下表返回 `sandbox.ReadyCmd` 的函数。调用 `GetCmd()` 可以查看底层命令。

| 方法 | 输入和检查方式 |
| --- | --- |
| `sandbox.WaitForPort(port int)` | 使用 ss 检查指定 TCP 或 UDP 端口是否已有监听 |
| `sandbox.WaitForFile(filename string)` | 检查指定路径是否为普通文件 |
| `sandbox.WaitForProcess(processName string)` | 使用 pgrep 按进程名模式匹配 |
| `sandbox.WaitForTimeout(milliseconds int64)` | 输入毫秒数，生成 sleep 命令，按整秒向下取整且至少 1 秒。延迟结束不保证服务已就绪 |
| `sandbox.WaitForURL(address string, statusCode *int)` | 使用 curl 和 grep 检查 HTTP 状态码。传 nil 表示 200 |
