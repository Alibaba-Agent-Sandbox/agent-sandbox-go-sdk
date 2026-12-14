"""Negative controls for the opt-in release runner. No cloud calls."""

from contextlib import redirect_stdout
from io import StringIO
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import check_live


def events(suite):
    return {name: "pass" for name in check_live.expected(suite)}


def lines(entries):
    for test, outcome in entries.items():
        row = {"Action": outcome}
        if test != "package":
            row["Test"] = test
        yield json.dumps(row)


class TestReleaseLive(unittest.TestCase):
    def test_complete_selection(self):
        for suite in check_live.SUITES:
            with self.subTest(suite=suite):
                result = check_live.assess(suite, 0, lines(events(suite)))
                self.assertEqual(result["errors"], [])

    def test_missing_and_skipped_results(self):
        for suite, name in (
            ("core", "TestLiveSandboxControl/Create"),
            ("read", "TestLivePreviewPOP/read/Quota.GetInfo"),
            ("owned", "TestLivePreviewPOP/owned-volume/Volume.GetInfo"),
            ("owned", "TestLivePreviewPOP/owned-snapshot/Snapshot.GetInfo"),
            ("regional", "TestLiveEnvdRegional/Regional/CommandHandle/Open"),
            ("data", "TestLiveEnvd/Files/Read/bytes"),
            ("snapshot", "TestLiveExtendedSandbox/SnapshotIDAndName/snapshot_name"),
            ("instance", "TestLiveReleaseMethods/instance/git"),
            ("keys", "TestLivePreviewPOP/owned-api-keys/APIKey.Reset"),
            ("mount", "TestLiveExtendedSandbox/NamedVolumeRead"),
            ("volume", "TestLiveReleaseMethods/volume/Volume.Delete"),
            ("group", "TestLiveReleaseMethods/resource-group/Team.verify-removal"),
            ("domain", "TestLiveReleaseMethods/custom-domain"),
            ("l4", "TestLivePrivateL4"),
            ("profiles", "package"),
        ):
            for status in (None, "skip", "fail"):
                with self.subTest(suite=suite, test=name, status=status):
                    selected = events(suite)
                    del selected[name]
                    if status:
                        selected[name] = status
                    result = check_live.assess(suite, 0, lines(selected))
                    self.assertTrue(any(name in err for err in result["errors"]))

    def test_failed_process_and_incomplete_stream(self):
        complete = list(lines(events("core")))
        for rc, stream in [(1, complete), (0, []), (0, complete + ["invalid"]),
                           (0, complete + complete),
                           (0, complete + ['{"Test":"NewChild","Action":"run"}']),
                           (0, complete + ['{"Test":"NewChild","Action":"skip"}'])]:
            with self.subTest(exit=rc, events=len(stream)):
                self.assertTrue(check_live.assess("core", rc, stream)["errors"])

    def test_profile_cleanup_summary_does_not_replace_failure(self):
        test = "TestHostedNativeTemplateProfiles"
        selected = events("profiles")
        selected[test] = "fail"
        for failure, detail in (
            ("filtered list contained an unrelated template", {"kind": "test"}),
            ("Template.GetInfo: HTTP 404", {"kind": "http", "http": 404}),
        ):
            with self.subTest(failure=failure):
                output = [
                    "110: PROFILE_RESULT {}",
                    "201: " + failure + " private-value",
                    "230: PROFILE_RESULT {}",
                    "234: TEMPLATE_CLEANUP verified HTTP 404 TemplateNotFound for 2/2 physical IDs",
                ]
                stream = [json.dumps({"Action": "output", "Test": test,
                                      "Output": "    profile_native_live_test.go:" + text}) for text in output]
                result = check_live.assess("profiles", 1, [*stream, *lines(selected)])
                self.assertIn(test + ": fail", result["errors"])
                self.assertEqual(result["diagnostics"][test], {
                    "location": "profile_native_live_test.go:201", **detail,
                })
                self.assertNotIn("private-value", json.dumps(result))

    def test_cli_rejects_partial_pass_and_omits_service_text(self):
        fixture = events("read")
        test = "TestLivePreviewPOP/read/Quota.GetInfo"
        fixture[test] = "skip"
        raw = "   preview_pop_live_test.go:265: map[errorType:*sandbox.APIError http:404 request_id_present:true] secret"
        sample = [json.dumps({"Action": "output", "Test": test, "Output": raw}), *lines(fixture)]
        proc = subprocess.CompletedProcess([], 0, stdout="\n".join(sample).encode())
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "test.json"
            console = StringIO()
            with (patch.dict(os.environ, {"SANDBOX_GO_LIVE": "1"}),
                  patch.object(sys, "argv", ["check_live.py", "--output", str(path), "read"]),
                  patch.object(subprocess, "check_output", return_value=""),
                  patch.object(subprocess, "run", return_value=proc), redirect_stdout(console)):
                self.assertEqual(check_live.main(), 1)
            report = path.read_text()
            self.assertNotIn("secret", report + console.getvalue())
            self.assertEqual(json.loads(report)["read"]["diagnostics"][test], {
                "kind": "APIError", "http": 404, "request_id_present": True,
                "location": "preview_pop_live_test.go:265",
            })


if __name__ == "__main__":
    unittest.main()
