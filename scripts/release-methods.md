# Regional release checks

Run these opt-in integration tests from the module root with Go 1.25 or later. The default unit test run skips them. They create billable resources and require an isolated Team with appropriate RAM access. See [credentials and endpoints](../docs/configuration.md) and [other live checks](../CONTRIBUTING.md).

Provide `SANDBOX_ENDPOINT`, `SANDBOX_TEAM_ID` and RAM credentials through the environment. Set `SANDBOX_API_KEY` to an existing key for that Team or grant permission to resolve its only readable active key. The historical metrics query by ID requires a Team key supplied through `SANDBOX_API_KEY` or `E2B_API_KEY`. No test here creates an API key.

| Subtest | Additional inputs and checks |
| --- | --- |
| `instance/git` | Set `SANDBOX_TEMPLATE_ID` to a ready Linux template with Git and Python 3. Run all 19 Git methods in one disposable sandbox. Git uses a local bare remote and synthetic credentials. The default branch and the requested shallow clone branch have different names and file contents. |
| `instance/mcp` | The same template needs an unused port 50005, an unused MCP token path and permission to run a command as root. Read two synthetic values from the gateway token file, then send a test marker to the generated URL with the business traffic token. Verify that the HTTP test server rejects the old bearer and echoes the marker with the current bearer. This checks the SDK helpers only. No managed MCP server is started. |
| `instance/sandbox-metrics` | Wait up to three minutes for actual samples. To use an earlier sample, provide `SANDBOX_METRICS_ID`, `SANDBOX_METRICS_FROM` and `SANDBOX_METRICS_TO` in the same Team. Both timestamps use RFC 3339. |
| `metrics`, `usage` | Read the Team's CPU monitoring result and usage for the preceding 24 complete UTC hours. Select a Team with active vCPU usage during this period. |
| `volume` | Provide `SDK_ACCEPTANCE_OSS_BUCKET` and `SDK_ACCEPTANCE_OSS_ENDPOINT`. Create a read-only volume configuration, find its exact name and ID in the Team catalog and delete the configuration. The test leaves the bucket and its objects intact. |
| `resource-group` | Provide `SDK_TEST_RESOURCE_GROUP_ID` for an existing group different from the initial group. Move a newly created Team, verify its membership and then delete that Team. |
| `custom-domain` | Provide a dedicated unbound wildcard `SDK_TEST_DOMAIN` (such as `*.sandbox.example.com`), `SDK_TEST_DOMAIN_ENDPOINT` for its region and local PEM files `SDK_TEST_CERT_FILE` and `SDK_TEST_KEY_FILE`. Configure both required CNAME records in advance. Use one client at a time for the selected domain. The test verifies creation, listing, retrieval, update and deletion. DNS records and certificates remain the caller’s responsibility. |
| `build`, `background` | Provide `SDK_ACCEPTANCE_TEMPLATE_IMAGE` for a regionally accessible Linux image. Check foreground and background builds, readiness, template discovery and tag assignment, visibility and removal. Delete the test templates by physical ID. |

Run the [required test checks](../CONTRIBUTING.md#release-checks-on-the-hosted-service) with both switches enabled. Supply a new report path in a private directory outside this checkout.

```sh
export SANDBOX_GO_LIVE=1 SANDBOX_GO_LIVE_RELEASE=1
python3 scripts/check_live.py --output ../additional-methods.json instance metrics build volume group domain
```

The runner requires each selected test and its expected subtests to pass. A raw `go test` exit code alone can miss skipped or unselected subtests. For diagnosis, select just one suite such as `instance`. Check cleanup failures before repeating a run.
