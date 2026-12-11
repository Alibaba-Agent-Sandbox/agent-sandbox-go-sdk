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
        "CreateSandbox": "TemplateID、TemplateName、SnapshotName 必须选一项。按模板启动时，填写或查到的模板 ID 不能是 UUID。实例的 CPU 和内存在模板上设置。",
        "UpdateSandbox": "Timeout 和 Network 每次只能修改一项。成功时返回的 SandboxInfo 可以没有实例字段。",
        "AllocateSandboxL4Endpoint": "需要已开通入站 VPC 的团队和已设置入站网络的实例。",
        "CreateTemplate": "普通模板在 RuntimeConfig 中设置 CPU 和内存。创建成功后从 result.Template.TemplateID 读取模板 ID。",
        "UpdateTemplate": "适用于普通模板。",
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
    order = sorted(ops, key=lambda x: (ORDER.index(x[1]), METHODS.index(x[2])))
    lines = [
        "# 控制方法、参数与返回值",
        "",
        "## 按任务查找方法",
        "",
        "方法都接受 `context.Context` 和一个请求结构。模块导入名为 `sandbox`。示例中的 ID、镜像地址 image、OSS 域名 ossEndpoint、存储桶 bucketName 和角色 roleARN 请替换为自己的值。",
        "",
        "| 入口 | 用途 | 方法 |",
        "| --- | --- | --- |",
    ]
    for res in ORDER:
        names = [f"[{m}](#{r.lower()}{m.lower()})" for _, r, m, *_ in order if r == res]
        lines.append(f"| `client.{res}` | {RESOURCE[res]} | {', '.join(names)} |")
    lines += [
        "",
        "## 如何调用资源方法",
        "",
        "可选标量用 `sandbox.Ptr(value)`。字段类型为 `sandbox.Optional[T]` 时，零值表示省略，`sandbox.Some(value)` 设置值，`sandbox.Null[T]()` 发送 JSON null。切片和映射的零值表示省略，空切片或空映射表示显式传空。",
        "",
        "`page, err := resource.List(ctx, req)` 返回首页。继续读取请调用 `page.NextPage(ctx)`，读完后返回 `io.EOF`。空页也可能带下一页游标。每一页可用 context 设置期限。从 `client.WithAPIHeaders(headers)` 返回的客户端调用 `List`，设置的请求头适用于每一页。用 `page.NextPage(ctx, overrides)` 覆盖本页的同名请求头，其他请求头继续发送。再调用 `NextPage(ctx)` 时沿用该客户端的设置。",
        "",
        "调用失败时检查返回的 error。每个结果对象的 `ResponseMetadata` 包含 `StatusCode int`、`RequestID string`、`Headers http.Header` 和 `EnvelopeFields map[string]any`。服务返回的其他允许字段保存在 `ExtraFields map[string]any`。表中的嵌套字段以父对象有值为前提，`[]` 表示列表中的一项。",
        "",
    ]
    lines.extend([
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
                if name == "SnapshotInfo" and go == "MemoryMB":
                    desc = "创建快照时的内存规格"
                if go == "EmptyBody":
                    desc = "设为 true 并省略更新字段，显式提交空对象。"
                    if mode == "preview":
                        desc += "此操作会同时移除 IP 和 VPC 限制。"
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
                if mode == "target" and root_input and action == "CreateTemplate":
                    if pos == "TemplateType":
                        required_text = "普通模板非必填，Layer 模板必填"
                        desc = "普通模板可省略或传 default，创建 Layer 必须传 layer。Layer 的 BuildConfig 只接受 Image、VPCConfig 和 RegistryConfig"
                    elif pos == "QoS":
                        required_text = "仅适用于 Layer 模板，非必填"
                        desc = "创建 Layer 时可显式传 sandbox.Null[string]()，普通模板应省略"
                if mode == "target" and output and name == "TemplateInfo":
                    if go == "QoS":
                        required_text = "普通模板必返，Layer 模板省略"
                        desc = "套餐。取值为 economy、default、performance"
                    elif go == "TemplateType":
                        required_text = "Layer 模板必返，普通模板可缺"
                        desc = "模板类型。取值为 default、layer"
                desc = desc.strip("。").replace("|", r"\|") or "—"
                lines.append(f"| `{pos}` | `{typ}` | {required_text} | {desc} |")
                inner = unwrap(typ)
                if inner in models.structs:
                    array = ("[host]" if typ.startswith("map[") else "") + (
                        "[]" if "[]" in typ else ""
                    )
                    collect(inner, pos + array + ".", output=output)

        collect(req, root_input=True)
        if mode == "target" and action == "ListTemplates":
            lines.append("| `Prefix` | `*string` | 非必填 | 按服务返回的模板名区分大小写筛选。省略或空字符串保留全部匹配项，空页仍可有下一页 |")
        if bound:
            lines.append("| `Connection` | `*DataConnection` | 非必填 | 实例连接选项。URL、DirectURL、Version、RequestTimeout、APIHeaders、Proxy 和 Logger 均可单独指定 |")
            if action == "ConnectSandbox":
                lines.append("| `Retries` | `*int` | 非必填 | 同一实例连接的 429 重试次数，要求有效 Retry-After 且在截止时间内。默认 0 |")
        lines += ["", "**出参**"]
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
        lines.extend(sample[:-2] + ["if err != nil { return err }"])
        if bound:
            lines.append("fmt.Println(sb.SandboxID)")
        elif method == "List":
            lines.append(f"fmt.Println(len(page.{arrays[resource]}))")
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
        lines.extend([f"fmt.Println({obj}.ResponseMetadata.StatusCode, {obj}.ResponseMetadata.RequestID)", "```", ""])
    lines += ["## 嵌套输入字段", "",
              "每个资源方法的入参表按父对象列出可填写的子字段，`[]` 表示列表项。网络、身份和卷挂载见 [Sandbox.Create](#sandboxcreate)，镜像、构建和运行规格见 [Template.Create](#templatecreate)，密钥来源限制见 [APIKey.Update](#apikeyupdate)。", ""]
    return "\n".join(lines)
