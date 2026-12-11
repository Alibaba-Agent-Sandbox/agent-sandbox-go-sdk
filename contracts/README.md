# Control contract sources

`control-2026-12-15.json` contains the 37 December operations and their referenced components. Eight additional operations use the August regional contract. It is the Go SDK subset of the publicly tracked Python SDK contract. The source OpenAPI digest identifies the original API revision. `reference.zh.json` contains the Chinese parameter notes used in the Go reference.

The generation script uses the Python standard library and the installed Go formatter. Regenerate the requests, models, wire validation and reference with `go generate ./...`. Run `python3 scripts/generate_controls.py --check` to check for changes. An independent checkout of the Python SDK can be compared using `python3 scripts/check_python_parity.py /path/to/agent-sandbox-python-sdk`.

The local HTTP tests use synthetic, non-secret examples from the Python contract test suite. They exercise the Go SDK's entry points and serialized results. Live tests use the separate service test configuration.

The public contract, method descriptions, and test cases were adapted under Apache-2.0 from the [candidate contract](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/5bf55d4f37742e3748a2b1ffd42f615871d4d5a4/specs/control-2026-12-15.json), [preview method reference](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/e88cedb8aef49f66cf444c38732d7c4c494ef46b/docs/preview-methods.md), [candidate method reference](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/5bf55d4f37742e3748a2b1ffd42f615871d4d5a4/docs/control.md) and [contract examples](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/tree/5bf55d4f37742e3748a2b1ffd42f615871d4d5a4/tests/fixtures).

[Response extensions](response-extensions.json) describe typed fields a service can supply in a receipt or page, independently of the request contract. Missing values stay absent.

[Regional POP operations](regional-operations-2026-08-20.json) supplies the eight operations served by Sandbox/2026-08-20. To reconstruct this projection, run `python scripts/project_regional_operations.py CATALOG.json OUTPUT.json` with the official regional metadata. The deployed numerical domain pagination fields are recorded separately from the catalog fields in the projection script. [Regional catalog](https://api.aliyun.com/meta/v1/products/Sandbox/versions/2026-08-20/api-docs.json)
