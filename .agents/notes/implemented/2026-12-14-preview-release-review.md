# Template read errors and release checks

[Issue 70](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/70) covers lost response metadata on a template lookup made by another operation. Return the failing read's operation, field, status and request ID. An outer call must not substitute its own request ID when that read omitted one.

The live checks use the corresponding resource error when verifying POP removal. Sandbox checks accept the gateway's missing-instance responses and fail on an unrelated credential or action error. The lifecycle suite checks the selected instance and state in running and paused lists and reads the state after reconnect. Hourly usage checks require a populated 24-hour result and preserve interval and metric assertions. These conditions apply to the test fixtures.

The pagination and template guides describe the API results and link to each resource's field definitions. Verification belongs in the pull request and CI.
