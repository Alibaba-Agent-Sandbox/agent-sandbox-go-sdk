# Production POP operations and supported E2B methods

## Scope

The preview SDK exposes eight production regional operations on CustomDomain, ResourceGroup, Metrics and ResourceUsage. Their inputs, wire names, response envelopes, RAM actions and resource scopes come from Sandbox/2026-08-20. CustomDomain supports list, create, detail, update and delete. ResourceGroup changes a resource’s group. Metrics reads metric data. ResourceUsage reads grouped usage. The December SDK also uses the August version for these eight regional calls.

## Public behavior

A sandbox exposes Git through the existing command channel. The 19 methods retain the parameters and result semantics of E2B 2.51.0, including the execution user, foreground and request timeouts, per-call environments, and Git identities. Metrics supports an instance-bound query and a regional Team-key query by ID, including retained history. The MCP helpers compute the 50005 endpoint and obtain the token from the template’s gateway file. Filesystem entry construction retains file metadata, time and symbolic links. ReadyCmd returns the caller’s supplied readiness check.

Connection and volume connection options mirror the pinned upstream parameter sets. A configured API client can borrow a language-native HTTP client at its control origin. The controls and instance history use their respective RAM or Team identity. The user-facing method guide identifies the inputs, return fields and transport options. Standalone volume configuration has local semantics.

## Compatibility and verification

The SDK builds usable derived HTTP client views and a working file-detail constructor. On forwarded HTTP requests an explicitly supplied origin header takes precedence over a proxy header with the same name. The pinned E2B metrics transport can expose the proxy value to the origin. Proxy-only headers are marked for consumption by a conforming intermediary. These differ from the pinned Python upstream's TypeError for the same calls. Go uses a concurrent HTTP client for both Python getter/setter pairs. Direct E2B fork still requires its upstream service operation. Snapshot creation has a separate cloud resource and receipt.

Generated regional fields, the two language-specific entry points, request and response behavior and failure handling are checked by the SDK regression suite and cross-language CI. In Hangzhou the two SDKs ran Git through envd, read instance sampling and accessed the POP read operations. The public DNS proof for a successful domain create/update/delete lifecycle requires a delegated wildcard. Real create reached CNAME validation.

[Python issue](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/issues/126) · [Go issue](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/43)
