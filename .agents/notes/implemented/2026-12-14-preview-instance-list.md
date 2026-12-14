# Regional sandbox lists, data addresses and open response values

Status: implemented

## Problem

[Issue 66](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/66) covers instances started directly by template ID. A gateway page can return a cloud name in the template ID field. A caller can also supply arbitrary metadata. Neither establishes the physical template of an instance.

## Decision

Use regional POP for filters on templates or nonempty resource tags. Keep instance metadata entirely under caller control. The Team gateway accepts a metadata query, while POP accepts template and tag filters. When neither can represent all of the supplied filters, report that limitation before lookup. This supersedes the earlier combination of template and metadata queries.

## API design

Leave an omitted state to each endpoint. When a caller specifies both a template ID and a name, send both physical filters directly to POP. Return the ordinary POP rows as received, including snapshot sources. Preserve the historical ID lookup on TemplateNotFound. A verified multi-size template uses physical IDs within the current POP page, excludes snapshot restores and returns the default ID and public name. Keep continuation on an empty page. Existing gateway cursors cannot resume a regional listing. A full traversal may read every candidate instance in the Team. Preserve service permission errors when resolving an ID.

Carry the business domain selected by the instance gateway independently of explicit envd and file addresses. Compare regions separately from private routing. When an explicit data address conflicts with a creation receipt, keep the confirmed instance and request IDs available.

Read absent and empty template types as default on lists and details. Preserve unknown strings for template types and timeout actions. Only default templates participate in size aggregation. Forward other template types in one creation request. Let POP evaluate the generated template names, tag counts and tag lengths. Keep lifecycle translation where the gateway requires boolean fields. Forward explicit L4 protocols unchanged, read the returned protocol and port numbers, and let the gateway evaluate an empty append request.

## Alternatives considered

Joining both services client-side would require extra reads and could mix different points in time. Selecting a single physical ID would omit other sizes. Injecting a metadata key cannot establish provenance for existing instances or other clients.

## Dependencies

Regional list access requires RAM permissions. Looking up the sizes for an ID requires template read access. The data plane continues to use the instance credentials.

## Test strategy

Check mixed launches, empty pages, forged metadata, permission denials and independent private address overrides. Check the generated structures with synthetic business constraints. Verify future values and rejected writes through HTTP fixtures, including request IDs. Exercise the hosted profiles suite separately from offline tests.

## Acceptance criteria

A default ID finds a sandbox launched on another size. Caller metadata is unchanged. Unsupported combinations send no request. A file override cannot re-enable a rejected public domain. An unknown response string preserves the rest of the page and its request ID.
