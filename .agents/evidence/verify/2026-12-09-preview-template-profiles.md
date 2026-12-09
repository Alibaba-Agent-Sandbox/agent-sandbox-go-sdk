# Go preview multi-size template acceptance

## Module and contract checks

Parent commit `a649dab4032930fe3daf8511bd4165a24c2a7ea5`. Go 1.25.14, Linux/amd64. `go test -count=1 ./...` and `go test -race -count=1 ./...` each passed 220 named tests/subtests. The seven opt-in cloud cases were skipped in those two invocations. `go vet ./...`, `go mod verify`, gofmt, generated-file parity and dependency checks passed. `python3 scripts/check_python_parity.py ../agent-sandbox-python-sdk` verified 37 operations, 74 Python signatures, 170 top-level fields and 79 reachable types. The consumer probe imported this checkout through a standalone Go module.

## SDK and service checks

[Sanitized per-method results](2026-12-09-preview-template-profiles.json) contain the observed types, IDs replaced consistently within each call sequence, selected fields, and return codes. Each hosted sequence used an existing authorized Team and Team key in Hangzhou. A second client checked the instance allocation (4 vCPUs, 8192 MiB) and ran `printf ready` (stdout `ready`, exit 0). The tests updated Internet access, read it back by each physical template ID, released the instance and verified its absence. They deleted the templates and confirmed each original ID returned `404 TemplateNotFound`.

A Python application additionally created one fixed-size template and instance. An external Go module found that instance using the fixed template ID. With the Team key and without RAM credentials, separate Python and Go processes listed and reconnected to the same instance and read a file containing `same-instance`. Python updated its timeout. A template-filtered page in each process reported missing credentials. The instance and template each returned 404 after cleanup. An earlier Go candidate returned the service's template name for a fixed-template match; the original probe passed after the ID projection was corrected.

A second Team-key-only probe used a newly created ready fixed template. With RAM credentials removed and instance-metadata credential lookup disabled, Python and Go each created and read a Sandbox by that physical ID. Python also tried selecting a size and resolving a name, both of which required the missing credentials. Each instance and the temporary template returned 404 after cleanup. An initial direct-ID probe against an existing catalog template received an HTTP 400 from Sandbox creation. That response did not establish a successful launch for that catalog template.

## Failure handling and review

Two rounds of independent review compared both clients, the regional contract, and the public guides. Focused regressions covered write ordering/concurrency, a failed or uncertain creation receipt, cleanup denied with 403, refusal before any write, name reuse, missing sizes during deletion, and cancellation. In a controlled transport failure after the service accepted an attached size, only the acknowledged non-default IDs received cleanup requests; the unconfirmed ID was not guessed and the default was retained. Error types, source IDs in filtered pages and the missing-size deletion behavior were checked in both languages.

The normal hosted sequences exercised the seven changed methods. The tests for missing or conflicting receipts and denied cleanup used controlled responses. Other account features such as inbound private endpoints were outside this run.

## Hosted Go run

`SANDBOX_GO_LIVE=1 SDK_LIVE_TEMPLATE_PROFILES=1 go test -count=1 -v . -run '^TestHostedNativeTemplateProfiles$'` passed. Three distinct size IDs were returned on create. Only the default was shown by the tag-filtered template list. The filtered instance page contained the ID of the newly created instance and the default ID. All three physical templates were absent after cleanup.

An earlier run failed an assertion comparing an immediately read size ID with its create receipt. The service can temporarily omit a member. The readiness check now waits within the test deadline for a missing ID or temporary TemplateNotFound, and immediately rejects a different nonempty ID or a failed build. The final run independently matched every nonempty ID to its create receipt.
