# Domain pagination follows service continuations

Status: implemented

## Problem

A saved opaque cursor can return a numeric page other than page one. The target paginator treated that response as an unexpected page. When a numeric request received a cursor, its successor also retained the old numeric page and page size.

## Decision

Use the service's returned continuation. Numeric pages and string cursors have independent repetition tracking. Advancing with a cursor removes the previous numeric pagination parameters; advancing numerically uses the returned page number and size.

## API design

No method, parameter or response field changes. The initial user request remains unchanged. Existing filters, current page results and request IDs remain readable. Repeated continuations still stop the iterator and retain the last response.

The migration table also records the reviewed preview's nullable template names and resource tags against the unchanged target response types. Existing readable fields are adjustments, not newly introduced fields.

## Alternatives considered

Assuming every initial request reads page one breaks saved cursors. Sending both numeric and cursor continuations delegates an SDK-created conflict to the service. No cursor parsing, offset translation or concurrent pagination is needed.

## Dependencies

Use the existing CustomDomain production POP operation, transport and paginator. The supplied contracts and dependencies remain unchanged.

## Test strategy

Call the public CustomDomain list API against a local HTTP service. Assert an initial opaque cursor can resume at page two and advance to page three; a numeric request can switch to a cursor without old numeric arguments; and a repeated numeric successor keeps the failing page's request ID. Run the full tests, documentation and generation checks.

## Acceptance criteria

Successor requests contain only the chosen continuation mode, preserve filters and terminate after the last page. The tests validate SDK request construction and response handling, not a new production service capability.

