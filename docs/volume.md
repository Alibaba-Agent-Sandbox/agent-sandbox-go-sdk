# 创建和管理存储卷

先在所属团队创建卷配置，再将卷名和实例内目录交给实例。读取卷内文件时，在已挂载的沙箱中按实际路径读写。[创建或追加挂载](sandbox.md) · [读写文件](files.md)

挂载 OSS 卷时，使用与存储桶地域匹配的完整 endpoint，例如杭州的 `https://oss-cn-hangzhou.aliyuncs.com`。卷配置创建成功后，还需确认模板已安装存储客户端，实例执行角色有权读取目标对象。

[初始化客户端](control.md#如何调用资源方法) · [读取请求 ID](control.md#读取请求-id-和公共响应信息)

**管理团队的卷配置**　[`List`](#volumelist)、[`GetInfo`](#volumegetinfo)、[`Create`](#volumecreate)、[`Update`](#volumeupdate)、[`Delete`](#volumedelete)

**用 Team Key 查看清单**　[`ListAvailable`](#volumelistavailable)

## Volume

在杭州按真实卷 ID 查询，Team 网关返回卷名和 ID，没有返回 E2B 独立文件服务所需的卷令牌。需要读写卷内文件时，可把命名卷挂到实例，再通过实例的文件方法访问挂载目录。

### Volume.ListAvailable

读取当前 Team 在该地域的卷清单。卷类型、挂载配置和资源标签可用 RAM 卷列表查询。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 可设置取消和超时 |
| `TeamID` | `string` | 必填 | 当前 Key 绑定的 Team ID。使用 RAM 查找已有 Key 时用于限定 Team |

**出参**　`*sandbox.AvailableResourcePage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `page.Items` | `[]map[string]any` | 必返 | 可为空列表。每项都包含非空的 `volumeID` 字符串，其他字段按服务返回读取 |
| `page.NextToken` | `*string` | 可缺 | 取自响应头 `X-Next-Token`。缺省为 `nil`。此方法没有续页入参 |
| `page.ResponseMetadata` | `ResponseMetadata` | 必返 | 本次 HTTP 状态和公共响应头。服务提供请求 ID 时可从这里读取 |

卷名称 `name` 可能缺省。

通过 `page.ResponseMetadata.RequestID` 读取本次请求 ID。

**调用及输出**

```go
page, err := client.Volume.ListAvailable(ctx, sandbox.ListAvailableVolumesRequest{TeamID: teamID})
if err != nil { return err }
fmt.Println(len(page.Items), page.ResponseMetadata.StatusCode)
```

在杭州运行该示例得到以下输出。

```text
0 200
```

### Volume.Create

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `Name` | `string` | 必填 | 最多字符 `128`，正则 `^[a-zA-Z0-9_-]+$` |
| `OSSVolumeConfig` | `*OSSVolumeConfig` | 非必填 | OSS 卷配置。服务按提交的字段检查存储配置 |
| `OSSVolumeConfig.BucketName` | `*string` | 非必填 | 存放数据的 OSS Bucket 名称 |
| `OSSVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `OSSVolumeConfig.Endpoint` | `*string` | 非必填 | Bucket 的访问地址 |
| `OSSVolumeConfig.ReadOnly` | `*bool` | 非必填 | 是否以只读方式挂载卷 |
| `Role` | `*string` | 非必填 | 挂载卷使用的角色 |
| `VPCConfig` | `*CreateVolumeVPCConfig` | 非必填 | 挂载卷使用的网络 |
| `VPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `VPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `VPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfig` | 非必填 | Agentic Bucket 卷配置 |
| `AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 非必填 | 关联的 Agentic Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketName` | `*string` | 非必填 | 存放数据的 OSS Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `AgenticBucketVolumeConfig.Endpoint` | `*string` | 非必填 | Bucket 的访问地址 |
| `AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 非必填 | 是否以只读方式挂载卷 |
| `JuiceFSVolumeConfig` | `*JuiceFSVolumeConfig` | 非必填 | JuiceFS 卷配置。仅发送已填字段，`&sandbox.JuiceFSVolumeConfig{}` 发送空对象 |
| `JuiceFSVolumeConfig.Name` | `*string` | 非必填 | 名称 |
| `JuiceFSVolumeConfig.BaseURL` | `*string` | 非必填 | 服务地址 |
| `JuiceFSVolumeConfig.RemoteDir` | `*string` | 非必填 | 卷对应的远端目录 |
| `JuiceFSVolumeConfig.Token` | `*string` | 非必填 | 访问存储服务的令牌 |
| `JuiceFSVolumeConfig.Args` | `[]string` | 非必填 | 参数列表 |
| `AgenticFSVolumeConfig` | `*CreateVolumeAgenticFSVolumeConfig` | 非必填 | Agentic FS 卷配置 |
| `AgenticFSVolumeConfig.ServerAddr` | `*string` | 非必填 | 文件系统挂载地址 |
| `AgenticFSVolumeConfig.UserID` | `*int32` | 非必填 | 文件访问使用的 POSIX 用户 ID |
| `AgenticFSVolumeConfig.GroupID` | `*int32` | 非必填 | 文件访问使用的 POSIX 组 ID |

**出参**

返回 `*sandbox.VolumeCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Volume` | `VolumeInfo` | 必返 | 存储卷信息 |
| `Volume.VolumeID` | `*string` | 必返 | 存储卷 ID |
| `Volume.Token` | `Optional[string]` | 可缺 | 服务返回的卷内容凭据 |
| `Volume.Domain` | `Optional[string]` | 可缺 | 服务返回的卷内容域名 |
| `Volume.UserID` | `*string` | 可缺 | 卷所属用户的 ID。 |
| `Volume.Name` | `*string` | 可缺 | 名称 |
| `Volume.TeamID` | `*string` | 可缺 | Team ID |
| `Volume.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Volume.StorageClass` | `*string` | 可缺 | 存储类型 |
| `Volume.Status` | `*string` | 可缺 | 状态 |
| `Volume.StatusReason` | `*string` | 可缺 | 卷处于当前状态的原因 |
| `Volume.CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Volume.UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Volume.OSSVolumeConfig` | `*OSSVolumeConfigInfo` | 可缺 | OSS 存储配置 |
| `Volume.OSSVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volume.AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volume.AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 文件访问使用的 POSIX 用户 ID |
| `Volume.AgenticFSVolumeConfig.GroupID` | `*int32` | 可缺 | 文件访问使用的 POSIX 组 ID |
| `Volume.AgenticFSVolumeConfig.AgenticSpaceID` | `*string` | 可缺 | 关联的 Agentic Space ID |
| `Volume.AgenticFSVolumeConfig.AccessPointID` | `*string` | 可缺 | 接入点 ID |
| `Volume.AgenticFSVolumeConfig.FileSystemID` | `*string` | 可缺 | 文件系统 ID |
| `Volume.Role` | `*string` | 可缺 | 挂载使用的 RAM 角色 ARN。 |
| `Volume.VPCConfig` | `*VolumeInfoVPCConfig` | 可缺 | 挂载卷时连接存储服务的 VPC 配置 |
| `Volume.VPCConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Volume.VPCConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Volume.VPCConfig.VSwitchIDs` | `[]string` | 可缺 | 交换机 ID 列表 |
| `Volume.AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfigInfo` | 可缺 | Agentic Bucket 配置 |
| `Volume.AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 可缺 | 关联的 Agentic Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.AgenticBucketVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.Token` | `*string` | 可缺 | 仅在服务回包提供时可读。 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

本例把已有 OSS Bucket 下的目录挂载为只读卷。

```go
result, err := client.Volume.Create(ctx, sandbox.CreateVolumeRequest{
    TeamID: teamID, Name: volumeName,
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{
        BucketName: sandbox.Ptr(bucketName), Endpoint: sandbox.Ptr(ossEndpoint),
        BucketPath: sandbox.Ptr("/" + marker + "/input/"), ReadOnly: sandbox.Ptr(true),
    },
})
if err != nil { return err }
v := result.Volume
if v.VolumeID != nil && v.StorageClass != nil && v.Status != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *v.VolumeID, *v.StorageClass, *v.Status)
}
```

**实际输出**

```text
201 <卷 ID> OSS AVAILABLE
```

### Volume.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `*string` | 非必填 | 省略时查询当前身份有权访问的资源。 |
| `Name` | `*string` | 非必填 | 名称 |
| `Status` | `*string` | 非必填 | 按卷状态筛选，如 `CREATING`、`AVAILABLE`、`ERROR`、`DELETING`。可用值由服务决定 |
| `ResourceGroupID` | `*string` | 非必填 | 资源组 ID |
| `UserID` | `*string` | 非必填 | 用户 ID |
| `MaxResults` | `*int32` | 非必填 | 请求的每页条数，省略时使用服务默认页长 |
| `NextToken` | `Optional[string]` | 非必填 | 上一页的续页标记，查第一页时省略 |
| `StorageClass` | `*string` | 非必填 | 按存储类型筛选，如 `OSS`、`AGENTIC_BUCKET`、`AGENTIC_FS`、`JUICE_FS`。可用值由服务决定 |

**出参**

返回 `*sandbox.VolumePage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `Volumes` | `[]VolumeInfo` | 必返 | 本页条目列表，可以为空 |
| `Volumes[].VolumeID` | `*string` | 可缺 | 存储卷 ID |
| `Volumes[].Token` | `Optional[string]` | 可缺 | 服务返回的卷内容凭据 |
| `Volumes[].Domain` | `Optional[string]` | 可缺 | 服务返回的卷内容域名 |
| `Volumes[].UserID` | `*string` | 可缺 | 卷所属用户的 ID。 |
| `Volumes[].Name` | `*string` | 可缺 | 名称 |
| `Volumes[].TeamID` | `*string` | 可缺 | Team ID |
| `Volumes[].ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Volumes[].StorageClass` | `*string` | 可缺 | 存储类型 |
| `Volumes[].Status` | `*string` | 可缺 | 状态 |
| `Volumes[].StatusReason` | `*string` | 可缺 | 卷处于当前状态的原因 |
| `Volumes[].CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Volumes[].UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Volumes[].OSSVolumeConfig` | `*OSSVolumeConfigInfo` | 可缺 | OSS 存储配置 |
| `Volumes[].OSSVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volumes[].OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volumes[].OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volumes[].OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volumes[].AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volumes[].AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volumes[].AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 文件访问使用的 POSIX 用户 ID |
| `Volumes[].AgenticFSVolumeConfig.GroupID` | `*int32` | 可缺 | 文件访问使用的 POSIX 组 ID |
| `Volumes[].AgenticFSVolumeConfig.AgenticSpaceID` | `*string` | 可缺 | 关联的 Agentic Space ID |
| `Volumes[].AgenticFSVolumeConfig.AccessPointID` | `*string` | 可缺 | 接入点 ID |
| `Volumes[].AgenticFSVolumeConfig.FileSystemID` | `*string` | 可缺 | 文件系统 ID |
| `Volumes[].Role` | `*string` | 可缺 | 挂载使用的 RAM 角色 ARN。 |
| `Volumes[].VPCConfig` | `*VolumeInfoVPCConfig` | 可缺 | 挂载卷时连接存储服务的 VPC 配置 |
| `Volumes[].VPCConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Volumes[].VPCConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Volumes[].VPCConfig.VSwitchIDs` | `[]string` | 可缺 | 交换机 ID 列表 |
| `Volumes[].AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfigInfo` | 可缺 | Agentic Bucket 配置 |
| `Volumes[].AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 可缺 | 关联的 Agentic Bucket 名称 |
| `Volumes[].AgenticBucketVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volumes[].AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volumes[].AgenticBucketVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volumes[].AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volumes[].JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volumes[].JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volumes[].JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volumes[].JuiceFSVolumeConfig.Token` | `*string` | 可缺 | 仅在服务回包提供时可读。 |
| `Volumes[].JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volumes[].JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `page.ResponseMetadata.StatusCode`、`page.ResponseMetadata.RequestID`。

**调用**

```go
page, err := client.Volume.List(ctx, sandbox.ListVolumesRequest{TeamID: sandbox.Ptr(teamID), Name: &volumeName})
if err != nil { return err }
for _, v := range page.Volumes {
    if v.Name != nil && v.StorageClass != nil && v.Status != nil {
        fmt.Println(*v.Name, *v.StorageClass, *v.Status)
    }
}
```

**实际输出**

```text
<卷名称> OSS AVAILABLE
```

### Volume.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `VolumeID` | `string` | 必填 | 卷 ID |

**出参**

返回 `*sandbox.VolumeGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Volume` | `VolumeInfo` | 必返 | 存储卷信息 |
| `Volume.VolumeID` | `*string` | 必返 | 存储卷 ID |
| `Volume.Token` | `Optional[string]` | 可缺 | 服务返回的卷内容凭据 |
| `Volume.Domain` | `Optional[string]` | 可缺 | 服务返回的卷内容域名 |
| `Volume.UserID` | `*string` | 可缺 | 卷所属用户的 ID。 |
| `Volume.Name` | `*string` | 可缺 | 名称 |
| `Volume.TeamID` | `*string` | 可缺 | Team ID |
| `Volume.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Volume.StorageClass` | `*string` | 可缺 | 存储类型 |
| `Volume.Status` | `*string` | 可缺 | 状态 |
| `Volume.StatusReason` | `*string` | 可缺 | 卷处于当前状态的原因 |
| `Volume.CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Volume.UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Volume.OSSVolumeConfig` | `*OSSVolumeConfigInfo` | 可缺 | OSS 存储配置 |
| `Volume.OSSVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volume.AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volume.AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 文件访问使用的 POSIX 用户 ID |
| `Volume.AgenticFSVolumeConfig.GroupID` | `*int32` | 可缺 | 文件访问使用的 POSIX 组 ID |
| `Volume.AgenticFSVolumeConfig.AgenticSpaceID` | `*string` | 可缺 | 关联的 Agentic Space ID |
| `Volume.AgenticFSVolumeConfig.AccessPointID` | `*string` | 可缺 | 接入点 ID |
| `Volume.AgenticFSVolumeConfig.FileSystemID` | `*string` | 可缺 | 文件系统 ID |
| `Volume.Role` | `*string` | 可缺 | 挂载使用的 RAM 角色 ARN。 |
| `Volume.VPCConfig` | `*VolumeInfoVPCConfig` | 可缺 | 挂载卷时连接存储服务的 VPC 配置 |
| `Volume.VPCConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Volume.VPCConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Volume.VPCConfig.VSwitchIDs` | `[]string` | 可缺 | 交换机 ID 列表 |
| `Volume.AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfigInfo` | 可缺 | Agentic Bucket 配置 |
| `Volume.AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 可缺 | 关联的 Agentic Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.AgenticBucketVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.Token` | `*string` | 可缺 | 仅在服务回包提供时可读。 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Volume.GetInfo(ctx, sandbox.GetVolumeRequest{TeamID: teamID, VolumeID: volumeID})
if err != nil { return err }
v := result.Volume
if v.Status != nil && v.OSSVolumeConfig != nil && v.OSSVolumeConfig.ReadOnly != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *v.Status, *v.OSSVolumeConfig.ReadOnly)
}
```

**实际输出**

```text
200 AVAILABLE true
```

### Volume.Update

**入参**

按需提交要修改的字段。挂载配置中的 `Role` 和 `VPCConfig` 可以分别传入。省略 `Role` 时请求不带该字段，传 `sandbox.Some("")` 会发送空字符串，传 `sandbox.Null[string]()` 会发送 JSON `null`。云服务决定是否接受以及如何处理这些值。

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `VolumeID` | `string` | 必填 | 卷 ID |
| `OSSVolumeConfig` | `*OSSVolumeConfig` | 非必填 | OSS 卷配置 |
| `OSSVolumeConfig.BucketName` | `*string` | 非必填 | 存放数据的 OSS Bucket 名称 |
| `OSSVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `OSSVolumeConfig.Endpoint` | `*string` | 非必填 | Bucket 的访问地址 |
| `OSSVolumeConfig.ReadOnly` | `*bool` | 非必填 | 是否以只读方式挂载卷 |
| `Role` | `Optional[string]` | 非必填 | 挂载卷使用的角色 |
| `VPCConfig` | `*UpdateVolumeVPCConfig` | 非必填 | 挂载卷使用的网络 |
| `VPCConfig.VPCID` | `*string` | 非必填 | VPC ID |
| `VPCConfig.SecurityGroupID` | `*string` | 非必填 | 安全组 ID |
| `VPCConfig.VSwitchIDs` | `[]string` | 非必填 | 交换机 ID 列表 |
| `AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfig` | 非必填 | Agentic Bucket 卷配置 |
| `AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 非必填 | 关联的 Agentic Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketName` | `*string` | 非必填 | 存放数据的 OSS Bucket 名称 |
| `AgenticBucketVolumeConfig.BucketPath` | `*string` | 非必填 | 卷对应的 Bucket 内路径 |
| `AgenticBucketVolumeConfig.Endpoint` | `*string` | 非必填 | Bucket 的访问地址 |
| `AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 非必填 | 是否以只读方式挂载卷 |
| `JuiceFSVolumeConfig` | `*JuiceFSVolumeConfig` | 非必填 | JuiceFS 卷配置。仅发送已填字段，`&sandbox.JuiceFSVolumeConfig{}` 发送空对象 |
| `JuiceFSVolumeConfig.Name` | `*string` | 非必填 | 名称 |
| `JuiceFSVolumeConfig.BaseURL` | `*string` | 非必填 | 服务地址 |
| `JuiceFSVolumeConfig.RemoteDir` | `*string` | 非必填 | 卷对应的远端目录 |
| `JuiceFSVolumeConfig.Token` | `*string` | 非必填 | 访问存储服务的令牌 |
| `JuiceFSVolumeConfig.Args` | `[]string` | 非必填 | 参数列表 |
| `AgenticFSVolumeConfig` | `*UpdateVolumeAgenticFSVolumeConfig` | 非必填 | Agentic FS 卷配置 |
| `AgenticFSVolumeConfig.ServerAddr` | `*string` | 非必填 | 文件系统挂载地址 |
| `AgenticFSVolumeConfig.UserID` | `*int32` | 非必填 | 文件访问使用的 POSIX 用户 ID |
| `AgenticFSVolumeConfig.GroupID` | `*int32` | 非必填 | 文件访问使用的 POSIX 组 ID |

**出参**

返回 `*sandbox.VolumeUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Volume` | `VolumeInfo` | 必返 | 存储卷信息 |
| `Volume.VolumeID` | `*string` | 必返 | 存储卷 ID |
| `Volume.Token` | `Optional[string]` | 可缺 | 服务返回的卷内容凭据 |
| `Volume.Domain` | `Optional[string]` | 可缺 | 服务返回的卷内容域名 |
| `Volume.UserID` | `*string` | 可缺 | 卷所属用户的 ID。 |
| `Volume.Name` | `*string` | 可缺 | 名称 |
| `Volume.TeamID` | `*string` | 可缺 | Team ID |
| `Volume.ResourceGroupID` | `*string` | 可缺 | 资源组 ID |
| `Volume.StorageClass` | `*string` | 可缺 | 存储类型 |
| `Volume.Status` | `*string` | 可缺 | 状态 |
| `Volume.StatusReason` | `*string` | 可缺 | 卷处于当前状态的原因 |
| `Volume.CreatedAt` | `*string` | 可缺 | 创建时间 |
| `Volume.UpdatedAt` | `*string` | 可缺 | 最后更新时间 |
| `Volume.OSSVolumeConfig` | `*OSSVolumeConfigInfo` | 可缺 | OSS 存储配置 |
| `Volume.OSSVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.OSSVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.OSSVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.OSSVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.AgenticFSVolumeConfig` | `*AgenticFSVolumeConfigInfo` | 可缺 | AgenticFS 文件系统配置 |
| `Volume.AgenticFSVolumeConfig.ServerAddr` | `*string` | 可缺 | 文件系统挂载地址 |
| `Volume.AgenticFSVolumeConfig.UserID` | `*int32` | 可缺 | 文件访问使用的 POSIX 用户 ID |
| `Volume.AgenticFSVolumeConfig.GroupID` | `*int32` | 可缺 | 文件访问使用的 POSIX 组 ID |
| `Volume.AgenticFSVolumeConfig.AgenticSpaceID` | `*string` | 可缺 | 关联的 Agentic Space ID |
| `Volume.AgenticFSVolumeConfig.AccessPointID` | `*string` | 可缺 | 接入点 ID |
| `Volume.AgenticFSVolumeConfig.FileSystemID` | `*string` | 可缺 | 文件系统 ID |
| `Volume.Role` | `*string` | 可缺 | 挂载使用的 RAM 角色 ARN。 |
| `Volume.VPCConfig` | `*VolumeInfoVPCConfig` | 可缺 | 挂载卷时连接存储服务的 VPC 配置 |
| `Volume.VPCConfig.VPCID` | `*string` | 可缺 | VPC ID |
| `Volume.VPCConfig.SecurityGroupID` | `*string` | 可缺 | 安全组 ID |
| `Volume.VPCConfig.VSwitchIDs` | `[]string` | 可缺 | 交换机 ID 列表 |
| `Volume.AgenticBucketVolumeConfig` | `*AgenticBucketVolumeConfigInfo` | 可缺 | Agentic Bucket 配置 |
| `Volume.AgenticBucketVolumeConfig.AgenticBucket` | `*string` | 可缺 | 关联的 Agentic Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketName` | `*string` | 可缺 | 存放数据的 OSS Bucket 名称 |
| `Volume.AgenticBucketVolumeConfig.BucketPath` | `*string` | 可缺 | 卷对应的 Bucket 内路径 |
| `Volume.AgenticBucketVolumeConfig.Endpoint` | `*string` | 可缺 | Bucket 的访问地址 |
| `Volume.AgenticBucketVolumeConfig.ReadOnly` | `*bool` | 可缺 | 是否以只读方式挂载卷 |
| `Volume.JuiceFSVolumeConfig` | `*JuiceFSVolumeConfigInfo` | 可缺 | JuiceFS 存储配置 |
| `Volume.JuiceFSVolumeConfig.Name` | `*string` | 可缺 | 名称 |
| `Volume.JuiceFSVolumeConfig.BaseURL` | `*string` | 可缺 | 服务地址 |
| `Volume.JuiceFSVolumeConfig.Token` | `*string` | 可缺 | 仅在服务回包提供时可读。 |
| `Volume.JuiceFSVolumeConfig.RemoteDir` | `*string` | 可缺 | 卷对应的远端目录 |
| `Volume.JuiceFSVolumeConfig.Args` | `[]string` | 可缺 | 参数列表 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Volume.Update(ctx, sandbox.UpdateVolumeRequest{
    TeamID: teamID, VolumeID: volumeID,
    OSSVolumeConfig: &sandbox.OSSVolumeConfig{
        BucketName: sandbox.Ptr(bucketName), Endpoint: sandbox.Ptr(ossEndpoint),
        BucketPath: sandbox.Ptr("/" + marker + "/output/"), ReadOnly: sandbox.Ptr(true),
    },
})
if err != nil { return err }
mount := result.Volume.OSSVolumeConfig
if mount != nil && mount.BucketPath != nil && mount.ReadOnly != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *mount.BucketPath, *mount.ReadOnly)
}
```

**实际输出**

```text
200 /<目录名>/output/ true
```

### Volume.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `TeamID` | `string` | 必填 | Team ID |
| `VolumeID` | `string` | 必填 | 卷 ID |

**出参**

返回 `*sandbox.OperationSuccessResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 状态码 |
| `ResponseMetadata.RequestID` | `string` | 服务提供时 | 本次 HTTP 请求 ID。省略时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 可为空 | 该次响应保留的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可为空 | 该次响应外层提供的额外字段 |
| `ExtraFields` | `map[string]any` | 可为空 | 响应正文中附加的服务字段，按原键读取 |

本次 HTTP 状态码和请求 ID 分别读取 `result.ResponseMetadata.StatusCode`、`result.ResponseMetadata.RequestID`。

**调用**

```go
result, err := client.Volume.Delete(ctx, sandbox.DeleteVolumeRequest{TeamID: teamID, VolumeID: volumeID})
if err != nil { return err }
if result.Message != nil {
    fmt.Println(result.ResponseMetadata.StatusCode, *result.Message)
}
```

**实际输出**

```text
200 success
```
