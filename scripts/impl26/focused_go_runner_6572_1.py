#!/usr/bin/env python3
"""6572.1 exact queue contention, economic and compatibility regression inventory, bounded independently per test."""
import argparse
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

if __package__:
    from . import focused_go_runner_6568_1 as engine
    from . import go_build_6569_2 as build
else:
    import focused_go_runner_6568_1 as engine
    import go_build_6569_2 as build

ROOT = Path(__file__).resolve().parents[2]
SELECTION = Path(__file__).with_name('focused_go_selection_6572_1.json')
PACKAGES = ('store/sqlite', 'faucet', 'httpapi', 'chain', 'app', 'worker')


def selection(path=SELECTION):
    with Path(path).open(encoding='utf-8') as file:
        data = json.load(file, object_pairs_hook=engine.unique_json)
    engine.require(set(data) == {'cut', 'base', 'packages'} and data['cut'] == '6572.1' and data['base'] == '6572', 'invalid selection version')
    groups = data['packages']
    engine.require(len(groups) == len(PACKAGES), 'wrong package count')
    for group, short in zip(groups, PACKAGES):
        engine.require(set(group) == {'package', 'pattern', 'expected'} and group['package'] == './cmd/scavium-faucet/internal/' + short, 'invalid group')
        names = group['expected']
        engine.require(names and names == sorted(set(names)) and all(engine.TEST_NAME.fullmatch(n) for n in names) and group['pattern'] == '^('+'|'.join(names)+')$', 'invalid test inventory')
    return groups


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--passes', type=int, choices=(1, 2), default=2)
    parser.add_argument('--timeout', default='600s')
    parser.add_argument('--build-timeout', default='600s')
    args = parser.parse_args()
    try:
        engine.duration_seconds(args.timeout)
        engine.duration_seconds(args.build_timeout)
        go = shutil.which('go')
        engine.require(go is not None, 'Go unavailable')
        groups = selection()
        total = sum(len(g['expected']) for g in groups)
        with tempfile.TemporaryDirectory(prefix='scavium-6572-1-focal-') as tmp:
            binaries, cases = {}, []
            for i, g in enumerate(groups):
                pkg = g['package']
                binary = Path(tmp) / f'focal-{i}.test'
                build.run_compilation([go, 'test', '-c', '-p', '2', '-buildvcs=false', '-o', str(binary), pkg], cwd=ROOT, timeout=args.build_timeout, label=pkg, expected_output=binary)
                result = subprocess.run([str(binary), '-test.list='+g['pattern']], cwd=ROOT/pkg[2:], text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, check=True, timeout=engine.duration_seconds(args.timeout)+15)
                names = engine.validate_discovered(result.stdout, g['expected'], pkg)
                binaries[pkg] = binary
                cases.extend((pkg, name) for name in names)
                print(f'==> inventory {pkg}: {len(names)} exact tests', flush=True)
            engine.require(len(cases) == total, 'incomplete inventory')
            all_subtests = 0
            for pass_no in range(1, args.passes + 1):
                subs = 0
                for i, (pkg, name) in enumerate(cases, 1):
                    print(f'==> pass {pass_no}/{args.passes} test {i}/{total}: {pkg}::{name}; budget={args.timeout}', flush=True)
                    result = engine.run_case(go, binaries[pkg], pkg, ROOT/pkg[2:], name, args.timeout)
                    subs += result['subtests']
                print(f'PASS focal 6572.1 pass={pass_no} top_level={total} subtests={subs} failed=0 skipped=0', flush=True)
                all_subtests += subs
        print(f'PASS focal 6572.1 total={total*args.passes} subtests={all_subtests}', flush=True)
        return 0
    except (engine.FocalError, OSError, ValueError, subprocess.SubprocessError) as err:
        print('FAIL focal 6572.1: '+str(err), file=sys.stderr, flush=True)
        return 1
    except KeyboardInterrupt:
        return 130

if __name__ == '__main__':
    sys.exit(main())
