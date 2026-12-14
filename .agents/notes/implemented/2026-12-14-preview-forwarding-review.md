# Service values, pagination and file links

Status: implemented

## Problem

[Issue 68](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/68) covers valid inputs that the SDK changed before transmission and successful responses it could discard. A shared envd gateway could also prevent the caller from receiving a usable sandbox handle.

## Decision

Keep service policy in the service. Check only what the SDK must encode, identify or operate. Remove generated object size limits along with the other business constraints. The network service decides how many headers it can apply.

## API design

Preserve omitted sandbox page sizes, empty regional tag lists, native template cursors, fractional CPU values, signed allocation values and empty response strings. Convert quota units without rounding and preserve the unlimited marker. Derive numbered continuations from the returned page and total. Domain pages use the returned cursor when present and fall back to numeric paging when supported. Cursor strings and page numbers are tracked separately. Automatic key selection still requires a complete, consistent result.

Use the configured control port as supplied. Compare host names when checking instance identity. A shared request origin that needs sandbox headers cannot provide an implicit standalone file link. Sign links locally when an instance file origin, version and applicable credentials are available. Overriding the data destination cannot establish a business domain.

## Alternatives considered

Rejecting a page after a concurrent count change would hide usable results. Guessing a file destination from a shared request endpoint would produce a link without the instance routing information. A service status is readable even when the foreground build helper cannot decide how to continue polling.

## Dependencies

Keep the existing POP, Team gateway and envd transports. No new dependency, cache or background request is needed.

Use pointers for input tag keys and values. Existing Go callers must use Ptr for supplied strings. An omitted value matches a key without specifying its value. A supplied empty value remains explicit. Retain physical template IDs and names in additional fields during aggregation. Show individual physical records when their profile metadata no longer matches their configuration. Keep identity and mutation checks separate from display.

Resolve OAuth references after serializing header replacements. Accept successful delete acknowledgements without a business code. Preserve unfamiliar build log levels.

Keep response objects open to additional fields while retaining typed maps and write-only exclusions. Output tag keys and values use pointers as well. In a read-only name lookup, an incomplete profile marker cannot establish membership. Keep the original page when no managed template matches. Offline receipt binding can use an explicit direct URL on its own. Match an explicit instance origin including its port when the receipt specifies one.

## Test strategy

Exercise the generated schemas and public HTTP calls, including a rejected write with a request ID. Check normalized page numbers, terminal and repeated cursors, inconsistent credential discovery, empty statuses, data origin overrides and offline file signing. Run hosted profile tests separately.

## Acceptance criteria

Every expressible tested input reaches the intended service. The caller retains readable rows and request IDs. A direct file address works independently of RPC. The SDK avoids routing credentials to another instance and preserves the original control response when data binding fails.
