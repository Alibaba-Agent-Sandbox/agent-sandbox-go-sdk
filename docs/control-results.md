# 控制方法调用示例与返回值

以下示例来自 Go 客户端在杭州的实际调用。输入和返回值以 Go 类型的 JSON 表示，ID、凭据、镜像地址等值已替换为 `<redacted>`。对象中的 `null`、空数组、空对象和数值均取自对应调用。创建、连接实例时，JSON 来自所返回的 `sb.Result`。完整字段和 Go 调用写法见[控制方法](control.md)。

## Sandbox.Create

入参

```json
{"metadata": {"go-sdk-test": "<redacted>"},"network": {"allowPublicTraffic": false},"teamId": "<redacted>","templateId": "<redacted>","timeout": 1200}
```

返回 `*sandbox.Sandbox`

```json
{
  "requestId": "<redacted>",
  "sandbox": {
    "accessToken": "<redacted>",
    "domain": "<redacted>",
    "sandboxId": "<redacted>",
    "templateId": "<redacted>",
    "trafficAccessToken": "<redacted>"
  }
}
```

## Sandbox.List

入参

```json
{"maxResults": 100,"state": ["running"],"teamId": "<redacted>"}
```

返回 `*sandbox.SandboxPage`

```json
{
  "requestId": "<redacted>",
  "sandboxes": [
    {
      "cpu": 2,
      "endAt": "<redacted>",
      "metadata": {
        "go-sdk-test": "<redacted>"
      },
      "sandboxId": "<redacted>",
      "startedAt": "<redacted>",
      "state": "running",
      "templateId": "<redacted>"
    },
    {
      "cpu": 2,
      "endAt": "<redacted>",
      "metadata": {
        "go-sdk-test": "<redacted>"
      },
      "sandboxId": "<redacted>",
      "startedAt": "<redacted>",
      "state": "running",
      "templateId": "<redacted>"
    }
  ]
}
```

## Sandbox.GetInfo

入参

```json
{"sandboxId": "<redacted>","teamId": "<redacted>"}
```

返回 `*sandbox.SandboxInfo`

```json
{
  "autoResume": false,
  "cpu": 2,
  "endAt": "<redacted>",
  "metadata": {
    "go-sdk-test": "<redacted>"
  },
  "network": {
    "allowInternetAccess": true,
    "allowPublicTraffic": false
  },
  "onTimeout": "kill",
  "sandboxId": "<redacted>",
  "startedAt": "<redacted>",
  "state": "running",
  "templateId": "<redacted>"
}
```

## Sandbox.Update

入参

```json
{"sandboxId": "<redacted>","teamId": "<redacted>","timeout": 1200}
```

返回 `*sandbox.SandboxInfo`

```json
{}
```

## Sandbox.Pause

入参

```json
{"sandboxId": "<redacted>","teamId": "<redacted>"}
```

返回 `*sandbox.OperationSuccessResult`

```json
{}
```

## Sandbox.Connect

入参

```json
{"sandboxId": "<redacted>","teamId": "<redacted>"}
```

返回 `*sandbox.Sandbox`

```json
{
  "requestId": "<redacted>",
  "sandbox": {
    "accessToken": "<redacted>",
    "domain": "<redacted>",
    "sandboxId": "<redacted>",
    "templateId": "<redacted>",
    "trafficAccessToken": "<redacted>"
  }
}
```

## Sandbox.Kill

入参

```json
{"sandboxId": "<redacted>","teamId": "<redacted>"}
```

返回 `*sandbox.OperationSuccessResult`

```json
{}
```

## Template.Create

以下为杭州同一模板的七次 SDK 调用。示例用 `<T1>`、`<T2>`、`<T3>` 代替模板 ID，`<S1>` 代替实例 ID。创建时指定 2 核、4096 MB，生成三档。各方法的完整输入和返回类型见[方法手册](control.md)。

