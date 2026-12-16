# Install the preview with the reduced resource API

Status: implemented

## Context

[PR #99](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/pull/99)
removed the public management resources. The earlier tag still exposes them.

## Decision

Use `v0.0.1-preview.1` for module installation and the corresponding examples.
Keep the existing module path and the earlier tag.

## Rationale

A numbered prerelease lets an existing application select the new API explicitly
and keeps source and documentation in sync.

## Scope

The installation instructions, examples and data guide change. All Go sources
and module dependencies stay unchanged. Directory creation follows the envd
response, including the documented behavior of envd 0.5.2.

## Alternatives

Moving the previous tag would invalidate its existing module checksums.

## Validation

Run documentation checks, cross-language checks, unit and race tests and the
hosted core and data suites. Compare the tagged module with the tested commit
by relative path and bytes. Verify a separate consumer without replacements.
Keep run results in CI and the pull request.

## Consequences

The tagged module has its own checksum. Private L4 allocation and TCP exchange
remain unverified in this release.
