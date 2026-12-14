# Regional sandbox lists, data addresses and open response values

Status: implemented

## Problem

[Issue 66](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/66) covers instances started directly by template ID. A gateway page can return a cloud name in the template ID field. A caller can also supply arbitrary metadata. Neither establishes the physical template of an instance.

## Decision

Use regional POP for filters on templates or nonempty resource tags. Keep instance metadata entirely under caller control. The Team gateway accepts a metadata query, while POP accepts template and tag filters. When neither can represent all of the supplied filters, report that limitation before lookup. This supersedes the earlier combination of template and metadata queries.

## API design

Preserve the existing state defaults and the exact historical ID lookup on TemplateNotFound. A verified multi-size template uses physical IDs within the current POP page, excludes snapshot restores and returns the default ID and public name. Keep continuation on an empty page. Existing gateway cursors cannot resume a regional listing. A full traversal may read every candidate instance in the Team. Preserve service permission errors when resolving an ID.

Carry the business domain selected by the instance gateway independently of explicit envd and file addresses. Compare regions separately from private routing. When an explicit data address conflicts with a creation receipt, keep the confirmed instance and request IDs available.

Read absent and empty template types as default on lists and details. Preserve unknown strings for template types and timeout actions. Only default templates participate in size aggregation. Keep the branch-specific inputs for template creation and lifecycle translation.

## Alternatives considered

Joining both services client-side would require extra reads and could mix different points in time. Selecting a single physical ID would omit other sizes. Injecting a metadata key cannot establish provenance for existing instances or other clients.

## Dependencies

Regional list access requires RAM permissions. Matching by ID requires template read access. The data plane continues to use the instance credentials.

## Test strategy

Check mixed launches, empty pages, forged metadata, permission denials and independent private address overrides. Use protocol fixtures for future response values. Exercise the hosted profiles suite separately from offline tests.

## Acceptance criteria

A default ID finds a sandbox launched on another size. Caller metadata is unchanged. Unsupported combinations send no request. A file override cannot re-enable a rejected public domain. An unknown response string preserves the rest of the page and its request ID.
