# Documentation structure alignment verification

Date: 2026-12-10. Scope: local Go fixtures, generated contracts, documentation
checks, and the independent Python preview contract at the CI pin
`299b313e050566987d5028d4df3d6b16475ebc17`. No new cloud resource was created.

| Check | Result |
| --- | --- |
| `go mod verify` | PASS. |
| `python3 scripts/generate_controls.py --check` | PASS: 37 operations, 52 path / 34 query / 84 body parameters. `docs/control.md` is no longer generated. |
| `python3 internal/native/generate.py --check` | PASS. |
| `python3 scripts/check_docs.py` | PASS: 36 Markdown files, 156 local links/anchors; argument tables valid. |
| `test -z "$(gofmt -l .)"` | PASS. |
| `go vet ./...` | PASS. |
| `go test ./...` | PASS. |
| `go test -race ./...` | PASS. |
| `python3 scripts/check_python_parity.py <299b313e checkout>` | PASS: 37 methods, 74 Python signatures, 170 fields, 79 nested/request/response types. |

The `.go` files and `schemas.json` are byte-identical to before this change; only
documentation, the doc-generation coupling and the doc check changed. The doc
code snippets are illustrative; the runnable programs under `examples/` are built
by `go test`. The four API Key writes and four Volume operations remain opt-in and
were not run, so their 实际输出 blocks are intentionally absent. Hosted-service
tests were not run in this local check.
