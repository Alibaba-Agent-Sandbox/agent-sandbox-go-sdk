# Snapshot live verification

Issue: https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/95

The extended snapshot scenario inherited an explicit Team Key client but used
POP-only name, Team and source-instance fields when recovering an uncertain
creation receipt. Team Key snapshot lists return IDs and names instead. The
shared live verifier now selects the existing RAM credential for snapshot calls
through `WithOptions`, keeping the original client, Team Key and transport for
instance operations. Resource ownership checks remain unchanged.

Both snapshot scenarios allow 90 seconds for the `Snapshot.Create` test request
and its call context. The previous 10-second SDK default and 25-second test
context could end the request before an observed successful creation completed.
Other methods keep their existing limits. This is test configuration, not a
change to SDK defaults or a service timing guarantee. Sanitized error records
now distinguish timeouts and expired contexts without emitting raw URLs.

Local transport regressions check signed POP snapshot requests, continued Team
Key instance requests, the actual request deadline, and a delayed response body
that would fail if only the context were extended. Validation results and cloud
run logs remain outside the checkout and are reported in the pull request. The
SDK runtime, public signatures and published Preview tag are unchanged.

Validation passed: the focused regressions, full Go suite, race suite, vet,
generation checks, documentation checks and script tests. Three isolated
mutations removing RAM selection, the request timeout override or the extended
context deadline each failed the regression. Both original cloud snapshot
scenarios also passed with the final test code: ownership queries, recovery by
ID and name with matching binary content, deletion and independent removal
checks. The cloud runs were performed separately from the local synthetic tests.
