#!/usr/bin/env python3
from pathlib import Path
from importlib.machinery import SourceFileLoader
root=Path(__file__).resolve().parent.parent
m=SourceFileLoader('witness1603',str(root/'scripts/verify-impl26-iter1461-contract-evidence.py')).load_module()
assert m.EXTRA_WITNESSES['PX4.1']==('./cmd/scavium-faucet/internal/httpapi',('TestWalletRegistrationHTTP1603','TestWalletRegistrationHTTPGuards1604'))
assert len(m.WITNESSES)+len(m.EXTRA_WITNESSES)>=30
assert len(m.ledger_module.audit(root)['contracts'])==46
print('PASS 1603: 30/46 individually mapped offline witnesses')
