# Profile final review verification

Date: 2026-12-10. Scope: local Go fixtures, generated contracts, documentation, and the independent Python preview contract checkout. No new cloud resource was created.

| Check | Result |
| --- | --- |
| `go mod verify` | PASS. |
| `python3 scripts/generate_controls.py --check` | PASS: 37 operations, 52 path / 34 query / 84 body parameters. |
| `python3 internal/native/generate.py --check` | PASS. |
| `test -z "$(gofmt -l .)"` | PASS. |
| `go vet ./...` | PASS. |
| `go test ./...` | PASS. |
| `go test -race ./...` | PASS. |
| `python3 scripts/check_python_parity.py ../sdk-profile-final-python` | PASS: 37 methods, 74 Python signatures, 170 fields, 79 nested/request/response types. |

Targeted regressions cover complete additional-size submission, one grouped service page, default-ID selection, and operation-level partial-write errors. The hosted-service tests remain opt-in and were not run in this local check.

The CI Python contract pin still references the previous reviewed Python commit until the Python preview change lands. After that merge, update the pin to the reviewed Python head and rerun parity.
