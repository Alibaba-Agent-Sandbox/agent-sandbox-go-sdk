# Go SDK contributor instructions

Read [the contribution guide](CONTRIBUTING.md) and [engineering index](.agents/README.md). Use the Go package at the module root. Check the current branch, worktree changes and projected control contract before changing a public method. Keep the hosted service, credentials, protocol data, models and error semantics aligned with the documented SDK version.

Put user tasks, parameters, results and examples in docs. Keep proposals and API decisions under .agents. Report check summaries in pull requests and keep detailed output in CI artifacts or outside the checkout. Describe exactly which Go artifact and service were exercised. Keep any credentials out of logs, fixtures, examples and Git.

## Keep business rules in the API

Forward every expressible input to its documented endpoint. Preserve omissions, empty values, casing, zero and false. Return service values, errors and request IDs. Do not turn a regional observation or documented service rule into an allowlist, range check, default filter, extra lookup, metadata marker or response filter.

A local rejection requires a concrete reason such as an unencodable request, conflicting credential or resource identities, or an explicit SDK operation such as selecting a template size. Explain which field would be lost or misrouted. Keep these exceptions narrow. Add an HTTP regression that checks the actual request and service error, or verifies zero requests when no faithful representation exists.
