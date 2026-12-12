# Contributing

Start from the public method that a Go application calls. Changes to a method should include its Go signature, the request or response field it affects, an example when usage changes, and a test for the observable behavior. Read the repository's [contributor instructions](AGENTS.md).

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
```

The default tests use local protocol fixtures. For opt-in regional tests, set `SANDBOX_GO_LIVE=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID` and `SANDBOX_TEMPLATE_ID`. Provide the exact RAM actions or Team key needed. The tests create disposable resources that may incur charges. Report outcomes and limitations in the pull request. Keep detailed run logs in CI or a directory outside the checkout. Never include credentials, signed URLs, private account identifiers or unfiltered logs in a contribution.

The optional live cases have distinct prerequisites:

| Test | Inputs |
| --- | --- |
| `TestLivePreviewPOP/owned-api-keys` | Requires explicit permission to issue a long-lived key. Set `SANDBOX_GO_LIVE=1`, `AGENT_SANDBOX_GO_LIVE_POP=1` and `SANDBOX_GO_LIVE_KEY_WRITES=1` for this invocation. Use a RAM identity that can create and remove the test Team and manage its key. The test operates on its own new Team. |
| `TestLivePreviewPOP/owned-volume` | Supply `SANDBOX_GO_OSS_BUCKET` and `SANDBOX_GO_OSS_ENDPOINT`, or `SANDBOX_GO_FIXTURE_VOLUME_ID` for a designated source configuration. The test manages a new volume configuration. |
| `TestLivePrivateL4` | Set `SANDBOX_GO_LIVE=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID`, `SANDBOX_TEMPLATE_ID`, `SANDBOX_GO_L4_VPC_ID`, `SANDBOX_GO_L4_VSWITCH_ID` and `SANDBOX_GO_L4_SECURITY_GROUP_ID`. Use an ingress-enabled Team, a template with Python 3, and a runner that can reach the returned private endpoint. |

To exercise multi-size templates with the normal client, set `SANDBOX_GO_LIVE=1`, `SDK_LIVE_TEMPLATE_PROFILES=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID` and `SDK_ACCEPTANCE_TEMPLATE_IMAGE`. Use RAM credentials for the template actions and an existing Team key. Run `go test -count=1 -v . -run '^TestHostedNativeTemplateProfiles$'`. The test creates two sizes, a 2-vCPU/4096-MB default and a 4-vCPU/12288-MB alternative. It unsets the size configuration and uses the default template ID with both size fields to launch the alternative. A second client checks the instance's CPU, memory and command output. The test verifies cleanup by ID. [Required RAM actions](docs/template.md#用同一个模板启动不同规格的实例)

Use a topic branch and a Conventional Commit. Describe the user-visible change, applicable SDK version, checks run and significant limitations in the pull request. Preserve notices under the project's [Apache-2.0 license](LICENSE).

The opt-in extended tests reuse one owned instance. Set `SANDBOX_GO_LIVE=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID`, `SANDBOX_TEMPLATE_ID` and the existing credentials, then run `go test -count=1 -run '^TestLiveExtendedSandbox$' -v`. Enable the checks you need.

- `SANDBOX_GO_LIVE_SNAPSHOT_RESTORE=1` recovers a binary file separately by snapshot ID and qualified name.
- `SANDBOX_GO_TARGET_TEST_BIN` points to a local test executable built from the 0.0.1 checkout with `go test -c -o /tmp/go-sdk-target.test .`. Both implementations run their data and handle checks on the same instance. The target receives its actual connection through stdin.
- `SANDBOX_GO_LIVE_APPEND_MOUNTS=1` requires a template with a storage client installed. For a second-generation template, set `BuildConfig.InstallStorageClients` to `sandbox.Ptr(true)` when building it. Set `SANDBOX_GO_OSS_BUCKET`, `SANDBOX_GO_OSS_ENDPOINT`, `SANDBOX_GO_OSS_OBJECT` and `SANDBOX_GO_OSS_OBJECT_SHA256`. Supply an existing readable object and its independently verified SHA-256. If the template needs an explicit FC storage role for the test bucket, set `SDK_ACCEPTANCE_MOUNT_ROLE_ARN` to its existing role ARN. Only the mount source receives it. When snapshot or data tests also run, their instance keeps its normal role. The test creates a read-only volume, appends it to the running instance, verifies the reported mount and hashes the bytes it reads. It releases the instance before deleting its volume.
