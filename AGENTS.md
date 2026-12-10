# Go SDK contributor instructions

Read [the contribution guide](CONTRIBUTING.md) and [engineering index](.agents/README.md). Use the Go package at the module root. Check the current branch, worktree changes and projected control contract before changing a public method. Keep the hosted service, credentials, protocol data, models and error semantics aligned with the documented SDK version.

Put user tasks, parameters, results and examples in docs. Keep proposals and API decisions under .agents. Report check summaries in pull requests and keep detailed output in CI artifacts or outside the checkout. Describe exactly which Go artifact and service were exercised. Keep any credentials out of logs, fixtures, examples and Git.
