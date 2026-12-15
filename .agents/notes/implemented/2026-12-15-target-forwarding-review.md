# Service-owned template combinations and pagination

Status: implemented

## Problem

The public template request combined the fields of both service variants, but its input validator still rejected combinations that could be sent as JSON. List decoding rejected a null cursor, and custom domain continuation retained an old cursor page size after selecting numeric pagination.

## Decision

Validate the template request's declared fields and shared required fields. Leave the template variant and business combinations to the service. Treat a top-level null list cursor as absent without changing numeric page information or response metadata.

## API design

No new parameter is introduced. Template creation preserves explicit runtime null and QoS strings or null. The guide distinguishes these serializable values from the current API contract, which declares only null QoS for Layer templates. Custom domain continuation uses the returned page size and next page number, removing the prior cursor and cursor page size. Native December user federation remains available; the migration guide identifies its absence from preview's independent input fields.

## Alternatives considered

Changing the supplied API contract would conceal its current declared semantics. A new bypass parameter or a broad nullable response model would add unnecessary public choices. The targeted translation retains all other request and response type checks.

## Dependencies

Use the existing POP transport and immutable service contracts. No runtime dependency, cloud lookup, cache or retry is added.

## Test strategy

Exercise public Go calls against a local HTTP service. Check null cursors on every list resource, numeric domain continuation after a cursor request, exact template request bodies, and original service error codes and request IDs. Run the full unit and race suites, generation checks, vet, module verification, documentation checks and paired Python guide checks.

## Acceptance criteria

Representable template combinations reach the service unchanged. The final list page stops without another request, while a domain response with numeric continuation can advance with its returned page size. These local protocol tests do not establish December API deployment availability or cloud acceptance of a particular template combination.
