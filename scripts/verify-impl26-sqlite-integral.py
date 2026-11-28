#!/usr/bin/env python3
"""Bounded full SQLite acceptance with top-level test accounting and JSONL logs.

This is deliberately distinct from segmented coverage: all SQLite tests share
one go test invocation. A timeout, missing test, or SKIP is never called PASS.
"""
import argparse
import json
import os
import re
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PACKAGE = './cmd/scavium-faucet/internal/store/sqlite'


def main():
    p = argparse.ArgumentParser()
    p.add_argument('--label', default='impl26.integral')
    p.add_argument('--race', action='store_true')
    p.add_argument('--list-only', action='store_true')
    p.add_argument('--wall-seconds', type=int, default=900)
    p.add_argument('--test-timeout', default='840s')
    args = p.parse_args()
    if args.wall_seconds < 10 or not re.fullmatch(r'[1-9][0-9]*[smh]', args.test_timeout):
        p.error('Invalid timeout')
    if not re.fullmatch(r'[a-zA-Z0-9._-]+', args.label):
        p.error('Invalid label')
    env = dict(os.environ, GOTOOLCHAIN=os.environ.get('GOTOOLCHAIN', 'local'))
    listing = subprocess.run(['go', 'test', '-list', '^Test', PACKAGE], cwd=ROOT, env=env,
                             capture_output=True, text=True, timeout=min(args.wall_seconds, 180))
    if listing.returncode:
        print(listing.stdout + listing.stderr, file=sys.stderr)
        return 2
    expected = {s.strip() for s in listing.stdout.splitlines() if re.fullmatch(r'Test\w+', s.strip())}
    if not expected:
        print('ERROR: empty test inventory', file=sys.stderr)
        return 2
    out = ROOT / 'logs' / args.label / ('sqlite-integral-race' if args.race else 'sqlite-integral')
    out.mkdir(parents=True, exist_ok=True)
    (out / 'inventory.json').write_text(json.dumps(sorted(expected), indent=2) + '\n')
    if args.list_only:
        print(json.dumps({'inventory_top_level': len(expected), 'executed': False}))
        return 0
    cmd = ['go', 'test'] + (['-race'] if args.race else []) + ['-json', '-count=1',
           '-timeout=' + args.test_timeout, PACKAGE]
    started = time.monotonic()
    timed_out = False
    with (out / 'test.jsonl').open('w') as stdout, (out / 'stderr.log').open('w') as stderr:
        try:
            proc = subprocess.run(cmd, cwd=ROOT, env=env, stdout=stdout, stderr=stderr,
                                  timeout=args.wall_seconds)
            status = proc.returncode
        except subprocess.TimeoutExpired:
            timed_out = True
            status = 124
    outcomes = {}
    failures = []
    skipped_subtests = []
    package_failures = 0
    malformed_lines = 0
    package_terminal = []
    for line in (out / 'test.jsonl').read_text().splitlines():
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            malformed_lines += 1
            continue
        action = event.get('Action')
        name = event.get('Test', '')
        if name in expected and action in ('pass', 'fail', 'skip'):
            outcomes[name] = action
        if name and action == 'fail':
            failures.append(name)
        if name and '/' in name and action == 'skip':
            skipped_subtests.append(name)
        if not name and action in ('pass', 'fail'):
            package_terminal.append(action)
        if not name and action == 'fail':
            package_failures += 1
    missing = sorted(expected - outcomes.keys())
    skipped = sorted(name for name, result in outcomes.items() if result == 'skip')
    passed = sum(result == 'pass' for result in outcomes.values())
    summary = dict(exit=status, timed_out=timed_out, elapsed_seconds=round(time.monotonic()-started, 2),
                   expected_top_level=len(expected), passed_top_level=passed,
                   failed_tests=failures, skipped_top_level=skipped, missing_top_level=missing,
                   package_failures=package_failures, skipped_subtests=skipped_subtests,
                   malformed_lines=malformed_lines, package_terminal_events=package_terminal, race=args.race,
                   note='Full SQLite single invocation; SKIP, missing and timeout are not certified.')
    (out / 'summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    print(json.dumps(summary), flush=True)
    certified = (status == 0 and not timed_out and not failures and not skipped
                 and not missing and not skipped_subtests and not malformed_lines
                 and package_terminal == ['pass'])
    summary['certified'] = certified
    (out / 'summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    return 0 if certified else (status or 1)


if __name__ == '__main__':
    try:
        sys.exit(main())
    except (OSError, subprocess.TimeoutExpired) as exc:
        print('ERROR:', exc, file=sys.stderr)
        sys.exit(2)
