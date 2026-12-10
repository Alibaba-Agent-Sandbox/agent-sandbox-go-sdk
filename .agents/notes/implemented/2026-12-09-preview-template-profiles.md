# Preview template sizes

Status: implemented in the preview source

## Decision

Template create, list, get, update and delete and Sandbox create and list share the regional template IDs. Every successful multi-size create returns the accepted ID for each size. A caller that needs build state retrieves it separately. Existing instance-ID operations use the Team key and do not look up templates. The SDK owns no template database or durable operation records.

## Failure handling

Create the preferred size first. Submit at most three further creates concurrently. If creation fails, compensate only the IDs confirmed by successful responses. Keep the original error and any cleanup error separately. Do not automatically replay a write. An update failure leaves prior accepted writes in place. Delete known non-default sizes first and retain the default when a missing size cannot be verified. Snapshots, names, and physical IDs remain distinct when filtering instances.

## Verification

The changes have regressions for ownership, permissions, concurrent writes, incomplete results, cancellation and filtered pages. See [executed tests and cloud results](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/blob/e48abe8ce418b9c7360beee68dea7f33d1ab6acb/.agents/evidence/verify/2026-12-09-preview-template-profiles.md).
