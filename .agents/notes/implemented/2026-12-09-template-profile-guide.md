# Template deletion and custom sizes

Status: implemented in the preview documentation

The [guide](../../../docs/template-profiles.md) and the generated [method reference](../../../docs/control.md) describe deletion by the supplied ID. Untagged templates are single templates, even when their names resemble a generated size. For a multi-size template the SDK uses its cloud tags and deletes the default size last. An initial detail read that returns 403 or 404 stops the operation.

The guide shows how to supply the optional sizes file before template creation. Later reads, launches and deletes use cloud template data. See the [verification](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/blob/e48abe8ce418b9c7360beee68dea7f33d1ab6acb/.agents/evidence/verify/2026-12-09-template-profile-guide.md).
