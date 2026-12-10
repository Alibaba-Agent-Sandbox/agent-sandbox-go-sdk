# Use one optional environment variable for template sizes

Status: implemented

`AGENT_SANDBOX_TEMPLATE_PROFILES` takes a JSON array. When the variable is unset or empty, the SDK creates the standard sizes and the requested default. When it contains an array, that array replaces the standard sizes. The requested default is always included, and each pair is created once. An empty array keeps only the default.

`Sandbox.Create` accepts both CPU and MemorySize or neither. A single field returns an error before transport. An explicit TemplateID plus size requires a cloud lookup. Create one instance with the ID of the matching template. The current cloud tags identify the templates created together and the expected sizes when some are temporarily missing.

[Shared product request](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/issues/91) · [Verification](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/blob/e48abe8ce418b9c7360beee68dea7f33d1ab6acb/.agents/evidence/verify/2026-12-09-inline-template-sizes.md)
