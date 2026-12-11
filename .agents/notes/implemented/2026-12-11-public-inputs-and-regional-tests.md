# Public inputs and regional test fixtures

`FileContent.FromPath` and `FileContent.FromBase64` accept an omitted or explicitly nil encoding to return the original bytes. The built-in UTF-16 and UTF-32 decoders honor an input BOM or the native byte order when it is absent. A valid Unicode replacement character is preserved. A malformed code unit remains an error. The Windows code pages 1250 through 1258 accept their numeric, cp-prefixed and windows-prefixed names. The named CP1255 decoder rejects 0xCA, an undefined entry in Microsoft’s conversion table. A caller-supplied Go decoder applies its own replacement and error policy.

A bound `Sandbox.AppendMounts` uses its own instance and Team. Nonempty IDs in the request must match that handle, as for bound Update and Connect. Callers can still supply explicit IDs to the unbound resource method.

The optional named-volume read test accepts an existing FC storage role when creating its mount source. Combining the test with snapshot recovery or instance data calls keeps the role confined to the mount source. The role belongs to the test operator.
