import contextlib
import io
import json
import os
from pathlib import Path
import select
import signal
import sys
import tempfile
import textwrap
import unittest
from unittest import mock

from scripts.impl26 import run_go_integral_6569_6 as runner
from scripts.impl26.run_go_integral_6569_6 import assess_run, inventory_from_events


def event(action, package="p", test=None, **extra):
    item = {"Action": action, "Package": package, **extra}
    if test is not None:
        item["Test"] = test
    return item


class Integral65696(unittest.TestCase):
    def complete(self):
        return [event("run", test="TestOne"), event("run", test="TestOne/child"),
                event("pass", test="TestOne/child"), event("pass", test="TestOne"),
                event("pass"), event("skip", package="no_tests")]

    def assess(self, events=None, code=0, expired=False):
        return assess_run({"p": ["TestOne"], "no_tests": []},
                          self.complete() if events is None else events, code, expired)

    def test_inventory_uses_compiled_names_and_no_test_packages(self):
        inventory = inventory_from_events([
            event("start"), event("output", Output="TestOne\n"),
            event("output", Output="BenchmarkNotRun\n"), event("pass"),
            event("skip", package="no_tests")])
        self.assertEqual({"p": ["TestOne"], "no_tests": []}, inventory)

    def test_duplicate_or_incomplete_inventory_fails(self):
        with self.assertRaises(ValueError):
            inventory_from_events([event("output", Output="TestOne\n")])
        with self.assertRaises(ValueError):
            inventory_from_events([event("output", Output="TestOne\n")] * 2 + [event("pass")])

    def test_full_parent_and_subtest_completions_pass(self):
        result = self.assess()
        self.assertEqual("PASS", result["status"])
        self.assertEqual(1, result["completed_top_level_tests"])
        self.assertEqual(2, result["observed_test_runs_including_subtests"])

    def test_go_success_cannot_hide_missing_test_or_package(self):
        for omit in ("TestOne", "p"):
            with self.subTest(omit=omit):
                events = [e for e in self.complete() if not
                          (e["Action"] == "pass" and
                           (e.get("Test") == omit or (omit == "p" and "Test" not in e)))]
                self.assertEqual("FAIL", self.assess(events)["status"])

    def test_subtest_skip_is_explicitly_incomplete_even_with_go_zero(self):
        events = self.complete()
        events[2] = event("skip", test="TestOne/child")
        result = self.assess(events)
        self.assertEqual("INCOMPLETE", result["status"])
        self.assertEqual([{"package": "p", "test": "TestOne/child"}],
                         result["skipped_tests_including_subtests"])

    def test_failure_exit_and_outer_timeout_each_fail(self):
        self.assertEqual("FAIL", self.assess(code=1)["status"])
        self.assertEqual("FAIL", self.assess(expired=True)["status"])
        events = self.complete()
        events[2] = event("fail", test="TestOne/child")
        self.assertEqual("FAIL", self.assess(events)["status"])

    def test_unknown_duplicate_and_completion_without_run_fail(self):
        variants = [self.complete() + [event("run", test="TestUnknown")],
                    self.complete() + [event("pass")],
                    self.complete() + [event("run", test="TestOne")],
                    self.complete() + [event("pass", test="TestOne/child")],
                    self.complete()[:2] + self.complete()[3:],
                    self.complete()[1:]]
        for events in variants:
            with self.subTest(events=events):
                self.assertEqual("FAIL", self.assess(events)["status"])


