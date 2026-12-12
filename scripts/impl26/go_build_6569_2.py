#!/usr/bin/env python3
"""Bound local Go compilations separately from the tests they produce."""

import argparse
import os
from pathlib import Path
import shutil
import signal
import subprocess
import sys
import time

if __package__:
    from . import focused_go_runner_6568_1 as engine
else:
    import focused_go_runner_6568_1 as engine


ROOT = Path(__file__).resolve().parents[2]
DEFAULT_BUILD_TIMEOUT = "600s"
PROGRESS_SECONDS = 15.0


class GoBuildError(engine.FocalError):
    """Compilation did not complete successfully within its own budget."""


def go_build_timeout(environ=None):
    """Use the build setting even when invoked directly through unittest."""
    source = os.environ if environ is None else environ
    value = source.get("GO_BUILD_TIMEOUT", DEFAULT_BUILD_TIMEOUT)
    try:
        engine.duration_seconds(value)
    except (engine.FocalError, TypeError) as exc:
        raise GoBuildError("invalid GO_BUILD_TIMEOUT: expected a positive duration such as 600s") from exc
    return value


def _stop_and_reap(process):
    # A compiler child can remain alive after the Go parent exits. Kill the
    # owned process group even when poll() already reports a parent exit.
    try:
        if os.name == "posix":
            os.killpg(process.pid, signal.SIGKILL)
        elif process.poll() is None:
            process.kill()
    except ProcessLookupError:
        pass
    process.wait()


def run_compilation(command, *, cwd, timeout=None, env=None, label="Go compilation",
                 expected_output=None, output=None):
    """Run one compilation with inherited output and an owned process group.

    The wall-clock deadline is per invocation. Go test execution limits are
    deliberately not consulted. No stdout/stderr pipes can block a compiler.
    """
    stream = sys.stdout if output is None else output
    budget = go_build_timeout(env) if timeout is None else timeout
    try:
        seconds = engine.duration_seconds(budget)
    except (engine.FocalError, TypeError) as exc:
        raise GoBuildError("invalid compilation timeout: expected a positive duration") from exc
    if not isinstance(command, (list, tuple)) or not command or not all(
            isinstance(arg, str) and arg and "\0" not in arg for arg in command):
        raise GoBuildError("compilation command must be a nonempty argument list")
    print(f"==> compile {label}; executable={command[0]}; budget={budget}", file=stream, flush=True)
    began = time.monotonic()
    next_progress = began + PROGRESS_SECONDS
    process = subprocess.Popen(command, cwd=cwd, env=env,
                               start_new_session=(os.name == "posix"))
    try:
        while True:
            now = time.monotonic()
            remaining = seconds - (now - began)
            if remaining <= 0:
                raise GoBuildError(
                    f"compilation timeout: {label}; budget={budget}; "
                    f"elapsed={now - began:.3f}s (compilation stage; no test execution in this command)")
            wait_for = min(remaining, max(0.001, next_progress - now))
            try:
                code = process.wait(timeout=wait_for)
                break
            except subprocess.TimeoutExpired:
                now = time.monotonic()
                if now >= next_progress and now - began < seconds:
                    print(f"==> still compiling {label}; elapsed={now - began:.1f}s; budget={budget}",
                          file=stream, flush=True)
                    next_progress = now + PROGRESS_SECONDS
        elapsed = time.monotonic() - began
        if code != 0:
            raise GoBuildError(f"compilation failed: {label}; exit={code}; elapsed={elapsed:.3f}s")
        if expected_output is not None and not Path(expected_output).is_file():
            raise GoBuildError(f"compilation produced no executable: {label}; expected={expected_output}")
        print(f"==> compiled {label}; elapsed={elapsed:.3f}s; budget={budget}", file=stream, flush=True)
        return subprocess.CompletedProcess(command, code)
    except BaseException as exc:
        print(f"FAIL compile {label}: {type(exc).__name__}: {exc}", file=stream, flush=True)
        raise
    finally:
        _stop_and_reap(process)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--build-timeout", "--timeout", dest="timeout")
    parser.add_argument("--go", default="go")
    parser.add_argument("--target", dest="targets", action="append", required=True,
                        help="local Go package; repeat for separate compilations")
    args = parser.parse_args(argv)
    try:
        timeout = go_build_timeout() if args.timeout is None else args.timeout
        engine.duration_seconds(timeout)
        go = shutil.which(args.go)
        if go is None:
            raise GoBuildError("Go compiler executable not found")
        for target in args.targets:
            if not target.startswith("./") or "\n" in target:
                raise GoBuildError("build targets must be local package paths beginning with ./")
            run_compilation([go, "build", "-p", "2", "-buildvcs=false", "-o", os.devnull, target],
                         cwd=ROOT, timeout=timeout, label=target)
        return 0
    except (engine.FocalError, OSError, ValueError, subprocess.SubprocessError) as exc:
        print("FAIL Go build: " + str(exc), file=sys.stderr, flush=True)
        return 1
    except KeyboardInterrupt:
        print("FAIL Go build: interrupted", file=sys.stderr, flush=True)
        return 130


if __name__ == "__main__":
    sys.exit(main())
