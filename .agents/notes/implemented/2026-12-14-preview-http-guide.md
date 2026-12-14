# Injected HTTP clients in the configuration guide

Status: implemented

## Problem

The quick configuration table omitted the optional control client, making its origin and effect on data connections hard to find.

## Decision

List the option next to the regional endpoint and link the existing HTTP examples.

## API Design

Only the configured control origin uses its client. The explicit default sandbox URL may be inherited separately.

## Alternatives considered

Repeating all transport options in the configuration table would duplicate the HTTP guide.

## Dependencies

No runtime changes.

## Test Strategy

Compare constructor arguments, origin checks, and same-version guides. Run the documentation checks.

## Acceptance criteria

The reader can find the correct type, scope, origin requirement and data address precedence from the main table.
