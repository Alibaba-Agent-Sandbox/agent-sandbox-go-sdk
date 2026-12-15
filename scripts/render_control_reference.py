"""Render Chinese Go control method tables from the public API and user-facing field notes."""

import json

ORDER = [
    "Sandbox",
    "Template",
    "Team",
    "APIKey",
    "Quota",
    "Volume",
    "Snapshot",
    "CustomDomain",
    "ResourceGroup",
    "Metrics",
    "ResourceUsage",
]
METHODS = [
    "Create",
    "List",
    "GetInfo",
    "Update",
    "Pause",
    "Connect",
    "Kill",
    "AllocateL4Endpoint",
    "Reset",
    "Delete",
    "Change",
]
RESOURCE = {
    "Sandbox": "运行实例",
    "Template": "模板",
    "Team": "团队",
    "APIKey": "团队凭据",
    "Quota": "团队配额",
    "Volume": "挂载卷",
    "Snapshot": "实例快照",
    "CustomDomain": "自定义域名", "ResourceGroup": "移动团队资源组",
    "Metrics": "监控指标", "ResourceUsage": "资源用量",
}
NOTES = {
    "preview": {
        "CreateSandbox": "TemplateID、TemplateName、SnapshotName 必须选一项。按模板启动时，填写或查到的模板 ID 不能是 UUID。实例的 CPU 和内存在模板上设置。",
        "UpdateSandbox": "Timeout 和 Network 每次只能修改一项。成功时返回的 SandboxInfo 可以没有实例字段。",
        "AllocateSandboxL4Endpoint": "需要已开通入站 VPC 的团队和已设置入站网络的实例。",
        "CreateTemplate": "普通模板在 RuntimeConfig 中设置 CPU 和内存。创建成功后从 result.Template.TemplateID 读取模板 ID。",
        "UpdateTemplate": "适用于普通模板。",
        "DeleteTeam": "团队仍有资源时，删除可能返回冲突错误。",
        "DeleteApiKey": "删除前须将状态设为 inactive。",
    },
    "target": {
        "CreateCustomDomain": """以 `sandbox.example.com` 为基础域名时，在 DNS 服务中添加两条 CNAME 记录。

| DNS 记录名 | CNAME 目标 |
| --- | --- |
| `api.sandbox.example.com` | 平台为本地域分配的控制链路 CNAME |
| `*.sandbox.example.com` | 平台为本账号、本地域分配的数据链路 CNAME |

创建时填写非空证书名，提供覆盖通配符域名的 PEM 证书链和匹配的未加密 RSA 私钥。下例省略 `TLSConfig`，使用服务默认配置。[阿里云自定义域名说明](https://help.aliyun.com/zh/agent-sandbox/custom-domain-name)""",
        "CreateSandbox": """TemplateID、TemplateName、SnapshotID、SnapshotName 必须选一项。

`CPU` 和 `MemorySize` 可同时填写，按已有模板的实际规格选择物理模板 ID。普通模板须匹配指定规格；已有多规格模板按云端标签选择匹配档。按 ID 选档需要 `sandbox:GetTemplate`，跨档或按名称选档还需要 `sandbox:ListTemplates`；名称查询会读取模板分页，候选缺少规格时再读取详情。两项均省略时直接提交原始模板或快照来源，不增加选档查询。这两个选项不会作为 CPU、内存字段发送给创建实例接口，也不会新建模板。仅传一项、快照来源附带规格或无法唯一选档时不创建实例。回执保留服务返回的物理模板 ID。[选档调用示例](template-to-sandbox.md#按已有模板规格创建实例)""",
        "UpdateTemplate": "清除可空配置字段时，显式传 Null 对应类型。",
    },
}


def required_output_paths(shape, schemas, go_name, prefix=""):
    if "$ref" in shape:
        return required_output_paths(
            schemas[shape["$ref"].split("/")[-1]], schemas, go_name, prefix
        )
    keys = {prefix + go_name(k) for k in shape.get("required", [])}
    for part in shape.get("allOf", []):
        keys |= required_output_paths(part, schemas, go_name, prefix)
    for key, value in shape.get("properties", {}).items():
        keys |= required_output_paths(
            value, schemas, go_name, prefix + go_name(key) + "."
        )
    if "items" in shape:
        keys |= required_output_paths(
            shape["items"], schemas, go_name, prefix.rstrip(".") + "[]."
        )
    return keys


