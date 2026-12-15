# Preview tag installation and template terminology

Status: implemented

## Context

The user authorized a `0.0.1 preview` Git tag after the release review and asked
for clear installation instructions. The user also asked for a concrete
description of template recipes and whether the Go directory layout needs changing.

## Decision

Document `go get` with `v0.0.1-preview`, verify the selected module version with
`go list -m`, and retrieve example source from the same tag. Use the same release
tag as the [Python SDK](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk).

Describe template builders as code that defines build configuration and steps.
Preserve public API names, existing anchors and documented service limitations.
Keep the public package at the module root and supporting implementations under
`internal`, as in the [Go module layout guide](https://go.dev/doc/modules/layout).

## Rationale

Fixed installation instructions select the reviewed source. Concrete build
terminology explains what the code does before a cloud request is submitted.
Moving files solely to reduce the number at the root provides no package boundary.

## Scope

README translations, the guide index, template descriptions and example setup.
No implementation or import path changes.

## Alternatives

Do not install a moving branch as the release, rename existing builder APIs,
create new public subpackages or add a package publication workflow.

## Validation

Check documentation links and paired Python guides. Require CI on the final
merge commit before tagging. Verify the annotated tag's commit, tag-triggered CI
and a separate consumer installed through the public tag without a local replace.
Keep run evidence outside the checkout and report it in the pull request.

## Consequences

Consumers can select `v0.0.1-preview` explicitly. Existing public calls and module
paths remain unchanged. The actual tag publication is verified after merging.
