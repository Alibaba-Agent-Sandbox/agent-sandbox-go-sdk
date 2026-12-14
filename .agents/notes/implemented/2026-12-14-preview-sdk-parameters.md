# Multi-size template writes and service parameters

Status: implemented

## Problem

[Issue 82](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/82) tracks public controls that introduced extra business choices. A caller could update or delete a single member of a managed template and leave the rest inconsistent. Team authentication also offered the ability to create a persistent key while looking up a credential.

## Decision

Read the supplied template and apply a managed change to its members. Return read failures before attempting a write. Ordinary templates still receive a single write. Retain size selection on launch. Team authentication only selects an existing usable key. Creating a key is an explicit resource operation.

## API design

Metrics and usage take the single service filter `SandboxPlan`. API key updates support explicit empty lists for both IP rules and allowed VPCs. Omitting all optional fields sends no body. The dedicated empty-object switch has been removed. The resource guides list the corresponding inputs and connection options. The physical template and volume catalogs identify required item IDs, optional fields and header cursors. Only the template catalog accepts a continuation token. The build and tag tables also distinguish required results, optional metadata and the empty HTTP 204 acknowledgement.

## Alternatives considered

Adding an alias or keeping a separate bypass would retain two ways to express the same operation. Sending an empty object automatically could clear restrictions when a caller omitted the body.

## Dependencies

The regional API owns the filter and source rules. Existing credential and data transports remain in use. No new runtime dependency is required.

## Test strategy

Check the writes made through a member ID, preflight read failures, and a Team without keys. Verify both physical templates independently after an update and after cleanup. Compare signed requests, installed Python signatures, Go models and the paired guide tables. Check omitted, null and empty inputs independently.

## Acceptance criteria

The public controls expose the requested workflows, the service receives each filter once, and failure receipts refer to the request that failed. Keep production coverage and the availability of the December API separate.
