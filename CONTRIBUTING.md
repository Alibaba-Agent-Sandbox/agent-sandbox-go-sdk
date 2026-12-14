# Contributing

Edit control examples and field descriptions in `scripts/render_control_reference.py` and `contracts/reference.zh.json`. Regenerate the resource pages with `python3 scripts/generate_controls.py`. Follow the [API forwarding rules](AGENTS.md#keep-business-rules-in-the-api).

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

The default tests use local protocol fixtures. Set `SANDBOX_GO_LIVE=1` and `SANDBOX_ENDPOINT` to run the read-only regional probe with a RAM identity. Set `SANDBOX_TEAM_ID` for reads inside a Team. The read suite calls every public regional List and GetInfo operation. The domain, metrics and resource-usage probes use the August POP contract. For detail lookups it uses the configured Team, `SANDBOX_TEMPLATE_ID`, and optional `SANDBOX_GO_FIXTURE_SANDBOX_ID`, `SANDBOX_GO_FIXTURE_KEY_ID`, `SANDBOX_GO_FIXTURE_SNAPSHOT_ID`, `SANDBOX_GO_FIXTURE_VOLUME_ID` and `SANDBOX_GO_FIXTURE_DOMAIN_NAME`. With no designated resource it uses the first returned ID, or sends a lookup with a random ID when the list supplies none. A service rejection fails that positive case. Run `go test -count=1 -run '^TestLiveTargetReadOnly$' -v` and preserve service rejections separately from positive results. To run the 25 data methods on a real instance, set `SANDBOX_TEMPLATE_ID` to a ready template and run `go test -count=1 -run '^TestLiveEnvd$' -v`. The test creates and releases one instance. For the same exercise from within the region, also set `SANDBOX_GO_LIVE_REGION=1` and point `SANDBOX_GO_LINUX_TEST_BINARY` to the Linux/amd64 test binary, then run `TestLiveEnvdRegional`. Report outcomes in the pull request and keep detailed results in CI or outside the checkout. Keep credentials and private identifiers out of logs, fixtures and issues.

### Target regional write tests

Run `SANDBOX_GO_LIVE_TARGET_WRITES=1 go test -count=1 -timeout=20m -run '^TestLiveTargetWrites$' -v .` with an explicit `SANDBOX_ENDPOINT` and RAM credentials. Select one scenario with a Go subtest filter such as `-run '^TestLiveTargetWrites$/^Volume$'`. Reads with the target API version run before writes. A rejected preflight fails the selected scenario. Keep the exit code and per-scenario passes, failures and skips when recording results.

| Scenario | Additional inputs | Operations and assertions |
| --- | --- | --- |
| TeamAndQuota | Permission to create a disposable Team and manage its quota | Create, update and read back the marked Team. Set its previously absent quota to zero, read back the three limits, delete the quota and Team, and verify removal. The test preserves the Team if it contains a quota whose write or current limits it could not confirm. |
| APIKey | `SANDBOX_GO_LIVE_KEY_WRITES=1`, explicit authorization to create and rotate a test Key | Create an isolated Team and a short-lived Key. Verify scope, identity, a distinct reset secret, inactive status, then confirm removal in details and lists. Credentials stay in memory. |
| Template | `SANDBOX_TEAM_ID`, `SANDBOX_GO_TEMPLATE_IMAGE` | Build a tagged second-generation template with 2048 MB, wait for ready, change to 3072 MB, verify ready and release it. |
| Volume | `SANDBOX_TEAM_ID`, `SANDBOX_GO_OSS_BUCKET`, `SANDBOX_GO_OSS_ENDPOINT` | Create a temporary read-only volume descriptor for an existing bucket. Update its path, read back the settings and delete the descriptor. |
| SandboxAndSnapshot | `SANDBOX_TEAM_ID`, `SANDBOX_TEMPLATE_ID` for a ready second-generation template | Create an instance, check the changed timeout, create and delete its named snapshot, pause, reconnect by instance ID, verify running and release the bound instance. |
| PrivateL4 | Same Team and ready template, plus `SANDBOX_GO_L4_VPC_ID`, `SANDBOX_GO_L4_VSWITCH_ID`, `SANDBOX_GO_L4_SECURITY_GROUP_ID`; the runner can reach this VPC | Start a test TCP listener in a new private instance, allocate its endpoint and check the returned address, protocol, port and a per-run challenge response. |

Local `go test -run 'TestTargetOwnedWritesReachEveryOperation|TestTargetWritePreflightsDoNotWriteOnInvalidVersion' .` runs the same resource scenarios with a local stateful POP service and a TCP peer. It checks that each of the 23 write operations reaches the peer and that each regional preflight stops on an unsupported API version.

Use a topic branch and a Conventional Commit. Describe the user-visible change, applicable SDK version, checks run and significant limitations in the pull request. Preserve notices under the project's [Apache-2.0 license](LICENSE).

When the target control deployment is unavailable, run `go test -c -o /tmp/go-sdk-target.test .` in this checkout. In the matching preview checkout, configure the ordinary live-test Team, region and ready template, set `SANDBOX_GO_TARGET_TEST_BIN=/tmp/go-sdk-target.test` and run `go test -count=1 -run '^TestLiveExtendedSandbox$' -v`. Both implementations run their data and handle checks on the same real instance. The test sends the instance connection to the worker through stdin and releases the owned instance. This verifies the target data methods independently of the target control deployment.
