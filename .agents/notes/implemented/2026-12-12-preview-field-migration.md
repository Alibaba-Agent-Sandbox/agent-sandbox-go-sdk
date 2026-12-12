# Regional preview fields in the 0.0.1 upgrade guide

Status: implemented

## Problem

Earlier rows described the regional source SDK before it exposed directly accepted inputs, response fields and numeric page tokens. [Issue 53](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/53)

## Decision

Revise the existing migration rows using the delivered regional SDK and the December contract. Team QoS has the same public spelling across versions but different values. The source accepts decimal page numbers and returns the next page number. The destination uses service-provided cursors.

## API design

Document each resource method's changes to public inputs and returned fields. Distinguish the content service credential of a volume from its JuiceFS mount credential, the instance gateway's input flags from a successful application outcome, and both versions' existing label and exact template name lookup.

## Alternatives considered

Counting a matching parameter name would hide the different values, required subfields, membership lookup, or result availability. Inferring an application outcome from a gateway acknowledgement would overstate deployment behavior.

## Dependencies

Use the regional SDK source for the preview side and the supplied December POP schemas for the destination. Each user guide retains its own language's names, types and access paths.

## Test strategy

Check the individual migration rows against both schemas and the public models. Validate the generated contracts, guide fields, links and matching method anchors in the two destination repositories.

The target module passed its normal and race-enabled tests, go vet, go mod verify and the generated control check. The document checker validated 29 Markdown files and 129 local links. Both guide checks and the paired control and data checks passed. Both tables have the same 40 method rows. This documentation review made no cloud requests.

## Acceptance criteria

A caller can identify changed field values, required storage and build inputs, and which response fields can be read after upgrading. Regions, observed server behavior and target-contract-only statements remain distinguishable.
