# Windows UTF-8 name for local file inputs

The preview accepts the case-insensitive encoding name `cp65001` in both `FileContent.FromPath` and `FileContent.FromBase64`. Python resolves this Windows code page to its ordinary UTF-8 decoder. The Go SDK uses its existing strict UTF-8 decoder for the same input. This preserves a leading byte order mark and reports malformed UTF-8 as a local error.

[Issue #41](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/41)
