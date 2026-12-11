# Go SDK contributor instructions

Read [the contribution guide](CONTRIBUTING.md) and [engineering index](.agents/README.md). Use the Go package at the module root. Check the current branch, worktree changes and projected control contract before changing a public method. The preview resource API covers Sandbox, Template, Team, APIKey, Quota, Volume, Snapshot, CustomDomain, ResourceGroup, Metrics and ResourceUsage. Keep the hosted service, credentials, protocol data, models and error semantics aligned with the documented SDK version.

Show the typed SDK call, fields an application can use, and genuine redacted output beside each method in docs. Keep proposals and API decisions under .agents. Report checks in the pull request and retain run logs outside the repository or as CI artifacts. Keep any credentials out of logs, fixtures, examples and Git.
