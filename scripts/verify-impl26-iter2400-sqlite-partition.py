#!/usr/bin/env python3
"""Run every top-level SQLite test in bounded, reproducible groups.

Usage: python3 scripts/verify-impl26-iter2400-sqlite-partition.py [--batch-size 25] [--timeout 120] [--only 0,1]
Requires Go and the project's offline module environment; never downloads modules.
"""
import argparse
import os
from pathlib import Path
import re
import subprocess
import sys

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--batch-size', type=int, default=25)
p.add_argument('--timeout', type=int, default=120)
p.add_argument('--only', default='', help='comma-separated zero-based batch indices')
p.add_argument('--output', default='impl26-sqlite-partition-results')
p.add_argument('--match', default='', help='optional regex matching test names before partitioning')
p.add_argument('--list-only', action='store_true', help='print selected batches without executing tests')
a = p.parse_args()
if a.batch_size < 1 or a.timeout < 1:
    p.error('batch-size and timeout must be positive')
root = Path(__file__).resolve().parents[1]
package = './cmd/scavium-faucet/internal/store/sqlite'
env = os.environ.copy()
env.setdefault('GOPROXY', 'off')
env.setdefault('GOSUMDB', 'off')
env.setdefault('GOTOOLCHAIN', 'local')
listed = subprocess.run(['go', 'test', package, '-list', '^Test'], cwd=root, env=env,
                        capture_output=True, text=True, timeout=a.timeout, check=True)
names = [s for s in listed.stdout.splitlines() if re.fullmatch(r'Test\w+', s)]
if not names or len(names) != len(set(names)):
    raise SystemExit('ERROR: missing or duplicate test names')
if a.match:
    try:
        matcher = re.compile(a.match)
    except re.error as exc:
        p.error(f'invalid --match regex: {exc}')
    names = [name for name in names if matcher.search(name)]
    if not names:
        p.error('--match did not select any tests')
groups = [names[i:i+a.batch_size] for i in range(0, len(names), a.batch_size)]
selected = set(range(len(groups))) if not a.only else {int(s) for s in a.only.split(',')}
if any(i < 0 or i >= len(groups) for i in selected):
    raise SystemExit('ERROR: invalid batch index')
if a.list_only:
    for i, group in enumerate(groups):
        if i in selected:
            print(f'batch {i:03d} ({len(group)}): ' + ', '.join(group))
    sys.exit(0)
out = root / a.output
out.mkdir(parents=True, exist_ok=True)
(out / 'manifest.txt').write_text('\n'.join(f'{i:03d} {name}' for i, name in enumerate(names))+'\n')
failed = []
for i, group in enumerate(groups):
    if i not in selected:
        continue
    pattern = '^(' + '|'.join(re.escape(name) for name in group) + ')$'
    cmd = ['go', 'test', '-count=1', f'-timeout={a.timeout}s', package, '-run', pattern]
    try:
        result = subprocess.run(cmd, cwd=root, env=env, capture_output=True,
                                text=True, timeout=a.timeout+15)
        status = result.returncode
        output = result.stdout + result.stderr
    except subprocess.TimeoutExpired as exc:
        status = 124
        output = f'PROCESS TIMEOUT after {a.timeout+15}s: {exc}\n'
    (out / f'batch-{i:03d}.log').write_text(output)
    print(f'batch {i+1}/{len(groups)}: {len(group)} tests, exit={status}', flush=True)
    if status:
        failed.append(i)
print(f'Total enumerated: {len(names)}; selected batches: {len(selected)}; failures/timeouts: {failed}')
sys.exit(1 if failed else 0)
