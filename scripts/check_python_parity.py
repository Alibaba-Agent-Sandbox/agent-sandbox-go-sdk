"""Compare Go control methods to an independently checked-out Python SDK. No packages are imported."""

import argparse
import ast
import json
from collections import Counter
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[1]
GO_FIELD = re.compile(r'^\s*\w+\s+(\S+)\s+`json:"([^",]+)(?:,[^"]+)?"`', re.M)
GO_METHOD = re.compile(
    r"^func \(s (\w+)Service\) (\w+)\(ctx context.Context, req (\w+)\) \(\*(\w+), error\) \{\n"
    r'\s*p, err := prepareControl\("([^"]+)"',
    re.M,
)


def snake(name):
    s = re.sub(r"(.)([A-Z][a-z]+)", r"\1_\2", name)
    return re.sub(r"([a-z0-9])([A-Z])", r"\1_\2", s).lower()


def assignments(source):
    return {
        n.targets[0].id: ast.literal_eval(n.value)
        for n in source.body
        if isinstance(n, ast.Assign) and isinstance(n.targets[0], ast.Name)
    }


def check(checkout):
    src = checkout / "src/agent_sandbox_sdk"
    meta = assignments(ast.parse((src / "_schema_data.py").read_text()))
    operations = meta["OPERATIONS"]
    pyclasses = {
        c.name: c
        for c in ast.parse((src / "_resources.py").read_text()).body
        if isinstance(c, ast.ClassDef)
    }
    structs = re.findall(r"^type (\w+) struct \{(.*?)^\}", (ROOT / "models_gen.go").read_text(), re.M | re.S)
    models = {name: {key: typ for typ, key in GO_FIELD.findall(body) if key != "-"} for name, body in structs}
    # Exported options omitted from JSON still belong to the public request signature.
    local_fields = {
        name: dict(re.findall(r'^\s*([A-Z]\w*)\s+(\S+)\s+`json:"-"`', body, re.M))
        for name, body in structs
    }
    generated = (ROOT / "control_gen.go").read_text()
    go = GO_METHOD.findall(generated)
    route_table = re.search(r"^var controlRoutes = map\[string\]controlOperation\{(.*?)^\}", generated, re.M | re.S)
    if route_table is None:
        raise ValueError("Cannot find the generated control route map")
    routes = dict(re.findall(r'^\s*"([^"]+)":\s*\{([^\n]*)\},$', route_table[1], re.M))
    ids = {row[-1] for row in go}
    if len(ids) != len(go) or ids != set(operations):
        raise ValueError(
            f"Missing or extra operations: {sorted(ids ^ set(operations))}"
        )
    # Include methods that do not use the canonical generator signature.
    # A second List alias would otherwise escape the cross-language comparison.
    expected_methods = {(resource, method) for resource, method, *_ in go}
    expected_methods.update({("Sandbox", "FromConnection"), ("Sandbox", "GetMetrics")})
    catalog_file = src / "_team_key_resources.py"
    if catalog_file.exists():
        mixins = {cl.name: cl for cl in ast.parse(catalog_file.read_text()).body if isinstance(cl, ast.ClassDef)}
        for resource in ("Template", "Volume"):
            per_mode = []
            for prefix in ("", "Async"):
                mixin = prefix + "Available" + resource + "s"
                cls = pyclasses[prefix + resource]
                if mixin not in {ast.unparse(base) for base in cls.bases}:
                    raise ValueError(f"Missing {mixin} on {prefix}{resource}")
                methods = {fn.name for fn in mixins[mixin].body
                           if isinstance(fn, (ast.FunctionDef, ast.AsyncFunctionDef)) and not fn.name.startswith("_")}
                if "list_available" not in methods:
                    raise ValueError(f"Missing {prefix}{resource}.list_available")
                per_mode.append(methods)
            if per_mode[0] != per_mode[1]:
                raise ValueError(f"Different sync/async {resource} methods: {sorted(per_mode[0] ^ per_mode[1])}")
            for method in per_mode[0]:
                public_name = "".join(part.capitalize() for part in method.split("_"))
                expected_methods.add((resource, public_name))
    exported_methods = set()
    for file in ROOT.glob("*.go"):
        if not file.name.endswith("_test.go"):
            exported_methods.update(re.findall(
                r"^func \(\w+ \*?(\w+)Service\) ([A-Z]\w*)\(", file.read_text(), re.M
            ))
    if exported_methods != expected_methods:
        raise ValueError(f"Missing or extra public resource methods: {sorted(exported_methods ^ expected_methods)}")
    schemas = meta["SCHEMAS"]["Target"]
    input_schemas = {**schemas, **meta.get("TARGET_INPUT_OVERRIDES", {})}
    output_schemas = {**schemas, **meta.get("TARGET_OUTPUT_OVERRIDES", {})}
    config_sources = (ROOT / "config.go").read_text()
    binding_file = ROOT / "connection_options.go"
    if binding_file.exists():
        config_sources += binding_file.read_text()
    go_schemas = json.loads((ROOT / "internal/contract/schemas.json").read_text())["$defs"]
    sandbox_body = go_schemas["in_CreateSandboxRequest"]["properties"]
    null_fields = {"metadata", "envVars", "network"}
    counters = Counter()
    visited = set()

    def check_input_field(shape, typ, required, path):
        # Python publishes normalized OpenAPI shapes. Optional[T] has three
        # states; *T has two. Slices and maps use nil to represent omission.
        def permits_null(node, schemas=input_schemas):
            if node.get("type") == "null" or None in node.get("enum", []):
                return True
            if "$ref" in node:
                return permits_null(schemas[node["$ref"].rsplit("/", 1)[1]], schemas)
            return any(permits_null(part, schemas) for part in node.get("anyOf", []) + node.get("allOf", []))

        if permits_null(shape):
            name = path.removeprefix("CreateSandbox.")
            sandbox_null_field = (name != path and name in null_fields
                                  and permits_null(sandbox_body[name], go_schemas))
            if not (sandbox_null_field or typ.startswith("Optional[")):
                raise ValueError(f"{path}: {typ} cannot distinguish omitted, null and a value")
        elif typ.startswith("Optional[") or (required and typ.startswith("*")):
            raise ValueError(f"{path}: {typ} differs from the required/nullable contract")
        elif not required and not typ.startswith(("*", "[]", "map[")):
            # Both public Go values use omitzero and preserve an explicit
            # empty value. Their method-level wire regressions cover both cases.
            build_value = (path, typ) in (("CreateTemplate.buildConfig", "TemplateBuildConfig"),
                                           ("CreateTemplate.buildConfig.image", "string"))
            if not build_value:
                raise ValueError(f"{path}: {typ} cannot represent an omitted field")
        check_type(shape, typ, "request", path)

    def check_type(shape, typ, direction, path, allow_superset=False):
        if not shape:
            return
        base = typ.removeprefix("*")
        if base.startswith("Optional["):
            base = base[9:-1]
        if "anyOf" in shape:
            nonnull = [branch for branch in shape["anyOf"]
                       if branch.get("type") != "null" and branch.get("enum") != [None]]
            for branch in nonnull:
                # Both branches use the ordinary Go build struct. Layer accepts
                # a subset of its fields, enforced by the request validator.
                layer = branch.get("$ref", "").endswith("/CreateLayerTemplateBuildConfig")
                check_type(branch, base, direction, path, allow_superset=layer)
            return
        if "$ref" in shape:
            key = shape["$ref"].split("/")[-1]
            definitions = input_schemas if direction == "request" else output_schemas
            check_type(definitions[key], base, direction, path, allow_superset)
            return
        if "oneOf" in shape and "properties" not in shape:
            # The ordinary/Layer alternatives are represented by a typed superset.
            for branch in shape["oneOf"]:
                check_type(branch, base, direction, path)
            return
        for branch in shape.get("allOf", []):
            if "$ref" in branch or "properties" in branch:
                check_type(branch, base, direction, path)
        t = shape.get("type")
        if t == "array":
            if not base.startswith("[]"):
                raise ValueError(f"{path}: {typ} must be a slice")
            check_type(shape["items"], base[2:], direction, path + "[]")
        elif t == "object" and "properties" in shape:
            fields = models[base]
            if direction == "request" and local_fields[base]:
                raise ValueError(f"{path}: unmatched nested options {sorted(local_fields[base])}")
            expected = {
                k
                for k, v in shape["properties"].items()
                if not v.get("writeOnly" if direction == "response" else "readOnly")
            }
            if expected - fields.keys() or (not allow_superset and fields.keys() != expected):
                raise ValueError(
                    f"{path}/{base}: missing or extra {fields.keys() ^ expected}"
                )
            if (base, direction) in visited:
                return
            visited.add((base, direction))
            for k in expected:
                if direction == "request":
                    check_input_field(shape["properties"][k], fields[k],
                                      k in shape.get("required", ()), path + "." + k)
                else:
                    check_type(shape["properties"][k], fields[k], direction, path + "." + k)
        elif t == "object" and "additionalProperties" in shape:
            if not base.startswith("map[string]"):
                raise ValueError(path + ":" + typ)
            elem = shape["additionalProperties"]
            if isinstance(elem, dict):
                check_type(elem, base[len("map[string]") :], direction, path + "[key]")
        elif t in ("integer", "number", "boolean", "string"):
            expected = {
                "integer": {"int", "int32", "int64"},
                "number": {"float32", "float64"},
                "boolean": {"bool"},
                "string": {"string"},
            }[t]
            fmt = shape.get("format")
            if fmt in ("int32", "int64", "float", "double"):
                expected = {{"float": "float32", "double": "float64"}.get(fmt, fmt)}
            if fmt == "float" and path.endswith((".runtimeConfig.cpu", ".snapshot.cpuCount", ".snapshots[].cpuCount")):
                expected = {"float64"}
            if base not in expected:
                raise ValueError(f"{path}: {typ} does not represent {fmt or t}")

    for resource, method, request, returned, action in go:
        record = operations[action]
        signature = {snake(k) for k in models[request]}
        local = local_fields[request]
        signature.update(snake(name) for name in local if name not in {"Connection", "NullFields"})
        if action == "CreateSandbox" and (local.get("CPU"), local.get("MemorySize")) != ("*float64", "*int32"):
            raise ValueError(f"{action}: expected the two typed, SDK-only size selectors")
        if action == "CreateSandbox" and local.get("NullFields") != "CreateSandboxNullFields":
            raise ValueError("CreateSandbox: missing explicit null for metadata, envVars and network")
        if action == "ListSandboxes" and local.get("TemplateName") != "*string":
            raise ValueError("ListSandboxes: expected the optional regional template name filter")
        if "Prefix" in local:
            assert local["Prefix"] == "*string"
        if "Connection" in local:
            if local["Connection"] != "*DataConnection":
                raise ValueError(f"{action}: untyped connection options")
            settings = re.search(r"type DataConnection struct \{([^}]*)\}", config_sources, re.S)
            for field, option in (("URL","envd_url"), ("DirectURL","envd_direct_url"), ("Version","envd_version"),
                                  ("Logger","logger"), ("Proxy","proxy")):
                if not settings or not re.search(r"\b" + field + r"\b", settings[1]):
                    raise ValueError(f"{action}: missing Go connection option {field}")
                signature.add(option)
        if "Retries" in local:
            assert local["Retries"] == "*int"
        for prefix in ("", "Async"):
            c = pyclasses[prefix + ("ApiKey" if resource == "APIKey" else resource)]
            f = next(
                n
                for n in c.body
                if isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef))
                and n.name == snake(method)
            )
            names = {
                v.arg for v in [*f.args.posonlyargs, *f.args.args, *f.args.kwonlyargs]
            } - {"cls", "self", "request_timeout", "api_headers"}
            if names != signature:
                raise ValueError(
                    f"{action}/{c.name}: different parameters: {names ^ signature}"
                )
        business = record["parameters"]
        route = routes[action]
        path = re.search(r'path: \[\]string\{([^}]*)\}', route)
        query = re.search(r'query: map\[string\]string\{([^}]*)\}', route)
        path_names = set(re.findall(r'"([^"]+)"', path[1])) if path else set()
        query_names = set(re.findall(r'"([^"]+)":', query[1])) if query else set()
        locations = {(key, "path") for key in path_names} | {(key, "query") for key in query_names}
        context_names = {"teamId"} if re.search(r"teamContext:\s*true", route) else set()
        locations.update((key, "context") for key in context_names)
        locations.update((key, "body") for key in models[request].keys() - path_names - query_names - context_names)
        headers = {}
        if action == "CreateSandbox" and "p.idempotencyKey = req.IdempotencyKey" in generated:
            headers["Idempotency-Key"] = local.get("IdempotencyKey", "")
        locations.update((key, "header") for key in headers)
        expected = {(key, loc) for loc, key, _, _ in business.values()}
        if locations != expected:
            raise ValueError(f"{action}: field names or positions differ: {sorted(locations ^ expected)}")
        for py, (loc, k, shape, required) in business.items():
            counters[loc] += 1
            typ = headers[k] if loc == "header" else models[request][k]
            check_input_field(shape, typ, required, action + "." + k)
        result, shape = next(iter(record["responses"].values()))
        result = {"Self": "SandboxConnectionResult"}.get(result, result)
        if action in ("CreateSandbox", "ConnectSandbox"):
            if returned != "Sandbox":
                raise ValueError(f"{action}: expected an instance")
            go_result = "SandboxConnectionResult"
        elif "project" in record:
            full = output_schemas[shape["$ref"].split("/")[-1]]
            shape = full["properties"][record["project"]]
            go_result = returned
        else:
            go_result = returned
        check_type(shape, go_result, "response", action + ".result")
    print(
        f"{checkout.name}: {len(go)} methods, {2 * len(go)} Python signatures, {sum(counters.values())} fields, {len(visited)} nested/request/response types"
    )


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("checkouts", nargs="+", type=Path)
    for checkout in p.parse_args().checkouts:
        check(checkout)


if __name__ == "__main__":
    main()
