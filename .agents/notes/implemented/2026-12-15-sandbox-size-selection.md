# Preserve explicit Sandbox size selection

Status: implemented

## Problem

The target SDK removed the preview `Sandbox.Create` CPU and memory selection options. The user explicitly requires both options to remain. These are not native fields of the supplied target CreateSandbox operation.

## Decision

Retain `CPU *float64` and `MemorySize *int32` as SDK-only options. An explicit pair reads existing cloud templates and selects one physical ID before the normal POP create. Omitting both options leaves the original one-request path unchanged.

## API design

An exact physical-template match needs no managed-group metadata. Switching members requires the existing cloud profile tags, manifest, actual runtime size and an unambiguous physical identity. Missing runtime data is read from the candidate detail. Target name selection follows all template pages because the API has no name filter. Surviving members do not require a surviving default member to select a different known size.

Only the resolved request template ID changes. User metadata and resource tags, API response fields, credentials, per-call settings and service errors/request IDs remain intact. Selection does not create templates, inject metadata, use a local cache, or change Template resource operations. No business range checks are added; incomplete or snapshot-based size selection cannot be encoded faithfully and is rejected without creating an instance.

The migration guide also corrects already-readable lifecycle values, unchanged Template list page-size optionality, metadata support, OAuth `M2m`/`UserFederation` credential paths and the preview build Name/Alias pointer types. These corrections follow actual declarations and local HTTP observations, not assumptions that the target service is deployed.

## Alternatives considered

Removing only the migration statement would promise unsupported parameters. Sending invented CPU/memory fields would not implement template selection. Porting all preview template lifecycle behavior would introduce unrelated writes and resource aggregation. Rewriting the returned template ID would discard the native physical identity.

## Dependencies

Use the existing target GetTemplate, ListTemplates and CreateSandbox operations. The supplied API contract is unchanged. Python implements the same public behavior: https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/issues/174. Go tracking: https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/91.

## Test strategy

Public Create calls use a local HTTP peer to observe omission, fractional/zero/negative values, exact physical matching with incomplete metadata, multi-page tagged member selection without a default, candidate detail reads, ambiguity, read permission failures, service request IDs, per-call headers, and unchanged request/response fields. Run generation, documentation, paired field checks and Go UT/race/vet. Keep detailed results outside the checkout.

## Acceptance criteria

Both optional fields are callable and documented. Omitted options add no lookups. Explicit selections produce one final native create with a confirmed physical ID and never rewrite the returned ID. Service deployment and real target E2E remain separate from these local protocol checks.

## Verification

`go test ./...`, `go test -race ./...`, `go vet ./...`, `go mod verify`, deterministic generation, documentation checks and paired Python control/data signature checks passed with Go 1.25.5. The focused selector suite passed four groups with 19 subcases. Independent cross-review caught the explicit-empty-name branch difference and it was fixed before the final race run. The counterpart's target Team.list preflight in Hangzhou returned HTTP 400 InvalidVersion; this is not a Go cloud acceptance result. No target create success or module publication is claimed. Final-head CI is recorded in the delivery PR linked to issue 91.
