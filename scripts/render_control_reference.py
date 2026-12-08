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
    "TemplateCache",
    "WarmPool",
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
]
RESOURCE = {
    "Sandbox": "运行实例",
    "Template": "模板",
    "Team": "团队",
    "APIKey": "团队凭据",
    "Quota": "团队配额",
    "Volume": "挂载卷",
    "Snapshot": "实例快照",
    "TemplateCache": "模板缓存",
    "WarmPool": "预热池",
}
NOTES = {
    "preview": {
        "CreateSandbox": "TemplateID、TemplateName、SnapshotName 必须选一项。按模板启动时，填写或查到的模板 ID 不能是 UUID。普通模板可用 CPU 和 MemorySize 选档。两项均省略时使用模板默认档，从快照恢复时省略这两项。",
        "UpdateSandbox": "Timeout 和 Network 每次只能修改一项。成功时返回的 SandboxInfo 可以没有实例字段。",
        "AllocateSandboxL4Endpoint": "需要已开通入站 VPC 的团队和已设置入站网络的实例。",
        "CreateTemplate": "在 RuntimeConfig 同时指定 CPU 和 MemorySize 会创建多规格模板。result.Template.TemplateID 是默认档 ID。最多可添加 18 个自定义标签。",
        "ListTemplates": "多规格模板在列表里显示一次。MaxResults 按返回的模板数计，ResourceTags 筛选各档共有的标签。",
        "GetTemplate": "传入任一仍可读的成员 ID，返回默认档详情和各档的构建状态。",
        "UpdateTemplate": "多规格模板会更新所有档的共同配置。保留各档的 CPU 和 MemorySize；单规格模板可照常修改规格。",
        "DeleteTemplate": "多规格模板会按真实 ID 删除可核实的档，默认档最后删除。部分失败返回 *sandbox.TemplateOperationIncomplete。",
        "ListSandboxes": "TemplateID 可筛选从同一多规格模板直接启动的实例。每次筛选一页实例，空页也可有 NextToken。疑似匹配的实例来源无法核实时返回错误。",
        "ConnectSandbox": "按 SandboxID 连接原实例。能核实模板来源时，结果含创建模板的默认档 ID。",
        "GetSandbox": "能核实模板来源时，TemplateID 为默认档 ID；CPU、MemorySize 为实例返回的实际规格。",
        "DeleteTeam": "团队仍有资源时，删除可能返回冲突错误。",
        "DeleteApiKey": "删除前须将状态设为 inactive。",
    },
    "target": {
        "CreateSandbox": "TemplateID、TemplateName、SnapshotID、SnapshotName 必须选一项。",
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


def example_call(models, resource, method, action, req, args, mode, allowed):
    # A request example uses real Go field types. Replace identifiers and service-owned values
    # with variables, so readers do not mistake sample IDs or storage endpoints for live ones.
    ids = {
        "teamId": "teamID",
        "sandboxId": "sandboxID",
        "templateId": "templateID",
        "snapshotId": "snapshotID",
        "volumeId": "volumeID",
        "apiKeyId": "apiKeyID",
    }
    values = {k: v for k, v in args.items() if k in allowed and k != "nextToken"}
    if method == "List":
        values = {k: v for k, v in values.items() if k in ("teamId", "maxResults")}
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
            "runtimeConfig": {"diskSize": 4096},
        }
    elif action == "CreateSandbox":
        values = {"teamId": "t", "templateId": "tpl", "timeout": 120}
    elif action in ("PauseSandbox", "ConnectSandbox") and mode == "preview":
        values.pop("memory", None)
    elif action == "UpdateApiKey":
        values = {"teamId": "t", "apiKeyId": "key", "name": "reports-reader"}
    elif action == "UpdateWarmPool":
        values["capacityPolicy"] = {"minReadySandboxes": 0}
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
            return (
                qualified
                + "{"
                + ", ".join(
                    go + ": " + render_value(typ, k, value[k])
                    for go, typ, k, _ in models.structs[t]
                    if k in value
                )
                + "}"
            )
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
    if mode == "preview":
        params["CreateTemplate"].pop("clientToken", None)
        params["ListSandboxes"]["templateId"] = "同一多规格模板中仍可读取的任一成员 ID"
        params["ListSandboxes"]["state"] = params["ListSandboxes"]["state"].replace("SnapshotFailed","snapshot_failed")
    order = sorted(ops, key=lambda x: (ORDER.index(x[1]), METHODS.index(x[2])))
    lines = [
        "# 控制方法",
        "",
        "方法都接受 `context.Context` 和一个请求结构。模块导入名为 `sandbox`。示例中的 ID、镜像地址 image、OSS 域名 ossEndpoint、存储桶 bucketName 和角色 roleARN 请替换为自己的值。",
        "",
        "| 入口 | 用途 | 方法 |",
        "| --- | --- | --- |",
    ]
    for res in ORDER:
        names = [f"`{m}`" for _, r, m, *_ in order if r == res]
        if mode == "preview" and res == "Template":
            names += ["`ResolveID`", "`GetOperation`"]
        lines.append(f"| `client.{res}` | {RESOURCE[res]} | {', '.join(names)} |")
    lines += [
        "",
        "可选标量用 `sandbox.Ptr(value)`。字段类型为 `sandbox.Optional[T]` 时，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。切片和映射的零值表示省略，空切片或空映射表示显式传空。",
        "",
        "查询一页用 `List(ctx, req)`。连续翻页用 `Pages(req)` 和 `NextPage(ctx)`，读完后返回 `io.EOF`。空页也可能带下一页游标。每次调用可通过 context 设置期限，自定义控制请求头使用 `client.WithAPIHeaders(headers)`。",
        "",
        "调用失败时检查返回的 error。每个结果对象的 `ResponseMetadata` 包含 `StatusCode int`、`RequestID string`、`Headers http.Header` 和 `EnvelopeFields map[string]any`。服务返回的其他允许字段保存在 `ExtraFields map[string]any`。表中的嵌套字段以父对象有值为前提，`[]` 表示列表中的一项。",
        "",
    ]
    current = None
    for action, resource, method, req, ret, fields in order:
        if resource != current:
            lines += [f"## {resource}", ""]
            current = resource
        bound = action in ("CreateSandbox", "ConnectSandbox")
        result = {
            "GetSandbox": "SandboxInfo",
            "UpdateSandbox": "SandboxInfo",
            "AllocateSandboxL4Endpoint": "L4EndpointInfo",
        }.get(action, ret)
        lines += [
            f"### {resource}.{method}",
            "",
            *example_call(
                models,
                resource,
                method,
                action,
                req,
                samples[action],
                mode,
                params[action],
            ),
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
                "TemplateCache": "TemplateCaches",
                "WarmPool": "WarmPools",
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
                    and go != "EmptyBody"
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
                if wire == "-" and go != "EmptyBody":
                    continue
                shape = fields.get(wire) if root_input else None
                desc = (
                    params[action].get(wire, "") if root_input else ""
                ) or labels.get(go, "")
                if go == "StatusReason" and resource == "TemplateCache":
                    desc = "缓存状态的原因"
                if go == "EmptyBody":
                    desc = "设为 true 并省略更新字段，显式提交空对象。"
                    if mode == "preview":
                        desc += "此操作会同时移除 IP 和 VPC 限制。"
                if not output and mode == "preview" and resource == "Template":
                    if pos == "RuntimeConfig.CPU":
                        desc = "vCPU 核数，至少 1 核，须为整核"
                    if method == "Create" and pos == "BuildConfig.RegistryConfig.AuthConfig.Password":
                        desc = "镜像仓库密码，仅单规格模板可用"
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
                    and go not in ("TemplateID", "Name")
                ):
                    continue
                if not output and pos == "QoS" and mode == "preview":
                    continue
                desc = desc.strip("。").replace("|", r"\|") or "—"
                lines.append(f"| `{pos}` | `{typ}` | {required_text} | {desc} |")
                inner = unwrap(typ)
                if inner in models.structs:
                    array = ("[host]" if typ.startswith("map[") else "") + (
                        "[]" if "[]" in typ else ""
                    )
                    collect(inner, pos + array + ".", output=output)

        collect(req, root_input=True)
        if mode == "preview" and action == "CreateSandbox":
            lines += [
                "| `CPU` | `*float32` | 非必填 | 正整核，选择模板中匹配的规格 |",
                "| `MemorySize` | `*int32` | 非必填 | 正整数，单位 MB。只传一项时须能唯一选档 |",
            ]
        if bound:
            lines += [
                "",
                "返回 `*sandbox.Sandbox`。用 `sb.SandboxID` 读取实例 ID，`sb.TeamID` 读取 Team ID，`sb.Result` 读取本次调用的结果。连接就绪后，可使用 `sb.Commands`、`sb.Files` 和 `sb.PTY`。下表列出 `sb.Result` 的字段。",
            ]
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
        if mode == "preview" and action in ("GetTemplate", "ListTemplates"):
            parent = "Template." if action == "GetTemplate" else "Templates[]."
            for name, kind, meaning in [
                ("Management", "*TemplateManagement", "多规格模板的管理进度"),
                ("Management.State", "string", "active 表示各档均可见，incomplete 表示缺少成员"),
                ("Management.OperationID", "string", "默认配置为空，仅旧显式存储模式返回操作 ID"),
            ]:
                if action == "GetTemplate":
                    lines.append(f"| `{parent}{name}` | `{kind}` | 多规格模板 | {meaning} |")
            if action == "GetTemplate":
                for name, kind, meaning in [
                    ("Profiles", "[]TemplateProfile", "第一项为默认档"),
                    ("Profiles[].CPU", "float32", "vCPU 核数"),
                    ("Profiles[].MemorySize", "int32", "内存 MB"),
                    ("Profiles[].TemplateID", "string", "该档真实 ID，尚未取得时为空"),
                    ("Profiles[].Status", "*PublicTemplateStatusInfo", "云端本次可见的构建状态，可为空"),
                    ("Profiles[].Status.State", "string", "如 building、ready、error"),
                    ("Profiles[].Status.FinishedAt", "*string", "服务返回的完成时间，可能缺省"),
                    ("Profiles[].Status.Reason.Step", "*string", "服务返回的构建步骤，Reason 可能为空"),
                    ("Profiles[].Status.Reason.Message", "*string", "服务返回的原因，可能缺省"),
                    ("Profiles[].OperationState", "string", "done 表示可见，missing 表示本次查询缺少该档"),
                    ("Profiles[].Error", "*TemplateProfileError", "服务返回的该档错误，可为空"),
                    ("Profiles[].Error.Code", "*string", "服务返回的错误码，可能缺省"),
                    ("Profiles[].Error.RequestID", "*string", "失败请求的 ID，可能缺省"),
                ]:
                    lines.append(f"| `{parent}{name}` | `{kind}` | 多规格模板 | {meaning} |")
        lines += [""]
        if mode == "preview" and action == "DeleteTemplate":
            lines += [
                "### Template.ResolveID", "",
                "`physicalID, err := client.Template.ResolveID(ctx, sandbox.ResolveTemplateIDRequest{TeamID: teamID, TemplateID: templateID, CPU: sandbox.Ptr(float32(4))})`", "",
                "| 入参 | Go 类型 | 填写条件 | 含义 |", "| --- | --- | --- | --- |",
                "| `TeamID` | `string` | 必填 | 所属 Team ID |",
                "| `TemplateID` | `string` | 必填 | 原始模板 ID |",
                "| `CPU` | `*float32` | 非必填 | 正整核 |",
                "| `MemorySize` | `*int32` | 非必填 | 内存 MB，正整数 |", "",
                "返回 `string`，即所选规格的真实模板 ID。可用于单档预热池、模板缓存。", "",
                "### Template.GetOperation", "",
                "仅用于已经显式配置 TemplateProfileStore 的模板。默认创建返回真实模板 ID，不生成操作 ID。", "",
                "`op, err := client.Template.GetOperation(ctx, sandbox.GetTemplateOperationRequest{TeamID: teamID, ClientToken: token})`", "",
                "| 入参 | Go 类型 | 填写条件 | 含义 |", "| --- | --- | --- | --- |",
                "| `TeamID` | `string` | 必填 | 所属 Team ID |",
                "| `OperationID` | `string` | 二选一 | 操作 ID |",
                "| `ClientToken` | `string` | 二选一 | 初次创建使用的标识 |", "",
                "返回 `*sandbox.TemplateOperation`。", "",
                "| 出参字段 | Go 类型 | 含义 |", "| --- | --- | --- |",
                "| `OperationID` | `string` | 当前操作 ID |",
                "| `ClientToken` | `string` | 创建标识 |",
                "| `State` | `string` | creating、active、updating、deleting、deleted、cancelling 或 cancelled |",
                "| `Members` | `[]TemplateProfile` | 各档及操作进度。第一项是默认档，可从 Members[0].TemplateID 读取其 ID |", "",
                "`op.Resume(ctx)` 续办原操作，返回 `sandbox.TemplateOperationResult` 和 `error`。具体结果是 `*sandbox.TemplateCreateResult`、`*sandbox.TemplateUpdateResult` 或 `*sandbox.OperationSuccessResult`。`op.Cancel(ctx)` 取消尚未完成的创建，返回 `*sandbox.OperationSuccessResult` 和 `error`。取消时若没有需要删除的档，成功结果为 nil。", "",
            ]
    return "\n".join(lines)
