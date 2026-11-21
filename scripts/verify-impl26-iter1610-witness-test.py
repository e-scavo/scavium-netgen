#!/usr/bin/env python3
"""Iter1610: verify new PhaseX witness identity and package ownership."""
from pathlib import Path
from importlib.machinery import SourceFileLoader
root = Path(__file__).resolve().parent.parent
m = SourceFileLoader('witness1610', str(root/'scripts/verify-impl26-iter1461-contract-evidence.py')).load_module()
expected = {
 'PX3.1': ('store/sqlite', ('TestMigrateCreatesRequiredTables','TestMigrateCreatesIndexes')),
 'PX3.3': ('faucet', ('TestPersistentReadServiceRuntimeTokenBudgetOverridesEnv','TestPersistentReadServiceDynamicTokenBudgetResolution')),
 'PX3.6': ('store/sqlite', ('TestTokenAuditBoundariesIter1040','TestLifecycleRollback1043TokenAuditAndReferences')),
}
for key, (folder, names) in expected.items():
 package, actual = m.EXTRA_WITNESSES[key]
 assert package.endswith('/'+folder) and actual == names, (key, package, actual)
 text = '\n'.join(f.read_text() for f in (root/'cmd/scavium-faucet/internal'/folder).glob('*_test.go'))
 for name in names:
  assert 'func '+name+'(' in text, (key,name)
assert len(m.WITNESSES) + len(m.EXTRA_WITNESSES) >= 33
assert len(m.ledger_module.audit(root)['contracts']) == 46
print('PASS 1610: 33/46 mapped witnesses, six new test symbols exist')
