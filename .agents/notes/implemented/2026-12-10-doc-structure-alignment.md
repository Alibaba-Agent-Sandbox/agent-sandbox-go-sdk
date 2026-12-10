# Documentation structure alignment with the Python SDK

The Go user docs now follow the same structure as the Python SDK. The Python
counterpart is [the Python preview method manual](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/main/docs/preview-methods.md).
Only the language idiom differs; the section layout and content coverage match.

| Item | Decision |
| --- | --- |
| Method manual | `docs/control.md` mirrors `docs/preview-methods.md`: a task index, how to call, per-resource methods with 入参 / 出参 / 调用 / 实际输出, then data methods, handles and the build recipe. Column headers stay Go-idiomatic (`入参 / Go 类型 / 填写条件 / 含义和取值`); required/optional uses `必填 / 非必填`. |
| Maintenance | `docs/control.md` is maintained by hand, like the Python manual. The doc-generation coupling is removed: `scripts/render_control_reference.py`, `contracts/reference.zh.json` and the `--target-docs` flag are deleted. `scripts/generate_controls.py` still generates and checks the `.go` files and `schemas.json`. |
| Doc check | Added `scripts/check_docs.py` (local links and anchors, and the `control.md` argument-table format), mirroring the Python `scripts/check_docs.py`. Wired into CI and the CONTRIBUTING definition of done. |
| Result examples | `docs/control-results.md` is folded into the per-method 实际输出 blocks and removed. |
| Configuration | `docs/configuration.md` is reordered to RAM-first to match Python (`配置 RAM 凭据` then `配置 Team API Key`). The Go `Config` field table and RAM Action table are kept as Go-specific reference. |
| Supporting docs | `docs/README.md`, `docs/data.md`, `docs/sandbox-states.md` and `examples/README.md` follow the Python counterparts. |
| Missing outputs | The four API Key writes and four Volume operations have no authorized Go cloud run, so they list 入参 / 出参 / 调用 only. The intro states this. No output is fabricated; `AllocateL4Endpoint` shows its real HTTP 503. |

No public method, request field, response field or runtime behavior changed.
