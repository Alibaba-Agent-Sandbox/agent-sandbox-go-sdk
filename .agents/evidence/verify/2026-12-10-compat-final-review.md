# Preview-to-0.0.1 compatibility final review verification

Date: 2026-12-10
Scope: local checks on the Go `0.0.1` branch (December target already present). Doc-only change to `docs/versions.md`. No new cloud resources.

## Corrections

- Restored nine methods as compatible additions: `TemplateCache.Create/List/GetInfo/Delete`, `WarmPool.Create/List/GetInfo/Update/Delete`.
- Connect/Update request `Timeout`: `*int32` -> `*int` (`ConnectSandboxRequest`, `UpdateSandboxRequest`); Create request `Timeout` stays `*int32`.
- Snapshot.List `MaxResults`: default 20, both versions accept int32, service decides page size; preview 1-100 cap only for Team/APIKey.
- Cache/pool output object inner `TeamID`/`TemplateID`: optional (contract `PublicTemplateCache`/`PublicWarmPool` required=None); object required by envelope. `WarmPool.List` page `NextToken` required (`Optional[string]`, null on last page); `TemplateCache.List` page `NextToken` optional.
- Header note added to match the Python "added" convention.

## Checks

- `python3 scripts/generate_controls.py --check`: PASS (46 operations, 66 path / 40 query / 88 body).
- Table integrity: each method row has exactly three pipes; the nine new rows carry no bold and no breaking marker.

## Limits

Local verification only; no cloud resources created and no live tests re-run this round.