REGIONAL_OBSERVATIONS = {
    "CreateCustomDomain": """```text
api.sandbox.example.com 示例域名
200 true
```""",
    "ListCustomDomains": """```text
api.sandbox.example.com 示例域名
200 true
```

本次创建后首次查询列表尚未找到该域名，随后用相同条件在第 1 页读到了它。要继续读取，请使用 `page.NextPage(ctx)`。杭州另一次按每页 1 条读取第 1 页时得到 HTTP 200，列表为空，请求 ID 有值。""",
    "GetCustomDomain": """```text
api.sandbox.example.com 示例域名
200 true
```

杭州查询一个未注册的域名时返回 HTTP 404，错误类型为 `*sandbox.APIError`，`Code` 为 `NotFound`，`RequestID` 有值。""",
    "UpdateCustomDomain": """```text
api.sandbox.example.com 更新后的示例域名
200 true
```

用创建时的通配符域名再次调用 `GetInfo`，读到了更新后的描述。""",
    "DeleteCustomDomain": """```text
200 true
```

删除后再次查询该域名得到 HTTP 404 和 `NotFound`，随后查列表也找不到该域名。DNS 记录仍由域名持有者管理。""",
    "GetMetricData": "在杭州按一个 Team 查询 `cpuUsedCores`、设置 60 秒周期时，调用返回 HTTP 200，包含 1 个指标结果，请求 ID 有值。",
    "GetResourceUsage": "在杭州按一个 Team 查询最近两个已结束的 UTC 整点小时，指定 `activeVCPU` 和 `Hour` 时，调用返回 HTTP 200。该时段有 0 个用量分组，请求 ID 有值。",
}

DOMAIN_OUTPUT = {
    "CertConfig": "域名使用的 HTTPS 证书配置",
    "Description": "自定义域名的描述",
    "CreatedAt": "域名的创建时间，Unix 时间戳，单位为毫秒",
    "UpdatedAt": "域名的最后更新时间，Unix 时间戳，单位为毫秒",
}
REGIONAL_OUTPUT = {
    "RegionalResourceUsageInfo": {
        "StartTime": "请求区间的起点，包含该时刻",
        "EndTime": "请求区间的终点，不包含该时刻",
    },
    "RegionalResourceUsageInfoGroupsItem": {
        "Dimensions": "本组用量对应的 Team、模板、快照或沙箱版本",
    },
    "RegionalResourceUsageInfoGroupsItemItemsItem": {
        "Unit": "用量单位。CPU 为 CoreSecond（核秒），内存和磁盘为 GiBSecond（GiB 秒）",
        "Total": "整个查询区间的累计用量，可省略。零表示累计用量为零",
    },
    "RegionalResourceUsageInfoGroupsItemItemsItemBucketsItem": {
        "StartTime": "这段用量统计的开始时间，包含此时刻",
        "EndTime": "这段用量统计的结束时间，区间不含此时刻",
    },
    "RegionalMetricDataInfo": {
        "StartTime": "时序查询的开始时间，包含此时刻",
        "EndTime": "时序查询的结束时间，区间不含此时刻",
    },
    "CustomDomainPage": {
        "Total": "匹配查询的域名总数",
    },
}

