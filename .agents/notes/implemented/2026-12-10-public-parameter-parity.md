# Parameter and result parity with the Python SDK

The regional client exposes the current Team gateway and the production POP API through seven resource bindings. Template and snapshot IDs and names are four independent create parameters. An explicit ID without a requested size can go directly to the service. Running instances accept additional named and inline volume mounts through a dedicated call with its own receipt.

Account-scoped operations can omit the Team. Numeric pagination preserves a missing page size. Quota input preserves an explicit null on each nullable concurrency field. Configured quota values use whole MB and reported usage can contain fractional MB. Template controls retain generation, image-copy and injection settings, prefix filtering and per-member write receipts.

A control result, page, or error exposes the request ID of the HTTP exchange that produced it. A nonempty body ID takes precedence, followed by the service request-ID headers. Client, connection and per-call options control request timeouts and support an explicit proxy and logger. A reconnect preserves the selected instance route and refreshes credentials from the new receipt. Bounded retries apply to a throttled connect with an eligible Retry-After.

Regenerate with `python3 scripts/generate_controls.py`. Run `go test -race ./...`, `go vet ./...`, the independent Python control comparison and the installed-Python data comparison in CI. The Go module implements the data protocols directly.
