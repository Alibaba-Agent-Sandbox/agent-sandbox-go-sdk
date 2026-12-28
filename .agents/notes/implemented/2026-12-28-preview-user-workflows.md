# Preview private access and creation recovery

Follow the task-based guides for the [Python Preview](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/tree/eed628121bea2c86f4614a467a9f59272e7229b0) while keeping Go examples on the Go public API.

- Reject an explicitly empty creation `IdempotencyKey` before any I/O. An intermediary can drop an empty header and turn a keyed create into an unkeyed create. `nil` still omits the header. The gateway decides which other encodable values it accepts.
- Treat an incomplete response and a confirmed unknown outcome separately. The public gateway workflow reconciles by sandbox ID or a saved task marker across list pages. Same-key retries require a gateway with verified de-duplication. A `504` reporting `create_outcome_unknown` stops automatic retries.
- Provide a runnable PrivateLink example for connecting to an existing sandbox or creating, checking, and releasing a test sandbox. Use the existing per-client proxy option for direct access. The mixed-network workflow documents the scope of the envd URL and the business and MCP addresses.
- Document how to verify the effective pre-stop hook and give `Kill` a request timeout that can accommodate the hook. A new template ID allows a tested cutover when a template update does not take effect for new instances.

The empty-key regression observes whether a request reaches an HTTP server. Guide snippets are checked locally. The regional gateway and template observations referenced by these guides come from the earlier [Preview API compatibility](2026-12-28-preview-api-compatibility.md) work.
