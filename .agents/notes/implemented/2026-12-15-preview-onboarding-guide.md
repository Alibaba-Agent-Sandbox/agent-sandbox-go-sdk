# Preview credentials and template onboarding

Status: implemented

## Context

Users need complete, runnable instructions for configuring AK/SK, STS and Team
Key access, creating a template, starting an instance and cleaning it up.
Existing snippets assumed knowledge of credential sources and initialization.

## Decision

Expand the configuration and template-to-sandbox guides with complete credential
initialization and read-only checks, private image authentication, template size
selection, independent instance detail reads and cleanup by known IDs. Keep
installation fixed to `v0.0.1-preview` and retain the existing module layout.

## Rationale

Each task should explain its credential, address, required RAM actions, return
values and resource effects. Examples must compile against the published module
and distinguish request acceptance, build readiness and successful cleanup.

## Scope

Both README languages, the guide index, configuration, template-to-sandbox
tutorial and example setup. The [Python SDK guides](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/tree/main/docs)
cover the same tasks. Runtime code, public parameters, dependencies, existing
example programs and release artifacts are unchanged.

## Alternatives

Do not add a credential helper, implicit Key creation, local business restrictions
or another example framework. Keep the root public package, license, contribution
and issue reporting entry points. Preserve historical cloud examples as history.

## Validation

Documentation, local links and paired guide/field checks pass. Eight complete Go
blocks and two combined programs compile as ten packages in an external module
using the public release tag without a local replace. The combined checks include
private image configuration and the multi-size request inside the full tutorial.
Independent review corrected a variable collision, response field usage and
overbroad readiness/cleanup wording. Required repository CI runs on the PR.

## Consequences

The online guides gain detail without changing SDK behavior or the published tag.
Compilation is not cloud verification; no new cloud test or release is claimed.
Detailed check output remains outside the checkout and is summarized in the PR.