| Go 调用和输入 | 实际返回字段 |
| --- | --- |
| `client.Template.Create(ctx, req)`，`req.RuntimeConfig` 中 CPU 为 2、MemorySize 为 4096 | `result.Template.TemplateID` 为 `"<T1>"`。按 `CPU, MemorySize, TemplateID` 读取 `result.Template.Profiles`，依次为 `2, 4096, "<T1>"`、`4, 8192, "<T2>"`、`8, 16384, "<T3>"` |
| `client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{TeamID: teamID, TemplateID: id})`，`id` 为 `<T2>` | `result.Template.TemplateID` 为 `"<T1>"`，各档的 `Status.State` 均为 `"ready"` |
| `client.Template.List(ctx, req)`，按本次创建时设置的资源标签筛选 | `len(page.Templates)` 为 `1`，`page.Templates[0].TemplateID` 为 `"<T1>"` |
| `client.Sandbox.Create(ctx, req)`，`TemplateName` 为创建时的公开名称，CPU 为 4、MemorySize 为 8192 | `sb.SandboxID` 为 `"<S1>"`，`*sb.Result.Sandbox.TemplateID` 为 `"<T1>"`。运行 `printf ready` 得到 `Stdout == "ready"`、`ExitCode == 0` |
| `client.Sandbox.List(ctx, req)`，`TemplateID` 为 `<T2>`，`State` 为 `[]string{"running"}` | 匹配项的 `SandboxID`、`TemplateID`、`State` 分别指向 `"<S1>"`、`"<T1>"`、`"running"` |
| `client.Template.Update(ctx, req)`，以 `<T2>` 为模板 ID，将 `AllowInternetAccess` 设为 `false` | `result.Template.TemplateID` 为 `"<T1>"`，`*result.Code` 为 `"200"`。按三个原 ID 读取的出网设置均为 `false` |
| `client.Template.Delete(ctx, sandbox.DeleteTemplateRequest{TeamID: teamID, TemplateID: id})`，`id` 为 `<T1>` | `*result.Code` 为 `"200"`，返回请求 ID。按三个原 ID 分别查询均返回 404 |

