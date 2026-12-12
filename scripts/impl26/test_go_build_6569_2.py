"""Compilation budgets, owned processes and the actual runner/probe integration."""

import io
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import unittest
from unittest import mock

from . import go_build_6569_2 as build
from . import focused_go_runner_6569_1 as focal
from . import test_focused_go_runner_6568_1 as probe


class GoBuild65692(unittest.TestCase):
    def test_build_default_override_and_test_budget_are_separate(self):
        self.assertEqual(build.go_build_timeout({}), "600s")
        self.assertEqual(build.go_build_timeout({"GO_TEST_TIMEOUT": "1ms"}), "600s")
        self.assertEqual(build.go_build_timeout({"GO_BUILD_TIMEOUT": "7m", "GO_TEST_TIMEOUT": "1ms"}), "7m")
        with mock.patch.dict(os.environ, {"GO_BUILD_TIMEOUT": "9m"}):
            self.assertEqual(build.go_build_timeout(), "9m")

    def test_invalid_build_budgets_are_rejected(self):
        for value in ("", "0s", "-1s", "1.5s", "60", "600s\n", "600s;true", None):
            with self.subTest(value=value), self.assertRaises(build.GoBuildError):
                build.go_build_timeout({"GO_BUILD_TIMEOUT": value})
        with mock.patch.object(build.subprocess, "Popen") as launch:
            with self.assertRaises(build.GoBuildError):
                build.run_compilation([sys.executable, "-c", "pass"], cwd=build.ROOT, timeout="0s")
            launch.assert_not_called()

    def test_successful_compilation_checks_output_and_reports_budget(self):
        with tempfile.TemporaryDirectory() as temporary:
            target = Path(temporary) / "compiled.test"
            output = io.StringIO()
            result = build.run_compilation(
                [sys.executable, "-c", "from pathlib import Path; import sys; Path(sys.argv[1]).write_text('built')", str(target)],
                cwd=temporary, timeout="10s", label="fixture", expected_output=target, output=output)
            self.assertEqual(result.returncode, 0)
            self.assertEqual(target.read_text(), "built")
            self.assertIn("budget=10s", output.getvalue())
            self.assertIn("==> compiled fixture; elapsed=", output.getvalue())

    def test_nonzero_compilation_is_failure(self):
        output = io.StringIO()
        with self.assertRaisesRegex(build.GoBuildError, "exit=7"):
            build.run_compilation([sys.executable, "-c", "raise SystemExit(7)"],
                                  cwd=build.ROOT, timeout="10s", label="negative", output=output)
        self.assertIn("FAIL compile negative", output.getvalue())
        self.assertNotIn("==> compiled", output.getvalue())

    def test_zero_exit_without_expected_executable_is_failure(self):
        with tempfile.TemporaryDirectory() as temporary:
            with self.assertRaisesRegex(build.GoBuildError, "produced no executable"):
                build.run_compilation([sys.executable, "-c", "pass"], cwd=temporary,
                                      timeout="10s", expected_output=Path(temporary)/"absent.test",
                                      output=io.StringIO())

    def test_timeout_stops_parent_and_compiler_child_without_late_artifact(self):
        if os.name != "posix":
            self.skipTest("process-group assertions require the supported POSIX backend host")
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            child_code = "import os,time; from pathlib import Path; Path('child.pid').write_text(str(os.getpid())); time.sleep(20); Path('late.test').write_text('unexpected')"
            parent_code = "import os,subprocess,sys,time; from pathlib import Path; Path('parent.pid').write_text(str(os.getpid())); subprocess.Popen([sys.executable,'-c',sys.argv[1]]); time.sleep(30)"
            output = io.StringIO()
            with self.assertRaisesRegex(build.GoBuildError, "compilation timeout.*budget=5s"):
                build.run_compilation([sys.executable, "-c", parent_code, child_code], cwd=root,
                                      timeout="5s", label="slow fixture", output=output)
            self.assertTrue((root/"parent.pid").is_file())
            self.assertTrue((root/"child.pid").is_file())
            parent = int((root/"parent.pid").read_text())
            child = int((root/"child.pid").read_text())
            with self.assertRaises(ProcessLookupError):
                os.kill(parent, 0)
            # Orphaned killed children may await their system reaper. They must
            # already be absent or a zombie, never a live compiler.
            deadline = time.monotonic() + 2
            while time.monotonic() < deadline:
                state = Path(f"/proc/{child}/stat")
                if not state.exists() or state.read_text().split(") ", 1)[1].startswith("Z"):
                    break
                time.sleep(0.01)
            else:
                self.fail("compiler child survived compilation timeout")
            self.assertFalse((root/"late.test").exists())
            self.assertIn("compilation stage; no test execution in this command", output.getvalue())

    def test_interruption_stops_and_reaps_process(self):
        original_wait = subprocess.Popen.wait
        seen = []

        def interrupt_once(process, *args, **kwargs):
            if not seen:
                seen.append(process)
                raise KeyboardInterrupt()
            return original_wait(process, *args, **kwargs)

        with mock.patch.object(subprocess.Popen, "wait", new=interrupt_once):
            with self.assertRaises(KeyboardInterrupt):
                build.run_compilation([sys.executable, "-c", "import time; time.sleep(30)"],
                                      cwd=build.ROOT, timeout="10s", output=io.StringIO())
        self.assertEqual(len(seen), 1)
        self.assertIsNotNone(seen[0].returncode)

    def test_compiler_child_is_stopped_when_parent_has_already_exited(self):
        if os.name != "posix":
            self.skipTest("process-group assertions require the supported POSIX backend host")
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            child_code = "import os,time; from pathlib import Path; Path('child.pid').write_text(str(os.getpid())); time.sleep(20); Path('late.test').write_text('unexpected')"
            parent_code = "import subprocess,sys,time; from pathlib import Path; subprocess.Popen([sys.executable,'-c',sys.argv[1]]);\nwhile not Path('child.pid').exists(): time.sleep(.005)\nraise SystemExit(7)"
            with self.assertRaisesRegex(build.GoBuildError, "exit=7"):
                build.run_compilation([sys.executable, "-c", parent_code, child_code], cwd=root,
                                      timeout="10s", output=io.StringIO())
            child = int((root/"child.pid").read_text())
            deadline = time.monotonic() + 2
            while time.monotonic() < deadline:
                state = Path(f"/proc/{child}/stat")
                if not state.exists() or state.read_text().split(") ", 1)[1].startswith("Z"):
                    break
                time.sleep(0.01)
            else:
                self.fail("compiler child survived its exited parent")
            self.assertFalse((root/"late.test").exists())

    def test_progress_uses_separate_build_budget(self):
        output = io.StringIO()
        with mock.patch.object(build, "PROGRESS_SECONDS", 0.02):
            build.run_compilation([sys.executable, "-c", "import time; time.sleep(.12)"],
                                  cwd=build.ROOT, timeout="10s", label="progress fixture", output=output)
        self.assertIn("still compiling progress fixture", output.getvalue())
        self.assertIn("budget=10s", output.getvalue())

    def test_probe_direct_setup_inherits_build_setting_and_isolated_environment(self):
        class Fixture(probe.CompiledGoProbeTests):
            pass

        try:
            with mock.patch.dict(os.environ, {"GO_BUILD_TIMEOUT": "7m", "GO_TEST_TIMEOUT": "1ms"}), \
                 mock.patch.object(probe.shutil, "which", return_value="/synthetic/go"), \
                 mock.patch.object(build, "run_compilation") as compile_probe:
                Fixture.setUpClass()
            compile_probe.assert_called_once()
            command = compile_probe.call_args.args[0]
            options = compile_probe.call_args.kwargs
            self.assertEqual(command[:5], ["/synthetic/go", "test", "-c", "-p", "2"])
            self.assertEqual(options["label"], "runner probe")
            self.assertEqual(options["expected_output"], Fixture.binary)
            self.assertEqual(build.go_build_timeout(options["env"]), "7m")
            for name in ("GO111MODULE", "GOWORK", "GOPROXY", "GOSUMDB"):
                self.assertEqual(options["env"][name], "off")
        finally:
            Fixture.doClassCleanups()

    def test_focal_prepare_uses_build_budget_for_all_three_binaries(self):
        groups, additional = focal.selection()
        discoveries = [subprocess.CompletedProcess([], 0, stdout="\n".join(g["expected"])+"\n")
                       for g in groups+additional]

        def compile_fixture(command, **kwargs):
            Path(command[command.index("-o")+1]).write_text("synthetic compiled binary")

        with tempfile.TemporaryDirectory() as temporary, \
             mock.patch.object(build, "run_compilation", side_effect=compile_fixture) as compile_go, \
             mock.patch.object(focal.subprocess, "run", side_effect=discoveries), \
             mock.patch("sys.stdout", new_callable=io.StringIO):
            binaries, selected = focal.prepare("go", Path(temporary), groups, additional, "7m", "180s")
        self.assertEqual(len(binaries), 3)
        self.assertEqual(len(selected), 75)
        self.assertEqual(compile_go.call_count, 3)
        for call in compile_go.call_args_list:
            self.assertEqual(call.kwargs["timeout"], "7m")

    def test_failed_focal_compilation_prevents_discovery(self):
        groups, additional = focal.selection()
        with tempfile.TemporaryDirectory() as temporary, \
             mock.patch.object(build, "run_compilation", side_effect=build.GoBuildError("failed compile")) as compile_go, \
             mock.patch.object(focal.subprocess, "run") as discover, \
             mock.patch("sys.stdout", new_callable=io.StringIO):
            with self.assertRaises(build.GoBuildError):
                focal.prepare("go", Path(temporary), groups, additional, "7m", "180s")
        compile_go.assert_called_once()
        discover.assert_not_called()

    def test_cli_builds_each_target_with_an_independent_budget(self):
        with mock.patch.object(build.shutil, "which", return_value="/synthetic/go"), \
             mock.patch.object(build, "run_compilation") as compile_go:
            self.assertEqual(build.main(["--timeout", "7m", "--target", "./cmd/one", "--target", "./cmd/two"]), 0)
        self.assertEqual(compile_go.call_count, 2)
        for call, target in zip(compile_go.call_args_list, ("./cmd/one", "./cmd/two")):
            self.assertEqual(call.kwargs["timeout"], "7m")
            self.assertEqual(call.args[0], ["/synthetic/go", "build", "-p", "2", "-buildvcs=false", "-o", os.devnull, target])

    def test_cli_invalid_timeout_and_compiler_failure_are_not_success(self):
        with mock.patch.object(build.shutil, "which", return_value="/synthetic/go"), \
             mock.patch.object(build, "run_compilation") as compile_go, \
             mock.patch("sys.stderr", new_callable=io.StringIO):
            self.assertEqual(build.main(["--timeout", "0s", "--target", "./cmd/one"]), 1)
            compile_go.assert_not_called()
            compile_go.side_effect = build.GoBuildError("compiler failed")
            self.assertEqual(build.main(["--target", "./cmd/one"]), 1)


if __name__ == "__main__":
    unittest.main()
