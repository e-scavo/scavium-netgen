#!/usr/bin/env python3
"""Ensure 1595-1597 witnesses remain distinct and tied to tested contracts."""
import importlib.machinery
from pathlib import Path
root = Path(__file__).resolve().parent.parent
mod = importlib.machinery.SourceFileLoader('evidence1597', str(root / 'scripts/verify-impl26-iter1461-contract-evidence.py')).load_module()
expected = {
    'PX4.2': ('./cmd/scavium-faucet/internal/faucet', ('TestTokenRegistrationRequiresWalletProofIter44',)),
    'PX5.2': ('./cmd/scavium-faucet/internal/faucet', ('TestPersistentOwnerWalletProofConsumesOnceIter51',)),
    'PX5.3': ('./cmd/scavium-faucet/internal/admin', ('TestInMemoryOwnerCampaignRequiresOwnedToken', 'TestOwnerCampaignMutationsRequireAtomicStoreIter1287')),
}
for key, witness in expected.items():
    assert mod.EXTRA_WITNESSES.get(key) == witness, key
    assert key not in mod.WITNESSES, key
assert len(mod.WITNESSES) + len(mod.EXTRA_WITNESSES) >= 23
assert len(mod.ledger_module.audit(root)['contracts']) == 46
print('PASS 1595-1597: 3 new mapped witnesses, 23/46 offline, 0 fully certified')
