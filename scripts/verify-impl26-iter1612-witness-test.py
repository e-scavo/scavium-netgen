#!/usr/bin/env python3
"""Iter1611-1612: enforce narrow PhaseX witness identities and inventory."""
from pathlib import Path
from importlib.machinery import SourceFileLoader
root = Path(__file__).resolve().parent.parent
m = SourceFileLoader('witness1612', str(root/'scripts/verify-impl26-iter1461-contract-evidence.py')).load_module()
expected = {
    'PX1.4': ('faucet', ('TestInMemoryWalletProofIsOptionalForLegacyClaim',)),
    'PX7.11': ('store/sqlite', ('TestVerifiedRegistration1016RejectsMissingCanonicalBlockWithoutSideEffects',)),
}
for key, (folder, tests) in expected.items():
    package, selected = m.EXTRA_WITNESSES[key]
    assert package.endswith('/'+folder) and selected == tests, (key, package, selected)
    files = (root/'cmd/scavium-faucet/internal'/folder).glob('*_test.go')
    text = '\n'.join(f.read_text() for f in files)
    for test in tests:
        assert 'func '+test+'(' in text, (key, test)
assert len(m.WITNESSES) + len(m.EXTRA_WITNESSES) == 35
assert len(m.ledger_module.audit(root)['contracts']) == 46
print('PASS 1612: 35/46 narrow offline witness mappings; 0 live certifications')
