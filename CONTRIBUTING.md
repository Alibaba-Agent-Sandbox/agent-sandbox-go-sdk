# Contributing

Start from the public method that a Go application calls. Changes to a method should include its Go signature, the request or response field it affects, an example when usage changes, and a test for the observable behavior. Read the repository's [contributor instructions](AGENTS.md).

Follow the [API forwarding rules](AGENTS.md#keep-business-rules-in-the-api). For changes to validation, use a value outside the known examples and verify the actual request and response through the public method.

Organize the user guide and method reference by the same tasks as the [Python SDK](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/main/docs/README.md). Edit the corresponding resource page under `docs/` and link new tasks from the [guide index](docs/README.md). Document this language’s callable parameters, return types, error handling and examples. Label observed output with its source language when the distinction matters.

Run these commands with Go 1.25 or newer. The generation check also uses Python 3 and gofmt during development.

Run `python3 /path/to/matching-python-sdk/scripts/check_user_guide_parity.py /path/to/matching-python-sdk .` to compare user tasks, documented methods, examples and request IDs across both guides. Use the same service version. Run `python3 /path/to/matching-python-sdk/scripts/check_user_guide_fields.py /path/to/matching-python-sdk .` to check control input and response tables and the Python data method parameters.

```sh
go mod verify
python3 scripts/generate_controls.py
git diff --exit-code
python3 scripts/check_docs.py
go test ./...
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p 'test_*.py'
```

The default tests use local protocol fixtures. For opt-in regional tests, set `SANDBOX_GO_LIVE=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID` and `SANDBOX_TEMPLATE_ID`. Provide the exact RAM actions or Team key needed. The tests create disposable resources that may incur charges. Report outcomes and limitations in the pull request. Keep detailed run logs in CI or a directory outside the checkout. Never include credentials, signed URLs, private account identifiers or unfiltered logs in a contribution.

The optional live cases have distinct prerequisites:

| Test | Inputs |
| --- | --- |
| `TestLivePreviewPOP/owned-api-keys` | Requires explicit permission to issue a long-lived key. Set `SANDBOX_GO_LIVE=1`, `AGENT_SANDBOX_GO_LIVE_POP=1` and `SANDBOX_GO_LIVE_KEY_WRITES=1` for this invocation. Use a RAM identity that can create and remove the test Team and manage its key. The test verifies that a RAM lookup leaves the new Team’s key list empty, then explicitly creates, resets, disables and deletes one key. |
| `TestLivePreviewPOP/owned-volume` | Supply `SANDBOX_GO_OSS_BUCKET` and `SANDBOX_GO_OSS_ENDPOINT`, or `SANDBOX_GO_FIXTURE_VOLUME_ID` for a designated source configuration. The test manages a new volume configuration. |
| `TestLivePrivateL4` | Set `SANDBOX_GO_LIVE=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID`, `SANDBOX_TEMPLATE_ID`, `SANDBOX_GO_L4_VPC_ID`, `SANDBOX_GO_L4_VSWITCH_ID` and `SANDBOX_GO_L4_SECURITY_GROUP_ID`. Use an ingress-enabled Team, a template with Python 3, and a runner that can reach the returned private endpoint. |

To exercise multi-size templates with the normal client, set `SANDBOX_GO_LIVE=1`, `SDK_LIVE_TEMPLATE_PROFILES=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID` and `SDK_ACCEPTANCE_TEMPLATE_IMAGE`. Use RAM credentials for the template actions and an existing Team key. Run `go test -count=1 -v . -run '^TestHostedNativeTemplateProfiles$'`. The test creates two sizes, a 2-vCPU/4096-MB default and a 4-vCPU/12288-MB alternative. It unsets the size configuration and uses the default template ID with both size fields to launch the alternative. A second client checks the instance's CPU, memory and command output. The test verifies cleanup by ID. [Required RAM actions](docs/template.md#用同一个模板启动不同规格的实例)

Use a topic branch and a Conventional Commit. Describe the user-visible change, applicable SDK version, checks run and significant limitations in the pull request. Preserve notices under the project's [Apache-2.0 license](LICENSE).

The opt-in extended tests reuse one owned instance. Set `SANDBOX_GO_LIVE=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID`, `SANDBOX_TEMPLATE_ID` and the existing credentials, then run `go test -count=1 -run '^TestLiveExtendedSandbox$' -v`. Enable the checks you need.

- `SANDBOX_GO_LIVE_SNAPSHOT_RESTORE=1` recovers a binary file separately by snapshot ID and qualified name. Supply RAM snapshot create, list, get and delete permissions: this test uses POP for snapshot ownership checks, while instance calls retain the existing Team key. Snapshot creation has a 90-second test request timeout and call deadline in both snapshot suites; other calls keep their existing limits. This test setting does not change the SDK default or promise a service completion time.
- `SANDBOX_GO_TARGET_TEST_BIN` points to a local test executable built from the 0.0.1 checkout with `go test -c -o /tmp/go-sdk-target.test .`. Both implementations run their data and handle checks on the same instance. The target receives its actual connection through stdin.
- `SANDBOX_GO_LIVE_APPEND_MOUNTS=1` requires a template with a storage client installed. For a second-generation template, set `BuildConfig.InstallStorageClients` to `sandbox.Ptr(true)` when building it. Set `SANDBOX_GO_OSS_BUCKET`, `SANDBOX_GO_OSS_ENDPOINT`, `SANDBOX_GO_OSS_OBJECT` and `SANDBOX_GO_OSS_OBJECT_SHA256`. For Hangzhou use an OSS endpoint such as `https://oss-cn-hangzhou.aliyuncs.com`. Supply an existing readable object and its independently verified SHA-256. If the template needs an explicit FC storage role for the test bucket, set `SDK_ACCEPTANCE_MOUNT_ROLE_ARN` to its existing role ARN. Only the mount source receives it. When snapshot or data tests also run, their instance keeps its normal role. The test creates a read-only volume, appends it to the running instance, verifies the reported mount and hashes the bytes it reads. It releases the instance before deleting its volume.

## Release checks on the hosted service

Run [the live test runner](scripts/check_live.py) from the module root with Python 3.10 or newer and Go 1.25 or newer. Use a dedicated Team, a ready test template, the applicable switches above and a new output file outside the checkout. Each selected suite creates its own disposable resources when needed. The runner does not enable any opt-in switches. Remove test filters and fail-fast flags from `GOFLAGS` so that cleanup subtests can run.

| Suite | Scope and additional setup |
| --- | --- |
| `core` | Create, inspect, list, change timeout, pause, reconnect and delete. After updating from 1200 to 600 seconds, check the expiry in a separate detail request. |
| `data`, `regional` | Run the envd and handle checks locally. The regional suite runs them from both locations. Set `SANDBOX_GO_LIVE_REGION=1` and `SANDBOX_GO_LINUX_TEST_BINARY` to the executable from the same checkout built with `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go test -c -o "$SANDBOX_GO_LINUX_TEST_BINARY" .`. |
| `pop` | Set `AGENT_SANDBOX_GO_LIVE_POP=1`, `SANDBOX_GO_TEMPLATE_IMAGE` and the OSS volume fixture. Runs `lists` and `owned`. Checks quota, template, snapshot and volume details on resources created by this run. The POP test uses RAM for snapshots and looks up the Team’s only readable active key for the source sandbox, even when `SANDBOX_API_KEY` is set. |
| `read` | Separate read-only check with `AGENT_SANDBOX_GO_LIVE_POP=1`. Requires existing quota, key, template, snapshot and volume entries. Missing entries block this check. |
| `keys` | Only with separate long-lived key authorization and both key switches above. Exercises a key in a new Team. |
| `profiles`, `snapshot`, `mount`, `l4` | Use the multi-size, snapshot restore, read-only OSS mount and private network fixtures described above. Run `l4` from a host that can reach the private address. |
| `instance`, `metrics`, `build`, `volume`, `group`, `domain` | Set `SANDBOX_GO_LIVE_RELEASE=1` and prepare [the additional fixtures](scripts/release-methods.md). These groups cover Git, MCP helpers, instance metrics, monitoring, usage, template builds, the volume catalog, resource group moves and custom domains. |

For a full run, configure all required fixtures first. Run the key command only after obtaining explicit approval for that run.

```sh
reports=$(mktemp -d)
python3 scripts/check_live.py --output "$reports/main.json" core data pop profiles snapshot mount regional
python3 scripts/check_live.py --output "$reports/additional.json" instance metrics build volume group domain
python3 scripts/check_live.py --output "$reports/private.json" l4
python3 scripts/check_live.py --output "$reports/keys.json" keys
```

Require success from each command. A nonzero exit, failed package, missing result, duplicate terminal event, skipped or failed subtest blocks that selection. A subset can only certify the named suites. Each JSON summary records the selected suites, process status and individual outcomes without raw service logs. The default offline test command does not run these cloud checks.
