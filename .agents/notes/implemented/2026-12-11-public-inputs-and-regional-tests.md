# Public inputs and regional test fixtures

`FileContent.FromPath` and `FileContent.FromBase64` accept an omitted or explicitly nil encoding to return the original bytes. The built-in UTF-16 and UTF-32 decoders honor an input BOM or the native byte order when it is absent. A valid Unicode replacement character is preserved. A malformed code unit remains an error. The Windows code page names `cp1250` through `cp1258` select the corresponding Windows encodings.

Regional control reads use the typed list and detail methods of all seven resources. Use a designated fixture or an ID returned by its list. Without a fixture, a diagnostic detail lookup uses a random ID and requires a successful service response to pass. A local HTTP contract scenario exercises the same runner independently of regional availability.
