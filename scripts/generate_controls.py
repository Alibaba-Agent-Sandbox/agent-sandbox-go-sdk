"""Generate the Go resource API from the redistributable control contract (stdlib only)."""

import argparse
import collections
import copy
import json
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[1]
SPEC = json.loads((ROOT / "contracts/control-2026-12-15.json").read_text())
EXTENSIONS = json.loads((ROOT / "contracts/preview-control-extensions.json").read_text())
REGIONAL = json.loads((ROOT / "contracts/regional-operations-2026-08-20.json").read_text())
SCHEMAS = {**SPEC["components"]["schemas"], **REGIONAL["schemas"]}
for name, schema in EXTENSIONS["schemas"].items():
    if name in SCHEMAS:
        SCHEMAS[name]["properties"].update(schema["properties"])
    else:
        SCHEMAS[name] = schema
for name, optional in EXTENSIONS["optionalProperties"].items():
    SCHEMAS[name]["required"] = [key for key in SCHEMAS[name]["required"] if key not in optional]
# Publish only the inputs accepted by the regional POP and Team gateway routes.
for name, fields in {
    "CreateSandboxRequest": ("clientToken", "idleTimeout", "pausedRetention", "resourceTags"),
    "UpdateSandboxRequest": ("idleTimeout", "volumeMounts"),
    "OAuthConfiguration": ("userAssertionRef",),
    "OAuthProvider": ("credentialRef",),
    "CreateDefaultTemplateInput": ("clientToken",),
    "CreateLayerTemplateInput": ("clientToken",),
    "CreateSnapshotInput": ("clientToken", "snapshotRetention"),
}.items():
    for field in fields:
        del SCHEMAS[name]["properties"][field]
update = SCHEMAS["UpdateSandboxRequest"]
update["anyOf"] = [{"required": [field]} for field in update["properties"]]
# The production volume operations receive the supplied backend configuration
# and report unusable combinations in their own error response.
for volume_operation in ("CreateVolumeInput", "UpdateVolumeInput"):
    SCHEMAS[volume_operation].pop("oneOf", None)
