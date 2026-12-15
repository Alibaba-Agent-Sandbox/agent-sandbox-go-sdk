# Preview request and response forwarding

Status: implemented

## Problem

[Issue 86](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/86) tracks the cross-language review of public inputs, actual requests, response projection and pagination. The gateway adapter discarded returned template names, resource tags and extension fields. Moving the internet-access flag could introduce an empty network object that the caller had not supplied. Template build names could not distinguish omission from an explicit empty string. Numeric domain continuation retained cursor-based page settings.

## Decision

Preserve returned template names and tags in their existing typed fields. Attach remaining gateway extension fields after typed decoding, so a future field that happens to share a model name does not acquire an unrelated local type restriction. Keep known authentication containers out of generic extensions; retain the existing explicit instance-token paths.

Preserve an explicitly supplied empty network object, but omit an object emptied only by translating the internet-access flag. Remove the preview-only `OAuth.UserFederation` declaration and its local scan: the gateway receives the actual reference in the destination network rule. Machine authorization and user identity/callback fields retain their wire mappings. `Provider` identifies an Alibaba Cloud Agent Identity OAuth configuration.

Build `Name` and `Alias` use pointers to distinguish omitted and explicitly empty strings. Existing alias precedence is unchanged. Numeric domain continuation sends the returned page number and page size without stale cursor arguments. A null cursor ends a cursor-based list; numbered account/domain lists still use their returned pagination metadata.

Malformed multi-size markers do not block reading an individual template. Name lookup without size selection skips those entries and lets the instance service handle the caller's original name. Size selection and managed writes still require a valid member identity; a valid group with missing members retains its existing failure behavior.

## Compatibility

`BuildTemplateRequest.Name` and `Alias` now take `*string`; callers use `sandbox.Ptr(name)`. `OAuthConfiguration.UserFederation` and its unused provider type are removed from preview. No new business parameter, credential source, service call or local cache is introduced.

## Verification

Local HTTP regressions cover create/connect/detail/list response fields and missing fields, raw allocation values, extension/model-name collisions, credential handling, network omission and explicit emptiness, foreground/background build-name presence, numeric domain continuation, null cursors across eight list resources, and malformed-marker reads versus writes and explicit size selection. Service rejections retain their request IDs.

The complete Go test suite, race detector, vet, module verification, generator consistency, documentation checks, script unit tests and paired Python/Go guide checks passed. A separate reviewer reproduced the extension/model-name collision through a public method and verified the correction. The Linux test executable builds independently. Detailed output belongs outside the checkout or in CI. These fixtures prove client request/response behavior; they do not establish service deployment support or real-cloud acceptance.
