# Target POP options, parameter forwarding and migration

Status: implemented

## Problem

The December client still duplicated service value policies, lacked shared instance options and described an older preview in its migration guide.

## Decision

Keep the December POP operations and the eight regional operations. Share connection and data behavior where the credentials and protocol allow. Keep the user guides aligned by resource and task.

## API Design

Forward representable service values. Preserve path structure, credentials, JSON types, omission and explicit null. Keep instance routes and signed file URLs separate. Describe service cursors and SDK name filtering, and point users of gateway-only methods to the actual available operations.

## Alternatives considered

Copying the Team gateway control path would require a different identity and could change mount, lifecycle and template semantics. Reimplementing business rules would require client releases for server policy changes.

## Dependencies

The supplied December contract, regional POP and the pinned E2B data protocol. No dependency on an adjacent checkout at runtime.

## Test Strategy

Use recording transports to check fields, error identities and data routing. Check the generated references against public methods, compare language pairs, and test installed clients separately from live service availability.

## Acceptance criteria

Local and CI tests exercise the actual SDK entry points. The upgrade table identifies changes in permission, fields and method availability. Live results are reported separately by API version.
