# List filters in the Go upgrade guide

Status: implemented

## Problem

The upgrade guide described a working preview filter as new and omitted the removal of `ListTemplatesRequest.Prefix`.

## Decision

Record the permission change for `Sandbox.List` with `TemplateID` and the missing prefix field in the target request. Distinguish the availability of the page size and template name from a new field. Remove the source snapshot ID from the new outputs where preview already returned it.

Use the Python guide's two-column layout. Give each Go method an anchor and group its input and output changes by addition, removal and adjustment.

## Validation

Compare the request structs with both versions' list and response handling. Exercise the existing prefix, page filter, and target control tests.

The reformatted table renders with GitHub Flavored Markdown. All 48 methods retain their order, changes, field types, and risk emphasis.
