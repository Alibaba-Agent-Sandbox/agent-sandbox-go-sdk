# Preview user guide scope

Status: implemented

## Problem

The [platform review](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/103) leaves domain management and account usage outside the default selection. The preview guides still directed readers to those tasks.

## Decision

Keep the public guide focused on templates, sandboxes, snapshots, volumes and in-instance operations. Remove the two standalone resource pages and their references from the guide index, method index, pagination and RAM instructions. Keep instance metrics and connection settings.

## API impact

This change affects documentation only. The SDK still exposes the five CustomDomain methods and ResourceUsage lookup. Authentication, types, request serialization and service calls are unchanged.

## Alternatives

Removing only the index links would leave the affected methods in permissions and pagination examples. Removing SDK bindings would change existing applications.

## Dependencies

The Go guide keeps cursor pagination for the documented resources, the instance metrics lookup and endpoint selection for existing sandboxes. The [other SDK](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk) follows the same documentation scope. Each CI job pins a matching peer revision.

## Verification

Check both guide indexes, anchors, [method reference](../../../docs/control.md), parameter and response tables. Compare the complete runtime method sets before filtering the six guide entries. Record results in the pull request and CI.

## Acceptance criteria

Both guides cover the same remaining tasks. The method and field checks must still detect missing documented entries, and the cross-language API check must still detect a change to any of the six SDK methods.