[创建模板与启动实例的完整示例](template-profiles.md#创建模板)

## Template.List

入参

```json
{"maxResults": 100,"resourceTags": [{"tagKey": "<redacted>","tagValue": "<redacted>"}],"teamId": "<redacted>"}
```

返回 `*sandbox.TemplatePage`

```json
{
  "code": "200",
  "maxResults": 100,
  "message": "success",
  "requestId": "<redacted>",
  "templates": [
    {
      "buildConfig": {
        "image": "<redacted>",
        "installStorageClients": false,
        "osType": "<redacted>"
      },
      "createdTime": "<redacted>",
      "name": "<redacted>",
      "resourceGroupId": "<redacted>",
      "resourceTags": [
        {
          "tagKey": "<redacted>",
          "tagValue": "<redacted>"
        }
      ],
      "runtimeConfig": {
        "allowInternetAccess": true,
        "cpu": 1,
        "diskSize": 15360,
        "memorySize": 2048
      },
      "status": {
        "finishedAt": "<redacted>",
        "state": "ready"
      },
      "teamId": "<redacted>",
      "teamName": "<redacted>",
      "templateId": "<redacted>",
      "templateType": "default"
    }
  ]
}
```

## Template.GetInfo

入参

```json
{"teamId": "<redacted>","templateId": "<redacted>"}
```

返回 `*sandbox.TemplateGetResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "template": {
    "buildConfig": {
      "image": "<redacted>",
      "installStorageClients": false
    },
    "createdTime": "<redacted>",
    "name": "<redacted>",
    "resourceGroupId": "<redacted>",
    "resourceTags": [
      {
        "tagKey": "<redacted>",
        "tagValue": "<redacted>"
      }
    ],
    "runtimeConfig": {
      "cpu": 1,
      "diskSize": 15360,
      "memorySize": 2048
    },
    "status": {
      "state": "building"
    },
    "teamId": "<redacted>",
    "teamName": "<redacted>",
    "templateId": "<redacted>",
    "templateType": "default"
  }
}
```

## Template.Update

以下示例修改固定模板的内存。更新多规格模板时省略 `RuntimeConfig.CPU` 和 `RuntimeConfig.MemorySize`。

入参

```json
{"runtimeConfig": {"memorySize": 3072},"teamId": "<redacted>","templateId": "<redacted>"}
```

返回 `*sandbox.TemplateUpdateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "template": {
    "templateId": "<redacted>"
  }
}
```

## Template.Delete

入参

```json
{"teamId": "<redacted>","templateId": "<redacted>"}
```

返回 `*sandbox.OperationSuccessResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>"
}
```

## Team.Create

入参

```json
{"description": "<redacted>","name": "<redacted>"}
```

返回 `*sandbox.TeamCreateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "team": {
    "allowUpdateTeamName": true,
    "createdTime": "<redacted>",
    "description": "<redacted>",
    "name": "<redacted>",
    "readOnly": false,
    "resourceGroupId": "<redacted>",
    "status": "active",
    "teamId": "<redacted>",
    "userId": "<redacted>"
  }
}
```

## Team.List

入参

```json
{"maxResults": 1}
```

返回 `*sandbox.TeamPage`

```json
{
  "code": "200",
  "maxResults": 1,
  "message": "success",
  "nextToken": "<redacted>",
  "requestId": "<redacted>",
  "teams": [
    {
      "allowUpdateTeamName": true,
      "createdTime": "<redacted>",
      "description": "",
      "name": "<redacted>",
      "readOnly": false,
      "resourceGroupId": "<redacted>",
      "status": "active",
      "teamId": "<redacted>",
      "userId": "<redacted>"
    }
  ],
  "total": 2
}
```

## Team.GetInfo

入参

```json
{"teamId": "<redacted>"}
```

返回 `*sandbox.TeamGetResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "team": {
    "allowUpdateTeamName": true,
    "createdTime": "<redacted>",
    "description": "<redacted>",
    "name": "<redacted>",
    "readOnly": false,
    "resourceGroupId": "<redacted>",
    "status": "active",
    "teamId": "<redacted>",
    "userId": "<redacted>"
  }
}
```

## Team.Update

入参

```json
{"description": "<redacted>","teamId": "<redacted>"}
```

返回 `*sandbox.TeamUpdateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "team": {
    "allowUpdateTeamName": true,
    "createdTime": "<redacted>",
    "description": "<redacted>",
    "name": "<redacted>",
    "readOnly": false,
    "resourceGroupId": "<redacted>",
    "status": "active",
    "teamId": "<redacted>",
    "userId": "<redacted>"
  }
}
```

## Team.Delete

入参

```json
{"teamId": "<redacted>"}
```

返回 `*sandbox.OperationSuccessResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>"
}
```

## APIKey.List

入参

```json
{"maxResults": 1,"teamId": "<redacted>"}
```

返回 `*sandbox.APIKeyPage`

```json
{
  "apiKeys": [
    {
      "apiKeyId": "<redacted>",
      "apiKeyMask": "<redacted>",
      "createdTime": "<redacted>",
      "ipBlacklist": [],
      "ipWhitelist": [],
      "lastUsedTime": "<redacted>",
      "name": "<redacted>",
      "resourceGroupId": "<redacted>",
      "source": "<redacted>",
      "status": "active",
      "teamId": "<redacted>",
      "teamName": "<redacted>",
      "userId": "<redacted>",
      "username": ""
    }
  ],
  "code": "200",
  "maxResults": 1,
  "message": "success",
  "requestId": "<redacted>"
}
```

## APIKey.GetInfo

入参

```json
{"apiKeyId": "<redacted>","teamId": "<redacted>"}
```

返回 `*sandbox.APIKeyGetResult`

```json
{
  "apiKey": {
    "apiKeyId": "<redacted>",
    "apiKeyMask": "<redacted>",
    "apiKeyValue": "<redacted>",
    "createdTime": "<redacted>",
    "ipBlacklist": [],
    "ipWhitelist": [],
    "lastUsedTime": "<redacted>",
    "name": "<redacted>",
    "resourceGroupId": "<redacted>",
    "source": "<redacted>",
    "status": "active",
    "teamId": "<redacted>",
    "teamName": "<redacted>",
    "userId": "<redacted>",
    "username": ""
  },
  "code": "200",
  "message": "success",
  "requestId": "<redacted>"
}
```

## Quota.List

入参

```json
{"maxResults": 100}
```

返回 `*sandbox.QuotaPage`

```json
{
  "code": "200",
  "maxResults": 100,
  "message": "success",
  "quotas": [],
  "requestId": "<redacted>"
}
```

## Quota.GetInfo

入参

```json
{"teamId": "<redacted>"}
```

返回 `*sandbox.QuotaGetResult`

```json
{
  "code": "200",
  "message": "success",
  "quota": {
    "instanceCount": 1,
    "tagValue": "<redacted>"
  },
  "requestId": "<redacted>",
  "usage": {
    "cpu": 0,
    "createSandboxConcurrency": 0,
    "createSnapshotConcurrency": 0,
    "instanceCount": 0,
    "memorySize": 0,
    "pauseConcurrency": 0,
    "resumeConcurrency": 0
  }
}
```

## Quota.Update

入参

```json
{"instanceCount": 1,"teamId": "<redacted>"}
```

返回 `*sandbox.QuotaUpdateResult`

```json
{
  "code": "200",
  "message": "success",
  "quota": {
    "instanceCount": 1,
    "tagValue": "<redacted>"
  },
  "requestId": "<redacted>"
}
```

## Quota.Delete

入参

```json
{"teamId": "<redacted>"}
```

返回 `*sandbox.OperationSuccessResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>"
}
```

## Volume.List

入参

```json
{"maxResults": 1,"teamId": "<redacted>"}
```

返回 `*sandbox.VolumePage`

```json
{
  "code": "200",
  "maxResults": 1,
  "message": "success",
  "requestId": "<redacted>",
  "volumes": []
}
```

## Snapshot.Create

入参

```json
{"name": "<redacted>","sandboxId": "<redacted>","teamId": "<redacted>"}
```

返回 `*sandbox.SnapshotCreateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "snapshot": {
    "cpuCount": 2,
    "createdTime": "<redacted>",
    "expiredTime": "<redacted>",
    "memoryMB": 2048,
    "name": "<redacted>",
    "resourceGroupId": "<redacted>",
    "resourceTags": [],
    "snapshotId": "<redacted>",
    "sourceSandboxId": "<redacted>",
    "status": "Available",
    "tag": "<redacted>",
    "teamId": "<redacted>",
    "teamName": "<redacted>",
    "userId": "<redacted>"
  }
}
```

## Snapshot.List

入参

```json
{"name": "<redacted>","sandboxId": "<redacted>","teamId": "<redacted>"}
```

返回 `*sandbox.SnapshotPage`

```json
{
  "maxResults": 20,
  "nextToken": "",
  "snapshots": [
    {
      "cpuCount": 2,
      "createdTime": "<redacted>",
      "expiredTime": "<redacted>",
      "memoryMB": 2048,
      "name": "<redacted>",
      "resourceGroupId": "<redacted>",
      "resourceTags": [],
      "snapshotId": "<redacted>",
      "sourceSandboxId": "<redacted>",
      "status": "Available",
      "tag": "<redacted>",
      "teamId": "<redacted>",
      "teamName": "<redacted>",
      "userId": "<redacted>"
    }
  ]
}
```

## Snapshot.GetInfo

入参

```json
{"snapshotId": "<redacted>","teamId": "<redacted>"}
```

返回 `*sandbox.SnapshotGetResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "snapshot": {
    "cpuCount": 2,
    "createdTime": "<redacted>",
    "expiredTime": "<redacted>",
    "memoryMB": 2048,
    "name": "<redacted>",
    "resourceGroupId": "<redacted>",
    "resourceTags": [],
    "snapshotId": "<redacted>",
    "sourceSandboxId": "<redacted>",
    "status": "Available",
    "tag": "<redacted>",
    "teamId": "<redacted>",
    "teamName": "<redacted>",
    "userId": "<redacted>"
  }
}
```

## Snapshot.Delete

入参

```json
{"snapshotId": "<redacted>","teamId": "<redacted>"}
```

返回 `*sandbox.OperationSuccessResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>"
}
```
