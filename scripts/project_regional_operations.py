"""Project the eight regional POP operations used by the SDK from the official catalog."""
import argparse
import hashlib
import json
from pathlib import Path

OPERATIONS = {
    "ListCustomDomains": "CustomDomain", "CreateCustomDomain": "CustomDomain",
    "GetCustomDomain": "CustomDomain", "UpdateCustomDomain": "CustomDomain",
    "DeleteCustomDomain": "CustomDomain", "ChangeResourceGroup": "ResourceGroup",
    "GetMetricData": "Metrics", "GetResourceUsage": "ResourceUsage",
}


def project(data):
    catalog = json.loads(data)
    if (catalog["info"]["product"], catalog["info"]["version"]) != ("Sandbox", "2026-08-20"):
        raise ValueError("Expected the Sandbox 2026-08-20 metadata")
    paths, schemas = {}, {}

    def shape(node):
        if "$ref" in node:
            source = node["$ref"].split("/")[-1]
            name = "Regional" + source
            if name not in schemas:
                schemas[name] = shape(catalog["components"]["schemas"][source])
            return {"$ref": "#/components/schemas/" + name}
        result = {k: node[k] for k in ("type", "format", "enum", "default", "minimum", "maximum",
                                       "minLength", "maxLength", "nullable") if k in node}
        if "properties" in node:
            result["properties"] = {k: shape(v) for k, v in node["properties"].items()}
            required = [k for k,v in node["properties"].items() if v.get("required") is True]
            if required:
                result["required"] = required
        for key in ("items", "additionalProperties"):
            if key in node:
                result[key] = shape(node[key]) if isinstance(node[key], dict) else node[key]
        return result

    for action, resource in OPERATIONS.items():
        original = catalog["apis"][action]
        op = {"operationId": action, "tags": [resource]}
        for param in original.get("parameters", []):
            where, schema = param["in"], shape(param["schema"])
            if where == "body":
                op["requestBody"] = {"content": {"application/json": {"schema": schema}}}
                if action == "ChangeResourceGroup":
                    op["requestBody"]["required"] = True
            else:
                field = {"name": param["name"], "in": where, "schema": schema}
                if where == "path" or param.get("required") or param["schema"].get("required"):
                    field["required"] = True
                if param.get("style") == "json":
                    field["x-cloudspec-parseType"] = "json"
                op.setdefault("parameters", []).append(field)
        op["responses"] = {
            status: {"content": {"application/json": {"schema": shape(response["schema"])}}}
            for status, response in original["responses"].items() if status.startswith("2")
        }
        if action == "ListCustomDomains":
            # The deployed numeric paginator also accepts these two query fields.
            for key in ("pageNumber", "pageSize"):
                op["parameters"].append({"name": key, "in": "query", "schema": {"type": "integer"}})
                op["responses"]["200"]["content"]["application/json"]["schema"]["properties"][key] = {"type": "integer"}
        if action in ("ListCustomDomains", "DeleteCustomDomain", "GetMetricData", "GetResourceUsage"):
            # The regional catalog documents a string business code of "200" on success.
            op["x-sdk-success-code"] = "200"
        if action in ("ListCustomDomains", "GetMetricData", "GetResourceUsage"):
            properties = op["responses"]["200"]["content"]["application/json"]["schema"]["properties"]
            properties.update(success={"type": "boolean"}, httpStatusCode={"type": "integer"})
        verb, = original["methods"]
        paths.setdefault(original["path"], {})[verb] = op
    return {"version": "2026-08-20", "catalogSha256": hashlib.sha256(data).hexdigest(),
            "paths": paths, "schemas": schemas}


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("catalog", type=Path)
    p.add_argument("output", type=Path)
    p.add_argument("--check", action="store_true", help="compare the projected contract without changing it")
    args = p.parse_args()
    projected = json.dumps(project(args.catalog.read_bytes()), indent=2) + "\n"
    if args.check:
        if args.output.read_text() != projected:
            raise SystemExit(f"stale regional API projection: {args.output}")
    else:
        args.output.write_text(projected)
