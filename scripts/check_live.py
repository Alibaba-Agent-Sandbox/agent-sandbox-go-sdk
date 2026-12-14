"""Run explicitly selected Go cloud suites and require every named check."""

import argparse
import json
import os
from pathlib import Path
import re
import shlex
import subprocess
import sys


DATA = """
IsRunning GetHost Files/MakeDir Files/WatchDir Files/Write Files/WriteFiles
Files/Read Files/Read/bytes Files/Read/missing Files/Read/stream Files/GetInfo
Files/Exists Files/List WatchHandle/GetNewEvents WatchHandle/Stop DownloadURL
UploadURL Files/Rename Files/Remove Files/WatchDir/callback WatchHandle/OnEvent
WatchHandle/StopCallback Commands/Run Commands/Run/background Commands/List
Commands/Connect Commands/SendStdin Commands/CloseStdin CommandHandle/Wait
Commands/Kill CommandHandle/Open CommandHandle/SendStdin CommandHandle/CloseStdin
CommandHandle/Disconnect CommandHandle/Kill PTY/Create PTY/Resize PTY/Connect
PTY/SendStdin PTY/Kill
""".split()
CORE = "Create GetInfo List Update Pause Connect Kill".split()
READ = "Team.List Team.GetInfo Quota.List APIKey.List APIKey.GetInfo Template.List Volume.List Snapshot.List".split()
DETAIL = "Quota.GetInfo Template.GetInfo Volume.GetInfo Snapshot.GetInfo".split()
OWNED = {
    "owned-team": """Team.Create Team.Update Team.GetInfo Team.Delete Team.verify-removal
                      Quota.Update Quota.GetInfo Quota.Delete Quota.verify-removal""",
    "owned-template": """Template.Create Template.GetInfo Template.List Template.Update
                          Template.verify-update Template.Delete Template.verify-removal""",
    "owned-volume": """Volume.Create Volume.GetInfo Volume.List Volume.Update
                        Volume.verify-update Volume.Delete Volume.verify-removal""",
    "owned-snapshot": """Snapshot.Create Snapshot.GetInfo Snapshot.List Snapshot.Delete
                          Snapshot.verify-removal source-cleanup source.verify-removal""",
}


def pattern(names):
    return "^(" + "|".join(map(re.escape, names)) + ")$"


# One selector per invocation. Selecting only leaf operations below a write
# scenario could accidentally filter out its cleanup subtests.
SUITES = {
    "core": ("TestLiveSandboxControl", pattern(CORE), CORE),
    "data": ("TestLiveEnvd", "", DATA),
    "regional": ("TestLiveEnvdRegional", "", [
        site + "/" + method for site in ("Workstation", "Regional") for method in DATA
    ] + ["Workstation", "Regional"]),
    "l4": ("TestLivePrivateL4", "", []),
    "profiles": ("TestHostedNativeTemplateProfiles", "", []),
    "read": ("TestLivePreviewPOP", "^read$", ["read"] + ["read/" + m for m in READ + DETAIL]),
    "lists": ("TestLivePreviewPOP", "^read$/" + pattern(READ), ["read"] + ["read/" + m for m in READ]),
    "owned": ("TestLivePreviewPOP", pattern(OWNED), list(OWNED) + [
        group + "/" + m for group, cases in OWNED.items() for m in cases.split()
    ]),
    "keys": ("TestLivePreviewPOP", "^owned-api-keys$", ["owned-api-keys"] + [
        "owned-api-keys/" + m for m in ("Team.Create", "APIKey.Create", "APIKey.Update", "APIKey.Reset", "APIKey.Delete")
    ]),
    "snapshot": ("TestLiveExtendedSandbox", "^SnapshotIDAndName$", ["SnapshotIDAndName"] + [
        "SnapshotIDAndName/" + m for m in ("Snapshot.Create", "snapshot_id", "snapshot_name",
                                          "Snapshot.Delete", "Snapshot.verify-removal")
    ]),
    "mount": ("TestLiveExtendedSandbox", "^NamedVolumeRead$", ["NamedVolumeRead", "NamedVolumeRead/Volume.Create"]),
    "instance": ("TestLiveReleaseMethods", "^instance$", [
        "instance", "instance/git", "instance/mcp", "instance/sandbox-metrics"
    ]),
    "metrics": ("TestLiveReleaseMethods", "^(metrics|usage)$", ["metrics", "usage"]),
    "build": ("TestLiveReleaseMethods", "^(build|background)$", ["build", "background"]),
    "volume": ("TestLiveReleaseMethods", "^volume$", [
        "volume", "volume/Volume.Create", "volume/Volume.Delete", "volume/Volume.verify-removal"
    ]),
    "group": ("TestLiveReleaseMethods", "^resource-group$", [
        "resource-group", "resource-group/Team.Create", "resource-group/Team.Delete", "resource-group/Team.verify-removal"
    ]),
    "domain": ("TestLiveReleaseMethods", "^custom-domain$", ["custom-domain"]),
}


