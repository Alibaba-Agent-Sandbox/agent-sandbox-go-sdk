# Service parameters and sandbox list filters

Status: implemented

## Problem

[Issue 82](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/82) tracks public controls that introduced extra business choices. The December contract has only an ID filter for the sandbox list. Resolving a template name scanned unrelated templates, added permissions and bound continuations to the SDK.

## Decision

Pass the template ID and the service cursor directly to ListSandboxes. Preserve the create selectors, returned template name and the requested template prefix option. The upgrade table now describes the actual list filters and changes in template write scope.

## API design

Metrics and usage take the single service filter `SandboxPlan`. API key updates support explicit empty lists for both IP rules and allowed VPCs. Omitting all optional fields sends no body. The dedicated empty-object switch has been removed. The resource guides list the corresponding inputs and connection options.

## Alternatives considered

Adding an alias or keeping a separate bypass would retain two ways to express the same operation. Sending an empty object automatically could clear restrictions when a caller omitted the body.

## Dependencies

The regional API owns the filter and source rules. Existing credential and data transports remain in use. No new runtime dependency is required.

## Test strategy

Check empty and final pages, a fresh paginator with an opaque service cursor and the absence of template queries. Compare signed requests, installed Python signatures, Go models and the paired guide tables. Check omitted, null and empty inputs independently.

## Acceptance criteria

The public controls expose the requested workflows, the service receives each filter once, and failure receipts refer to the request that failed. Keep production coverage and the availability of the December API separate.
