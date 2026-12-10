# Control contract sources

`control-2026-12-15.json` is the pinned input contract with 37 resource operations and their referenced components. The current Team-key gateway also provides an independent operation to append mounts on a running instance. The preview generator exposes 38 operations across seven resources. The source OpenAPI digest identifies the original API revision.

The generation script uses the Python standard library and the installed Go formatter. Regenerate the requests, models and wire validation with `go generate ./...`. Run `python3 scripts/generate_controls.py --check` to check for changes. `docs/control.md` is maintained by hand, like the Python SDK's `docs/preview-methods.md`; `python3 scripts/check_docs.py` checks its argument tables, links and anchors. The preview wire projection uses the public types in this checkout. Check its three generated files with `python3 internal/native/generate.py --check`. For an offline check, append the path to a local Python SDK checkout at the revision pinned in `internal/native/generate.py`. The generator verifies the hashes of the native wire definitions and HTTP examples before using them.

An independent checkout of the Python SDK can be compared using `python3 scripts/check_python_parity.py /path/to/agent-sandbox-python-sdk`.

The [preview extensions](preview-control-extensions.json) contain the reviewed native template-name prefix, plan, source image registry, copy destination and response fields. The generator combines them with the pinned December contract for the preview module. Prefix lookup covers ordinary names and the service names of managed templates. [Alibaba Cloud Sandbox API metadata](https://api.aliyun.com/meta/v1/products/Sandbox/versions/2026-08-20/api-docs.json)

The Team-key Sandbox detail and list can return named mounts with their paths. The current Sandbox detail specification documents this field separately from the POP API. [Alibaba Cloud named volume mounts](https://help.aliyun.com/zh/agent-sandbox/append-mount-volume)

The local HTTP tests use synthetic, non-secret examples from the Python contract test suite. They exercise the Go SDK's entry points and serialized results. Live tests use the separate service test configuration.

The public contract, method descriptions, and test cases were adapted under Apache-2.0 from the [candidate contract](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/5bf55d4f37742e3748a2b1ffd42f615871d4d5a4/specs/control-2026-12-15.json), [preview method reference](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/e88cedb8aef49f66cf444c38732d7c4c494ef46b/docs/preview-methods.md), [candidate method reference](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/5bf55d4f37742e3748a2b1ffd42f615871d4d5a4/docs/control.md) and [contract examples](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/tree/5bf55d4f37742e3748a2b1ffd42f615871d4d5a4/tests/fixtures).
