# Service response fields and data options

The Go SDK exposes the same business parameters and responses as the matching Python SDK. Go contexts, pointers and return values express cancellation, field presence and errors. Runtime dependencies remain native Go.

## Requests

Commands.Run and PTY.Create use a *string for Cwd. A nil Cwd omits the protobuf field. A pointer to an empty string sends an explicitly empty working directory. Optional User fields preserve the distinction between an omitted and empty username for the relevant envd headers and file URLs.

## Responses

APIError.Code exposes the service code as text. RawCode keeps the original string or JSON number. The HTTP status, headers and request ID belong to the same failed request. Filesystem HTTP errors expose the service message through EnvdHTTPError.Message. Its Error method reports the operation and status.

The original instance gateway capacity fields keep their MiB units. POP memory and disk sizes use MB. The reference generator scopes the snapshot memory field description to its own response model.

Missing required response fields use the name supplied by the schema validator. The contract error retains the response status and request ID.

## Compatibility

Callers setting Cwd can use Ptr("/work"). Existing calls omitting Cwd still omit the field. Resource methods and their business input counts stay the same.

Quota.Update requires the usage object declared by the target service. A missing or null object is a response contract error. A zero-valued field remains zero.

Each multipart or compressed upload in a batch receives the per-request transport deadline. Multipart filenames preserve the encoding used by E2B for quotation marks and line breaks.

## Acceptance strategy

Call the public client in an external module and exercise typed request and response fields. Cover ordinary, empty and omitted values separately. Exercise commands, PTY and files on a live instance and compare the bytes and process exit value. Capture each run outside the checkout.
