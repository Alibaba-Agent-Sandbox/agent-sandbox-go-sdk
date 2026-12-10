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
}
NOTES = {
    "preview": {
        "CreateSandbox": "TemplateID、TemplateName、SnapshotName 必须选一项。模板 ID 不能是 UUID。CPU 和 MemorySize 须同时指定或同时省略。指定规格时，SDK 按模板 ID 或名称查询云上可用规格，启动匹配的一档。省略规格且能读取多规格模板时使用默认档。仅有 Team Key 时，可省略规格按真实模板 ID 启动该档。快照恢复时省略这两项。",
        "UpdateSandbox": "Timeout 和 Network 每次只能修改一项。成功时返回的 SandboxInfo 可以没有实例字段。",
        "AllocateSandboxL4Endpoint": "需要已开通入站 VPC 的团队和已设置入站网络的实例。",
        "CreateTemplate": "普通模板在 RuntimeConfig 中同时指定 CPU 和 MemorySize 时，该组合作为默认档。result.Template.TemplateID 是默认档 ID，不是最小规格档的 ID。默认档先创建，其余各档同时提交，SDK 不设置额外并发档数上限。只要有一档失败，整次创建返回 *sandbox.TemplateOperationError。最多可添加 18 个自定义标签。可用环境变量 `AGENT_SANDBOX_TEMPLATE_PROFILES` 替换内置的三个可选规格，传 `[]` 只创建默认档。[自定义规格清单](template-profiles.md#自定义规格清单)",
        "ListTemplates": "列表读到默认档时显示该多规格模板一次。MaxResults 限制服务本页返回的物理模板数，不是合并后的模板数；本页可能变短或为空，只要 NextToken 有值就继续翻页。ResourceTags 筛选各档共有的标签。",
        "GetTemplate": "单规格模板返回自己的详情。多规格可传其中任一档的 ID，返回默认档详情和各档自己的 ID、规格、构建状态。默认档是创建时填写的规格，不是最小规格。创建时声明的某一档当前查不到时返回 *sandbox.TemplateOperationError；某档构建状态为 error 是返回数据，不会让查询本身失败。",
        "UpdateTemplate": "多规格模板会更新各档的共同配置。`[]` 创建的模板也会保留创建时的 CPU 和内存。只要有一档失败，整次更新返回 *sandbox.TemplateOperationError，并停止提交后续档。",
        "DeleteTemplate": "单规格只删除传入的 ID。多规格删除同一次创建的各档，默认档最后删。ID 不存在或无权读取时返回查询错误。只要有一档缺少删除确认，整次删除返回 *sandbox.TemplateOperationError。",
        "ListSandboxes": "TemplateID 可筛选从固定模板或同一多规格模板直接启动的实例。每次筛选一页实例，空页也可有 NextToken。疑似匹配的实例来源无法核实时返回错误。",
        "ConnectSandbox": "按 SandboxID 连接原实例。返回实例服务给出的模板标识。",
        "GetSandbox": "TemplateID 为实例服务返回的模板标识。CPU、MemorySize 为实例的实际规格。",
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
        params["CreateTemplate"]["teamId"] = "所属 Team ID。固定模板需 sandbox:CreateTemplate。多规格创建还需 sandbox:ListTemplates，部分失败后的清理需 sandbox:DeleteTemplate。"
        params["GetTemplate"]["templateId"] = "模板的真实 ID，需 sandbox:GetTemplate。两档及以上可传其中任一档的 ID，还需 sandbox:ListTemplates。"
        params["UpdateTemplate"]["templateId"] = "普通模板的真实 ID，需 sandbox:GetTemplate 和 sandbox:UpdateTemplate。两档及以上可传其中任一档的 ID，还需 sandbox:ListTemplates。"
        params["DeleteTemplate"]["templateId"] = "要删除的模板 ID。多规格可传其中任一档的 ID。需要 sandbox:GetTemplate 和 sandbox:DeleteTemplate，两档及以上还需 sandbox:ListTemplates。"
        params["CreateSandbox"]["templateId"] = "模板 ID。选规格需 sandbox:GetTemplate。用默认档 ID 启动默认档只查该 ID。需要查其他档时还需 sandbox:ListTemplates。省略规格也可传当前 Team 可用的模板别名。"
        params["CreateSandbox"]["templateName"] = "当前 Team 内唯一的普通模板名，需 sandbox:ListTemplates。列表缺少所选规格的字段时还需 sandbox:GetTemplate。"
        params["ListSandboxes"]["templateId"] = "固定模板的 ID，或多规格模板其中任一档的 ID"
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
        lines.append(f"| `client.{res}` | {RESOURCE[res]} | {', '.join(names)} |")
    lines += [
        "",
        "可选标量用 `sandbox.Ptr(value)`。字段类型为 `sandbox.Optional[T]` 时，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。切片和映射的零值表示省略，空切片或空映射表示显式传空。",
        "",
        "查询一页用 `List(ctx, req)`。连续翻页用 `Pages(req)` 和 `NextPage(ctx)`，读完后返回 `io.EOF`。空页也可能带下一页游标。每次调用可通过 context 设置期限，自定义控制请求头使用 `client.WithAPIHeaders(headers)`。",
        "",
        "Team 和 API Key 最多可查询 10000 页。如果最后一页仍有未读记录，返回该页和 `*sandbox.PaginationError`。",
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
                    if pos != "IAM.ManagedIdentity.OAuth":
                        continue
                if wire == "-" and go != "EmptyBody":
                    continue
                shape = fields.get(wire) if root_input else None
                desc = (
                    params[action].get(wire, "") if root_input else ""
                ) or labels.get(go, "")
                if (
                    mode == "preview"
                    and action == "CreateSandbox"
                    and pos == "IAM.ManagedIdentity.OAuth"
                ):
                    desc = "托管身份的 OAuth 配置。当前 preview 不支持，传入返回 `*sandbox.UnsupportedError`"
                if go == "EmptyBody":
                    desc = "设为 true 并省略更新字段，显式提交空对象。"
                    if mode == "preview":
                        desc += "此操作会同时移除 IP 和 VPC 限制。"
                if output and mode == "preview" and go == "TemplateID":
                    if action == "CreateSandbox":
                        desc = "已核实多规格模板时返回默认档的真实 ID。其他情况取服务回执，可能为云模板名或缺省。"
                    elif action == "ListSandboxes":
                        desc = "按模板筛选时为固定模板或默认档的真实 ID。未按模板筛选时取服务返回的模板标识。"
                    elif action in ("GetSandbox", "ConnectSandbox"):
                        desc = "实例服务返回的模板标识，可能为云模板名或缺省。"
                if not output and mode == "preview" and resource == "Template":
                    if pos == "RuntimeConfig.CPU":
                        desc = "vCPU 核数，至少 1 核，须为整核"
                    if method == "Create" and pos == "BuildConfig.RegistryConfig.AuthConfig.Password":
                        desc = "镜像仓库密码"
                    if pos == "RuntimeConfig.MemorySize":
                        desc = "内存容量，1 至 2,147,483,647 MB，实际可用规格取决于地域和模板"
                    if method == "Update" and pos in ("RuntimeConfig.CPU", "RuntimeConfig.MemorySize"):
                        desc += "。仅未使用规格清单创建的普通模板可修改"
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
                "| `CPU` | `*float32` | 非必填 | 正整核，与 MemorySize 同时指定 |",
                "| `MemorySize` | `*int32` | 非必填 | 正整数，单位 MB，与 CPU 同时指定 |",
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
        if mode == "preview" and action == "CreateTemplate":
            for name, kind, meaning in [
                ("Profiles", "[]TemplateProfile", "本次成功创建的各档，默认档排第一"),
                ("Profiles[].CPU", "float32", "CPU 核数"),
                ("Profiles[].MemorySize", "int32", "内存 MB"),
                ("Profiles[].CloudName", "string", "控制台显示的云模板名"),
                ("Profiles[].TemplateID", "string", "创建该档返回的真实 ID"),
            ]:
                lines.append(f"| `Template.{name}` | `{kind}` | 多规格模板 | {meaning} |")
        if mode == "preview" and action == "GetTemplate":
            parent = "Template."
            for name, kind, meaning in [
                ("Profiles", "[]TemplateProfile", "第一项为默认档"),
                ("Profiles[].CloudName", "string", "该档在控制台显示的名称"),
                ("Profiles[].CPU", "float32", "vCPU 核数"),
                ("Profiles[].MemorySize", "int32", "内存 MB"),
                ("Profiles[].TemplateID", "string", "该档自己的真实 ID"),
                ("Profiles[].Status", "*PublicTemplateStatusInfo", "云端本次可见的构建状态，可为空"),
                ("Profiles[].Status.State", "string", "如 building、ready、error"),
                ("Profiles[].Status.FinishedAt", "*string", "服务返回的完成时间，可能缺省"),
                ("Profiles[].Status.Reason.Step", "*string", "服务返回的构建步骤，Reason 可能为空"),
                ("Profiles[].Status.Reason.Message", "*string", "服务返回的原因，可能缺省"),
            ]:
                lines.append(f"| `{parent}{name}` | `{kind}` | 多规格模板 | {meaning} |")
        lines += [""]
    return "\n".join(lines)
