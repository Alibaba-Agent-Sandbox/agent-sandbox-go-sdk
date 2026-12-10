# Profile final review

This record supersedes the F15 three-worker cap in the 2026-12-09 preview review. The Python counterpart is [the Python profile final review](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/main/.agents/notes/implemented/feature/2026-12-10-profile-final-review.md).

| Item | Decision |
| --- | --- |
| Additional sizes | After the default size succeeds, submit every additional size concurrently. The SDK does not impose an extra concurrency cap. |
| Template list | Return one service page per SDK page. `MaxResults` limits physical service-page items; grouping may produce a shorter or empty logical page while `NextToken` remains. |
| Default ID | `Template.TemplateID` is the creation-time requested size, not the smallest size. Each `Profiles[i].TemplateID` is that size's own ID. |
| Public failure | Use `TemplateOperationError{TemplateID, Cause}`. Do not expose per-profile pending/done/failed/cleanup state. |
| Build status | A profile build `error` is returned data from `GetInfo`, not a failed `GetInfo` call. A declared missing profile is an operation failure. |

No public ID resolver, database, TemplateCache, or WarmPool entry is added.
