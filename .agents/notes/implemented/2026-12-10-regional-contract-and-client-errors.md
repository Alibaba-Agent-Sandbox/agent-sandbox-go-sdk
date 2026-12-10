# Regional control fields and client error handling

Status: implemented

## Problem

Callers could filter a template by name but could not express several other inputs in the regional Sandbox catalog or read fields actually returned by the service. A failed multi-size operation could lose a known resource identity or a request ID. The handbooks also made it hard to distinguish a successful cloud response, a service rejection and a local validation error.

## Decision

Expose the supported regional template source and independent copy destination settings and the Team subscription plan through the existing typed resource methods. Keep the cursor with its original filters. Document the fields on the method that uses them. Provide a single operation failure and make the known resource IDs and causes available when a caller needs to investigate it.

## API design

Template creation takes the default size from the caller. Once it has an ID, all remaining unique sizes can be submitted. Each member has its own cloud template ID, and logical pages can be empty while the next cursor is present. Preserve the distinction between an omitted field, a null field and an explicit false value in control requests. Each sandbox runtime binds its instance identity and credentials independently.

## Alternatives considered

A public per-size execution ledger would require callers to interpret internal scheduling. Replaying a write after the request may have been sent would risk duplicating it. A plan-to-QoS conversion would assign regional subscription values a meaning absent from the destination contract.

## Dependencies

The regional Sandbox/2026-08-20 catalog defines the POP adapter. Team Key instance control and envd use their respective service contracts. The 0.0.1 migration table belongs to the destination branch.

## Test strategy

Check the generated types against the Python preview source and the Go presence rules. Run the race-enabled suite with shared credentials, captured requests, partial template operations and multipart filenames. Compile the documented method calls and distinguish service responses from errors raised before HTTP.

## Acceptance criteria

Each supported field reaches the intended service location and its typed result preserves returned values. A target instance can start despite unrelated size drift. Failed writes retain available diagnostics, and examples identify which fields come from a response. Execution logs belong in CI or outside the checkout.
