# Go preview multi-size templates

## Problem

An application needs one template name and a choice of instance sizes. The hosted service assigns a separate immutable ID to each physical template. A cloud name alone cannot identify an already-deleted member or prove ownership of a replacement.

## Decision

The CPU and memory supplied together at template creation define its default size. Add the built-in and configured pairs, remove duplicates, and keep the default first. A template has the same public ID in both SDKs. One Sandbox creation selects one physical template. Reconnect and deletion of an instance still use its own ID.

## API design

Expose size selection on instance creation and template ID resolution. Keep the five existing template operations. A typed incomplete-operation result exposes the operation ID, member IDs and outcomes. A fresh client can inspect the operation and resume confirmed failures or cancel an unfinished creation. Cloud names are labels. The original ID and current Team, type and size determine the targets for group writes.

## Alternatives considered

Parsing sibling names alone would let a newly created namesake inherit an unrelated deletion. A local cache would lose partial operations when a client restarts on a different host. An uncertain write cannot be replayed by observing an empty list. Current POP has no operation for multi-resource transactions or deduplication of individual template creations.

## Dependencies

The application supplies one cloud store offering consistent reads and atomic revision checks. An adapter accepts an existing Alibaba Cloud Tablestore table. A Team record coordinates template changes, and separate immutable records identify an instance's original template. Record access and native RAM or Team-key permissions are independent. There is no additional envd protocol or runtime dependency on the other SDK. [Other language implementation](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/issues/82)

## Test strategy

Use real hosted templates and instances across independent processes to exercise selection, build state, return values and cleanup. Include deterministic transport and store failures for ambiguous writes, partial deletion, stale handles and competing clients. Keep provider-specific store results separate from a live run with another cloud store.

## Acceptance criteria

Two clients see the same template. Starting with a nondefault physical ID and no size returns the template default. An explicit size launches exactly one matching instance. Updates and deletes operate on recorded IDs only. A client can report already-completed work after failure without treating an unknown result as a success.
