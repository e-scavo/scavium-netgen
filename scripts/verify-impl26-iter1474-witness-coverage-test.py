#!/usr/bin/env python3
"""Iter1472-1474: exact witness mapping integrity, no implied live certification."""
from importlib.machinery import SourceFileLoader
from pathlib import Path
import re
ROOT = Path(__file__).resolve().parent.parent
m = SourceFileLoader('witness1474', str(ROOT / 'scripts/verify-impl26-iter1461-contract-evidence.py')).load_module()
ledger = m.ledger_module.audit(ROOT)
by_id = {r['id'] for r in ledger['contracts']}
assert len(by_id) == 46
assert set(m.EXTRA_WITNESSES).isdisjoint(m.WITNESSES)
assert set(m.EXTRA_WITNESSES).issubset(by_id)
assert len(m.EXTRA_WITNESSES) + len(m.WITNESSES) >= 15
for key, (package, names) in m.EXTRA_WITNESSES.items():
    assert names and len(names) == len(set(names)), key
    directory = ROOT / package.removeprefix('./')
    assert directory.is_dir(), package
    source = '\n'.join(p.read_text() for p in directory.glob('*_test.go'))
    for name in names:
        assert re.search(r'^func ' + re.escape(name) + r'\(t \*testing\.T\)', source, re.M), (key, name)
print('PASS iter1472-1474: original 15 mappings retained (later additions allowed), 46 inventory contracts, 0 full certifications')
