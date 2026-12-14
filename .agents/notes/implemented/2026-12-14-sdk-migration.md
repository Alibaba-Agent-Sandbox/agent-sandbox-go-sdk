# Regional clients and resource results

Status: implemented

## Problem

Applications need consistent client setup and resource reads across SDK versions.

## Decision

Keep one explicit RAM provider and the default credential chain. Applications can pass an access key pair or STS credentials to the Alibaba Cloud provider.

## API design

Accept either spelling of the regional POP endpoint at construction. Check both values against the same origin when both are supplied. Keep the Team gateway and data-plane settings separate. An omitted type in a complete TemplateInfo denotes an ordinary template.

Preserve API-specific cursors, the returned resource identity and visible lifecycle states. Update and snapshot eligibility depends on the service's recorded creation source. The target template operations have separate generation restrictions.

## Alternatives considered

Duplicating access key fields on the root client would introduce another precedence rule. Filling missing response fields from the request would hide missing service data.

## Dependencies

Use the existing Alibaba Cloud credentials library. RAM permissions and service availability remain regional prerequisites.

## Test strategy

Check signed requests with conflicting environment credentials, template result shapes, pagination and regional routing. Compare the guides with the public types and exercise installed clients separately.

## Acceptance criteria

Explicit credentials sign the intended requests. Missing template types default only on complete records. Verify response values and failures independently of API version availability. Record live outcomes and cleanup outside the source tree.
