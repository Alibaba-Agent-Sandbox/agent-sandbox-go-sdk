# Go preview multi-size templates using existing Sandbox services

## Hosted run

Hangzhou, 2026-12-08, existing Team key and RAM, no profile store. A unique business tag separated the resources created in this run. Only resources created by this test were modified. Python and Go used independent clients. These observations apply to the named source/build of the step; this was not a package publication.

| Call | Observed result |
| --- | --- |
| Python `Template.create` with 1 CPU, 2048 MB | Nonempty default ID. Independent Sandbox POP returned four distinct physical IDs. Their CPU/MB pairs were `[(1,2048),(2,4096),(4,8192),(8,16384)]`. All reached `ready`. One SDK list item; the application tag survived on all four. |
| Go `Template.GetInfo`, `ResolveID`, `Sandbox.Create` | Four members, one matching 4/8192 ID, one new instance. Its creation result contained the default template ID. |
| Python `Sandbox.connect`, Go `Sandbox.Connect/GetInfo`, envd file read/write | Same instance. The template was configured with 4 CPU and 8192 MB. The independent terminated-instance lookup returned `cpu=4`, raw `extra_fields["memoryMB"]=8192` (MiB), and `memory_size is UNSET` because the value does not convert exactly to integer MB. The first Go run exposed the physical alias on reconnect. With the default RAM chain fixed, Go binary `4538cb6f` returned the default ID and read back the bytes written by Python. Python async readback also matched. |
| Go `Template.Update` | Four independent native reads showed internet access set to false. |
| Python `Template.delete` interrupted, then fresh reads | One real physical deletion completed. The next write was deliberately refused by the test transport before submission. The error listed `[pending,done,failed,pending]`. The deleted ID returned 404. The default ID returned `incomplete` and four planned entries with `[done,missing,done,done]`. Three physical members remained. An initial evidence counter tested the truthiness of the missing sentinel and miscounted this row; the explicit sentinel check and independent native reads agreed. |
| Filtered instance lists | Initially the implementation scanned historical pages for 146.4 s in one traversal. The revised Python call with terminated state and a page size of 20 sent one actual instance-page request, returned the matching owned instance and a next cursor in 1.60 s. Go returned that same instance and a next cursor in 1.34 s. The original traversal used different filters. These times are observations, not a comparative benchmark. |
| Go `Template.Delete` after partial deletion | The default ID still resolved the surviving members. The call completed. Native Get returned 404 for **each of the four original IDs** and no template with the unique ownership tag remained. The instance was independently confirmed 404. |

Python directory digest at initial creation: `fe888132cf434ecafa126a1b1f235f1df42331e63d4d8dfb3e996ad00bbce3d8`. At the partial deletion and one-page check: `88833326fda78d6494057ba5f2effdb3cf977f703209f5f776216122202bf033`. Go binary at final termination-page lookup and cleanup: `eb70623f97117819810730aa5877c30f710458034fc19a0cf8dee804d4b9a7f0`. Source changes after these steps are covered separately by the installed-artifact and regression checks. No Tablestore service or table was provisioned; no Team key was created or rotated.

## Adversarial review

The first round traced the database requirement from the examples through the clients and compared it with the service's template IDs, names, tags and pagination. The second round challenged identity on reconnect, old IDs, nondefault sizing, tag-filter visibility, names reused after deletion, read error classification, and actual page consumption. Read-only validation and per-ID checks precede batch writes. Partial writes are observable, with no cross-template transaction or history on an already-deleted ID.

## Standalone Go client on the real service

The package-root opt-in `TestHostedNativeTemplateProfiles` used the normal client, existing RAM and an existing Team key. The first run incorrectly expected an integer MB field from the raw 8192 MiB instance response. It failed that assertion and independently cleaned up its three templates and one instance. After the assertion was corrected, the full test passed in 8.96 s. Go created three physical templates with one public list item, picked the 4-CPU size, reconnected using a separate client, received the same instance and default template ID, and ran `printf ready` with stdout `ready` and exit code 0. Each owned template ID and the instance returned 404 after cleanup, and a query for the unique test tag returned no matching templates.

## Local checks and remaining coverage

- Go 1.25.14: `go mod verify`, deterministic control generation, formatting, `go vet ./...` and `go test -count=1 -race ./...` passed. The race run reported **271 passing tests and subtests** and eight opt-in skips. The separate package-root opt-in hosted test was executed as recorded above. The legacy adapter was exercised locally; no actual Tablestore table was used.
- Mixed-client regression tests independently reproduced and then prevented a single physical update/deletion when an older explicit store client receives a tagged multi-size member. No additional service reads are needed for the guard. Other regressions cover missing members, ambiguous writes, read retry limits, name reuse with a different default, filtered empty pages with a cursor and source verification.
- The shared design in the Python repository renders 30 distinct method flows. [Full method flowcharts](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/blob/main/.agents/design/多规格模板与批量操作设计.md).
