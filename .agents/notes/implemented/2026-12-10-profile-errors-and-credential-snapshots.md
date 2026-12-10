# Template failures and concurrent credential resolution

## Multi-size template errors

A multi-size template operation reports its default template ID and its underlying errors. Retaining a second copy of each service error in a private profile field added no information for callers or for rollback. Failed creates now retain only the distinction needed for rollback. A missing receipt can mean that the service accepted the write, so cleanup preserves the default when another size has an unknown outcome. Cleanup failures remain in the returned error chain.

A template alias with no requested size can go to the Sandbox gateway when the template service returns TemplateNotFound. Supplying CPU and memory requires a confirmed size. The original lookup error reaches the caller before a create request in that case.

## Signing concurrent requests

GetCredential may reuse the model returned on its preceding call. The client copies the four signing values under the existing credential lock, shared with its header views. Concurrent requests can then sign independently.
