# Public inputs and regional test fixtures

`FileContent.FromPath` and `FileContent.FromBase64` accept an omitted or explicitly nil encoding to return the original bytes. The built-in UTF-16 and UTF-32 decoders honor an input BOM or the native byte order when it is absent. A valid Unicode replacement character is preserved. A malformed code unit remains an error. The Windows code pages 1250 through 1258 accept their numeric, cp-prefixed and windows-prefixed names. The named CP1255 decoder rejects 0xCA, an undefined entry in Microsoft’s conversion table. A caller-supplied Go decoder applies its own replacement and error policy.

Regional control reads use the typed list and detail methods of all seven resources. Use a designated fixture or an ID returned by its list. Without a fixture, a diagnostic detail lookup uses a random ID and requires a successful service response to pass. A local HTTP contract scenario exercises the same runner independently of regional availability.