def example_call(models, resource, method, action, req, args, mode, allowed):
    # A request example uses real Go field types. Replace identifiers and service-owned values
    # with variables, so readers do not mistake sample IDs or storage endpoints for live ones.
    ids = {
        "teamId": "teamID",
        "teamID": "teamID",
        "sandboxId": "sandboxID",
        "templateId": "templateID",
        "snapshotId": "snapshotID",
        "volumeId": "volumeID",
        "apiKeyId": "apiKeyID",
    }
    values = {k: v for k, v in args.items() if k in allowed and k != "nextToken"}
    if method == "List":
        values = {k: v for k, v in values.items() if k in ("teamId", "maxResults")}
    if resource == "CustomDomain":
        if method == "List":
            values = {"pageNumber": 1, "pageSize": 50}
        elif method == "Create":
            values = {
                "domainName": "example", "description": "示例域名",
                "certConfig": {"certName": "sdk-domain-acceptance", "certificate": "cert", "privateKey": "key"},
            }
        elif method == "Update":
            values = {"domainName": "example", "description": "更新后的示例域名"}
        ids.update(domainName="domainName", certificate="string(certificatePEM)", privateKey="string(privateKeyPEM)")
    if resource == "Metrics":
        values = {"teamID": "t", "metricNames": ["cpuUsedCores"], "period": 60}
    if resource == "ResourceUsage":
        values = {"teamID": "t", "usageNames": ["activeVCPU"], "granularity": "Hour", "startTime": "start", "endTime": "end"}
        ids.update(startTime="startTime", endTime="endTime")
    if resource == "ResourceGroup":
        ids.update(resourceId="teamID", newResourceGroupId="resourceGroupID")
    if action == "CreateTemplate":
        values = {
            "teamId": "t",
            "name": "report-template",
            "buildConfig": {"image": "image"},
            "runtimeConfig": {"cpu": 2, "memorySize": 4096},
        }
    elif action == "UpdateTemplate":
        values = {
            "teamId": "t",
            "templateId": "tpl",
            "runtimeConfig": {"memorySize": 4096},
        }
    elif action == "CreateSandbox":
        values = {"teamId": "t", "templateId": "tpl", "timeout": 120}
    elif action in ("PauseSandbox", "ConnectSandbox") and mode == "preview":
        values.pop("memory", None)
    elif action == "UpdateApiKey":
        values = {"teamId": "t", "apiKeyId": "key", "name": "reports-reader"}
    if action in ("CreateVolume", "UpdateVolume"):
        values["ossVolumeConfig"] = {
            "endpoint": "ossEndpoint",
            "bucketName": "bucketName",
        }
        values["role"] = "roleARN"

    def render_value(t, key, value):
        qualified = "sandbox." + t if t in models.structs else t
        if t.startswith("Optional["):
            inner = t[9:-1]
            if value is None:
                return (
                    "sandbox.Null["
                    + ("sandbox." if inner in models.structs else "")
                    + inner
                    + "]()"
                )
            return "sandbox.Some(" + render_value(inner, key, value) + ")"
        if t.startswith("*"):
            inner = t[1:]
            v = render_value(inner, key, value)
            return "&" + v if inner in models.structs else "sandbox.Ptr(" + v + ")"
        if t.startswith("[]"):
            inner = t[2:]
            return (
                "[]"
                + ("sandbox." if inner in models.structs else "")
                + inner
                + "{"
                + ", ".join(render_value(inner, key, v) for v in value)
                + "}"
            )
        if t in models.structs:
            members = [
                go + ": " + render_value(typ, k, value[k])
                for go, typ, k, _ in models.structs[t]
                if k in value
            ]
            if t == "RegionalCertConfig":
                return qualified + "{\n        " + ",\n        ".join(members) + ",\n    }"
            return qualified + "{" + ", ".join(members) + "}"
        if t.startswith("map[string]"):
            return (
                t
                + "{"
                + ", ".join(
                    json.dumps(k) + ": " + json.dumps(v) for k, v in value.items()
                )
                + "}"
            )
        if key in ids:
            return ids[key]
        if value in ("image", "ossEndpoint", "bucketName", "roleARN"):
            return value
        if t in ("int32", "int64", "float32", "float64"):
            return t + "(" + str(value) + ")"
        return json.dumps(value, ensure_ascii=False)

    variable = (
        "sb"
        if action in ("CreateSandbox", "ConnectSandbox")
        else "page"
        if method == "List"
        else "result"
    )
    lines = [f"{variable}, err := client.{resource}.{method}(ctx, sandbox.{req}{{"]
    lines += [
        "    " + go + ": " + render_value(t, k, values[k]) + ","
        for go, t, k, _ in models.structs[req]
        if k in values
    ]
    return ["```go", *lines, "})", "```", ""]


RESOURCE_FILES = {
    "Sandbox": "sandbox", "Template": "template", "Team": "team", "APIKey": "api-key",
    "Quota": "quota", "Volume": "volume", "Snapshot": "snapshot", "CustomDomain": "custom-domain",
    "ResourceGroup": "resource-group", "Metrics": "metrics", "ResourceUsage": "resource-usage",
}