# The regional template create and read operations have no subscription tier field.
del SCHEMAS["CreateLayerTemplateInput"]["properties"]["qos"]
del SCHEMAS["PublicTemplate"]["properties"]["qos"]
# Keep the Layer input distinct while allowing other types through to POP.
SCHEMAS["CreateDefaultTemplateInput"]["properties"]["templateType"] = {"type": "string", "not": {"const": "layer"}}
# A regional template update can change the plan and build or runtime fields together.
del SCHEMAS["PublicUpdateTemplateInput"]["anyOf"]
# The instance gateway receives explicit pause memory and auto-resume options.
del SCHEMAS["CreateSandboxRequest"]["not"]
# The preview instance gateway accepts a list of rules for each host.
# Its response identifies rejected rule combinations.
# August publishes the instruction names and an array of strings. The
# per-instruction December argument constraints do not apply to this endpoint.
SCHEMAS["TemplateBuildStep"].pop("oneOf")
SCHEMAS["JuiceFSVolumeConfig"]["properties"]["token"].pop("writeOnly", None)
EXCLUDE = {"CustomDomain", "ResourceGroup", "ResourceTag", "Metric", "ResourceUsage"}
METHODS = {
    "ChangeResourceGroup": "Change",
    "DeleteSandbox": "Kill",
    "ConnectSandbox": "Connect",
    "PauseSandbox": "Pause",
    "AllocateSandboxL4Endpoint": "AllocateL4Endpoint",
    "AppendSandboxMounts": "AppendMounts",
    "ResetApiKey": "Reset",
}
INITIALISMS = {
    v.lower(): v
    for v in (
        "ACR",
        "API",
        "APIs",
        "CPU",
        "FS",
        "HTTP",
        "HTTPS",
        "IAM",
        "ID",
        "IDs",
        "IP",
        "JSON",
        "MB",
        "MCP",
        "TLS",
        "CA",
        "L4",
        "OAuth",
        "OS",
        "OSS",
        "PTY",
        "QoS",
        "TCP",
        "URI",
        "URL",
        "UUID",
        "VPC",
        "VPCs",
    )
}
NAMES = {
    "E2BTeam": "Team",
    "E2BSnapshot": "Snapshot",
    "E2BVolume": "Volume",
    "PublicTemplate": "Template",
    "Tag": "ResourceTag",
    "CreateNetwork": "SandboxNetworkCreate",
    "UpdateNetworkRequest": "SandboxNetworkUpdate",
    "CreateIAM": "SandboxIdentity",
    "CreateTemplateBuildConfig": "TemplateBuildConfig",
    "CreateTemplateCopyAction": "TemplateImageCopyConfig",
    "PublicUpdateTemplateCopyAction": "TemplateImageCopyUpdateConfig",
    "CreateTemplateRuntimeConfig": "TemplateRuntimeConfig",
    "PublicUpdateTemplateRuntimeConfig": "TemplateRuntimeUpdateConfig",
    "PublicUpdateTemplateBuildConfig": "TemplateBuildUpdateConfig",
}
PROJECT = {
    "GetSandbox": ("sandbox", "SandboxInfo"),
    "UpdateSandbox": ("sandbox", "SandboxInfo"),
    "AllocateSandboxL4Endpoint": ("endpoint", "L4EndpointInfo"),
}
NULL_INPUT = {
    "CreateApiKeyInput": {"allowedVpcs"},
    "UpdateApiKeyInput": {"ipWhitelist", "ipBlacklist", "allowedVpcs"},
}
# Preview acknowledges template writes with the ID alone and updates a sandbox with an empty body.
SPARSE = {
    "Sandbox": {"sandboxId", "teamId", "state", "onTimeout", "autoResume"},
    "SandboxConnection": {
        "teamId",
        "state",
        "onTimeout",
        "autoResume",
        "accessToken",
        "domain",
    },
    "PublicTemplate": {"name", "teamId", "status", "resourceTags"},
    "PublicTemplateStatus": {"state"},
    "TemplateInfoResourceTagsItem": {"tagKey", "tagValue"},
    "SandboxPage": {"maxResults"},
    "QuotaUpdateResult": {"usage"},
    "OSSVolumeConfig": {"endpoint"},
    "AgenticBucketVolumeConfig": {"agenticBucket", "bucketName", "endpoint"},
}
BANNER = "// Code generated by scripts/generate_controls.py. DO NOT EDIT.\n\npackage sandbox\n\n"


def go_name(s):
    words = re.sub(r"([A-Z]+)([A-Z][a-z])", r"\1_\2", s)
    words = re.sub(r"([a-z0-9])([A-Z])", r"\1_\2", words)
    return "".join(
        INITIALISMS.get(p.lower(), p[:1].upper() + p[1:]) for p in words.split("_")
    )


def ref(s):
    return s["$ref"].rsplit("/", 1)[-1]


def deref(s):
    return SCHEMAS[ref(s)] if "$ref" in s else s


def resolve_param(s):
    return SPEC["components"]["parameters"][ref(s)] if "$ref" in s else s


def body_fields(raw):
    s = deref(raw)
    if "properties" in s:
        return s["properties"], set(s.get("required", []))
    branches = [deref(v) for v in s.get("oneOf", [])]
    if not branches:
        return {}, set()
    # The ordinary-template build model is a superset of the Layer input. Both go through
    # the full oneOf validator, which selects and constrains the variant on the wire.
    merged = {}
    for b in branches:
        for k, v in b["properties"].items():
            if k not in merged:
                merged[k] = copy.deepcopy(v)
            elif v.get("nullable"):
                merged[k]["nullable"] = True
    return merged, set.intersection(*(set(b.get("required", [])) for b in branches))


def nullable(s):
    if s.get("nullable") or (None in s.get("enum", [])):
        return True
    if "$ref" in s:
        return nullable(deref(s))
    if "allOf" in s:
        return any(nullable(v) for v in s["allOf"])
    return False


