# Review the preview-to-target migration guide

Status: implemented

## Problem

The guide repeated legacy signatures and full result trees for removed methods, included unchanged behavior, and described some target service rules too broadly.

## Decision

Keep the 69 method rows and anchors while removing repeated and unsupported comparisons. Preserve actual field and model changes, required/null distinctions, permissions and replacement limitations. Use target-contract wording for service behavior and keep unknown response strings open.

## API design

No code or API changes. `Sandbox.Create` retains `CPU` and `MemorySize` for the original physical template or an existing preview size member. The guide still describes physical-template CRUD, public response-model renames, pointer/Optional changes and complete mount-array semantics. Removed methods are summarized as whole entry points, without implying shared response types disappear globally.

## Alternatives considered

Removing changed methods would hide real migration work. Repeating every nested response field makes those changes harder to identify. Shared field descriptions use exact references within the method table.

## Dependencies

The reviewed preview is Go `6d131c6396edac20d3c678d7100de6666734caf8`; target source is `e1e5af5835d967bb7b9e2b934ea8fbafe826e827`. Compare the [Python migration guide](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/0.0.1/docs/versions.md), public Go models and the supplied December API contract.

## Test strategy

Independent reviewers cover templates, sandboxes and other resources, then cross-review the complete changes. Check local documentation and paired-guide contracts. Go conclusions use its own implementation and generated models; Python HTTP probes are supplementary evidence, not Go cloud acceptance. Detailed evidence remains outside the repository, with CI results in the pull request.

## Acceptance criteria

All 69 anchors and true parameter/type/behavior changes remain. Descriptions distinguish target API rules from verified regional behavior, and documentation and cross-language checks pass. No new cloud resources or SDK restrictions are introduced.