def resource_header(resource):
    lines = [f"# {resource}", "",
             "[控制方法与请求 ID](control.md) · [配置与权限](configuration.md) · [分页](pagination.md)", ""]
    if resource in ("Sandbox", "Template"):
        lines.extend(["[完整示例：从镜像创建模板、等待就绪、运行命令并清理](template-to-sandbox.md)", ""])
    if resource == "Template":
        lines.extend(["[镜像、构建步骤和就绪检查的配方写法](recipes.md)", ""])
    version = "2026-08-20" if resource in ("CustomDomain", "ResourceGroup", "Metrics", "ResourceUsage") else "2026-12-15"
    lines.extend([f"使用所选地域的 `{version}` 接口。表中业务取值和范围由服务端判定，嵌套字段的必填条件在填写父对象时生效。"
                  "示例中的 ID 和资源名称请换成自己的值。未附实际输出的示例仅展示调用和取值方式。", ""])
    return lines


def reference_pages(index, resources):
    """Keep old method links usable while distributing the reference by resource."""
    files = {}
    for name, lines in resources.items():
        filename = RESOURCE_FILES[name] + ".md"
        index.extend(["", f"## {name}", ""])
        for line in lines:
            if line.startswith("## "):
                method = line[3:].strip("`")
                anchor = method.lower().replace(".", "")
                index.extend([f'<a id="{anchor}"></a>', f'- [`{method}`]({filename}#{anchor})', ""])
        files[filename] = "\n".join(lines).strip() + "\n"
    files["control.md"] = "\n".join(index).strip() + "\n"
    return files

