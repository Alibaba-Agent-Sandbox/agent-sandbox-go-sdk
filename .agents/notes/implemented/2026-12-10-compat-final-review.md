# Preview-to-0.0.1 compatibility doc final review

Status: implemented

## Problem

The Go upgrade table omitted the nine TemplateCache and WarmPool methods that the December contract exposes but preview removed, typed the Connect and Update request `Timeout` as `*int32` instead of `*int`, and claimed a preview 100-item page cap for Snapshot.List that the SDK does not enforce.

## Decision

Restore the nine cache/pool methods as compatible additions (no breaking marker, no bold). Type Connect/Update request `Timeout` as `*int` (Create stays `*int32`). State that Snapshot.List `MaxResults` defaults to 20 with no SDK 1-100 cap (only Team/APIKey use the numbered-page cap). Mark the cache/pool output object's inner `TeamID`/`TemplateID` optional, matching the contract (`PublicTemplateCache`/`PublicWarmPool` have no required inner fields) and the Python table; the object itself stays required by the envelope. Add the header note that "added" includes fields present in preview but only usable or returned in 0.0.1, keeping wording consistent with Python.

## API design

One row per changed public method. Group by input/output, then added/removed/adjusted. Bold only incompatible clauses; mark caller-visible breakage. Multi-profile template changes are excluded.

## Validation

Local generation check and table-integrity review; no new cloud resources this round.
