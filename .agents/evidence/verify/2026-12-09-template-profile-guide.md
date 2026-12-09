# Verification of the Go template guide

The candidate changes the guides and their generator. The Go runtime matches `ff7e4315e35ab0f5cf9d5d73160e5e55511089d0`.

## Local calls

On Linux/amd64 and Go 1.25.14, nine existing focused tests passed. Five additional subtests used a local HTTP service to check the examples and errors.

| Input | Observed result |
| --- | --- |
| Default 1/2048, JSON adds 4/12288 and repeats a built-in size | Five sizes. After removing the file, a launch at 4/12288 submitted one instance creation, and the returned handle contained the default template ID. |
| Delete an ordinary template whose name resembles a generated size | The delete targeted only its ID. A different template remained. |
| Delete a template with one of the two reserved tags missing | A template identification error preceded any delete. |
| First detail read returns 403 or 404 | The caller received the corresponding service error. Zero deletes. |

Existing tests also covered partial deletion and the instance ID returned in the error for a contradictory creation receipt. The public client used controlled responses in these tests.

## Repository checks

`go mod verify`, `go test -race ./...`, `go vet ./...` and `git diff --check` passed. `gofmt -l .` reported no files. Two runs of `python3 scripts/generate_controls.py` produced identical documentation. Python and Go reviewers independently checked the published method names, default size and deletion semantics.

The cloud cases are opt-in. [Separate hosted-service results](2026-12-09-preview-template-profiles.md) cover creation, selection and removal on Hangzhou.
