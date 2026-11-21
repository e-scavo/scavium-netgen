#!/usr/bin/env python3
"""1598-1600: explicitly scoped PhaseX offline witnesses, never live certification."""
from importlib.machinery import SourceFileLoader
from pathlib import Path
root = Path(__file__).resolve().parent.parent
mod = SourceFileLoader('evidence1600', str(root / 'scripts/verify-impl26-iter1461-contract-evidence.py')).load_module()
expected = {
    'PX2.2': ('./cmd/scavium-faucet/internal/httpapi', ('TestAdminRequiresToken', 'TestAdminWrongToken', 'TestAdminGetClaimNotFound')),
    'PX4.4': ('./cmd/scavium-faucet/internal/admin', ('TestRegistrationReviewRequiresAtomicStoreIter38', 'TestPhaseXInMemoryRegistrationSharedReviewAndDuplicate')),
    'PX3.5': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestDynamicBudgetRejectsDisabledTokenInsideClaimTransaction',)),
}
for key, witness in expected.items():
    assert key not in mod.WITNESSES, key
    assert mod.EXTRA_WITNESSES.get(key) == witness, key
assert len(mod.WITNESSES) + len(mod.EXTRA_WITNESSES) == 26
assert len(mod.ledger_module.audit(root)['contracts']) == 46
print('PASS 1598-1600: 26/46 offline mappings, 0 fully certified')
