# Agent Sandbox Go SDK 使用指南

本指南适用于 `main` 上的 Preview 源码。[安装当前源码](../README.md#安装当前源码) · [v0.0.1-preview.1 使用指南](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/tree/v0.0.1-preview.1/docs)

需要 Go 1.25 或更高版本。第一次使用时，跟随快速开始安装 SDK、配置 Team 凭据，从模板创建一个沙箱，运行程序后释放实例。[安装与快速开始](../README.md#从模板创建沙箱并运行-python) · [可运行示例](../examples/README.md)

[从镜像创建模板并启动沙箱](template-to-sandbox.md) 提供两条完整路径，涵盖地域、凭据、最小权限、等待构建、运行命令和资源清理。

## 第一次接入

1. [安装当前源码](../README.md#安装当前源码)，确认本机语言版本满足要求。
2. [选择并配置凭据](configuration.md)：已有 Team Key 可启动现有模板；使用 `Template.Create` 从镜像创建模板还需要具备模板权限的 RAM 身份（AK/SK、STS 或运行平台角色）。先完成指南中的只读检查。
3. [运行完整案例](template-to-sandbox.md)：从已有模板启动，或从镜像创建模板、等待就绪，再运行程序；最后核对规格并释放本次资源。

日常开发可按下面的资源页查完整入参、出参和示例。请求超时、实例期限与构建等待时间的用途不同，见[客户端选项](client-options.md)。

## 模板、沙箱与存储

| 想做什么 | 使用指南 |
| --- | --- |
| 从镜像创建模板、查看构建日志、给构建版本设置标签 | [Template 模板](template.md) · [选择 CPU 和内存规格](template.md#用同一个模板启动不同规格的实例) · [配置销毁前的钩子](template.md#配置销毁前的钩子) |
| <a id="创建实例运行命令与清理"></a>从就绪模板启动实例，按实例 ID 连接、暂停或释放 | [Sandbox 沙箱](sandbox.md) · [判断实例状态](sandbox.md#sandbox-状态) · [创建超时后找回实例](sandbox.md#创建超时或断连后查找实例) |
| <a id="从快照恢复文件"></a>保存当前实例，并从同一快照启动另一个实例 | [Snapshot 快照](snapshot.md#从快照恢复文件) |
| 创建存储卷、挂载到正在运行的实例 | [Volume 存储卷](volume.md) · [给实例追加挂载](sandbox.md#sandboxappendmounts) |

## 在实例内工作

| 想做什么 | 使用指南 |
| --- | --- |
| 启动命令、读取输出、等待进程结束 | [命令与进程](commands.md) |
| <a id="上传本地文件"></a>上传和下载文件、传输二进制、监听目录变化 | [文件与目录](files.md) |
| 打开交互终端、输入字节或调整窗口大小 | [PTY 交互终端](pty.md) |
| 克隆仓库、切换分支、提交和推送 | [Git](git.md) |
| 在新连接的实例上组合使用命令、终端和文件 | [实例操作示例](data.md) |
| 查看单个沙箱的运行指标 | [实例指标](sandbox.md#sbgetmetrics) |

## 团队与管理

| 想做什么 | 使用指南 |
| --- | --- |
| 查询或管理团队 | [Team 团队](team.md) |
| 创建、查看或轮换团队凭据 | [APIKey 团队 API Key](api-key.md) |
| 查看用量、调整或恢复团队配额 | [Quota 配额](quota.md) |
| 变更团队所属的资源组 | [ResourceGroup 资源组](resource-group.md) |
| 通过 RAM 查询服务的云监控数据 | [Metrics 云监控](metrics.md) |

## 配置与排错

| 想做什么 | 使用指南 |
| --- | --- |
| 选择地域和凭据，查看每项操作需要的 RAM 权限 | [凭据与权限](configuration.md) |
| 在 VPC 中访问管控入口和实例 | [PrivateLink 配置和 Go 示例](configuration.md#通过-privatelink-从-vpc-访问实例) |
| 给客户端配置超时、代理、重试，或为一次调用覆盖配置 | [客户端选项](client-options.md) |
| <a id="控制参数与错误"></a>读取服务错误、请求 ID 和每一页的响应 | [调用方法和错误处理](control.md) · [分页](pagination.md) |
