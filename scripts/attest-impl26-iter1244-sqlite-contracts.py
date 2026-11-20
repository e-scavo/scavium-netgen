#!/usr/bin/env python3
"""Attest selected SQLite-backed PhaseX contracts from actual 16-shard JSON runs.

This is focused evidence, NOT full functional certification.
"""
import json
import pathlib
import re
import sys

if len(sys.argv) != 3:
    raise SystemExit('usage: attest-impl26-iter1244-sqlite-contracts.py LOGDIR REPORT.md')
root, target = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
package = 'scavium-netgen/cmd/scavium-faucet/internal/store/sqlite'
names = (root / 'tests.txt').read_text().splitlines()
assert names and len(names) == len(set(names)), 'invalid SQLite test inventory'
seen = {}
for shard in range(16):
    regex = (root / f'shard-{shard:02d}.regex').read_text().strip()
    expected = {name for name in names if re.fullmatch(regex, name)}
    runs, passes, skips, failures = set(), set(), set(), set()
    package_pass = False
    for line in (root / f'shard-{shard:02d}.jsonl').read_text().splitlines():
        event = json.loads(line)
        assert event.get('Package') == package, f'unexpected package in shard {shard}'
        action, name = event.get('Action'), event.get('Test', '')
        if name and '/' not in name and name.startswith('Test'):
            if action == 'run':
                assert name not in runs, f'duplicate RUN {name}'
                runs.add(name)
            if action == 'pass':
                assert name not in passes, f'duplicate PASS {name}'
                passes.add(name)
            if action == 'skip': skips.add(name)
            if action == 'fail': failures.add(name)
        elif not name and action == 'pass': package_pass = True
    assert package_pass and not skips and not failures and runs == expected == passes, f'shard {shard} incomplete'
    for name in passes:
        assert name not in seen, f'duplicate across shards: {name}'
        seen[name] = shard
assert set(seen) == set(names), 'missing SQLite tests'
# Each link is backed by a named, executed test; no inferred full acceptance.
evidence = {
    'PX3.1': ['TestVerifiedTokenRegistrationAtomicAndDisabled', 'TestMigrateHandlesPartiallyAppliedAddColumnMigrations'],
    'PX5.5': ['TestDisableCampaignWithAuditAtomicRollback'],
    'PX6.4': ['TestFencedConfirmationProofRollback314', 'TestClaimWalletChallengeAtomicRollbackAndReplayIter50'],
    'PX7.9': ['TestVerifiedTokenRegistrationAtomicAndDisabled'],
    'PX7.13': ['TestVerifiedTokenRegistrationAtomicAndDisabled'],
}
for requirement, tests in evidence.items():
    for name in tests:
        assert name in seen, f'missing evidence {requirement}: {name}'
lines = ['# Impl26 iter1244 — evidencia focalizada SQLite', '',
         f'- Inventario SQLite verificado: **{len(seen)}/{len(names)}** pruebas top-level, 16 shards, sin SKIP.',
         '- La vinculación a requisitos NO certifica aceptación integral ni pruebas externas.', '',
         '| Requisito | Pruebas ejecutadas | Estado |', '|---|---|---|']
for requirement, tests in sorted(evidence.items()):
    lines.append(f'| {requirement} | ' + ', '.join(f'`{test}`' for test in tests) + ' | EVIDENCIA FOCALIZADA |')
lines += ['', f'**Resultado: {len(evidence)} requisitos adicionales con evidencia SQLite ejecutada; 0 certificados integralmente.**', '']
target.write_text('\n'.join(lines))
print(f'PASS SQLite {len(seen)} tests; {len(evidence)} focused contract links; report {target}')
