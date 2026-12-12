#!/usr/bin/env python3
"""Execute the full 6569 focal inventory with an independent budget per test."""
import argparse
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
from collections import Counter

if __package__:
    from . import focused_go_runner_6568_1 as engine
    from . import go_build_6569_2 as go_build
else:
    import focused_go_runner_6568_1 as engine
    import go_build_6569_2 as go_build

ROOT = Path(__file__).resolve().parents[2]
SELECTION = Path(__file__).with_name("focused_go_selection_6569_1.json")
PATTERNS = {
    './cmd/scavium-faucet/internal/store/sqlite': ('^(TestIter6569|TestIter6562|TestIter6566SQLite|TestIter6568|TestVerifiedRegistrationChallengeRollbackAndReplayIter47|TestIter6561PilotCreateDisabledAndAtomicAudit)', 32),
    './cmd/scavium-faucet/internal/httpapi': ('^(TestIter6569|TestIter6564|TestIter6566|TestIter6567Admission|TestIter6568)', 27),
    './cmd/scavium-faucet/internal/admin': ('^(TestAdmin5305|TestRole5300|TestRole5129|TestAdmin5314)', 4),
}
ADDITIONAL_PATTERNS = {"^TestDurableFixture6568_1": 4, '^(TestRateLimiter(1778|1779|1780|1782|1783|6569_1)|TestIter5741RateLimitWriter)': 8}

def selection(path=SELECTION):
    with Path(path).open(encoding="utf-8") as file:
        data = json.load(file, object_pairs_hook=engine.unique_json)
    engine.require(set(data) == {"cut", "baseline", "packages", "additional"}
                   and data["cut"] == "6569.1" and data["baseline"] == "6569",
                   "wrong 6569.1 selection")
    groups = data["packages"]
    extra = data["additional"]
    engine.require(isinstance(groups, list) and len(groups) == len(PATTERNS)
                   and isinstance(extra, list) and len(extra) == 2, "wrong package inventory")
    seen_packages, seen_tests, seen_extra = set(), set(), set()
    for i, group in enumerate(groups + extra):
        engine.require(isinstance(group, dict) and set(group) == {"package", "pattern", "expected"},
                       "invalid group")
        pkg, pattern, names = group["package"], group["pattern"], group["expected"]
        if i < len(groups):
            engine.require(pkg in PATTERNS and pkg not in seen_packages
                           and pattern == PATTERNS[pkg][0], "baseline pattern or package drift")
            seen_packages.add(pkg)
            count = PATTERNS[pkg][1]
        else:
            engine.require(pkg == "./cmd/scavium-faucet/internal/store/sqlite"
                           and pattern in ADDITIONAL_PATTERNS and pattern not in seen_extra, "additional pattern drift")
            seen_extra.add(pattern)
            count = ADDITIONAL_PATTERNS[pattern]
        engine.require(isinstance(names, list) and len(names) == count
                       and all(isinstance(n, str) and engine.TEST_NAME.fullmatch(n) for n in names)
                       and names == sorted(set(names)), "invalid sealed test list")
        for name in names:
            engine.require((pkg, name) not in seen_tests, "overlapping selection")
            seen_tests.add((pkg, name))
    engine.require(seen_packages == set(PATTERNS) and seen_extra == set(ADDITIONAL_PATTERNS) and len(seen_tests) == 75, "incomplete selection")
    return groups, extra

def prepare(go, work, groups, extra, build_timeout, timeout):
    binaries = {}
    selected = []
    for i, pkg in enumerate(PATTERNS, 1):
        binary = work / f"focal-{i}.test"
        print(f"==> compile {i}/3: {pkg}", flush=True)
        go_build.run_compilation(
            [go, "test", "-c", "-p", "2", "-buildvcs=false", "-o", str(binary), pkg],
            cwd=ROOT, timeout=build_timeout, label="focal test binary: " + pkg)
        engine.require(binary.is_file(), "missing compiled test binary")
        binaries[pkg] = binary
    for i, group in enumerate(groups + extra):
        pkg = group["package"]
        result = subprocess.run([str(binaries[pkg]), "-test.list=" + group["pattern"]],
                                cwd=ROOT/pkg[2:], text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, check=True,
                                timeout=engine.duration_seconds(timeout)+15)
        names = engine.validate_discovered(result.stdout, group["expected"], pkg)
        kind = "baseline" if i < len(groups) else "additional"
        print(f"==> inventory {kind}: {pkg}: {len(names)} exact tests", flush=True)
        selected.extend((pkg, n, kind) for n in names)
    return binaries, selected

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--passes", type=int, choices=(1, 2), default=2)
    parser.add_argument("--timeout", default="180s")
    parser.add_argument("--build-timeout", default="600s")
    args = parser.parse_args()
    try:
        engine.duration_seconds(args.timeout)
        engine.duration_seconds(args.build_timeout)
        go = shutil.which("go")
        engine.require(go is not None, "Go unavailable")
        groups, extra = selection()
        with tempfile.TemporaryDirectory(prefix="scavium-6569.1-focal-") as tmp:
            binaries, selected = prepare(go, Path(tmp), groups, extra, args.build_timeout, args.timeout)
            totals = Counter()
            for pass_number in range(1, args.passes + 1):
                passed = Counter()
                for index, (pkg, name, kind) in enumerate(selected, 1):
                    print(f"==> pass {pass_number}/{args.passes} test {index}/75 [{kind}] {pkg}::{name}; budget={args.timeout}", flush=True)
                    result = engine.run_case(go, binaries[pkg], pkg, ROOT/pkg[2:], name, args.timeout)
                    passed[kind] += 1
                    passed["subtests"] += result["subtests"]
                    print(f"==> completed {name}: {result['elapsed']:.3f}s; subtests={result['subtests']}", flush=True)
                engine.require(passed["baseline"] == 63 and passed["additional"] == 12, "incomplete pass")
                totals.update(passed)
                print("PASS focal " + json.dumps(dict(passed, pass_number=pass_number, failed=0, skipped=0,
                      timeout_scope="one_top_level_and_all_subtests"), sort_keys=True), flush=True)
        print("PASS focal total " + json.dumps(dict(totals), sort_keys=True), flush=True)
        return 0
    except (engine.FocalError, OSError, ValueError, subprocess.SubprocessError) as exc:
        print("FAIL focal 6569.1: " + str(exc), file=sys.stderr, flush=True)
        return 1
    except KeyboardInterrupt:
        return 130

if __name__ == "__main__":
    sys.exit(main())
