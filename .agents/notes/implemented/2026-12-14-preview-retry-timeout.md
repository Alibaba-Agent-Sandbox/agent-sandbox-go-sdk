# Retry timing for injected API clients

Status: implemented

## Problem

A POP read, Team gateway read or reconnect that received HTTP 429 could wait past the injected HTTP client's timeout and send a second request. A subsequent error could hide the original rate limit.

## Decision

Use the matching API client's shortest configured HTTP phase timeout for retry scheduling when no request timeout was supplied. Keep the existing overall context deadline, request timeout precedence, retry count and write behavior.

## API design

The retry helper receives the destination origin for each request. Metrics use the same helper. The default template read policy also respects the HTTP retry deadline. Requests on other origins continue to use their own timeout settings. Public signatures stay unchanged.

## Alternatives considered

Applying a single timeout to all origins would also change requests outside the injected client's scope.

## Dependencies

The existing API client exposes timeout and origin information.

## Test strategy

Use local HTTP responses to reproduce the first 429, a one-second Retry-After, and a second 403. Set the injected read timeout to 300 ms and exercise POP, Team listing, reconnect and the default template read policy independently.

## Acceptance criteria

Each first call returns 429 without replay. A separate call returns 403 and sends the session cookie from the first response. The pull request records the verification results.
