# Template prefix and typed Go results

The preview exposes the optional `ListTemplatesRequest.Prefix *string` on `Template.List` and `Template.Pages`. The regional API filters physical names. The pager carries its position across the ordinary-name and managed-name queries so callers can search by the public template name. A nil or empty prefix preserves the existing service cursor.

A resource method accepts a typed request and returns a Go result or an instance handle. Examples read the business fields and `ResponseMetadata` from that object. For a service failure, `errors.As` exposes an `APIError` with the request ID and filtered headers. A rejection in a successful HTTP envelope also preserves the service's structured error details.

Customer examples belong beside the method. Run logs belong in CI artifacts or outside the checkout. The [Python implementation](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/pull/98) uses the same name and continuation semantics.
