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

The optional live cases have distinct prerequisites:

| Test | Inputs |
| --- | --- |
| `TestLivePreviewPOP/owned-api-keys` | Requires explicit permission to issue a long-lived key. Set `SANDBOX_GO_LIVE=1`, `AGENT_SANDBOX_GO_LIVE_POP=1` and `SANDBOX_GO_LIVE_KEY_WRITES=1` for this invocation. Use a RAM identity that can create and remove the test Team and manage its key. The test operates on its own new Team. |
| `TestLivePreviewPOP/owned-volume` | Supply `SANDBOX_GO_OSS_BUCKET` and `SANDBOX_GO_OSS_ENDPOINT`, or `SANDBOX_GO_FIXTURE_VOLUME_ID` for a designated source configuration. The test manages a new volume configuration. |
| `TestLivePrivateL4` | Set `SANDBOX_GO_LIVE=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID`, `SANDBOX_TEMPLATE_ID`, `SANDBOX_GO_L4_VPC_ID`, `SANDBOX_GO_L4_VSWITCH_ID` and `SANDBOX_GO_L4_SECURITY_GROUP_ID`. Use an ingress-enabled Team, a template with Python 3, and a runner that can reach the returned private endpoint. |

To exercise multi-size templates with the normal client, set `SANDBOX_GO_LIVE=1`, `SDK_LIVE_TEMPLATE_PROFILES=1`, `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID` and `SDK_ACCEPTANCE_TEMPLATE_IMAGE`. Use RAM credentials for the template actions and an existing Team key. Run `go test -count=1 -v . -run '^TestHostedNativeTemplateProfiles$'`. This creates three sizes and one instance, checks the selected size and command output through a second client, then verifies cleanup. [Required RAM actions](docs/template-profiles.md)

To verify an existing Tablestore adapter separately, set `SDK_LIVE_PROFILE_TABLESTORE=1`, `OTS_ENDPOINT`, `OTS_INSTANCE` and `OTS_TABLE` in addition to the Team, endpoint, image and credentials. Run `go test -count=1 -v ./profilestoretables -run '^TestHostedTemplateProfiles$'`. The adapter uses the supplied table for that test.

Use a topic branch and a Conventional Commit. Describe the user-visible change, applicable SDK version, checks run and significant limitations in the pull request. Preserve notices under the project's [Apache-2.0 license](LICENSE).
