# Resource-based preview SDK guides

Both READMEs and the [guide index](../../../docs/README.md) lead to resource references. Template owns its recipes, logs and size selection. Sandbox owns the lifecycle and state queries. Files, commands and PTY keep their handle methods with the calls that return those handles. Older guide URLs retain their fragment targets and point readers to the corresponding section.

Use the same task order as the [Python guides](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/main/docs/README.md). Keep typed Go calls, returned values, request IDs and observed outputs with the owning Go method. The file signing example can run locally. The command and PTY guides explain the output writers, the metrics reference describes sample values, and the quota reference distinguishes usage from the configured limit.

Run the Go documentation check and the paired method and field checks against the public SDKs. See the pull request and CI for the executed checks and their scope.
