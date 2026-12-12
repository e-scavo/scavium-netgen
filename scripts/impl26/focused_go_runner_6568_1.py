#!/usr/bin/env python3
"""Run the sealed 6568 focal coverage with an independent budget per test.

Compilation can be cached; test results cannot. Each top-level test and all of
its subtests run in a new process in their package directory. The inventory is
checked against the compiled binary before any acceptance test is executed.
Only local synthetic tests are selected; this runner has no deployment action.
"""

import argparse
from collections import Counter
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import threading
import time

ROOT = Path(__file__).resolve().parents[2]
SELECTION = Path(__file__).with_name("focused_go_selection_6568_1.json")
BASELINE_COUNTS = {
    "./cmd/scavium-faucet/internal/store/sqlite": 55,
    "./cmd/scavium-faucet/internal/faucet": 11,
    "./cmd/scavium-faucet/internal/httpapi": 34,
    "./cmd/scavium-faucet/internal/chain": 3,
    "./cmd/scavium-faucet/internal/funding": 7,
    "./cmd/scavium-faucet/internal/canonicalrpc": 3,
    "./cmd/scavium-faucet/maintenance/accounting-reconcile": 3,
    "./cmd/scavium-faucet/internal/worker": 4,
    "./cmd/scavium-faucet/internal/app": 5,
}
TEST_NAME = re.compile(r"Test[A-Za-z0-9_]+\Z")
TIMEOUT = re.compile(r"([1-9][0-9]*)(ms|s|m|h)\Z")


class FocalError(RuntimeError):
    """The evidence is insufficient to report a successful focal run."""


def require(condition, message):
    if not condition:
        raise FocalError(message)


def duration_seconds(value):
    match = TIMEOUT.fullmatch(value)
    require(match is not None, "timeout must be a positive duration such as 180s")
    return int(match[1]) * {"ms": 0.001, "s": 1, "m": 60, "h": 3600}[match[2]]


def unique_json(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "duplicate JSON key: " + key)
        result[key] = value
    return result


def validate_selection(data):
    require(isinstance(data, dict), "selection must be an object")
    require(data.get("version") == "6568.1", "wrong selection version")
    require(data.get("baseline_cut") == "6568", "wrong baseline cut")
    require(type(data.get("baseline_total")) is int and data["baseline_total"] == 125,
            "baseline must contain all 125 original top-level tests")
    packages, additional = data.get("packages"), data.get("additional")
    require(isinstance(packages, list) and isinstance(additional, list), "missing selections")
    counts, all_names = {}, set()
    for group_index, groups in enumerate((packages, additional)):
        for item in groups:
            require(isinstance(item, dict), "selection entry must be an object")
            package, pattern, names = item.get("package"), item.get("pattern"), item.get("expected")
            require(package in BASELINE_COUNTS, "unexpected package in focal selection")
            require(isinstance(pattern, str) and pattern and "\n" not in pattern,
                    "missing or malformed focal pattern")
            require(isinstance(names, list) and names, "empty expected test inventory")
            require(all(isinstance(n, str) and TEST_NAME.fullmatch(n) for n in names),
                    "invalid top-level test name")
            require(len(names) == len(set(names)), "duplicate test name in inventory")
            require(names == sorted(names), "test inventory must be sorted")
            for name in names:
                require((package, name) not in all_names, "overlapping test inventories")
                all_names.add((package, name))
            if group_index == 0:
                require(package not in counts, "duplicate baseline package")
                counts[package] = len(names)
    require(counts == BASELINE_COUNTS, "baseline package coverage differs from sealed 6568")
    return packages, additional


def load_selection(path=SELECTION):
    with Path(path).open(encoding="utf-8") as source:
        data = json.load(source, object_pairs_hook=unique_json)
    return validate_selection(data)


