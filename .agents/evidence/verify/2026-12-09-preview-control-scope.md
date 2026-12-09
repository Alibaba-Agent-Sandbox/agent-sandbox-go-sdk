# Go preview resource removal

Date: 2026-12-09. Parent revision: `aacb2fa7eb0b115eeda168b44800d007b439f52d`.

## Public contract

Removed both exported client fields, nine control operations, their request and response types, and the two `ListPages` methods. Seven resources with 37 control operations remain. A separate Go consumer compiled the seven retained resource selectors and the template CPU/memory request fields. Compiling the removed selectors, resource types and list pagination references produced undefined-field/type errors.

## Module and contract checks

| Executed check | Result |
| --- | --- |
| `go mod verify`, `go vet ./...`, `go test -count=1 ./...`, `go test -race -count=1 ./...`, `gofmt -l .` | Passed with Go 1.25.14. The formatting check listed no files. Live tests requiring specific resources and opt-in credentials were skipped by the normal test runner. |
| `python scripts/generate_controls.py --check` | 37 operations, with 52 path, 34 query and 84 JSON input fields. |
| `python scripts/check_python_parity.py <matching-python-preview>` | 37 operations, 74 sync/async Python signatures, 170 input fields and 79 related types matched. |
| Native generator, using the pinned Python source | Reproduced the three generated Go native contract files byte for byte. |
| Independent review against the parent | The 44 remaining Go control and list-pagination methods and 136 retained public model declarations matched. Retained request and response fixtures matched. The two resources are absent from the user reference, examples and multi-size design. |

## Read-only cloud checks

A separate Go module imported the candidate through a module replacement and used existing RAM credentials against `sandbox.cn-hangzhou.aliyuncs.com`. Both reads requested one item. The Template query used the Team ID from the preceding response.

| Go call | HTTP | Result |
| --- | --- | --- |
| `client.Team.List(ctx, sandbox.ListTeamsRequest{MaxResults: sandbox.Ptr(int32(1))})` | 200 | One `TeamInfo` in `TeamPage.Teams` |
| `client.Template.List(ctx, sandbox.ListTemplatesRequest{TeamID: teamID, MaxResults: sandbox.Ptr(int32(1))})` | 200 | One `TemplateInfo` in `TemplatePage.Templates` |

No cloud resources were created, changed or deleted. These two reads did not requalify every preview operation against the service.
