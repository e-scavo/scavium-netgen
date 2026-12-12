"""Meaningful runner failures and a real compiled-Go cumulative-timeout probe."""

import copy
import io
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import unittest
from unittest import mock

from scripts.impl26 import focused_go_runner_6568_1 as runner
from scripts.impl26 import go_build_6569_2 as go_build


class SelectionTests(unittest.TestCase):
    def setUp(self):
        self.data = json.loads(runner.SELECTION.read_text(encoding="utf-8"))

    def test_exact_original_patterns_and_125_plus_4_inventory(self):
        baseline, additional = runner.validate_selection(self.data)
        old = (runner.ROOT / "scripts/check-impl26-functional-6568.sh").read_text(encoding="utf-8")
        pairs = re.findall(r"run_focus (\./\S+) '([^']+)'", old)
        self.assertEqual(pairs, [(x["package"], x["pattern"]) for x in baseline])
        self.assertEqual(sum(len(x["expected"]) for x in baseline), 125)
        self.assertEqual(sum(len(x["expected"]) for x in additional), 4)

    def test_missing_duplicate_unexpected_and_empty_discovery_fail(self):
        for output in ("", "TestA\n", "TestA\nTestB\nTestB\n", "TestA\nTestC\n", "noise\nTestA\nTestB\n"):
            with self.subTest(output=output), self.assertRaises(runner.FocalError):
                runner.validate_discovered(output, ["TestA", "TestB"], "fixture")
        self.assertEqual(runner.validate_discovered("TestB\nTestA\n", ["TestA", "TestB"], "fixture"), ["TestA", "TestB"])

    def test_invalid_duplicate_and_overlapping_inventory_fail(self):
        variants = []
        changed = copy.deepcopy(self.data)
        changed["packages"][0]["expected"].pop()
        variants.append(changed)
        changed = copy.deepcopy(self.data)
        changed["packages"][0]["expected"].append(changed["packages"][0]["expected"][0])
        variants.append(changed)
        changed = copy.deepcopy(self.data)
        changed["packages"].append(changed["packages"][0])
        variants.append(changed)
        changed = copy.deepcopy(self.data)
        changed["additional"][0]["expected"] = [changed["packages"][0]["expected"][0]]
        variants.append(changed)
        for value in variants:
            with self.subTest(value=value), self.assertRaises(runner.FocalError):
                runner.validate_selection(value)
        with self.assertRaises(runner.FocalError):
            json.loads('{"version":1,"version":2}', object_pairs_hook=runner.unique_json)

    def test_invalid_durations_and_failed_compilation_fail(self):
        for value in ("0s", "-1s", "180", "1.5s", "1s\n", "180s;true"):
            with self.subTest(value=value), self.assertRaises(runner.FocalError):
                runner.duration_seconds(value)
        self.assertEqual(runner.duration_seconds("180s"), 180)
        self.assertEqual(runner.duration_seconds("3m"), 180)
        baseline, additional = runner.load_selection()
        with tempfile.TemporaryDirectory() as temporary, mock.patch.object(runner.subprocess, "run", return_value=subprocess.CompletedProcess([], 3)) as call:
            with self.assertRaisesRegex(runner.FocalError, "compilation failed"):
                runner.prepare("go", runner.ROOT, Path(temporary), baseline, additional, "180s")
            self.assertEqual(call.call_count, 1)
            self.assertEqual(call.call_args.kwargs["timeout"], 300)

    def test_two_passes_prepare_once_and_execute_every_test_again(self):
        baseline, _ = runner.load_selection()
        selected = [(g["package"], name, "baseline") for g in baseline for name in g["expected"]]
        binaries = {package: Path("unused.test") for package in runner.BASELINE_COUNTS}
        with mock.patch.object(runner, "prepare", return_value=(binaries, selected)) as prepare, \
             mock.patch.object(runner, "run_case", return_value={"subtests": 0, "elapsed": 0.1}) as execute, \
             mock.patch("sys.stdout", new_callable=io.StringIO):
            self.assertEqual(runner.main(["--passes", "2"]), 0)
        self.assertEqual(prepare.call_count, 1)
        self.assertEqual(execute.call_count, 250)
        first = [call.args[4] for call in execute.call_args_list[:125]]
        second = [call.args[4] for call in execute.call_args_list[125:]]
        self.assertEqual(first, second)


