# Single template creation with omitted size fields

The [size guide](../../../docs/template-profiles.md) now states what the client sends for CPU only, memory only and neither field. The service determines whether it accepts the request. To request just one explicit size, supply both fields and set the extra-size array to `[]`.

The public Go API is unchanged. The [shared design](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/main/.agents/design/多规格模板与批量操作设计.md) contains the seven-method index and partial-write risks. [Go verification](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/blob/e48abe8ce418b9c7360beee68dea7f33d1ab6acb/.agents/evidence/verify/2026-12-09-template-size-fields.md)