def method_name(action):
    if action in METHODS:
        return METHODS[action]
    return next(
        name
        for prefix, name in (
            ("Create", "Create"),
            ("Get", "GetInfo"),
            ("Describe", "GetInfo"),
            ("List", "List"),
            ("Delete", "Delete"),
            ("Update", "Update"),
        )
        if action.startswith(prefix)
    )


def ops():
    for path, methods in {**SPEC["paths"], **EXTENSIONS.get("paths", {}), **REGIONAL["paths"]}.items():
        for verb, o in methods.items():
            if (
                verb == "parameters"
                or o.get("x-sandbox-sdk-expose") is False
                or (o["tags"][0] in EXCLUDE and path not in REGIONAL["paths"])
            ):
                continue
            fields = {}
            for p in [*methods.get("parameters", []), *o.get("parameters", [])]:
                p = resolve_param(p)
                s = p.get("schema") or p["content"]["application/json"]["schema"]
                enc = (
                    "json"
                    if "content" in p or p.get("x-cloudspec-parseType") == "json"
                    else ""
                )
                if not enc and s.get("type") == "array":
                    assert p.get("style", "form") == "form" and p.get("explode", True)
                    enc = "repeat"
                fields[p["name"]] = (p["in"], s, bool(p.get("required")), enc)
            for parameter in o.get("x-sdk-context", []):
                fields[parameter["name"]] = ("context", parameter["schema"], parameter.get("required", False), "")
            body = (
                o.get("requestBody", {})
                .get("content", {})
                .get("application/json", {})
                .get("schema")
            )
            if body:
                props, required = body_fields(body)
                for k, v in props.items():
                    if k in NULL_INPUT.get(
                        body.get("$ref", "").rsplit("/", 1)[-1], set()
                    ):
                        v = {**v, "nullable": True}
                    assert k not in fields
                    fields[k] = ("body", v, k in required, "")
            a = o["operationId"]
            if a in EXTENSIONS["optionalTeamActions"]:
                location, shape, _, encoding = fields["teamId"]
                fields["teamId"] = (location, shape, False, encoding)
            for wire, shape in EXTENSIONS["queries"].get(a, {}).items():
                fields[wire] = ("query", shape, False, "form-map" if shape.get("type") == "object" else "")
            res = {
                int(k): v["content"]["application/json"]["schema"]
                for k, v in o["responses"].items()
                if k.startswith("2")
            }
            assert len(res) == 1, a
            yield (
                a,
                go_name(o["tags"][0]),
                method_name(a),
                verb.upper(),
                path,
                fields,
                body,
                bool(o.get("requestBody", {}).get("required")),
                res,
            )


def output_name(action, resource, method, shape):
    if shape.get("$ref", "").endswith("/POPSuccess"):
        return "OperationSuccessResult"
    if action in ("ConnectSandbox", "CreateSandbox"):
        return "SandboxConnectionResult"
    if action in PROJECT:
        return (
            "SandboxResult"
            if action != "AllocateSandboxL4Endpoint"
            else "L4EndpointResult"
        )
    return resource + (
        "Page"
        if method == "List"
        else ("Get" if method == "GetInfo" else method) + "Result"
    )


