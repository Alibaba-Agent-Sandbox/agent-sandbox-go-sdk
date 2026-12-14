# Regional clients and resource results

Status: implemented

## Problem

Applications need consistent client setup and resource reads across SDK versions.

## Decision

Keep one explicit RAM provider and the default credential chain. Applications can pass an access key pair or STS credentials to the Alibaba Cloud provider.

## API design

Use the numeric memory and disk allocations reported by the hosted instance service. The same instance reports those values through the regional POP list. Decimal conversion lost ordinary allocations such as 2048 and changed others. Keep the raw values and leave missing sizes unset.

Return the documented default type for ordinary templates when detail and list responses omit it. Keep sparse write acknowledgments sparse.

Require matching regions for official POP and instance gateways. A private gateway cannot implicitly authorize a public data route.

## Alternatives considered

Duplicating access key fields on the root client would introduce another precedence rule. Filling missing response fields from the request would hide missing service data.

## Dependencies

Use the existing Alibaba Cloud credentials library. RAM permissions and service availability remain regional prerequisites.

## Test strategy

Check signed requests with conflicting environment credentials, template result shapes, pagination and regional routing. Compare the guides with the public types and exercise installed clients separately.

## Acceptance criteria

Explicit credentials sign the intended requests. Missing template types default only on complete records. Verify response values and failures independently of API version availability. Record live outcomes and cleanup outside the source tree.
