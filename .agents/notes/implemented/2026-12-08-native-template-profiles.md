# Multi-size templates on the Sandbox service

## Problem

Supplying CPU and memory together required a separate application-managed store. This was an SDK implementation choice. The hosted service can create, list and describe individual templates with user resource tags.

## Decision

Use two resource tags on each template for the creation identity and the canonical list of sizes, with the default first. Use native template reads to verify Team, type, immutable ID, physical name and size. Create one instance from one selected physical ID. No application database or local persistence is needed for the normal flow.

## API design

Keep per-size selection, the public default ID, user metadata and physical targeting of warm pools and caches. The native mode returns the current cloud state and a partial-write error with known IDs. It cannot retrieve a durable operation by token. The older explicitly configured store path still serves existing callers. A filtered instance page consumes one corresponding service page and retains its cursor, even when no entry matches.

## Alternatives considered

Names alone can match an unrelated replacement. Requiring persistent receipts or a database for every SDK installation would add another service and administration surface. The Sandbox service has no multi-template atomic transaction. Deleted IDs without another live member cannot be recovered on this path.

## Dependencies

The new path uses existing Sandbox APIs, Team credentials for instance control, RAM access to template reads and the existing data-plane credentials. Both languages share native wire tag values and use independently implemented clients.

## Verification

Check default behavior, positive and negative source identity, pagination, partial operations and exact retry behavior. Separate real hosted resources, local fault-injected tests, diagram rendering and installed-artifact results in the dated verification record.

## Acceptance criteria

Use a normal client with no store to create multiple physical templates, resolve a nondefault size, start exactly one instance and read the same file from another client. Updates and deletes address only verified original physical IDs. Show the extent of partial failure without promising atomicity, historical recovery or transparent retry of an uncertain write.

[Task](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/8) · [Other SDK](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/issues/84)