class Writer:
    def __init__(self):
        self.structs = {}
        self.responses = set()
        self.outputs = set()

    def type(self, s, name, out):
        if "$ref" in s:
            n = ref(s)
            return self.type(
                deref(s), go_name(NAMES.get(n, n)) + ("Info" if out else ""), out
            )
        for ch in s.get("allOf", []):
            if "$ref" in ch or "type" in ch:
                return self.type(ch, name, out)
        k = s.get("type")
        if k == "array":
            return "[]" + self.type(s["items"], name + "Item", out)
        if k == "object":
            if "properties" in s:
                self.declare(s, name, out)
                return name
            item = s.get("additionalProperties")
            return "map[string]" + (
                self.type(item, name + "Value", out)
                if isinstance(item, dict)
                else "any"
            )
        if k == "integer":
            return {"int32": "int32", "int64": "int64"}.get(s.get("format"), "int")
        if k == "number":
            return "float32" if s.get("format") == "float" else "float64"
        return {"string": "string", "boolean": "bool", "null": "any"}[k]

    def field(self, name, wire, shape, required, out):
        t = self.type(shape, name + go_name(wire), out)
        # Preserve the numeric JSON value for these regional CPU fields. The
        # service declares float range, but can return more than 24 significant bits.
        if (name, wire) in {("TemplateRuntimeConfig", "cpu"), ("TemplateRuntimeUpdateConfig", "cpu"),
                            ("PublicTemplateRuntimeConfigInfo", "cpu"), ("SnapshotInfo", "cpuCount")}:
            t = "float64"
        if nullable(shape):
            t = f"Optional[{t}]"
        elif not required and (name, wire) in (("CreateTemplate", "buildConfig"), ("TemplateBuildConfig", "image")):
            # Keep nonempty struct/string literals source compatible. The Go
            # value also records whether an empty value was explicitly set.
            pass
        elif not required and not (t.startswith("[]") or t.startswith("map[")):
            t = "*" + t
        return (go_name(wire), t, wire, required)

    def declare(self, s, name, out, source=None):
        if name in self.structs:
            return
        self.structs[name] = []
        if out:
            self.outputs.add(name)
        sparse = SPARSE.get(source or name)
        if out and not sparse:
            sparse = next(
                (
                    fields
                    for schema, fields in SPARSE.items()
                    if go_name(NAMES.get(schema, schema)) + "Info" == name
                ),
                set(),
            )
        for k, shape in s["properties"].items():
            if shape.get("writeOnly" if out else "readOnly"):
                continue
            required = k in s.get("required", [])
            # A key-only ListSandboxes filter differs from an explicit empty value.
            if not out and name == "ResourceTag":
                required = False
            if out and (
                k in (sparse or ())
                or k in ("requestId", "code", "message")
                and name in self.responses
            ):
                required = False
            self.structs[name].append(self.field(name, k, shape, required, out))

    def model_file(self):
        lines = [BANNER]
        for name, fields in sorted(self.structs.items()):
            if name.endswith("Request"):
                lines.append(f"// {name} supplies the parameters to {name[:-7]}.")
            lines.append(f"type {name} struct {{")
            if name in ("GetMetricDataRequest", "GetResourceUsageRequest"):
                lines.extend(["// QoS selects the service's sandboxPlan filter. SandboxPlan remains accepted.",
                              'QoS *string `json:"qos,omitzero"`'])
            if name == "TemplateBuildConfig":
                lines.extend(["explicitEmpty bool", "imagePresent bool", "recipeFinal bool", "recipe *buildRecipeState"])
            if name in self.outputs:
                lines.append('controlResultFields `json:"-"`')
                if name.endswith("Page"):
                    lines.append(f'pageContinuation[{name}] `json:"-"`')
                if name in ("SandboxPage", "SnapshotPage"):
                    query_type = {"SandboxPage": "ListSandboxesRequest", "SnapshotPage": "ListSnapshotsRequest"}[name]
                    lines.append("// Query is an independent copy of the caller's original list parameters.")
                    lines.append(f'Query {query_type} `json:"-"`')
            if name == "TemplateInfo":
                lines.append('Profiles []TemplateProfile `json:"-"`')
            if name == "OperationSuccessResult":
                lines.append("headerOnlyID bool")
            for go, t, wire, req in fields:
                if go == "EmptyBody" and wire == "-":
                    lines.append("// EmptyBody sends {} when no update fields are set.")
                tag = wire + ("" if wire == "-" or req else ",omitzero")
                lines.append(f'{go} {t} `json:"{tag}"`')
            lines.extend(["}", ""])
        return "\n".join(lines)


