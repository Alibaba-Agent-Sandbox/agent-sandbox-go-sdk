# Preview release checks

A passing Go package can contain skipped live subtests. The release runner selects complete resource scenarios and checks each expected terminal event, including owned resource cleanup. The ordinary Go suite retains opt-in cloud tests. CI exercises the runner with synthetic omissions, duplicates, skips and failures.

Keep the regional tests with the module so an independent checkout can exercise builds, Git, the MCP URL and token helpers, metrics, resource groups, custom domains and the volume catalog. Use isolated resources and explicit switches. The POP scenario needs a RAM client for snapshot ownership and removal checks. Its source instance uses the selected Team's existing key via lookup. Other suites can exercise an explicit Team key.

Use a distinct branch and content for Git, a non-overlapping expiration window for timeout updates, and separate proxy and origin observations. Check both the workstation and regional test results. A service refusal, unavailable fixture or missing child prevents a selected suite from passing. The local HTTP server in the test instance checks the MCP helpers only. Keep regional results separate from offline CI.
