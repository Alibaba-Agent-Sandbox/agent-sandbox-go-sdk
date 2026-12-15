# Nullable sandbox responses and domain pagination transitions

Status: implemented

## Problem and scope

The forwarding changes preserved gateway template names and resource tags, but the output schema still rejected explicit JSON null. Local HTTP fixtures reproduced this through create, connect, detail and list, including nullable tag keys and values. A second fixture showed that domain pagination retained `pageSize` when the service switched from a numbered page to a cursor.

## Decision

Allow null for `templateName` and `resourceTags` on sandbox response models and for resource-tag keys and values. Reuse `Optional` to preserve missing, null and concrete values. Input schemas and request models do not change. Only these six output fields change type; the production multi-size name assignment and existing readers use the corresponding `Some` and `Get` operations. There is no compatibility shim.

When a custom-domain response provides a nonempty cursor, continuation removes both prior numeric fields, `pageNumber` and `pageSize`. The initial explicit query remains unchanged. Team and API-key numbered pagination retains its existing page-size mapping.

Do not add a keyword-based scanner to response extensions. Names such as `tokenCount`, `jwtIssuer` and an MCP configuration can be legitimate service fields. Returning those fields to the authenticated caller is distinct from publishing logs. Known credential fields retain their existing explicit handling; unrelated extensions remain readable.

## Validation

Local HTTP regressions passed for the four sandbox entry points with null, empty and concrete values, verified JSON serialization preserves explicit null, retained the response request ID and inspected both domain requests. Existing tests also distinguish missing fields and read nested tag extensions through the updated output types. Full Go tests, race, vet, module verification, generated-file checks, script tests and matching Python/Go guide checks passed. The 124 generated input definitions are unchanged. Logs are kept outside the repository. This follow-up does not perform new cloud calls or extend deployment claims.
