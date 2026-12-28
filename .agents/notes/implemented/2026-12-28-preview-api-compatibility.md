# Preview API compatibility

Use the existing Preview lineage and align the client with the current Sandbox 2026-08-20 regional contract and [the Python Preview reference](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/tree/eed628121bea2c86f4614a467a9f59272e7229b0). The tagged Go Preview stays independently addressable. The source guides distinguish main from that tag.

- Restore the Team, APIKey, Quota, ResourceGroup and Metrics methods. Team Key discovery only reads existing credentials. When a Key operation explicitly selects a Team, the relevant service data must confirm its scope before the SDK returns or mutates the Key. Restore the guides for those five resources under the existing guide scope.
- Carry the create idempotency key in the individual request. Keep the gateway's response status, error codes, retry hint and available sandbox ID. Let the API decide valid business values and create outcomes. An idempotency header on the request does not establish that the selected gateway has enabled de-duplication.
- Use the selected same-region PrivateLink Team gateway for control. Preserve the gateway's domain receipt and derive the trusted private route separately. Document both fully private and mixed public-control/private-data setups.
- Project the template pre-stop hook on create and update, including command arguments and optional timeout. The runtime execution outcome is observed outside the sandbox. A create or update receipt alone does not establish that the hook executed.
- Keep the raw [Sandbox 2026-08-20 API catalog](../../../contracts/sandbox-api.json) for future comparisons. Its operations and schemas match the first December 28 Python Preview snapshot. The later snapshot updates RAM metadata.

Verification output belongs in the PR and its check artifacts. Local request serialization, cloud service behavior and the released module are separate evidence.
