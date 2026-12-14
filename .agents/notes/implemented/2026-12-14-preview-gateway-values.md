# Preview gateway parameters, metrics and build results

Status: implemented

## Problem

[Issue 75](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/75) covers a second validation pass that blocked a nullable volume role, default values added to paging and L4 requests, and metrics and builds that depended on local assumptions.

## Decision

Forward the supplied page token to the page number field and leave omitted values to the regional service. Keep the server's request ID on failures. Use the Team gateway for metrics independently of envd. Encode each required ID as one nonempty path segment, including literal dots, so a metrics call cannot change its target route.

## API design

Keep the current public method signatures. Preserve an explicit null role inside the mount configuration. Let the service handle an empty build name. Wait for ready or error while exposing intermediate build states through the status method. Let custom recipe images provide their own tools. Preserve an explicit COPY mode of zero.

Forward typed future recipe steps for JSON builds. Keep the conversion rules for exporting local Dockerfiles separate. Accept empty strings in upload receipts and surface explicit regional failure flags even when the HTTP response is 200.

An explicit empty proxy on the API client selects a direct connection and preserves origin TLS verification.

## Alternatives considered

Parsing a page token locally changes its spelling and can hide a service error. Choosing an implicit protocol or page number fixes the service default in a client release. Matching a recipe image by name says nothing about which tools are installed in it.

## Dependencies

Keep the existing POP, Team and E2B clients. Coordinate with the [other SDK](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/issues/158). The shared gateway and the regional API still have different credential scopes and supported filters.

## Test strategy

Capture HTTP paths, bodies, query strings and actual errors at the receiver. Exercise profile selection, data calls, build waiting and cleanup with the live scripts. Apply a deadline to the test build without changing the SDK waiting policy.

## Acceptance criteria

Omitted fields stay absent, service errors remain distinguishable from a local encoding failure, unknown intermediate states allow polling to continue, and metrics preserve their target and credentials. See the pull request for executed validation and exclusions.
