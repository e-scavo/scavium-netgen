#!/usr/bin/env python3
"""Run the complete Go suite once per package, with compiled inventory and JSON.

No test filtering, process-per-test isolation, retries, or result cache. Package
parallelism controls competing test binaries, not concurrency inside a test.
"""
import argparse
import json
import os
from pathlib import Path
import re
import shlex
import shutil
import signal
import subprocess
import sys
import tempfile
import time

ROOT = Path(__file__).resolve().parents[2]
TEST_NAME = re.compile(r"^(?:Test|Fuzz|Example)(?:[^a-z].*)?$")
FILTER_FLAGS = {"run", "skip", "short", "list", "count", "failfast", "shuffle"}


def read_events(path):
    events = []
    with Path(path).open(encoding="utf-8") as source:
        for number, line in enumerate(source, 1):
            if not line.strip():
                continue
            try:
                item = json.loads(line)
            except json.JSONDecodeError as error:
                raise ValueError(f"{path.name}:{number}: invalid JSON event") from error
            if not isinstance(item, dict) or not isinstance(item.get("Action"), str):
                raise ValueError(f"{path.name}:{number}: malformed Go event")
            events.append(item)
    return events


def inventory_from_events(events):
    inventory, terminal = {}, {}
    for event in events:
        package = event.get("Package")
        if not isinstance(package, str) or not package:
            continue
        inventory.setdefault(package, set())
        if "Test" not in event and event["Action"] in ("pass", "fail", "skip"):
            terminal[package] = event["Action"]
        if event["Action"] == "output":
            name = event.get("Output", "").strip()
            if TEST_NAME.fullmatch(name):
                if name in inventory[package]:
                    raise ValueError(f"duplicate listed test: {package}::{name}")
                inventory[package].add(name)
    if not inventory:
        raise ValueError("compiled test inventory is empty")
    for package in inventory:
        if terminal.get(package) not in ("pass", "skip"):
            raise ValueError(f"incomplete or failed inventory: {package}")
    return {package: sorted(tests) for package, tests in sorted(inventory.items())}


def assess_run(inventory, events, returncode, timed_out=False):
    terminal, top, skipped, failed, seen_run, completed, problems = {}, {}, [], [], set(), set(), []
    for event in events:
        package, name, action = event.get("Package"), event.get("Test"), event["Action"]
        if not package:
            continue
        if package not in inventory:
            problems.append(f"unexpected package: {package}")
            continue
        if name is None:
            if action in ("pass", "fail", "skip"):
                if package in terminal:
                    problems.append(f"repeated package completion: {package}")
                terminal[package] = {"action": action, "elapsed": event.get("Elapsed")}
            continue
        if not isinstance(name, str) or name.split("/", 1)[0] not in inventory[package]:
            problems.append(f"unlisted test: {package}::{name}")
            continue
        key = (package, name)
        if action == "run":
            if key in seen_run:
                problems.append(f"repeated test run: {package}::{name}")
            seen_run.add(key)
        if action in ("pass", "fail", "skip"):
            if key not in seen_run:
                problems.append(f"completion without run: {package}::{name}")
            if key in completed:
                problems.append(f"repeated completion: {package}::{name}")
            completed.add(key)
            if "/" not in name:
                if key in top:
                    problems.append(f"repeated test completion: {package}::{name}")
                top[key] = action
            if action == "fail":
                failed.append({"package": package, "test": name})
            if action == "skip":
                skipped.append({"package": package, "test": name})
    for package, name in sorted(seen_run - completed):
        problems.append(f"unfinished test/subtest: {package}::{name}")
    for package, names in inventory.items():
        result = terminal.get(package, {}).get("action")
        if result != "pass" and not (result == "skip" and not names):
            problems.append(f"package did not pass: {package} ({result})")
        for name in names:
            if (package, name) not in top:
                problems.append(f"missing test completion: {package}::{name}")
    if returncode != 0:
        problems.append(f"go test exit: {returncode}")
    if timed_out:
        problems.append("outer wall deadline reached; process group terminated")
    # A Go exit of zero can include omitted tests. Preserve that distinction.
    status = "FAIL" if problems or failed else ("INCOMPLETE" if skipped else "PASS")
    return {
        "status": status, "go_exit_code": returncode, "wall_timeout": timed_out,
        "expected_packages": len(inventory),
        "expected_top_level_tests": sum(map(len, inventory.values())),
        "completed_top_level_tests": len(top),
        "passed_top_level_tests": sum(value == "pass" for value in top.values()),
        "observed_test_runs_including_subtests": len(seen_run),
        "failed_tests_including_subtests": failed,
        "skipped_tests_including_subtests": skipped,
        "package_results": terminal, "problems": problems,
    }