def normalized(s, mode, parent=None):
    if "$ref" in s:
        return {"$ref": "#/$defs/" + mode + "_" + ref(s)}
    x = copy.deepcopy(s)
    # Preserve wire types and dispatch choices. Business values are evaluated by the API.
    for key in ("pattern", "minimum", "maximum", "maxLength", "maxItems", "minItems",
                "uniqueItems", "minProperties", "maxProperties"):
        x.pop(key, None)
    if parent != "path":
        x.pop("minLength", None)
    if mode != "in" or parent not in ("templateType", "LifecycleOnTimeout"):
        x.pop("enum", None)
    if mode != "in" or x.get("format") in ("uri", "uuid"):
        x.pop("format", None)
    if mode == "preview":
        # Retain required identities while allowing the sparse current-service receipts.
        if "required" in x:
            skip = {"code", "message", "requestId"} | SPARSE.get(parent, set())
            x["required"] = [k for k in x["required"] if k not in skip]
        if parent == "SandboxPage":
            # The regional list can return an empty string or null at the end.
            x["properties"]["nextToken"] = {"type": "string", "nullable": True}
        if parent == "PublicTemplate":
            x.pop("oneOf", None)
            x["properties"]["resourceTags"]["items"].pop("required", None)
        if parent in ("Sandbox", "SandboxConnection"):
            for k in ("alias", "clientID", "envdVersion", "memoryMB", "diskSizeMB", "accountID", "userID",
                      "sandboxIdleTimeoutInSeconds", "secure", "envdAccessToken"):
                x["properties"][k] = {}
    if mode == "in" and parent in NULL_INPUT:
        for k in NULL_INPUT[parent]:
            x["properties"][k]["nullable"] = True
    if mode == "in" and parent == "Tag":
        x.pop("required")
    for k in ("items", "not", "additionalProperties"):
        if isinstance(x.get(k), dict):
            x[k] = normalized(x[k], mode)
    props = x.get("properties", {})
    if props:
        x["properties"] = {k: normalized(v, mode, k) for k, v in props.items()}
    if mode == "in" and parent in ("CreateTemplateRuntimeConfig", "PublicUpdateTemplateRuntimeConfig"):
        # All public Go values inside the documented float range are serialized
        # at their original float64 precision, as in the Python SDK.
        max_float32 = float.fromhex("0x1.fffffep127")
        x["properties"]["cpu"].update(minimum=-max_float32, maximum=max_float32)
    for k in ("anyOf", "oneOf", "allOf"):
        if k in x:
            x[k] = [normalized(v, mode) for v in x[k]]
    if mode != "in":
        forbidden = [k for k, v in props.items() if v.get("writeOnly")]
        if forbidden:
            x["required"] = [k for k in x.get("required", []) if k not in forbidden]
            x.setdefault("allOf", []).extend(
                {"not": {"required": [k]}} for k in forbidden
            )
    # Public numeric formats are encoded in Go types. Bounds here also cover shape-only inputs.
    intbits = {"int32": 32, "int64": 64}.get(x.get("format"))
    if intbits:
        x["minimum"], x["maximum"] = -(1 << (intbits - 1)), (1 << (intbits - 1)) - 1
    if x.get("nullable"):
        del x["nullable"]
        return {"anyOf": [x, {"type": "null"}]}
    return x


def jsonlit(s):
    return json.dumps(s, ensure_ascii=False)


