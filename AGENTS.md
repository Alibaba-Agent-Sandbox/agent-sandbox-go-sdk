# Go SDK contributor instructions

Read [the contribution guide](CONTRIBUTING.md) and [engineering index](.agents/README.md). Use the Go package at the module root. Check the current branch, worktree changes and projected control contract before changing a public method. The preview resource API covers Sandbox, Template, Volume, Snapshot, Team, APIKey, Quota, ResourceGroup, Metrics, CustomDomain and ResourceUsage. Automatic Team Key lookup is read-only. Applications call Team and API Key management operations explicitly. Preserve Team IDs, explicit Key binding, automatic Key lookup, resource tag fields and instance metrics. Keep the hosted service, credentials, protocol data, models and error semantics aligned with the documented SDK version.

Show the typed SDK call, fields an application can use, and genuine redacted output beside each method in docs. Keep proposals and API decisions under .agents. Report checks in the pull request and retain run logs outside the repository or as CI artifacts. Keep any credentials out of logs, fixtures, examples and Git.

## Keep business rules in the API

Forward every expressible input to its documented endpoint. Preserve omissions, empty values, casing, zero and false. Return service values, errors and request IDs. Do not turn a regional observation into an allowlist, range check, default filter, extra lookup, metadata marker or response filter.

A local rejection requires a concrete reason such as an unencodable request, conflicting credential or resource identities, or an explicit SDK operation such as selecting a template size. Explain which field would be lost or misrouted. Keep these exceptions narrow. Add an HTTP regression that checks the actual request and service error, or verifies zero requests when no faithful representation exists.