def expected(suite):
    parent, _, children = SUITES[suite]
    return {"package", parent} | {parent + "/" + name for name in children}


def diagnostic(output):
    # Match known test source locations. Do not echo arbitrary service error text.
    location = re.match(r"\s*([a-z0-9_]+_test\.go:\d+):", output)
    # Result and cleanup summaries can follow a failure. A verified deletion logs HTTP 404.
    if not location or output[location.end():].lstrip().startswith(
        ("POP_RESULT ", "CONTROL_RESULT ", "PROFILE_RESULT ", "TEMPLATE_CLEANUP verified ")
    ):
        return None
    result = {"location": location[1], "kind": "test"}
    if status := re.search(r"\b(?:http:|HTTP )([1-5]\d\d)\b", output):
        result.update(http=int(status[1]), kind="http")
    if present := re.search(r"\brequest_id_present:(true|false)\b", output):
        result["request_id_present"] = present[1] == "true"
    if kind := re.search(r"errorType:\*sandbox\.(APIError|ContractError|PaginationError|EnvdHTTPError)\b", output):
        result["kind"] = kind[1]
    return result


def assess(suite, exit_code, lines):
    # Keep only safe fields, never service payloads or test log text.
    results = {}
    errors = []
    details = {}
    started = set()
    if exit_code:
        errors.append(f"go test exited {exit_code}")
    for line in lines:
        try:
            event = json.loads(line)
            action = event["Action"]
        except (ValueError, TypeError, KeyError):
            errors.append("invalid Go test event")
            continue
        if action == "build-fail":
            errors.append("build failed")
        test = event.get("Test", "package")
        if not re.fullmatch(r"[A-Za-z0-9_./#-]+", test):
            errors.append("invalid test name")
            continue
        if action == "run":
            started.add(test)
        if action == "output":
            if detail := diagnostic(event.get("Output", "")):
                details[test] = detail
        if action not in ("fail", "pass", "skip"):
            continue
        if test in results:
            errors.append("duplicate result for " + test)
        results[test] = action
        if action != "pass":
            errors.append(test + ": " + action)
    errors.extend("missing " + test for test in sorted((expected(suite) | started) - results.keys()))
    failed = {k: v for k, v in details.items() if results.get(k) in ("skip", "fail")}
    return {"exit": exit_code, "tests": results, "errors": errors, "diagnostics": failed}


def run(suite):
    parent, suffix, _ = SUITES[suite]
    selector = "^" + parent + "$" + ("/" + suffix if suffix else "")
    env = dict(os.environ, GOWORK="off")
    if suite in ("mount", "snapshot"):
        env.pop("SANDBOX_GO_TARGET_TEST_BIN", None)
        env.pop("SANDBOX_GO_LIVE_SNAPSHOT_RESTORE" if suite == "mount" else "SANDBOX_GO_LIVE_APPEND_MOUNTS", None)
    cmd = ["go", "test", "-mod=readonly", "-count=1", "-json", "-timeout=15m", "-run", selector, "."]
    result = subprocess.run(cmd, cwd=Path(__file__).resolve().parents[1], env=env, capture_output=True)
    return assess(suite, result.returncode, result.stdout.splitlines())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", required=True, type=Path, help="new JSON summary file")
    parser.add_argument("suites", choices=[*SUITES, "pop"], nargs="+",
                        help="pop runs lists and owned, read requires preexisting fixtures")
    args = parser.parse_args()
    if os.getenv("SANDBOX_GO_LIVE") != "1":
        parser.error("set SANDBOX_GO_LIVE=1 to authorize live tests")
    flags = subprocess.check_output(["go", "env", "GOFLAGS"], text=True)
    if any(re.match(r"^--?(?:test\.)?(?:skip|run|failfast)(?:=|$)", flag) for flag in shlex.split(flags)):
        parser.error("remove test filters and failfast from GOFLAGS so cleanup subtests can run")
    suites = dict.fromkeys(name for suite in args.suites for name in (("lists", "owned") if suite == "pop" else (suite,)))
    results = {}
    with args.output.open("x", encoding="utf-8") as report:
        for suite in suites:
            result = results[suite] = run(suite)
            print(suite, "FAIL" if result["errors"] else "PASS", *result["errors"], flush=True)
            report.seek(0)
            json.dump(results, report, indent=2)
            report.truncate()
            report.flush()
    return int(any(r["errors"] for r in results.values()))


if __name__ == "__main__":
    sys.exit(main())
