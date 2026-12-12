# Sandbox list filters and readable service fields

Sandbox.List queries stored cloud template names and resource tags through the regional August ListSandboxes operation. It verifies the requested Team and the exact name on returned records. A name can match an instance whose source template is no longer listed. Explicit state values use CSV. The regional branch sends running and paused for the existing SDK default. Source template IDs and accepted tags can also be combined, including multiple physical sizes of a logical template.

The Team-key instance gateway handles non-empty metadata filters. The SDK resolves a unique current name before combining it with this filter. A native empty name search can also resolve a managed default when the caller can read templates. Missing permission for that optional lookup keeps the original empty POP receipt. Non-empty metadata and resource tags cannot be combined in the same query.

Snapshot replies preserve the received names array. Instance replies preserve the reported domain, HTTPS ports and explicitly allowed proxy fields. Volume replies preserve the actual content service token and domain. These response-only fields distinguish missing data, null and concrete values. An invalid create receipt can identify the source template when the instance and Team identity checks pass.

Both instance and snapshot pages provide a fresh copy of the original list input in Query. Continuing a name-resolved list retains the selected physical template ID. A continuation passed to a new caller checks its Team, name, route and source identity. Direct native name queries keep the service's cursor.

The bound sandbox also exposes its effective data connection configuration. Regression cases exercise public calls, HTTP receipts and cursors. See [Go issue 48](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/48).
