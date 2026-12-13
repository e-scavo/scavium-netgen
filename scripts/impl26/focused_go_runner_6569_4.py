#!/usr/bin/env python3
"""Exercise the live replacements for the 15 audited obsolete declarations."""

import argparse
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

if __package__:
    from . import focused_go_runner_6568_1 as engine
    from . import go_build_6569_2 as go_build
else:
    import focused_go_runner_6568_1 as engine
    import go_build_6569_2 as go_build

ROOT = Path(__file__).resolve().parents[2]
SELECTION = Path(__file__).with_name("focused_go_selection_6569_4.json")
COUNTS = {
    "./cmd/scavium-faucet/internal/abuse": 8,
    "./cmd/scavium-faucet/internal/admin": 8,
    "./cmd/scavium-faucet/internal/faucet": 13,
    "./cmd/scavium-faucet/internal/httpapi": 8,
    "./cmd/scavium-faucet/internal/store/sqlite": 12,
    "./cmd/scavium-faucet/internal/worker": 5,
    "./cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal": 2,
}


def selection(path=SELECTION):
    with Path(path).open(encoding="utf-8") as source:
        data = json.load(source, object_pairs_hook=engine.unique_json)
    engine.require(set(data) == {"cut", "base", "packages"} and
                   data["cut"] == "6569.4" and data["base"] == "6569.3",
                   "wrong 6569.4 focal selection")
    groups = data["packages"]
    engine.require(isinstance(groups, list) and len(groups) == len(COUNTS),
                   "incomplete package inventory")
    seen = set()
    for group in groups:
        engine.require(isinstance(group, dict) and set(group) == {"package", "expected"},
                       "invalid selection group")
        package, names = group["package"], group["expected"]
        engine.require(package in COUNTS and package not in seen, "unexpected or repeated package")
        engine.require(isinstance(names, list) and len(names) == COUNTS[package] and
                       all(isinstance(n, str) and engine.TEST_NAME.fullmatch(n) for n in names) and
                       names == sorted(set(names)), "invalid exact test inventory")
        seen.add(package)
    engine.require(seen == set(COUNTS), "missing selected package")
    return groups


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--passes", type=int, choices=(1, 2), default=2)
    parser.add_argument("--timeout", default="180s")
    parser.add_argument("--build-timeout", default="600s")
    parser.add_argument("--go", default="go")
    args = parser.parse_args(argv)
    try:
        engine.duration_seconds(args.timeout)
        engine.duration_seconds(args.build_timeout)
        go = shutil.which(args.go)
        engine.require(go is not None, "Go compiler executable not found")
        groups = selection()
        total = sum(COUNTS.values())
        with tempfile.TemporaryDirectory(prefix="scavium-6569.4-focal-") as temp:
            binaries, selected = {}, []
            for index, group in enumerate(groups, 1):
                package, expected = group["package"], group["expected"]
                binary = Path(temp) / f"focal-{index}.test"
                go_build.run_compilation(
                    [go, "test", "-c", "-p", "2", "-buildvcs=false", "-o", str(binary), package],
                    cwd=ROOT, timeout=args.build_timeout, label="focal test binary: " + package,
                    expected_output=binary)
                pattern = "^(" + "|".join(expected) + ")$"
                result = subprocess.run([str(binary), "-test.list=" + pattern], cwd=ROOT/package[2:],
                                        text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                                        check=True, timeout=engine.duration_seconds(args.timeout)+15)
                names = engine.validate_discovered(result.stdout, expected, package)
                print(f"==> inventory {package}: {len(names)} exact tests", flush=True)
                binaries[package] = binary
                selected.extend((package, name) for name in names)
            engine.require(len(selected) == total, "incomplete compiled inventory")
            for pass_number in range(1, args.passes + 1):
                subtests = 0
                for index, (package, name) in enumerate(selected, 1):
                    print(f"==> pass {pass_number}/{args.passes} test {index}/{total} "
                          f"{package}::{name}; budget={args.timeout}", flush=True)
                    result = engine.run_case(go, binaries[package], package, ROOT/package[2:], name, args.timeout)
                    subtests += result["subtests"]
                    print(f"==> completed {name}: {result['elapsed']:.3f}s; subtests={result['subtests']}", flush=True)
                print("PASS focal " + json.dumps({"cut": "6569.4", "pass": pass_number,
                      "top_level": total, "subtests": subtests, "failed": 0, "skipped": 0,
                      "timeout_scope": "one_top_level_and_all_subtests"}, sort_keys=True), flush=True)
        return 0
    except (engine.FocalError, OSError, ValueError, subprocess.SubprocessError) as exc:
        print("FAIL focal 6569.4: " + str(exc), file=sys.stderr, flush=True)
        return 1
    except KeyboardInterrupt:
        return 130


if __name__ == "__main__":
    sys.exit(main())
