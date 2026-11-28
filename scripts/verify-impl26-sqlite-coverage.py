#!/usr/bin/env python3
"""Inventory top-level SQLite Go tests against the segment selectors; no test execution."""
import argparse
import json
import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SEGMENT_SCRIPT = ROOT / 'scripts/verify-impl26-sqlite-segments.sh'


def patterns():
    found = {}
    for line in SEGMENT_SCRIPT.read_text().splitlines():
        match = re.match(r"\s*([a-z][a-z0-9-]*)\) pattern='([^']+)' ;;", line)
        if match and match.group(1) != 'all':
            found[match.group(1)] = re.compile(match.group(2))
    if not found:
        raise RuntimeError('No segment selectors parsed')
    return found


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--output', default='')
    args = parser.parse_args()
    env = dict(os.environ, GOTOOLCHAIN=os.environ.get('GOTOOLCHAIN', 'local'))
    cmd = ['go', 'test', '-list', '^Test', './cmd/scavium-faucet/internal/store/sqlite']
    proc = subprocess.run(cmd, cwd=ROOT, env=env, capture_output=True, text=True)
    if proc.returncode:
        sys.stderr.write(proc.stdout + proc.stderr)
        return proc.returncode
    tests = sorted(set(line.strip() for line in proc.stdout.splitlines() if re.fullmatch(r'Test\w+', line.strip())))
    if not tests:
        sys.stderr.write('No SQLite tests discovered; refusing empty inventory\n')
        return 2
    selectors = patterns()
    matches = {name: [segment for segment, pattern in selectors.items() if pattern.search(name)] for name in tests}
    uncovered = [name for name, segments in matches.items() if not segments]
    result = {
        'package': './cmd/scavium-faucet/internal/store/sqlite',
        'test_count': len(tests),
        'covered_count': len(tests) - len(uncovered),
        'uncovered_count': len(uncovered),
        'segment_counts': {segment: sum(segment in segments for segments in matches.values()) for segment in selectors},
        'uncovered_tests': uncovered,
        'tests': matches,
        'note': 'Static top-level selection only; subtests, execution results, and race are not certified.',
    }
    if args.output:
        path = ROOT / args.output
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(result, indent=2, ensure_ascii=False) + '\n')
    print(f'total={len(tests)} covered={len(tests)-len(uncovered)} uncovered={len(uncovered)}')
    if not args.output:
        for name in uncovered:
            print('UNCOVERED', name)
    return 0


if __name__ == '__main__':
    sys.exit(main())
