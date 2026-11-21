#!/usr/bin/env python3
"""1475-1479: verify additional cross-phase evidence names and phase boundaries.

A mapped test proves a limited offline behavior, never the complete live contract.
"""
import importlib.machinery
from pathlib import Path
import re

root = Path(__file__).resolve().parent.parent
mod = importlib.machinery.SourceFileLoader('evidence1479', str(root / 'scripts/verify-impl26-iter1461-contract-evidence.py')).load_module()
ledger = mod.ledger_module.audit(root)
all_ids = {row['id'] for row in ledger['contracts']}
combined = {key: (mod.PACKAGE, tests) for key, tests in mod.WITNESSES.items()}
assert not set(combined).intersection(mod.EXTRA_WITNESSES)
combined.update(mod.EXTRA_WITNESSES)
assert len(combined) >= 20 and len(all_ids) == 46
assert set(combined).issubset(all_ids)
expected_new = {'PX2.1', 'PX3.4', 'PX4.5', 'PX5.4', 'PX6.4'}
assert expected_new.issubset(combined)
for key, (package, tests) in combined.items():
    assert tests and len(set(tests)) == len(tests), key
    directory = root / package.removeprefix('./')
    assert directory.is_dir(), key
    source = '\n'.join(path.read_text(encoding='utf-8') for path in directory.glob('*_test.go'))
    for test in tests:
        assert re.fullmatch(r'Test[A-Za-z0-9_]+', test), (key, test)
        assert re.search(r'^func\s+' + re.escape(test) + r'\(t \*testing\.T\)', source, re.M), (key, test)
print(f'PASS iter1475-1479: {len(combined)} exact cross-phase mappings, 46 contracts, 0 fully certified')
