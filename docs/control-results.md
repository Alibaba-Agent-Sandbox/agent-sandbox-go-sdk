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

Go 客户端在杭州创建了默认 2 核、4096 MB 的模板。`teamID`、`name`、`image`、`token` 和 `marker` 为本次调用的实际值，示例已脱敏。

```go
result, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
    TeamID: teamID, Name: name, ClientToken: sandbox.Ptr(token),
    RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{
        CPU: sandbox.Ptr(float32(2)), MemorySize: sandbox.Ptr(int32(4096)),
    }),
    BuildConfig: sandbox.TemplateBuildConfig{Image: image, OSType: sandbox.Ptr("linux-amd64")},
    ResourceTags: []sandbox.CreateTemplateResourceTagsItem{{
        TagKey: sandbox.Ptr("sdk-multisize-test"), TagValue: sandbox.Ptr(marker),
    }},
})
```

返回 `*sandbox.TemplateCreateResult`。下列两行分别显示本次创建的 `result.Template.TemplateID`（已脱敏），以及复用同一请求后，两次返回的 `Template.TemplateID` 是否相同。

```text
<default-id>
true
```

按这个 ID 查询全部规格和启动实例的示例见[多规格模板](template-profiles.md)。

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

## 多规格模板的 ID 和操作结果

`id4` 是 4 核档的物理 ID，表中 ID 已脱敏。

| 调用 | 本次返回 |
| --- | --- |
| `client.Template.ResolveID(ctx, sandbox.ResolveTemplateIDRequest{TeamID: teamID, TemplateID: id4})` | `"<default-id>"`，类型为 `string` |
| `client.Template.ResolveID(ctx, sandbox.ResolveTemplateIDRequest{TeamID: teamID, TemplateID: id4, CPU: sandbox.Ptr(float32(4)), MemorySize: sandbox.Ptr(int32(8192))})` | `"<physical-4c-id>"`，即传入的 `id4` |

原来显式配置了 `TemplateProfileStore` 的应用，还可以读取并操作之前的创建或删除任务。

| 调用 | 返回 |
| --- | --- |
| `createOp, err := client.Template.GetOperation(ctx, sandbox.GetTemplateOperationRequest{TeamID: teamID, OperationID: createOperationID})` | `createOp.State == "creating"`，`createOp.Members[0].OperationState == "done"`，`createOp.Members[0].TemplateID == "<default-id>"` |
| `deleteOp.Resume(ctx)` | 实际结果类型为 `*sandbox.OperationSuccessResult`，`*result.Code == "200"`，`*result.Message == "success"` |
| `createOp.Cancel(ctx)` | 已创建的默认档被删除。返回 `*sandbox.OperationSuccessResult`，`*result.Code == "200"`，`*result.Message == "success"` |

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

## TemplateCache.Create

入参

```json
{"teamId": "<redacted>","templateId": "<redacted>"}
```

返回 `*sandbox.TemplateCacheCreateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "templateCache": {
    "createdTime": "<redacted>",
    "imageDigest": "<redacted>",
    "imageSizeMB": 587,
    "progress": 0,
    "readyTime": "",
    "status": "creating",
    "statusReason": "<redacted>",
    "teamId": "<redacted>",
    "templateId": "<redacted>"
  }
}
```

## TemplateCache.List

入参

```json
{"teamId": "<redacted>","templateId": "<redacted>"}
```

返回 `*sandbox.TemplateCachePage`

```json
{
  "code": "200",
  "maxResults": 20,
  "message": "success",
  "requestId": "<redacted>",
  "templateCaches": [
    {
      "createdTime": "<redacted>",
      "imageDigest": "<redacted>",
      "imageSizeMB": 587,
      "progress": 100,
      "readyTime": "<redacted>",
      "status": "ready",
      "statusReason": "",
      "teamId": "<redacted>",
      "templateId": "<redacted>"
    }
  ]
}
```

## TemplateCache.GetInfo

入参

```json
{"teamId": "<redacted>","templateId": "<redacted>"}
```

返回 `*sandbox.TemplateCacheGetResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "templateCache": {
    "createdTime": "<redacted>",
    "imageDigest": "<redacted>",
    "imageSizeMB": 587,
    "progress": 0,
    "readyTime": "",
    "status": "creating",
    "statusReason": "<redacted>",
    "teamId": "<redacted>",
    "templateId": "<redacted>"
  }
}
```

## TemplateCache.Delete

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

## WarmPool.Create

入参

```json
{"capacityPolicy": {"minReadySandboxes": 0},"teamId": "<redacted>","templateId": "<redacted>"}
```

返回 `*sandbox.WarmPoolCreateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "warmPool": {
    "capacityPolicy": {
      "minReadySandboxes": 0,
      "scheduledPolicies": []
    },
    "deleting": false,
    "teamId": "<redacted>",
    "templateId": "<redacted>"
  }
}
```

## WarmPool.List

入参

```json
{"maxResults": 100,"teamId": "<redacted>"}
```

返回 `*sandbox.WarmPoolPage`

```json
{
  "code": "200",
  "message": "success",
  "nextToken": null,
  "requestId": "<redacted>",
  "warmPools": [
    {
      "capacityPolicy": {
        "minReadySandboxes": 0,
        "scheduledPolicies": []
      },
      "deleting": false,
      "teamId": "<redacted>",
      "templateId": "<redacted>"
    }
  ]
}
```

## WarmPool.GetInfo

入参

```json
{"teamId": "<redacted>","templateId": "<redacted>"}
```

返回 `*sandbox.WarmPoolGetResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "warmPool": {
    "capacityObservedTime": "<redacted>",
    "capacityPolicy": {
      "minReadySandboxes": 0,
      "scheduledPolicies": []
    },
    "currentError": null,
    "deleting": false,
    "preparing": 0,
    "ready": 0,
    "releasing": 0,
    "sourceUnavailable": false,
    "targetCapacity": 0,
    "teamId": "<redacted>",
    "templateId": "<redacted>"
  }
}
```

## WarmPool.Update

入参

```json
{"capacityPolicy": {"minReadySandboxes": 1},"teamId": "<redacted>","templateId": "<redacted>"}
```

返回 `*sandbox.WarmPoolUpdateResult`

```json
{
  "code": "200",
  "message": "success",
  "requestId": "<redacted>",
  "warmPool": {
    "capacityPolicy": {
      "minReadySandboxes": 1,
      "scheduledPolicies": []
    },
    "deleting": false,
    "teamId": "<redacted>",
    "templateId": "<redacted>"
  }
}
```

## WarmPool.Delete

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