def validate_discovered(output, expected, package):
    names = output.splitlines()
    require(names and all(TEST_NAME.fullmatch(n) for n in names),
            f"empty or malformed compiled test inventory: {package}")
    require(len(names) == len(set(names)), f"duplicate discovered test: {package}")
    require(set(names) == set(expected),
            f"compiled selection mismatch in {package}: "
            f"missing={sorted(set(expected) - set(names))}; "
            f"unexpected={sorted(set(names) - set(expected))}")
    return sorted(names)


class CaseEvidence:
    """Accept only complete, consistent test2json evidence for one exact test."""

    def __init__(self, package, name):
        self.package = package
        self.name = name
        self.started = False
        self.runs = set()
        self.completed = set()
        self.package_terminal = None
        self.errors = []

    def consume(self, event):
        require(isinstance(event, dict), "test event must be an object")
        require(event.get("Package") == self.package, "test event package differs")
        action, name = event.get("Action"), event.get("Test")
        require(action in {"start", "run", "pause", "cont", "pass", "fail", "skip", "output"},
                "unrecognized test event action")
        require(name is None or (isinstance(name, str) and
                (name == self.name or name.startswith(self.name + "/"))),
                "unexpected test outside exact top-level selection")
        if action == "start":
            require(not self.started and name is None, "duplicate or malformed package start")
            self.started = True
            return
        require(self.started, "test event precedes package start")
        require(self.package_terminal is None, "test event follows package completion")
        if action == "output":
            require(isinstance(event.get("Output"), str), "missing test output")
            return
        if action == "run":
            require(name is not None and name not in self.runs, "duplicate or missing test start")
            self.runs.add(name)
            return
        if action in {"pause", "cont"}:
            require(name in self.runs and name not in self.completed, "invalid test scheduling event")
            return
        if action in {"fail", "skip"}:
            self.errors.append(f"{action}: {name or self.package}")
        if name is None:
            self.package_terminal = action
        else:
            require(name in self.runs and name not in self.completed,
                    "duplicate terminal event or test did not start")
            self.completed.add(name)

    def finish(self, returncode):
        require(returncode == 0, f"test process exited {returncode}: {self.name}")
        require(not self.errors, "; ".join(self.errors))
        require(self.package_terminal == "pass", "missing successful package completion")
        require(self.name in self.runs, "expected top-level test did not run")
        require(self.runs == self.completed, "missing terminal test or subtest event")
        return {"top_level": 1, "subtests": len(self.completed) - 1}


def stop_process(process):
    if process.poll() is not None:
        return
    try:
        if os.name == "posix":
            os.killpg(process.pid, signal.SIGKILL)
        else:
            process.kill()
    except ProcessLookupError:
        pass


def run_case(go, binary, package, package_dir, name, timeout, output=sys.stdout):
    seconds = duration_seconds(timeout)
    require(TEST_NAME.fullmatch(name) is not None, "invalid exact test name")
    command = [go, "tool", "test2json", "-p", package, "-t", str(binary),
               "-test.v=test2json", "-test.count=1", "-test.timeout=" + timeout,
               "-test.run=^" + name + "$"]
    evidence = CaseEvidence(package, name)
    began = time.monotonic()
    expired = threading.Event()
    process = subprocess.Popen(command, cwd=package_dir, stdout=subprocess.PIPE,
                               stderr=subprocess.STDOUT, text=True, encoding="utf-8",
                               errors="strict", start_new_session=(os.name == "posix"))

    def expire():
        expired.set()
        stop_process(process)

    # The Go timeout supplies the useful goroutine dump. This second deadline
    # also catches pre-test initialization or a broken child process/converter.
    timer = threading.Timer(seconds + 15, expire)
    timer.daemon = True
    timer.start()
    try:
        for line in process.stdout:
            try:
                event = json.loads(line, object_pairs_hook=unique_json)
            except (ValueError, FocalError) as exc:
                raise FocalError(f"invalid test2json stream for {name}: {exc}") from exc
            evidence.consume(event)
            if event["Action"] == "output":
                output.write(event["Output"])
                output.flush()
        returncode = process.wait()
        require(not expired.is_set(), f"outer watchdog expired for {name}")
        result = evidence.finish(returncode)
        result["elapsed"] = round(time.monotonic() - began, 3)
        return result
    finally:
        timer.cancel()
        stop_process(process)
        process.wait()
        process.stdout.close()