def execute(command, repo, env, stdout_path, stderr_path, wall_seconds):
    started = time.monotonic()
    with stdout_path.open("w", encoding="utf-8") as stdout, stderr_path.open("w", encoding="utf-8") as stderr:
        process = subprocess.Popen(command, cwd=repo, env=env, stdout=stdout, stderr=stderr,
                                   start_new_session=(os.name == "posix"))
        expired = False
        try:
            process.wait(timeout=wall_seconds)
        except subprocess.TimeoutExpired:
            expired = True
            if os.name == "posix":
                try:
                    os.killpg(process.pid, signal.SIGTERM)
                except ProcessLookupError:
                    pass
                try:
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    pass
                # The leader can exit on SIGTERM while a child keeps running.
                # Complete the group cleanup even when wait() already returned.
                try:
                    os.killpg(process.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                process.wait()
            else:
                process.terminate()
                try:
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait()
        return process.returncode, expired, time.monotonic() - started


def diagnostic_tail(path, *, lines=24, characters=3500):
    """Retain the actual compiler or test error, not just its return code.

    Go's -json stream may contain compiler output in Output events, while
    subprocess diagnostics may be on stderr. Neither is silently discarded.
    """
    path = Path(path)
    if not path.is_file():
        return ""
    if path.suffix == ".jsonl":
        output = []
        try:
            for event in read_events(path):
                if event.get("Action") == "output" and event.get("Output"):
                    output.append(str(event["Output"]).rstrip())
            records = output
        except ValueError:
            # Even a partially written or malformed JSON stream must leave
            # a useful compiler-error excerpt in the operator's summary.
            records = path.read_text(encoding="utf-8", errors="replace").splitlines()
    else:
        records = path.read_text(encoding="utf-8", errors="replace").splitlines()
    return "\n".join(records[-lines:])[-characters:]


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, default=ROOT)
    parser.add_argument("--go", default=os.environ.get("GO_CMD", "go"))
    parser.add_argument("--timeout", default=os.environ.get("TEST_TIMEOUT", "1800s"),
                        help="budget for all tests in each package (default 1800s)")
    parser.add_argument("--package-parallelism", type=int,
                        default=os.environ.get("TEST_PACKAGE_PARALLELISM", "1"))
    parser.add_argument("--inventory-wall-seconds", type=int, default=600)
    parser.add_argument("--wall-seconds", type=int, default=10800)
    parser.add_argument("--output", type=Path)
    parser.add_argument("--race", action="store_true")
    args = parser.parse_args(argv)
    if not re.fullmatch(r"[1-9][0-9]*(?:s|m|h)", args.timeout):
        parser.error("--timeout must be a positive whole number of seconds, minutes, or hours")
    if args.package_parallelism < 1 or min(args.inventory_wall_seconds, args.wall_seconds) < 1:
        parser.error("parallelism and wall deadlines must be positive")
    go = shutil.which(args.go)
    if go is None:
        parser.error("Go executable not found")
    repo = args.repo.resolve()
    env = dict(os.environ, GOTOOLCHAIN=os.environ.get("GOTOOLCHAIN", "local"),
               PYTHONDONTWRITEBYTECODE="1")
    try:
        go_environment = json.loads(subprocess.run(
            [go, "env", "-json", "GOFLAGS", "GOENV"], cwd=repo, env=env,
            capture_output=True, text=True, timeout=30, check=True).stdout)
        if not isinstance(go_environment, dict) or any(
                not isinstance(go_environment.get(key), str) for key in ("GOFLAGS", "GOENV")):
            raise ValueError("go env did not report GOFLAGS and GOENV strings")
        effective_flags = go_environment["GOFLAGS"]
        flags = shlex.split(effective_flags)
    except (ValueError, OSError, subprocess.SubprocessError) as error:
        parser.error(f"cannot read effective Go environment: {error}")
    for value in flags:
        flag = value.lstrip("-").split("=", 1)[0].removeprefix("test.")
        if flag in FILTER_FLAGS:
            parser.error(f"GOFLAGS cannot restrict/repeat the full inventory: {value}")
    # Go also reads flags saved by `go env -w`. Pin the validated value for both
    # commands; an empty environment value would fall back to GOENV again, so a
    # nonempty whitespace value represents a validated empty flag list.
    env["GOFLAGS"] = effective_flags or " "
    if args.output is None:
        output = Path(tempfile.mkdtemp(prefix="scavium-go-integral-6569.7-"))
    else:
        output = args.output.resolve()
        output.mkdir(parents=True, exist_ok=False)
    base = [go, "test", "-json", "-count=1", f"-p={args.package_parallelism}"]
    if args.race:
        base.append("-race")
    listing = base + ["-list=.", "./..."]
    running = base + [f"-timeout={args.timeout}", "./..."]
    version = subprocess.run([go, "version"], cwd=repo, env=env, capture_output=True,
                             text=True, timeout=30, check=True).stdout.strip()
    metadata = {"cut": "6569.7", "go_version": version, "repo": str(repo),
                "inventory_command": listing, "run_command": running,
                "package_timeout": args.timeout, "package_parallelism": args.package_parallelism,
                "one_test_process_per_package": True, "race": args.race,
                "output_directory": str(output), "GOFLAGS": effective_flags,
                "GOENV": go_environment["GOENV"]}
    print(f"Inventory: {version}; output={output}", flush=True)
    summary = dict(metadata, status="FAIL")
    try:
        code, expired, seconds = execute(listing, repo, env, output / "inventory.jsonl",
                                        output / "inventory.stderr.log", args.inventory_wall_seconds)
        summary.update(inventory_exit_code=code, inventory_wall_seconds=seconds)
        if code or expired:
            summary["inventory_stderr_tail"] = diagnostic_tail(output / "inventory.stderr.log")
            summary["inventory_output_tail"] = diagnostic_tail(output / "inventory.jsonl")
            reason = "inventory wall deadline" if expired else f"compiled inventory exit {code}"
            raise ValueError(f"{reason}; see inventory.stderr.log / inventory.jsonl in {output}")
        inventory = inventory_from_events(read_events(output / "inventory.jsonl"))
        (output / "inventory.json").write_text(json.dumps(inventory, indent=2) + "\n")
        print(f"Running all {sum(map(len, inventory.values()))} top-level tests in "
              f"{len(inventory)} packages; {args.timeout} per package, -p={args.package_parallelism}",
              flush=True)
        code, expired, seconds = execute(running, repo, env, output / "test.jsonl",
                                        output / "test.stderr.log", args.wall_seconds)
        summary.update(assess_run(inventory, read_events(output / "test.jsonl"), code, expired))
        summary["suite_wall_seconds"] = seconds
        if summary["status"] != "PASS":
            summary["suite_stderr_tail"] = diagnostic_tail(output / "test.stderr.log")
            summary["suite_output_tail"] = diagnostic_tail(output / "test.jsonl")
    except (ValueError, OSError, subprocess.SubprocessError) as error:
        summary.update(status="FAIL", diagnostic=str(error))
    (output / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps({key: value for key, value in summary.items()
                      if key not in ("package_results", "problems")}, indent=2), flush=True)
    if summary.get("problems"):
        print(f"Recorded {len(summary['problems'])} problems in {output / 'summary.json'}")
    return 0 if summary["status"] == "PASS" else 1


if __name__ == "__main__":
    raise SystemExit(main())