def render(root, models, ops, mode, schemas, go_name):
    reference = json.loads((root / "contracts/reference.zh.json").read_text())
    samples = {
        case["action"]: case["input"]
        for case in json.loads(
            (root / "internal/contract/testdata/operations.json").read_text()
        )
    }
    labels = reference["labels"]
    params = reference["inputs"][mode]
    order = sorted(ops, key=lambda x: (ORDER.index(x[1]), METHODS.index(x[2])))
    lines = [
        "# 控制方法、参数与返回值",
        "",
        "## 按任务查找方法",
        "",
        "方法都接受 `context.Context` 和一个请求结构。模块导入名为 `sandbox`。示例中的 ID、镜像地址 image、OSS 域名 ossEndpoint、存储桶 bucketName 和角色 roleARN 请替换为自己的值。",
        "",
        "域名、资源组变更、指标和资源用量使用所在地域的 Sandbox/2026-08-20 接口。", "",
        "| 入口 | 用途 | 方法 |",
        "| --- | --- | --- |",
    ]
    for res in ORDER:
        names = [f"[{m}]({RESOURCE_FILES[r]}.md#{r.lower()}{m.lower()})" for _, r, m, *_ in order if r == res]
        lines.append(f"| `client.{res}` | {RESOURCE[res]} | {', '.join(names)} |")
    lines += [
        "",
        "## 如何调用资源方法",
        "",
        "可选标量用 `sandbox.Ptr(value)`。字段类型为 `sandbox.Optional[T]` 时，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。JSON 中，切片和映射的零值表示省略，非 nil 的空切片或空映射显式传空。重复的查询参数按元素发送，空切片不产生查询项。",
        "",
        "`page, err := resource.List(ctx, req)` 返回首页。继续读取请调用 `page.NextPage(ctx)`，读完后返回 `io.EOF`。空页也可能带下一页游标。每一页可用 context 设置期限。从 `client.WithAPIHeaders(headers)` 返回的客户端调用 `List`，设置的请求头适用于每一页。用 `page.NextPage(ctx, overrides)` 覆盖本页的同名请求头，其他请求头继续发送。再调用 `NextPage(ctx)` 时沿用该客户端的设置。",
        "",
        "调用失败时检查返回的 error。每个结果对象的 `ResponseMetadata` 包含 `StatusCode int`、`RequestID string`、`Headers http.Header` 和 `EnvelopeFields map[string]any`。服务返回的其他允许字段保存在 `ExtraFields map[string]any`。表中的嵌套字段以父对象有值为前提，`[]` 表示列表中的一项。",
        "",
    ]
    lines.extend([
        "Team、ApiKey、Template、Sandbox、Volume 和 Snapshot 列表都可以用 `MaxResults` 指定每页条数，用 `NextToken` 续读。手动续读时保留原来的地域、Team、筛选条件和每页条数，原样传回上一页的非空游标。不要解析游标或在不同接口之间复用。CustomDomain 另支持按页码和每页条数查询。", "",
        "### 读取请求 ID 和公共响应信息", "",
        "创建或连接实例后读 `sb.Result.ResponseMetadata`。其他成功响应读 `result.ResponseMetadata`，列表首页和续页读 `page.ResponseMetadata`。每次成功响应的 `StatusCode`、`RequestID` 都对应这次 HTTP 请求。", "",
        "```go",
        "var apiErr *sandbox.APIError",
        "if errors.As(err, &apiErr) {",
        "    fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.RequestID)",
        "}",
        "```", "",
        "服务返回的业务码可从 `apiErr.Code` 读取字符串形式。从 `apiErr.RawCode` 可区分 JSON 字符串（`string`）和数字（`json.Number`）。服务省略业务码时这两个字段分别为 `\"\"` 和 `nil`。HTTP 状态码单独从 `apiErr.StatusCode` 读取。", "",
        "服务已响应但缺少必须字段时，`*sandbox.ContractError` 提供有问题的 `Field` 和收到的 `RequestID`。在发送前发现输入错误时没有云端请求 ID。实例内命令、文件和终端的错误使用相应的数据接口。[实例方法](data-examples.md)", "",
    ])
    index, resources = lines, {}
    current = None
    for action, resource, method, req, ret, fields in order:
        if resource != current:
            lines = resources[resource] = resource_header(resource)
            if resource == "CustomDomain":
                lines.extend(["以下 Go 示例使用新加坡地域端点 `https://sandbox.ap-southeast-1.aliyuncs.com`。示例以 `*.sandbox.example.com` 代替实际提交的通配符域名，描述也已脱敏。在这次调用中，服务返回 `api.sandbox.example.com`。各段中的 `domainName` 均为创建时提交的通配符域名，输出中的 `true` 表示本次响应带有请求 ID。", ""])
            current = resource
        bound = action in ("CreateSandbox", "ConnectSandbox")
        result = {
            "GetSandbox": "SandboxInfo",
            "UpdateSandbox": "SandboxInfo",
            "AllocateSandboxL4Endpoint": "L4EndpointInfo",
        }.get(action, ret)
        lines += [
            f"## {resource}.{method}",
            "",
            "**入参**",
            "",
        ]
        note = NOTES.get(mode, {}).get(action)
        if note:
            lines += [note, ""]
        lines += [
            "| 入参 | Go 类型 | 填写条件 | 含义和取值 |",
            "| --- | --- | --- | --- |",
        ]
        schema = schemas[("pre_" if mode == "preview" else "res_") + action]
        guaranteed = required_output_paths(schema, schemas, go_name)
        if action in ("GetSandbox", "UpdateSandbox", "AllocateSandboxL4Endpoint"):
            member = (
                "Endpoint." if action == "AllocateSandboxL4Endpoint" else "Sandbox."
            )
            guaranteed = {f[len(member) :] for f in guaranteed if f.startswith(member)}
        if mode == "preview":
            if action in ("CreateSandbox", "ConnectSandbox"):
                guaranteed.update(
                    ("Sandbox.SandboxID", "Sandbox.Domain", "Sandbox.AccessToken")
                )
            if action == "GetSandbox":
                guaranteed.update(("SandboxID", "State"))
            if action == "ListSandboxes":
                guaranteed.update(("Sandboxes[].SandboxID", "Sandboxes[].State"))
            if action in (
                "DescribeApiKey",
                "ResetApiKey",
                "UpdateApiKey",
                "CreateApiKey",
            ):
                guaranteed.add("APIKey.TeamID")
            if action == "GetTemplate":
                guaranteed.update(("Template.TeamID", "Template.TemplateType"))
            if action == "ListTemplates":
                guaranteed.update(("Templates[].TeamID", "Templates[].TemplateType"))
        if method == "List":
            arrays = {
                "Sandbox": "Sandboxes",
                "Template": "Templates",
                "Team": "Teams",
                "APIKey": "APIKeys",
                "Quota": "Quotas",
                "Volume": "Volumes",
                "Snapshot": "Snapshots",
                "CustomDomain": "CustomDomains",
            }
            guaranteed.add(arrays[resource])

        def unwrap(t):
            if t.startswith("Optional["):
                t = t[len("Optional[") : -1]
            return t.removeprefix("*").removeprefix("map[string]").removeprefix("[]")

        def collect(name, prefix="", root_input=False, output=False):
            for go, typ, wire, required in models.structs[name]:
                pos = prefix + go
                if (
                    root_input
                    and mode == "preview"
                    and wire not in params[action]
                ):
                    continue
                if (
                    output
                    and mode == "preview"
                    and pos in reference["previewAbsent"].get(action, [])
                ):
                    continue
                if (
                    mode == "preview"
                    and action == "CreateSandbox"
                    and pos.startswith("IAM.ManagedIdentity.OAuth")
                ):
                    continue
                if wire == "-":
                    continue
                shape = fields.get(wire) if root_input else None
                desc = (
                    params[action].get(wire, "") if root_input else ""
                ) or labels.get(go, "")
                if output:
                    desc = REGIONAL_OUTPUT.get(name, {}).get(go, desc)
                    if resource == "CustomDomain":
                        desc = DOMAIN_OUTPUT.get(go, desc)
                if action == "GetMetricData" and output and go == "Value":
                    desc = "该时刻的指标采样值，单位见 Unit"
                if name == "SnapshotInfo" and go == "MemoryMB":
                    desc = "创建快照时的内存规格"
                if not output and mode == "preview" and resource == "Template":
                    if pos == "RuntimeConfig.CPU":
                        desc = "vCPU 核数，至少 1 核，须为整核"
                    if pos == "RuntimeConfig.MemorySize":
                        desc = "内存容量，1 至 2,147,483,647 MB，实际可用规格取决于地域和模板"
                    if pos == "RuntimeConfig.AllowedVPCs" and method == "Update":
                        desc = "传空列表可清除入站 VPC 列表，不能传 null"
                if shape and (values := shape[1].get("enum")):
                    enum = "、".join(f"`{v}`" for v in values if v is not None)
                    if enum and mode == "target":
                        desc += "。可选 " + enum if desc else "可选 " + enum
                required_text = (
                    ("必返" if pos in guaranteed else "可缺")
                    if output
                    else ("必填" if required else "非必填")
                )
                if (
                    output
                    and mode == "preview"
                    and action == "UpdateSandbox"
                    and not prefix
                ):
                    continue
                if (
                    output
                    and mode == "preview"
                    and action == "CreateTemplate"
                    and pos.startswith("Template.")
                    and go != "TemplateID"
                ):
                    continue
                if not output and pos == "QoS" and mode == "preview":
                    continue
                if mode == "target" and not output and action == "CreateTemplate":
                    if pos == "BuildConfig.VPCConfig":
                        desc = "构建时访问镜像仓库的网络。Layer 填写此项时需提供以下三个字段"
                    elif pos.startswith("BuildConfig.VPCConfig."):
                        required_text = "普通模板非必填，Layer 模板必填"
                    elif pos == "BuildConfig.RegistryConfig.AuthConfig":
                        desc = "Layer 使用认证时同时传入用户名和密码。无需认证时可省略或传空对象"
                    elif pos.startswith("BuildConfig.RegistryConfig.CertConfig") or (
                        pos.startswith("BuildConfig.") and not pos.startswith(
                            ("BuildConfig.Image", "BuildConfig.RegistryConfig")
                        )
                    ):
                        required_text = "仅适用于 普通模板，" + required_text
                    elif pos == "TemplateType":
                        required_text = "普通模板非必填，Layer 模板必填"
                        desc = "普通模板可省略或传 default，创建 Layer 必须传 layer。Layer 的 BuildConfig 只接受 Image、VPCConfig 和 RegistryConfig"
                    elif pos == "QoS":
                        required_text = "仅适用于 Layer 模板，非必填"
                        desc = "当前服务合同仅为 Layer 声明空值，普通模板应省略。SDK 保留字符串和显式 null，由服务端判断是否接受"
                if mode == "target" and output and name == "TemplateInfo":
                    if go == "QoS":
                        required_text = "普通模板必返，Layer 模板省略"
                        desc = "套餐。取值为 economy、default、performance"
                    elif go == "TemplateType":
                        required_text = "必返"
                        desc = "模板类型，例如 `default`、`layer`。服务省略该字段或返回空字符串时按 `default` 读取，其他字符串原样保留"
                desc = desc.strip("。").replace("|", r"\|") or "—"
                lines.append(f"| `{pos}` | `{typ}` | {required_text} | {desc} |")
                inner = unwrap(typ)
                if inner in models.structs:
                    array = ("[host]" if typ.startswith("map[") else "") + (
                        "[]" if "[]" in typ else ""
                    )
                    collect(inner, pos + array + ".", output=output)

        collect(req, root_input=True)
        if action == "UpdateApiKey":
            lines += ["", "省略所有更新字段时不发请求体。要清空全部来源限制，将 `IPWhitelist` 和 `IPBlacklist` 都设为 `sandbox.Some([]sandbox.IPConfig{})`，将 `AllowedVPCs` 设为 `sandbox.Some([]string{})`。"]
        if mode == "target" and action == "ListTemplates":
            lines.append("| `Prefix` | `*string` | 非必填 | 按服务返回的模板名区分大小写筛选。省略或空字符串保留全部匹配项，空页仍可有下一页 |")
        if mode == "target" and action == "CreateSandbox":
            lines.extend([
                "| `CPU` | `*float64` | 非必填 | 与 MemorySize 同传，按已有模板的 vCPU 核数选档，支持小数 |",
                "| `MemorySize` | `*int32` | 非必填 | 与 CPU 同传，按已有模板的内存容量选档，单位 MB |",
            ])
        if bound:
            lines += [
                "| `Connection` | `*DataConnection` | 非必填 | 本次调用及返回的实例句柄使用的连接设置。省略时沿用客户端设置 |",
                "| `Connection.URL` | `string` | 非必填 | 实例的 envd 地址，供命令、文件和健康检查等请求使用 |",
                "| `Connection.DirectURL` | `string` | 非必填 | 生成文件上传和下载链接使用的直连地址，须能从使用链接的一端访问 |",
                "| `Connection.Version` | `string` | 非必填 | 实例运行的 envd 版本。回执包含版本时，显式填写的版本应与回执一致 |",
                "| `Connection.RequestTimeout` | `*time.Duration` | 非必填 | 本次控制请求及新句柄的请求超时。指向零值时关闭 SDK 超时，仍可通过 context 取消 |",
                "| `Connection.APIHeaders` | `http.Header` | 非必填 | 控制请求的附加 HTTP 头。同名字段覆盖客户端设置，认证和签名头由 SDK 生成 |",
                "| `Connection.Proxy` | `string` | 非必填 | 本次控制请求及新句柄的代理 URL，例如 `http://proxy.example:8080` |",
                "| `Connection.Logger` | `*slog.Logger` | 非必填 | 记录本次控制请求及新句柄的请求日志 |",
            ]
            if action == "ConnectSandbox":
                lines.append("| `Retries` | `*int` | 非必填 | 同一实例连接的 429 重试次数，要求有效 Retry-After 且在截止时间内。默认 0 |")
        lines += ["", "**出参**"]
        if bound:
            lines += [
                "",
                "返回 `*sandbox.Sandbox`。用 `sb.SandboxID` 读取实例 ID，`sb.TeamID` 读取 Team ID，`sb.Result` 读取本次调用的结果。连接就绪后，可使用 `sb.Commands`、`sb.Files` 和 `sb.PTY`。下表列出 `sb.Result` 的字段。",
            ]
        elif action == "ListSandboxes":
            lines += ["", "返回 `*sandbox.SandboxPage`。`page.Query` 保留调用者传入的参数，每页都有独立副本。可从 `page.Query.TemplateID` 和 `page.Query.MaxResults` 读取模板 ID 与请求页大小。`page.MaxResults` 表示本页结果携带的值。"]
        elif action == "ListSnapshots":
            lines += ["", "返回 `*sandbox.SnapshotPage`。每页可从 `page.Query.Name`、`page.Query.SandboxID`、`page.Query.MaxResults` 读取最初传入的参数，即使本页为空也能读取。"]
        else:
            lines += ["", f"返回 `*sandbox.{result}`。"]
        if mode == "preview" and action == "UpdateSandbox":
            lines += ["", "读取本次调用的响应信息用 `result.ResponseMetadata`。", ""]
            continue
        if mode == "preview" and action in ("PauseSandbox", "DeleteSandbox"):
            lines += [
                "",
                "服务返回空正文时，`Code` 和 `Message` 为 nil。请求 ID 也可来自响应头。空正文用 `json.Marshal(result)` 序列化为 `{}`。",
            ]
        lines += [
            "",
            "| 出参字段 | Go 类型 | 返回情况 | 含义 |",
            "| --- | --- | --- | --- |",
        ]
        collect(result, output=True)
        lines.extend([
            "| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |",
            "| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |",
            "| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |",
            "| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |",
            "| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |",
            "", "**调用**", "",
        ])
        sample = example_call(models, resource, method, action, req, samples[action], mode, params[action])
        obj = "sb.Result" if bound else "page" if method == "List" else "result"
        if action == "CreateCustomDomain":
            sample[1:1] = [
                'domainName := "*.sandbox.example.com" // 替换为自己的通配符域名',
                'certificatePEM, err := os.ReadFile("fullchain.pem")',
                "if err != nil { return err }",
                'privateKeyPEM, err := os.ReadFile("privkey.pem")',
                "if err != nil { return err }", "",
            ]
        lines.extend(sample[:-2] + ["if err != nil { return err }"])
        if bound:
            lines.append("fmt.Println(sb.SandboxID)")
        elif action == "ListCustomDomains":
            lines.extend([
                'name := "api." + strings.TrimPrefix(domainName, "*.")',
                "for _, item := range page.CustomDomains {",
                "    if item.DomainName != nil && *item.DomainName == name && item.Description != nil {",
                "        fmt.Println(*item.DomainName, *item.Description)",
                "    }",
                "}",
            ])
        elif resource == "CustomDomain":
            if method != "Delete":
                lines.extend([
                    "if result.DomainName != nil && result.Description != nil {",
                    "    fmt.Println(*result.DomainName, *result.Description)",
                    "}",
                ])
        elif method == "List":
            lines.append(f"fmt.Println(len(page.{arrays[resource]}))")
        elif action == "ChangeResourceGroup":
            lines.append("fmt.Println(result.ResponseMetadata.RequestID)")
        elif resource == "Metrics":
            lines.append("if result.MetricData != nil { fmt.Println(len(result.MetricData.Results)) }")
        elif resource == "ResourceUsage":
            lines.append("if result.ResourceUsage != nil { fmt.Println(len(result.ResourceUsage.Groups)) }")
        elif result == "OperationSuccessResult":
            lines.append("if result.Message != nil { fmt.Println(*result.Message) }")
        elif result == "L4EndpointInfo":
            lines.append("fmt.Println(result.Host, result.Port)")
        elif result == "SandboxInfo":
            lines.append("if result.State != nil { fmt.Println(*result.State) }")
        else:
            identity = {"APIKey": "APIKey.APIKeyID", "Quota": "Quota.CPU", "Team": "Team.TeamID",
                        "Template": "Template.TemplateID", "Volume": "Volume.VolumeID", "Snapshot": "Snapshot.SnapshotID"}[resource]
            if resource in {"Snapshot", "Template"}:
                lines.append(f"fmt.Println(result.{identity})")
            else:
                lines.append(f"if result.{identity} != nil {{ fmt.Println(*result.{identity}) }}")
        request_id = f"{obj}.ResponseMetadata.RequestID"
        if resource == "CustomDomain":
            request_id += ' != ""'
        lines.extend([f"fmt.Println({obj}.ResponseMetadata.StatusCode, {request_id})", "```", ""])
        if action in {"ListCustomDomains", "GetMetricData", "GetResourceUsage", "DeleteCustomDomain"}:
            lines.extend(["", "本操作的业务成功码为字符串 `\"200\"`。服务在 HTTP 200 正文中返回其他非空字符串业务码时，会返回 `*sandbox.APIError`，可读取 `StatusCode`、`Code` 和 `RequestID`。", ""])
        if action in REGIONAL_OBSERVATIONS:
            lines.extend(["**实际输出**", "", REGIONAL_OBSERVATIONS[action], ""])
    return reference_pages(index, resources)
