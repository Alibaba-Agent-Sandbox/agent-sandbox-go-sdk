# Preview parameter forwarding and template builds

The preview client sends the fields provided by the caller to the regional POP or the Team-key gateway. The server evaluates network rules, outbound proxy configuration and build steps. The named Team determines the credentials used for each operation.

A physical template ID remains a valid historical sandbox filter after its template has disappeared. With the native list filters, a TemplateNotFound lookup can continue using the original ID. A recognized multi-size template still uses its verified members. Authentication, transport and other service errors keep their original request information.

A root client can supply the envd URL once or change it for a particular call. The receipt supplies each sandbox’s own token. Existing domain, public traffic port and control-plane settings retain their individual meanings. The sandbox detail projection exposes an omitted, explicitly null, false or true network flag.

The regional template resource supports alias checks, listing and modifying build tags, reading the status of a specific build and submitting a recipe using the Team API key. The build reservation and submission have independent request IDs. Build-in-background returns once submission is accepted. The blocking variant reads the status and log entries for the returned build. A subsequent failure preserves the reserved identifiers for the caller. POP resource tags and template build tags remain distinct.

A recipe can be rendered in the E2B format and used with the regional build endpoint. Ordinary POP template creation and update use their individual production buildConfig fields. Source files are only involved when explicitly selected in a recipe. Cache or signed upload responses determine the next file operation. A regional build that rejects the requested steps reports the server’s own reason.

The root retry count uses a pointer. Omission selects the default. An explicit zero disables retries.

Tracking issue [#58](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/58). Executed comparisons and backend observations are recorded in the pull request.
