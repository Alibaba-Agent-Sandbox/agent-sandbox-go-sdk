# Preview template size inputs and partial updates

Go 1.25.14, preview base `5d5d023`. A test overlay exercised `Template.Create` against the existing local HTTP fixture. The three partial or omitted-size calls each sent one creation with the original name and made no detail or list request.

| Request size | Size fields received by the HTTP server |
| --- | --- |
| CPU only | `{"cpu": 2}` |
| Memory only | `{"memorySize": 2048}` |
| Neither | No CPU or memory field |
| Both and empty extra-size array | `{"cpu": 2, "memorySize": 2048}`. One creation with the default-size suffix. |

The same fixture rejected a memory-only create with HTTP 400 and code `InvalidSize`. The client preserved the error and issued one create.

A separate three-size test started with disk size 4096 on every template. The last update to 7168 failed, leaving `[7168, 7168, 4096]`. An explicit restore to 4096 failed on the second template, leaving `[4096, 7168, 4096]`. The corresponding per-size states were `[done, done, failed]` and `[done, failed, pending]`.

`go mod verify`, `go vet ./...`, `go test ./...` and `go test -race ./...` passed. `python3 scripts/generate_controls.py` produced no tracked changes. No cloud writes or IAM changes were needed for this documentation update. Regional acceptance of omitted size fields was outside these tests. [Earlier hosted-service evidence](2026-12-09-inline-template-sizes.md)