def prepare(go, root, build_dir, baseline, additional, timeout, build_timeout="300s"):
    binaries = {}
    groups = baseline + additional
    for index, package in enumerate(BASELINE_COUNTS, 1):
        binary = build_dir / ("focal-" + str(index) + (".exe" if os.name == "nt" else ".test"))
        print(f"==> compile {index}/9: {package}", flush=True)
        result = subprocess.run([go, "test", "-c", "-p", "1", "-buildvcs=false", "-o", str(binary), package],
                                cwd=root, timeout=duration_seconds(build_timeout))
        require(result.returncode == 0, f"test compilation failed: {package}")
        require(binary.is_file(), f"test compiler did not create binary: {package}")
        binaries[package] = binary
    selected = []
    for group_index, group in enumerate(groups):
        package = group["package"]
        directory = root / package[2:]
        result = subprocess.run([str(binaries[package]), "-test.list=" + group["pattern"]],
                                cwd=directory, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, timeout=duration_seconds(timeout) + 15)
        require(result.returncode == 0, f"compiled test discovery failed: {package}")
        discovered = validate_discovered(result.stdout, group["expected"], package)
        kind = "baseline" if group_index < len(baseline) else "additional"
        print(f"==> inventory {kind}: {package}: {len(discovered)} exact tests", flush=True)
        selected.extend((package, name, kind) for name in discovered)
    require(sum(kind == "baseline" for _, _, kind in selected) == 125,
            "original 6568 coverage is incomplete")
    return binaries, selected


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--passes", type=int, choices=(1, 2), default=2)
    parser.add_argument("--timeout", default="180s", help="budget per top-level test including its subtests")
    parser.add_argument("--build-timeout", default="300s", help="separate limit per test-binary compilation")
    parser.add_argument("--go", default="go", help="Go executable, not a shell command")
    args = parser.parse_args(argv)
    try:
        duration_seconds(args.timeout)
        duration_seconds(args.build_timeout)
        go = shutil.which(args.go)
        require(go is not None, "Go compiler executable not found")
        baseline, additional = load_selection()
        totals = Counter()
        with tempfile.TemporaryDirectory(prefix="scavium-6568.1-focal-") as temporary:
            binaries, selected = prepare(go, ROOT, Path(temporary), baseline, additional, args.timeout, args.build_timeout)
            for pass_number in range(1, args.passes + 1):
                passed = Counter()
                for index, (package, name, kind) in enumerate(selected, 1):
                    print(f"==> pass {pass_number}/{args.passes} test {index}/{len(selected)} "
                          f"[{kind}] {package}::{name}; budget={args.timeout}", flush=True)
                    result = run_case(go, binaries[package], package, ROOT / package[2:], name, args.timeout)
                    passed[kind] += 1
                    passed["subtests"] += result["subtests"]
                    print(f"==> completed {name}: {result['elapsed']:.3f}s; "
                          f"subtests={result['subtests']}", flush=True)
                require(passed["baseline"] == 125 and passed["additional"] == len(selected) - 125,
                        "completed coverage differs from sealed inventory")
                totals.update(passed)
                print("PASS focal " + json.dumps({"pass": pass_number, "baseline": passed["baseline"],
                      "additional": passed["additional"], "subtests": passed["subtests"],
                      "skipped": 0, "failed": 0, "timeout_scope": "one_top_level_and_all_subtests"}, sort_keys=True), flush=True)
        print("PASS focal total " + json.dumps(dict(totals), sort_keys=True), flush=True)
        return 0
    except (FocalError, OSError, ValueError, subprocess.SubprocessError) as exc:
        print("FAIL focal 6568.1: " + str(exc), file=sys.stderr, flush=True)
        return 1
    except KeyboardInterrupt:
        print("FAIL focal 6568.1: interrupted", file=sys.stderr, flush=True)
        return 130


if __name__ == "__main__":
    sys.exit(main())
