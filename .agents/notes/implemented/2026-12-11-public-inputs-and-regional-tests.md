# Public inputs and regional test fixtures

`FileContent.FromPath` and `FileContent.FromBase64` accept an omitted or explicitly nil encoding to return the original bytes. The built-in UTF-16 and UTF-32 decoders honor an input BOM or the native byte order when it is absent. A valid Unicode replacement character is preserved. A malformed code unit remains an error. The Windows code pages 1250 through 1258 accept their numeric, cp-prefixed and windows-prefixed names. The named CP1255 decoder rejects 0xCA, an undefined entry in Microsoft’s conversion table. A caller-supplied Go decoder applies its own replacement and error policy.

Regional control reads use the typed list and detail methods of all seven resources. Use a designated fixture or an ID returned by its list. Without a fixture, a diagnostic detail lookup uses a random ID and requires a successful service response to pass. A local HTTP contract scenario exercises the same runner independently of regional availability.

The target regional write suite exercises disposable resources through their public SDK methods. Each scenario checks target-version availability before its first write. Resource mutations and cleanup use the identity and marker created by that scenario. Key rotation on a new isolated Team has a separate explicit opt-in. The private endpoint assertion compares a per-run response from a listener inside the instance.

The regional acceptance driver treats the request ID as optional on the six target list operations where the POP contract permits it. Sandbox.List and required receipt types retain their request-ID check. For a sparse creation receipt, Key, Volume and Snapshot ownership is established by the explicitly scoped endpoint, a unique per-run name and an independent detail lookup before cleanup. A supplied Team must match.

The acceptance test registers quota cleanup after a successful write confirms the new Team and all three requested limits. When the write is uncertain or rejected and a quota is present, the test preserves both the quota and its Team. A resource-specific missing-quota response allows removal of the Team owned by this run.
