#!/usr/bin/env python3
"""Fail-closed identity-level attestation of completed SQLite race shards."""
import json
import pathlib
import re
import sys

if len(sys.argv) < 4:
    raise SystemExit('usage: attest-impl26-iter1252-race-shards.py SHARD_DIR LOG_DIR INDEX [INDEX...]')
shards = pathlib.Path(sys.argv[1]); logs = pathlib.Path(sys.argv[2]); indices = [int(v) for v in sys.argv[3:]]
all_seen = set()
for index in indices:
    pattern = (shards / f'shard-{index:02d}.regex').read_text().strip()
    expected = set(pattern.removeprefix('^(').removesuffix(')$').split('|')) if pattern != '^$' else set()
    log = logs / f'race-{index}.jsonl'
    runs, passes, skips, package_pass = [], [], [], 0
    expected_package = 'scavium-netgen/cmd/scavium-faucet/internal/store/sqlite'
    for line in log.read_text().splitlines():
        event = json.loads(line)
        action = event.get('Action'); name = event.get('Test')
        if event.get('Package') != expected_package:
            raise SystemExit(f'FAIL shard {index}: unexpected package identity')
        if action == 'fail':
            raise SystemExit(f'FAIL shard {index}: test or package failed')
        if name and '/' not in name:
            if action == 'run': runs.append(name)
            if action == 'pass': passes.append(name)
            if action == 'skip': skips.append(name)
        elif not name and action == 'pass': package_pass += 1
    if set(runs) != expected or set(passes) != expected or len(runs) != len(expected) or len(passes) != len(expected) or skips or package_pass != 1:
        raise SystemExit(f'FAIL shard {index}: expected={len(expected)} runs={len(runs)} passes={len(passes)} skips={len(skips)} package_pass={package_pass}')
    if all_seen.intersection(expected):
        raise SystemExit(f'FAIL duplicate identity across shards: {index}')
    all_seen.update(expected)
    print(f'PASS shard {index}: {len(expected)} identities, race run/pass, no skips')
print(f'PASS {len(indices)} race shards, {len(all_seen)} distinct top-level tests')
