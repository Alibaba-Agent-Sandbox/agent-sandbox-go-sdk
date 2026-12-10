# Parameter and result parity with the Python SDK

The regional POP client continues to sign and send the supplied versioned contract. The public control set contains 37 operations on seven resources. Template listing supports a case-sensitive name prefix across cursors. Response extensions describe only data supplied by a successful response and are separate from write inputs.

A control result, page, or error exposes the request ID of the HTTP exchange that produced it. A nonempty body ID takes precedence, followed by the service request-ID headers. Client, connection and per-call options control request timeouts and support an explicit proxy and logger. A reconnect preserves the selected instance route and refreshes credentials from the new receipt. Bounded retries apply to a throttled connect with an eligible Retry-After.

Regenerate with `python3 scripts/generate_controls.py`. Run `go test -race ./...`, `go vet ./...`, the independent Python control comparison and the installed-Python data comparison in CI. The Go module implements the data protocols directly.

The version comparison records that an attempted Layer update returns the service disposition and its request ID through the ordinary Template update call.