class EventTests(unittest.TestCase):
    def events(self):
        return [{"Package": "p", "Action": "start"},
                {"Package": "p", "Action": "run", "Test": "TestA"},
                {"Package": "p", "Action": "pass", "Test": "TestA"},
                {"Package": "p", "Action": "pass"}]

    def test_missing_terminal_duplicate_unexpected_and_nonzero_rejected(self):
        variants = [self.events()[:-1], self.events()[:1] + self.events()[2:],
                    self.events()[:3] + [self.events()[2]] + self.events()[3:],
                    self.events()[:2] + [{"Package": "p", "Action": "run", "Test": "TestA/child"}] + self.events()[2:],
                    self.events() + [{"Package": "p", "Action": "output", "Output": "late"}]]
        changed = self.events()
        changed[2] = {"Package": "p", "Action": "pass", "Test": "TestB"}
        variants.append(changed)
        changed = self.events()
        changed[2] = {"Package": "wrong", "Action": "pass", "Test": "TestA"}
        variants.append(changed)
        for events in variants:
            with self.subTest(events=events), self.assertRaises(runner.FocalError):
                result = runner.CaseEvidence("p", "TestA")
                for event in events:
                    result.consume(event)
                result.finish(0)
        result = runner.CaseEvidence("p", "TestA")
        for event in self.events():
            result.consume(event)
        with self.assertRaises(runner.FocalError):
            result.finish(7)


class CompiledGoProbeTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.go = shutil.which("go")
        if cls.go is None:
            raise RuntimeError("Go is required; runner validation must not silently skip")
        cls.temp = tempfile.TemporaryDirectory(prefix="scavium-6568.1-runner-probe-")
        cls.addClassCleanup(cls.temp.cleanup)
        cls.root = Path(cls.temp.name)
        cls.binary = cls.root / ("probe.exe" if os.name == "nt" else "probe.test")
        (cls.root / "fixture.txt").write_text("package working directory", encoding="utf-8")
        (cls.root / "probe_test.go").write_text('''package probe
import ("os"; "testing"; "time")
func TestProbeFastA(t *testing.T) { time.Sleep(600*time.Millisecond) }
func TestProbeFastB(t *testing.T) { time.Sleep(600*time.Millisecond) }
func TestProbeFail(t *testing.T) { t.Fatal("intentional failure") }
func TestProbePanic(t *testing.T) { panic("intentional panic") }
func TestProbeSkip(t *testing.T) { t.Skip("intentional skip") }
func TestProbeChildSkip(t *testing.T) { t.Run("child",func(t *testing.T) {t.Skip("child skip")}) }
func TestProbeTimeout(t *testing.T) { time.Sleep(5*time.Second) }
func TestProbeWorkingDirectory(t *testing.T) { if b,e:=os.ReadFile("fixture.txt"); e!=nil || string(b)!="package working directory" {t.Fatal("wrong package cwd",e)} }
func TestProbeChildren(t *testing.T) { for _,name:=range []string{"first","second"} {t.Run(name,func(t *testing.T){})} }
''', encoding="utf-8")
        env = dict(os.environ, GO111MODULE="off", GOWORK="off", GOPROXY="off", GOSUMDB="off")
        go_build.run_compilation([cls.go, "test", "-c", "-p", "2", "-buildvcs=false", "-o", str(cls.binary)],
                             cwd=cls.root, env=env, label="runner probe",
                             expected_output=cls.binary)

    def run_probe(self, name, timeout="1s"):
        output = io.StringIO()
        result = runner.run_case(self.go, self.binary, "probe", self.root, name, timeout, output)
        return result, output.getvalue()

    def test_cumulative_timeout_reproduced_and_independent_budgets_pass(self):
        grouped = subprocess.run([str(self.binary), "-test.run=^TestProbeFast", "-test.timeout=1s", "-test.v"],
                                 cwd=self.root, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                                 timeout=runner.duration_seconds("1s") + 15)
        self.assertNotEqual(grouped.returncode, 0)
        self.assertIn("test timed out after 1s", grouped.stdout)
        for name in ("TestProbeFastA", "TestProbeFastB"):
            result, output = self.run_probe(name)
            self.assertEqual(result["top_level"], 1)
            self.assertIn("--- PASS: " + name, output)

    def test_real_failure_panic_skip_subtest_skip_and_timeout_are_not_pass(self):
        for name in ("TestProbeFail", "TestProbePanic", "TestProbeSkip", "TestProbeChildSkip", "TestProbeTimeout"):
            with self.subTest(name=name), self.assertRaises(runner.FocalError):
                self.run_probe(name, "100ms" if name == "TestProbeTimeout" else "1s")

    def test_missing_selected_test_is_not_pass(self):
        with self.assertRaises(runner.FocalError):
            self.run_probe("TestProbeDoesNotExist")

    def test_real_cwd_subtests_and_second_execution(self):
        for _ in range(2):
            result, _ = self.run_probe("TestProbeWorkingDirectory")
            self.assertEqual(result["top_level"], 1)
        result, output = self.run_probe("TestProbeChildren")
        self.assertEqual(result["subtests"], 2)
        self.assertIn("TestProbeChildren/second", output)


if __name__ == "__main__":
    unittest.main()
