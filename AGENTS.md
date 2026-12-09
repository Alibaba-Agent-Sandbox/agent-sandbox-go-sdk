# Go SDK contributor instructions

Read [the contribution guide](CONTRIBUTING.md) and [engineering index](.agents/README.md). Use the Go package at the module root. Check the current branch, worktree changes and projected control contract before changing a public method. The preview resource API covers Sandbox, Template, Team, APIKey, Quota, Volume and Snapshot. Keep the hosted service, credentials, protocol data, models and error semantics aligned with the documented SDK version.

Put user tasks, parameters, results and examples in docs. Put proposals and method-level verification under .agents. Describe exactly which Go artifact and service were exercised. Keep any credentials out of logs, fixtures, examples and Git.
