#!/usr/bin/env python3
"""Run the exact classified-cleanup regression inventory with independent budgets."""

import argparse
import hashlib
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
SELECTION = Path(__file__).with_name("focused_go_selection_6569_5.json")
# Pinned after semantic classification; no broad selector or runtime discovery.
COUNTS = {
    "./cmd/scavium-faucet/internal/admin": 9,
    "./cmd/scavium-faucet/internal/app": 2,
    "./cmd/scavium-faucet/internal/chain": 22,
    "./cmd/scavium-faucet/internal/faucet": 1,
    "./cmd/scavium-faucet/internal/httpapi": 2,
    "./cmd/scavium-faucet/internal/revocationauthority": 1,
    "./cmd/scavium-faucet/internal/store/sqlite": 52,
    "./cmd/scavium-faucet/internal/worker": 3,
    "./cmd/scavium-faucet/maintenance/recovery-inspect": 3
}
SELECTION_SHA256 = "a49c286aa4e685db832aa72763f92d391087f32241e4883b07df013bc4d3cb8b"



def selection(path=SELECTION):
    engine.require(bool(COUNTS) and len(SELECTION_SHA256) == 64,
                   "6569.5 inventory has not been sealed")
    raw = Path(path).read_bytes()
    engine.require(len(raw) <= 1024 * 1024 and
                   hashlib.sha256(raw).hexdigest() == SELECTION_SHA256,
                   "6569.5 focal inventory hash differs from the reviewed selection")
    data = json.loads(raw.decode("utf-8"), object_pairs_hook=engine.unique_json)
    engine.require(isinstance(data, dict) and set(data) == {"cut", "base", "packages"} and
                   data["cut"] == "6569.5" and data["base"] == "6569.4",
                   "wrong 6569.5 focal selection")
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
    parser.add_argument("--timeout", default="600s")
    parser.add_argument("--build-timeout", default="600s")
    parser.add_argument("--go", default="go")
    parser.add_argument("--list-packages", action="store_true",
                        help="print the validated exact package inventory and exit")
    args = parser.parse_args(argv)
    try:
        engine.duration_seconds(args.timeout)
        engine.duration_seconds(args.build_timeout)
        groups = selection()
        if args.list_packages:
            print("\n".join(group["package"] for group in groups))
            return 0
        go = shutil.which(args.go)
        engine.require(go is not None, "Go compiler executable not found")
        total = sum(COUNTS.values())
        with tempfile.TemporaryDirectory(prefix="scavium-6569.5-focal-") as temp:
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
                print("PASS focal " + json.dumps({"cut": "6569.5", "pass": pass_number,
                      "top_level": total, "subtests": subtests, "failed": 0, "skipped": 0,
                      "timeout_scope": "one_top_level_and_all_subtests"}, sort_keys=True), flush=True)
        return 0
    except (engine.FocalError, OSError, ValueError, subprocess.SubprocessError) as exc:
        print("FAIL focal 6569.5: " + str(exc), file=sys.stderr, flush=True)
        return 1
    except KeyboardInterrupt:
        return 130


if __name__ == "__main__":
    sys.exit(main())
