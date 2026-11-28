#!/usr/bin/env bash
# PhaseX.5 five original criteria: focused evidence only, not formal E2E certification.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOTOOLCHAIN:=local}"
export GOTOOLCHAIN
python3 - <<'PY'
import json
from pathlib import Path
criteria = {
 'PX5.1': ('httpapi', 'TestAdminCampaignEndpointsRequireAuth', 'Owner/admin HTTP authorization witness'),
 'PX5.2': ('faucet', 'TestPersistentOwnerWalletProofConsumesOnceIter51', 'Wallet challenge single-use witness'),
 'PX5.3': ('admin', 'TestInMemoryOwnerCampaignRequiresOwnedToken', 'Ownership boundary witness'),
 'PX5.4': ('admin', 'TestSQLiteReadAdminServiceRollsBackCampaignDisableWhenAuditFails', 'Durable audit rollback witness'),
 'PX5.5': ('admin', 'TestSQLiteReadAdminServiceRollsBackCampaignCreateWhenAuditFails', 'Transactional create rollback witness'),
}
for key, (pkg, test, desc) in criteria.items():
    p = Path('cmd/scavium-faucet/internal') / pkg
    if not any(('func '+test+'(') in f.read_text(errors='replace') for f in p.glob('*_test.go')):
        raise SystemExit('MISSING '+key+' '+test)
Path('/tmp/impl26-px5-3911-manifest.json').write_text(json.dumps({'scope':'focused offline witnesses, NOT E2E certification', 'criteria':[{ 'id':k,'package':v[0],'test':v[1],'description':v[2], 'certified':False} for k,v in criteria.items()]}, indent=2)+'\n')
print('PX5: 5/5 named test witnesses located; 0/5 formally certified')
PY
for entry in \
 'httpapi:TestAdminCampaignEndpointsRequireAuth' \
 'faucet:TestPersistentOwnerWalletProofConsumesOnceIter51' \
 'admin:TestInMemoryOwnerCampaignRequiresOwnedToken' \
 'admin:TestSQLiteReadAdminServiceRollsBackCampaignDisableWhenAuditFails' \
 'admin:TestSQLiteReadAdminServiceRollsBackCampaignCreateWhenAuditFails'; do
 pkg="${entry%%:*}"; test="${entry#*:}"
 go test "./cmd/scavium-faucet/internal/$pkg" -run "^${test}$" -count=2 -timeout=120s
done
