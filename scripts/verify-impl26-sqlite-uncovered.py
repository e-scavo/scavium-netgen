#!/usr/bin/env python3
"""Deterministic, disjoint execution of SQLite tests absent from named segments.

Inventory is regenerated from go test -list on each invocation. Shard assignment
is based on sorted test names, and the anchored regex matches only selected names.
"""
import argparse
import json
import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / 'scripts'))
import importlib.util
spec = importlib.util.spec_from_file_location('sqlite_coverage', ROOT / 'scripts/verify-impl26-sqlite-coverage.py')
coverage = importlib.util.module_from_spec(spec)
spec.loader.exec_module(coverage)
PACKAGE = './cmd/scavium-faucet/internal/store/sqlite'


def inventory(env):
    p = subprocess.run(['go', 'test', '-list', '^Test', PACKAGE], cwd=ROOT, env=env, capture_output=True, text=True)
    if p.returncode:
        raise RuntimeError(p.stdout + p.stderr)
    tests = sorted(set(s.strip() for s in p.stdout.splitlines() if re.fullmatch(r'Test\w+', s.strip())))
    if not tests:
        raise RuntimeError('Empty SQLite test inventory')
    selectors = coverage.patterns()
    return tests, [name for name in tests if not any(pattern.search(name) for pattern in selectors.values())]


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--shards', type=int, default=16)
    parser.add_argument('--shard', type=int, required=True)
    parser.add_argument('--label', default='impl26.uncovered')
    parser.add_argument('--list-only', action='store_true')
    parser.add_argument('--race', action='store_true')
    parser.add_argument('--timeout', default='180s')
    args = parser.parse_args()
    if args.shards < 1 or args.shards > 128 or args.shard < 0 or args.shard >= args.shards:
        parser.error('Invalid shard index or count')
    env = dict(os.environ, GOTOOLCHAIN=os.environ.get('GOTOOLCHAIN', 'local'))
    tests, uncovered = inventory(env)
    selected = uncovered[args.shard::args.shards]
    if not selected:
        print('EMPTY_SHARD; no tests executed')
        return 2
    regex = '^(?:' + '|'.join(re.escape(name) for name in selected) + ')$'
    assert all(bool(re.fullmatch(regex, name)) == (name in selected) for name in tests)
    out = ROOT / 'logs' / args.label / ('sqlite-uncovered-%03d-of-%03d%s' % (args.shard, args.shards, '-race' if args.race else ''))
    out.mkdir(parents=True, exist_ok=True)
    manifest = {'total': len(tests), 'uncovered': len(uncovered), 'shards': args.shards,
                'shard': args.shard, 'selected': selected, 'regex': regex,
                'note': 'Selection only until test process exits successfully; no external E2E certification.'}
    (out / 'manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    print(f'total={len(tests)} uncovered={len(uncovered)} shard={args.shard}/{args.shards} selected={len(selected)}', flush=True)
    if args.list_only:
        return 0
    cmd = ['go', 'test'] + (['-race'] if args.race else []) + ['-json', '-count=1', '-timeout=' + args.timeout, '-run', regex, PACKAGE]
    with (out / 'test.jsonl').open('w') as stdout, (out / 'stderr.log').open('w') as stderr:
        result = subprocess.run(cmd, cwd=ROOT, env=env, stdout=stdout, stderr=stderr)
    counts = {'pass': 0, 'fail': 0, 'skip': 0}
    passed = set()
    failed = []
    for line in (out / 'test.jsonl').read_text().splitlines():
        try: entry = json.loads(line)
        except json.JSONDecodeError: continue
        action, name = entry.get('Action'), entry.get('Test', '')
        if name and action in counts:
            counts[action] += 1
            if action == 'pass' and name in selected: passed.add(name)
            if action == 'fail': failed.append(name)
    missing = sorted(set(selected) - passed)
    summary = {'exit': result.returncode, 'counts_including_subtests': counts,
               'selected_top_level': len(selected), 'passed_top_level': len(passed),
               'missing_top_level': missing, 'failed': failed}
    (out / 'summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    print(json.dumps(summary), flush=True)
    return result.returncode or (1 if missing or failed else 0)


if __name__ == '__main__':
    try: sys.exit(main())
    except (RuntimeError, OSError) as exc:
        print('ERROR:', exc, file=sys.stderr)
        sys.exit(2)
