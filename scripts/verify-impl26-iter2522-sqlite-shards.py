#!/usr/bin/env python3
"""Bounded, resumable SQLite test shards. Offline; never claims full PASS for partial runs."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time

PACKAGE = './cmd/scavium-faucet/internal/store/sqlite'

def main():
    p = argparse.ArgumentParser()
    p.add_argument('--shards', type=int, default=32)
    p.add_argument('--start', type=int, default=0)
    p.add_argument('--end', type=int)
    p.add_argument('--timeout', type=int, default=120)
    p.add_argument('--output', type=Path, required=True)
    a = p.parse_args()
    if a.shards < 1 or a.shards > 256 or a.timeout < 10:
        p.error('invalid shards or timeout')
    end = a.shards if a.end is None else a.end
    if not (0 <= a.start < end <= a.shards):
        p.error('invalid shard range')
    env = os.environ.copy()
    for name in ('GOMODCACHE',):
        if not env.get(name):
            p.error(f'{name} is required')
    env.update(GOPROXY='off', GOSUMDB='off', GOTOOLCHAIN='local')
    root = Path(__file__).resolve().parent.parent
    listed = subprocess.run(['go','test','-list','^Test',PACKAGE], cwd=root, env=env,
                            capture_output=True, text=True, timeout=a.timeout, check=True)
    tests = sorted({line for line in listed.stdout.splitlines() if re.fullmatch(r'Test[A-Za-z0-9_]+', line)})
    if not tests:
        raise RuntimeError('no tests discovered')
    inventory = hashlib.sha256('\n'.join(tests).encode()).hexdigest()
    results = []
    a.output.parent.mkdir(parents=True, exist_ok=True)
    for shard in range(a.start, end):
        selected = [t for t in tests if int(hashlib.sha256(t.encode()).hexdigest(),16) % a.shards == shard]
        record = dict(shard=shard, total_shards=a.shards, test_count=len(selected), inventory_sha256=inventory)
        if selected:
            pattern = '^(' + '|'.join(map(re.escape, selected)) + ')$'
            start = time.monotonic()
            try:
                proc = subprocess.run(['go','test','-count=1',f'-timeout={a.timeout}s','-run',pattern,PACKAGE],
                                      cwd=root, env=env, capture_output=True, text=True, timeout=a.timeout+25)
                record.update(status='PASS' if proc.returncode == 0 else 'FAIL', returncode=proc.returncode,
                              log=(proc.stdout+proc.stderr)[-10000:])
            except subprocess.TimeoutExpired as exc:
                record.update(status='TIMEOUT', log=str(exc))
            record['elapsed_seconds'] = round(time.monotonic()-start,2)
        else:
            record['status'] = 'EMPTY'
        results.append(record)
        a.output.write_text(json.dumps(dict(inventory_sha256=inventory, total_tests=len(tests),
                                            total_shards=a.shards, range=[a.start,end],
                                            results=results), indent=2)+'\n')
        print(f"shard {shard}/{a.shards}: {record['status']} ({len(selected)} tests)", flush=True)
        if record['status'] not in ('PASS','EMPTY'):
            return 1
    print('PARTIAL_PASS' if a.start != 0 or end != a.shards else 'ALL_SHARDS_PASS')
    return 0

if __name__ == '__main__':
    sys.exit(main())