@unittest.skipUnless(os.name == "posix", "executable fixture uses a POSIX shebang")
class IntegralEnvironment65696(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory(prefix="go-integral-env-")
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.goenv = self.root / "goenv"
        self.calls = self.root / "calls.jsonl"
        self.go = self.root / "fake-go"
        # Model Go's environment/config precedence without compiling or running
        # the project suite. Every test command remains observable in the log.
        self.go.write_text(f"#!{sys.executable}\n" + textwrap.dedent(r'''
            import json
            import os
            from pathlib import Path
            import sys

            args = sys.argv[1:]
            config = Path(os.environ["GOENV"])
            saved = dict(line.split("=", 1) for line in config.read_text().splitlines() if "=" in line)
            flags = os.environ.get("GOFLAGS") or saved.get("GOFLAGS", "")
            with open(os.environ["SCAVIUM_TEST_FAKE_GO_LOG"], "a") as output:
                output.write(json.dumps({"args": args, "flags": flags}) + "\n")
            if args == ["env", "-json", "GOFLAGS", "GOENV"]:
                print(json.dumps({"GOFLAGS": flags, "GOENV": str(config)}))
            elif args == ["version"]:
                print("go version go1.23.2 fixture/fixture")
                rewrite = os.environ.get("SCAVIUM_TEST_REWRITE_GOENV")
                if rewrite:
                    config.write_text("GOFLAGS=" + rewrite + "\n")
            elif args and args[0] == "test":
                def emit(action, test=None, **extra):
                    value = {"Action": action, "Package": "p", **extra}
                    if test is not None:
                        value["Test"] = test
                    print(json.dumps(value))
                emit("start")
                if "-list=." in args:
                    emit("output", Output="TestOne\n")
                else:
                    emit("run", "TestOne")
                    emit("run", "TestOne/child")
                    emit("pass", "TestOne/child")
                    emit("pass", "TestOne")
                emit("pass")
            else:
                raise SystemExit(90)
        '''))
        self.go.chmod(0o755)

    def environment(self):
        env = dict(os.environ, GOENV=str(self.goenv), SCAVIUM_TEST_FAKE_GO_LOG=str(self.calls))
        env.pop("GOFLAGS", None)
        return env

    def test_persisted_filters_rejected_before_inventory_even_with_empty_environment(self):
        for flag in ("-run=./not_selected", "-test.skip=child", "--short=true"):
            for ambient in (None, ""):
                with self.subTest(flag=flag, ambient=ambient):
                    self.goenv.write_text("GOFLAGS=" + flag + "\n")
                    self.calls.unlink(missing_ok=True)
                    env = self.environment()
                    if ambient is not None:
                        env["GOFLAGS"] = ambient
                    diagnostic = io.StringIO()
                    with mock.patch.dict(os.environ, env, clear=True), contextlib.redirect_stderr(diagnostic):
                        with self.assertRaises(SystemExit) as caught:
                            runner.main(["--repo", str(self.root), "--go", str(self.go)])
                    self.assertEqual(2, caught.exception.code)
                    self.assertIn("GOFLAGS cannot restrict/repeat", diagnostic.getvalue())
                    calls = [json.loads(line) for line in self.calls.read_text().splitlines()]
                    self.assertEqual([["env", "-json", "GOFLAGS", "GOENV"]], [call["args"] for call in calls])

    def test_validated_flags_are_pinned_and_recorded_for_both_package_commands(self):
        for number, flags in enumerate(("", "-vet=off")):
            with self.subTest(flags=flags):
                self.goenv.write_text("GOFLAGS=" + flags + "\n")
                self.calls.unlink(missing_ok=True)
                output = self.root / f"output-{number}"
                env = self.environment()
                # A subsequent config change must not alter test selection
                # after the runner has validated the effective Go flags.
                env["SCAVIUM_TEST_REWRITE_GOENV"] = "-run=./not_selected"
                with mock.patch.dict(os.environ, env, clear=True), contextlib.redirect_stdout(io.StringIO()):
                    code = runner.main(["--repo", str(self.root), "--go", str(self.go), "--output", str(output)])
                self.assertEqual(0, code)
                summary = json.loads((output / "summary.json").read_text())
                self.assertEqual("PASS", summary["status"])
                self.assertEqual(flags, summary["GOFLAGS"])
                self.assertEqual(str(self.goenv), summary["GOENV"])
                calls = [json.loads(line) for line in self.calls.read_text().splitlines()]
                commands = [call for call in calls if call["args"][0] == "test"]
                self.assertEqual(2, len(commands))
                self.assertIn("-list=.", commands[0]["args"])
                self.assertNotIn("-list=.", commands[1]["args"])
                for command in commands:
                    self.assertEqual(flags or " ", command["flags"])
                    self.assertIn("-count=1", command["args"])
                    self.assertEqual("./...", command["args"][-1])


@unittest.skipUnless(os.name == "posix" and hasattr(os, "fork"), "requires POSIX process groups")
class IntegralDeadline65696(unittest.TestCase):
    def test_deadline_kills_descendant_after_leader_exits_on_term(self):
        with tempfile.TemporaryDirectory(prefix="go-integral-deadline-") as temporary:
            root = Path(temporary)
            stdout = root / "stdout"
            script = textwrap.dedent('''
                import os
                import signal
                import sys

                print(os.getpid(), flush=True)
                if os.fork() == 0:
                    signal.signal(signal.SIGTERM, signal.SIG_IGN)
                    connection = open(sys.argv[1], "wb", buffering=0)
                    connection.write(b"ready")
                while True:
                    signal.pause()
            ''')
            pipe = root / "child.pipe"
            os.mkfifo(pipe)
            reader = os.open(pipe, os.O_RDONLY | os.O_NONBLOCK)
            try:
                code, expired, _ = runner.execute(
                    [sys.executable, "-c", script, str(pipe)],
                    root, dict(os.environ), stdout, root / "stderr", 1)
                self.assertTrue(expired)
                self.assertNotEqual(0, code)
                chunks = []
                while True:
                    ready, _, _ = select.select([reader], [], [], 1)
                    self.assertTrue(ready, "descendant survived and kept the pipe open")
                    chunk = os.read(reader, 32)
                    if not chunk:
                        break
                    chunks.append(chunk)
                # EOF proves the resistant child no longer holds the open
                # pipe, including when it awaits reaping as a zombie.
                self.assertEqual(b"ready", b"".join(chunks))
            finally:
                if stdout.exists() and stdout.read_text().strip():
                    try:
                        os.killpg(int(stdout.read_text().splitlines()[0]), signal.SIGKILL)
                    except ProcessLookupError:
                        pass
                os.close(reader)

    def test_deadline_tolerates_group_disappearing_after_term(self):
        with tempfile.TemporaryDirectory(prefix="go-integral-single-") as temporary:
            root = Path(temporary)
            code, expired, _ = runner.execute(
                [sys.executable, "-c", "import signal; signal.pause()"],
                root, dict(os.environ), root / "stdout", root / "stderr", 0.1)
            self.assertTrue(expired)
            self.assertNotEqual(0, code)


if __name__ == "__main__":
    unittest.main()
