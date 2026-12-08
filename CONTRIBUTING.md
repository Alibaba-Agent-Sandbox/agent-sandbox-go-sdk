# Contributing

Start from the public method that a Go application calls. Changes to a method should include its Go signature, the request or response field it affects, an example when usage changes, and a test for the observable behavior. Read the repository's [contributor instructions](AGENTS.md).

Run these commands with Go 1.25 or newer. The generation check also uses Python 3 and gofmt during development.

```sh
go mod verify
python3 scripts/generate_controls.py
git diff --exit-code
go test ./...
go test -race ./...
go vet ./...
```

The default tests use local protocol fixtures. For opt-in regional tests, set `SANDBOX_GO_LIVE=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID` and `SANDBOX_TEMPLATE_ID`. Provide the exact RAM actions or Team key needed. The tests create disposable resources that may incur charges. See the [verification record](.agents/evidence/verify/2026-12-08-go-sdk.md) for commands and observed results. Never include credentials, signed URLs, private account identifiers or unfiltered logs in a contribution.

Use a topic branch and a Conventional Commit. Describe the user-visible change, applicable SDK version, checks run and significant limitations in the pull request. Preserve notices under the project's [Apache-2.0 license](LICENSE).
