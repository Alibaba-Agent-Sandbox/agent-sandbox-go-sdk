# Template size override and exact selection

Tested on 2026-12-09 from preview base `6f1be3b` with Go 1.25.14. Independent Go test binary SHA-256 `a66ad2287391c424bcfc22f45a4db8aa6dd3cefdd2d30e56a82bf2280df25949`.

## Host-side checks

`go test -count=1 -json ./...` produced 223 passing tests/subtests and seven opt-in skips in the local run. `go test -race -count=1 ./...`, `go vet ./...`, `go mod verify` and gofmt checks passed. Regenerating the control guide produced the same bytes. The cross-language parity check against the corresponding Python worktree covered 37 methods, 74 Python signatures, 170 fields and 79 nested or request/response types.

Two negative controls against the prior implementation exposed the extra 8/16384 size and a cloud request for a CPU-only input. The fixed public Go entry point rejected an incomplete pair before transport, required template access for explicit sizes and used the chosen member ID in its only instance write. A different or invalid value of the environment variable after creation did not affect reads or deletion. Controlled tests also covered `[]`, duplicates, invalid JSON and a 403 on template lookup.

## Hangzhou service

Ran the candidate binary with `-test.count=1 -test.run '^TestHostedNativeTemplateProfiles$'`. Result was PASS. Created a temporary template with 2/4096 as its default and set `AGENT_SANDBOX_TEMPLATE_PROFILES` to `[{"cpu":4,"memory_size":12288},{"cpu":2,"memory_size":4096}]`. Cleared the variable before querying, selecting, updating and deleting the template.

| Go call | Actual returned values or observations |
| --- | --- |
| Template.Create and GetInfo | `[(2,4096,"<T1>"), (4,12288,"<T2>")]`, both ready. IDs redact distinct service IDs. |
| Template.List | One entry with default ID `<T1>`. |
| Sandbox.Create with TemplateID `<T1>`, CPU 4 and MemorySize 12288 | Returned `<S1>` and exposed the default ID `<T1>`. An independent connection read CPU 4 and memoryMB 12288. |
| Commands.Run on the connected instance | `printf ready` returned stdout `"ready"`, exit code 0. |
| Sandbox.List, Template.Update | The filtered list found the created instance. Both underlying templates returned allowInternetAccess=false after update. |
| Kill and Template.Delete | The released instance returned 404. Both original template IDs returned 404 TemplateNotFound after deletion. |

Independent reviews checked the SDK tags, CPU/memory lookup, permission errors and candidate documentation. The hosted result covers this particular feature on the Hangzhou service. This run did not publish a Go version.
