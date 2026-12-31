# Pin the Go Preview.3 release

Status: implemented

## Context

Preview.3 delivers name-based sandbox creation, managed template resolution, and
the gateway request and response changes reviewed in [PR #109] and [PR #111].

## Decision

Pin installation guides and examples to `v0.0.1-preview.3`. Publish the merged
version through the Git tag and a GitHub prerelease.

## Rationale

An exact module version gives Go consumers reproducible installation and examples.

## Scope

Bilingual READMEs, installation steps and the example guide. The release
candidate takes its Go code and module dependencies from `f24a615d`.

## Alternatives

Installing from a branch would resolve different revisions over time.

## Validation

Run the Go CI matrix and the paired SDK contract checks. Exercise hosted create,
execute, reconnect, read and release from a separate module consuming the candidate
commit. After publication, compare the publicly downloaded module with that
candidate and verify the tagged module checksums.

## Consequences

Consumers can select Preview.3 with the versioned module path shown in the README.

[PR #109]: https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/pull/109
[PR #111]: https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/pull/111