def generate():
    w = Writer()
    methods = []
    defs = {
        mode + "_" + k: normalized(v, mode, k)
        for mode in ("in", "out", "preview")
        for k, v in SCHEMAS.items()
    }
    table = []
    index = []
    for a, resource, method, verb, path, fs, body, body_req, success in ops():
        g = go_name(a)
        req = g + "Request"
        w.structs[req] = [
            w.field(g, k, shape, required, False)
            for k, (_, shape, required, _) in fs.items()
        ]
        if a == "CreateSandbox":
            # Client-side selection is resolved to one physical template before sending.
            w.structs[req].extend([("CPU", "*float32", "-", False), ("MemorySize", "*int32", "-", False)])
        if a in ("UpdateTemplate", "DeleteTemplate"):
            w.structs[req].append(("PhysicalOnly", "bool", "-", False))
        if a in ("CreateSandbox", "ConnectSandbox"):
            w.structs[req].append(("Connection", "*DataConnection", "-", False))
        if a == "ConnectSandbox":
            w.structs[req].append(("Retries", "*int", "-", False))
        if a == "ListSandboxes":
            w.structs[req].append(("TemplateName", "*string", "-", False))
        if a == "UpdateApiKey":
            w.structs[req].append(("EmptyBody", "bool", "-", False))
        code, shape = next(iter(success.items()))
        ret = output_name(a, resource, method, shape)
        w.responses.add(ret)
        w.declare(deref(shape), ret, True)
        if a in PROJECT:
            w.responses.add(PROJECT[a][1])
        locations = {}
        for loc in ("path", "query"):
            props = {
                k: normalized(s, "in", loc)
                for k, (location, s, r, e) in fs.items()
                if location == loc
            }
            reqs = [k for k, (location, s, r, e) in fs.items() if location == loc and r]
            locations[loc] = {
                "type": "object",
                "properties": props,
                "additionalProperties": False,
            }
            if reqs:
                locations[loc]["required"] = reqs
        if body:
            locations["body"] = normalized(body, "in")
        defs["req_" + a] = {
            "type": "object",
            "properties": locations,
            "required": ["path", "query"] + (["body"] if body_req else []),
            "additionalProperties": False,
        }
        defs["res_" + a] = normalized(shape, "out")
        defs["pre_" + a] = normalized(deref(shape), "preview", ret)
        if a == "DeleteTemplate":
            # Current POP receipts include these optional public envelope fields.
            defs["pre_" + a]["properties"].update({
                "success": {"type": "boolean"},
                "httpStatusCode": {"type": "integer"},
            })
        path_keys = [k for k, v in fs.items() if v[0] == "path"]
        query_keys = {k: v[3] for k, v in fs.items() if v[0] == "query"}
        spec = []
        if path in REGIONAL["paths"]:
            spec.extend(["regionalMethod:" + jsonlit(verb), "regionalPath:" + jsonlit(path)])
        if path_keys:
            spec.append("path: []string{" + ",".join(map(jsonlit, path_keys)) + "}")
        if any(v[0] == "context" for v in fs.values()):
            assert {k for k, v in fs.items() if v[0] == "context"} == {"teamId"}
            spec.append("teamContext:true")
        if a in EXTENSIONS["optionalTeamActions"]:
            spec.append("optionalTeam:true")
        if query_keys:
            spec.append(
                "query: map[string]string{"
                + ",".join(jsonlit(k) + ":" + jsonlit(v) for k, v in query_keys.items())
                + "}"
            )
        if method == "List":
            items = [
                k
                for k, v in deref(shape)["properties"].items()
                if v.get("type") == "array"
            ]
            assert len(items) == 1
            spec.append(f"items:{jsonlit(items[0])}")
        if body_req:
            spec.append("bodyRequired:true")
        table.append(jsonlit(a) + ":{" + ",".join(spec) + "},")
        methods.append((resource, method, a, req, ret, PROJECT.get(a), fs))
        index.append((a, resource, method, req, ret, fs))
    examples = json.loads((ROOT / "internal/contract/testdata/operations.json").read_text())
    expected = {case["action"] for case in examples}
    generated = {row[2] for row in methods}
    if expected != generated or len(expected) != len(examples) or len(generated) != len(methods):
        raise ValueError(f"missing, extra or duplicate public contract examples: {expected ^ generated}")
    deps = set()

    def references(s):
        if isinstance(s, dict):
            if "$ref" in s:
                k = ref(s)
                if k not in deps:
                    deps.add(k)
                    references(defs[k])
            for v in s.values():
                references(v)
        elif isinstance(s, list):
            for v in s:
                references(v)

    for k in list(defs):
        if k.startswith(("req_", "pre_")):
            deps.add(k)
            references(defs[k])
    executable = {
        "$schema": "https://json-schema.org/draft/2020-12/schema",
        "$defs": {k: v for k, v in defs.items() if k in deps},
    }
    resources = sorted({r for r, *_ in methods})
    lines = [BANNER, 'import "context"', "", "type Resources struct {"]
    lines.extend(r + " " + r + "Service" for r in resources)
    lines += ["}", "", "func newResources(c *Client) Resources { return Resources{"]
    lines.extend(f"{r}:{r}Service{{c}}," for r in resources)
    lines += ["}}", ""]
    lines.extend(f"type {r}Service struct {{ c *Client }}" for r in resources)
    for r, m, a, req, ret, proj, fs in methods:
        bind = a in ("CreateSandbox", "ConnectSandbox")
        dest = "Sandbox" if bind else proj[1] if proj else ret
        lines.extend(
            [
                "",
                f"// {m} calls {a} for the selected resource.",
                f"func (s {r}Service) {m}(ctx context.Context, req {req}) (*{dest},error) {{",
                f"p,err:=prepareControl({jsonlit(a)}, req, "
                + ("req.EmptyBody" if a == "UpdateApiKey" else "false")
                + ")",
                "if err!=nil { return nil,err }",
            ]
        )
        if a == "CreateSandbox":
            lines.append("p.profileCPU,p.profileMemory = req.CPU,req.MemorySize")
        if a in ("UpdateTemplate", "DeleteTemplate"):
            lines.append("p.physicalOnly = req.PhysicalOnly")
        if bind:
            retries = "req.Retries" if a == "ConnectSandbox" else "nil"
            lines.append(f"s.c,err=s.c.connectionForCall(ctx,req.Connection,{retries});if err!=nil{{return nil,err}}")
            lines.extend(
                [
                    "r,err:=p.execute(ctx,s.c)",
                    "if err!=nil{return nil,err}",
                    "sb,err:=s.c.bindSandbox(r,p.action,req.TeamID)",
                    "return sb,p.receiptError(r,err)",
                ]
            )
        elif m == "List":
            lines.append(f"return newPager[{dest}](s.c,p).nextPage(ctx)")
        else:
            lines += [
                f"return fetchControlPage[{dest}](ctx,s.c,p,{jsonlit(proj[0] if proj else '')})"
            ]
        lines += ["}"]
    lines += ["", "var controlRoutes=map[string]controlOperation{", *table, "}", ""]
    lines.append("var regionalReceipts = map[string]struct {code string; statusFields bool}{")
    for methods in REGIONAL["paths"].values():
        for operation in methods.values():
            if "x-sdk-success-code" in operation:
                schema = operation["responses"]["200"]["content"]["application/json"]["schema"]
                has_status = "true" if "success" in schema.get("properties", {}) else "false"
                lines.append(f'{json.dumps(operation["operationId"])}: {{{json.dumps(operation["x-sdk-success-code"])}, {has_status}}},')
    lines.extend(["}", ""])
    for r in sorted(w.responses):
        fallback = (
            'if v.RequestID==nil && meta.RequestID!="" {v.RequestID=Ptr(meta.RequestID)}'
            if any(k == "RequestID" for k, _, _, _ in w.structs[r])
            else ""
        )
        lines.append(
            f"func (v *{r}) attachControlMetadata(meta ResponseMetadata) {{ v.ResponseMetadata = meta; {fallback} }}"
        )
    return (
        {
            "models_gen.go": w.model_file(),
            "control_gen.go": "\n".join(lines) + "\n",
            "internal/contract/schemas.json": json.dumps(
                executable, ensure_ascii=False, separators=(",", ":")
            )
            + "\n",
        },
        index,
        w,
        defs,
    )


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--check", action="store_true")
    args = p.parse_args()
    files, index, _, _ = generate()
    for name, value in files.items():
        if name.endswith(".go"):
            value = subprocess.run(
                ["gofmt"], input=value, text=True, stdout=subprocess.PIPE, check=True
            ).stdout
        path = ROOT / name
        if args.check:
            if path.read_text() != value:
                raise SystemExit(f"stale generated file: {name}")
        else:
            path.write_text(value)
    counts = collections.Counter(value[0] for *_, fields in index for value in fields.values())
    print(f"{len(index)} operations, {counts['path']} path / {counts['query']} query / {counts['body']} body parameters")


if __name__ == "__main__":
    main()
