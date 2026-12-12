# Sandbox list filters and readable service fields

The December ListSandboxes contract takes a template ID. The SDK accepts an exact template name, scans all Team template pages while ignoring layer templates, and resolves distinct physical IDs. A missing name or ambiguous name produces a lookup error. Only a unique match leads to a ListSandboxes request. Returned instance pages keep their own request ID. Target response decoding continues to enforce the supplied contract.

Both instance and snapshot pages provide a fresh copy of the original list input in Query. Continuing a name-resolved list retains the selected physical template ID. A continuation passed to a new caller checks its Team, name, route and source identity. Direct native name queries keep the service's cursor.

The bound sandbox also exposes its effective data connection configuration. Regression cases exercise public calls, HTTP receipts and cursors. See [Go issue 48](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/48).
