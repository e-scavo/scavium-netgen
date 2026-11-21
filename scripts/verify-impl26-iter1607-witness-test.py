#!/usr/bin/env python3
"""Iter1607: focused offline witness mappings must refer to real test symbols."""
from pathlib import Path
from importlib.machinery import SourceFileLoader
root=Path(__file__).resolve().parent.parent
m=SourceFileLoader('witness1607',str(root/'scripts/verify-impl26-iter1461-contract-evidence.py')).load_module()
expected={
 'PX3.2':('admin',('TestInMemoryAdminServiceReservedTokenIDsCannotBeShadowed','TestInMemoryListTokensLargeOffset')),
 'PX4.3':('admin',('TestPhaseXInMemoryRegistrationSharedReviewAndDuplicate','TestInMemoryAdminServiceReservedRegistrationReviewRollsBackStatus')),
 'PX5.1':('httpapi',('TestAdminCampaignEndpointsRequireAuth','TestAdminCampaignUpdateEndpoint','TestAdminCampaignDispatchRejectsUnsupportedMethods')),
}
for key,(folder,names) in expected.items():
 package,actual=m.EXTRA_WITNESSES[key]
 assert package.endswith('/'+folder) and actual==names,(key,package,actual)
 files=list((root/'cmd/scavium-faucet/internal'/folder).glob('*_test.go'))
 text='\n'.join(f.read_text() for f in files)
 for name in names:
  assert ('func '+name+'(') in text,(key,name)
assert len(m.WITNESSES)+len(m.EXTRA_WITNESSES)>=30
assert len(m.ledger_module.audit(root)['contracts'])==46
print('PASS 1607: 30/46 individually mapped witnesses; all seven new tests exist')
