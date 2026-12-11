# Contributing

Start from the public method that a Go application calls. Changes to a method should include its Go signature, the request or response field it affects, an example when usage changes, and a test for the observable behavior. Read the repository's [contributor instructions](AGENTS.md).

Run these commands with Go 1.25 or newer. The generation check also uses Python 3 and gofmt during development.

Run `python3 /path/to/matching-python-sdk/scripts/check_user_guide_parity.py /path/to/matching-python-sdk .` to compare user tasks, documented methods, examples and request IDs across both guides. Use the same service version. Run `python3 /path/to/matching-python-sdk/scripts/check_user_guide_fields.py /path/to/matching-python-sdk .` to compare each control method’s parameter and response-field tables.

```sh
go mod verify
python3 scripts/check_docs.py
python3 scripts/generate_controls.py
git diff --exit-code
go test ./...
go test -race ./...
go vet ./...
```

The default tests use local protocol fixtures. Set `SANDBOX_GO_LIVE=1` and `SANDBOX_ENDPOINT` to run the read-only regional probe with a RAM identity. Set `SANDBOX_TEAM_ID` for reads inside a Team. The read suite exercises List and GetInfo on all seven resources. For detail lookups it uses the configured Team, `SANDBOX_TEMPLATE_ID`, and optional `SANDBOX_GO_FIXTURE_SANDBOX_ID`, `SANDBOX_GO_FIXTURE_KEY_ID`, `SANDBOX_GO_FIXTURE_SNAPSHOT_ID` and `SANDBOX_GO_FIXTURE_VOLUME_ID`. With no designated resource it uses the first returned ID, or sends a lookup with a random ID when the list supplies none. A service rejection fails that positive case. Run `go test -count=1 -run '^TestLiveTarget' -v` and preserve service rejections separately from positive results. To run the 25 data methods on a real instance, set `SANDBOX_TEMPLATE_ID` to a ready template and run `go test -count=1 -run '^TestLiveEnvd$' -v`. The test creates and releases one instance. For the same exercise from within the region, also set `SANDBOX_GO_LIVE_REGION=1` and point `SANDBOX_GO_LINUX_TEST_BINARY` to the Linux/amd64 test binary, then run `TestLiveEnvdRegional`. Report outcomes in the pull request and keep detailed results in CI or outside the checkout. Keep credentials and private identifiers out of logs, fixtures and issues.

Use a topic branch and a Conventional Commit. Describe the user-visible change, applicable SDK version, checks run and significant limitations in the pull request. Preserve notices under the project's [Apache-2.0 license](LICENSE).

When the target control deployment is unavailable, run `go test -c -o /tmp/go-sdk-target.test .` in this checkout. In the matching preview checkout, configure the ordinary live-test Team, region and ready template, set `SANDBOX_GO_TARGET_TEST_BIN=/tmp/go-sdk-target.test` and run `go test -count=1 -run '^TestLiveExtendedSandbox$' -v`. Both implementations run their data and handle checks on the same real instance. The test sends the instance connection to the worker through stdin and releases the owned instance. This verifies the target data methods independently of the target control deployment.
