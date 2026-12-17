#!/usr/bin/env python3
"""Verify exact 6573 inventory, preimages, append-only audit and 6572.1 history."""
import argparse
import json
from pathlib import Path
import re
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6572_1 as previous

CUT = '6573'
DOC = 'docs/scavium-faucet/'
AUDIT = previous.AUDIT
MANIFEST = DOC+'SCAVIUM_Faucet_Impl26_SHA256_Corte6573.txt'
DELTA = DOC+'SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6573.json'
ARCHIVE_PREFIX = DOC+'historical-cuts/6573/'
BASE_ZIP_SHA = '36a2c12de0e5daf84bab90b4d46ad6ef3222c3be375a8e4c5485786adef71dc3'
OLD_MANIFEST_SHA = 'abbca33acdd7e43b29e157dfb466107b6e4619b5db72342d7cb70588ab911203'
OLD_AUDIT_BYTES = 2811803
OLD_AUDIT_SHA = 'da9b9c4883a5d95389d4692408a7052aa835b2e26b96efded749a91c73dbac0c'
REPAIR = 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_store_fence_iter5837_test.go'
REPAIR_SEAL = '0e1f59a070db2659a56171896be79bf869a25b604ba8cf2c13a8ce2fc114e4b1'
MODIFIED = {
    REPAIR: '1aad91e8ce91d618ad85d9165269e223dfc2606a2a1c4bafcd2051dafc8b486b',
    'cmd/scavium-faucet/.agent/rules.md': 'a8198a023ef08d2c210df1a2f895ff51ae10613bebc4a1af1bfa9f8695c2bbdb',
    'cmd/scavium-faucet/.agent/commands.md': 'c34f5e3c83d5fbf05b756b61fdaab8fb70ac158abd29f044801ade30c9ac832e',
    'cmd/scavium-faucet/internal/frontend/admin/index.html': '6e6b3d97798199ac1fc949db5b59fb8bc17990153e731a825b4721230ae783b2',
}
NEW_FILES = {
    'cmd/scavium-faucet/internal/frontend/admin/managed-lifecycle-6573.js',
    'cmd/scavium-faucet/internal/frontend/admin_lifecycle_iter6573_test.go',
    'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_transversal_iter6573_test.go',
    'scripts/check-impl26-functional-6573.sh',
    'scripts/test-impl26-iter6573-managed-admin.js',
    'scripts/impl26/verify_impl26_delivery_6573.py',
    DOC+'SCAVIUM_Faucet_Impl26_TESTNET_RC.md',
    DOC+'SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6573.log',
    *{DOC+f'SCAVIUM_Faucet_Impl26_{kind}_Corte6573.md' for kind in ('ENTREGA','PROMPT_MAESTRO','HANDOFF','PROXIMA_TAREA','X5')},
}
PREIMAGES = {ARCHIVE_PREFIX+n+'.original.txt' for n in MODIFIED}
REQUIRED = set(MODIFIED)|NEW_FILES|PREIMAGES|{AUDIT, DELTA}
safe, require, digest, check_sha = previous.safe, previous.require, previous.digest, previous.check_sha


def archive(name):
    return ARCHIVE_PREFIX+name+'.original.txt'


def read_manifest(root):
    values = {}
    for line in safe(root, MANIFEST).read_text('utf-8').splitlines():
        match = re.fullmatch(r'([a-f0-9]{64})  scavium-netgen/([A-Za-z0-9_./-]+)', line)
        require(match is not None, 'manifest_invalid', MANIFEST)
        value, name = match.groups()
        require(name not in values, 'manifest_duplicate', MANIFEST)
        values[name] = value
    require(set(values)==REQUIRED, 'manifest_inventory_mismatch', MANIFEST)
    return values


def expected_delta(manifest):
    return dict(cut=CUT, base='6572.1', base_zip_sha256=BASE_ZIP_SHA,
                base_manifest_sha256=OLD_MANIFEST_SHA,
                base_audit_bytes=OLD_AUDIT_BYTES, base_audit_sha256=OLD_AUDIT_SHA,
                modified={n:dict(previous=h,current=manifest[n],archive=archive(n)) for n,h in sorted(MODIFIED.items())},
                new_files=sorted(NEW_FILES), frozen_contract='6572 r2', historical_6571_1_original_audit_available=False)


def verification_names(root):
    return previous.verification_names(root)|REQUIRED|{MANIFEST}


def verify(root=ROOT):
    root=Path(root).resolve()
    check_sha(root,previous.MANIFEST,OLD_MANIFEST_SHA)
    audit=safe(root,AUDIT).read_bytes()
    require(digest(audit[:OLD_AUDIT_BYTES])==OLD_AUDIT_SHA,'base_audit_prefix_changed',AUDIT)
    require(audit[OLD_AUDIT_BYTES:].startswith(b'\n\n## Corte 6573'),'audit_append_missing',AUDIT)
    manifest=read_manifest(root)
    for n,h in sorted(manifest.items()):
        check_sha(root,n,h)
    for n,h in sorted(MODIFIED.items()):
        check_sha(root,archive(n),h)
        require(manifest[n]!=h,'unchanged_modified_file',n)
    require(manifest[REPAIR]==REPAIR_SEAL,'historical_test_repair_invalid',REPAIR)
    actual_delta=json.loads(safe(root,DELTA).read_text('utf-8'),object_pairs_hook=previous.previous.strict_json.unique_pairs)
    require(actual_delta==expected_delta(manifest),'delta_scope_invalid',DELTA)
    for n in sorted(n for n in REQUIRED if n.endswith('.go') and n!=REPAIR):
        data=safe(root,n).read_bytes()
        require(previous.previous.imports.normalize_import_groups(data,n)==data,'import_group_drift',n)
    # Verify the exact applied 6572.1 tree in a private historical projection.
    # Do not revert any current files or manufacture the unavailable 6571.1 audit.
    with tempfile.TemporaryDirectory(prefix='scavium-6573-shadow-') as tmp:
        shadow=Path(tmp)/'scavium-netgen'
        shadow.mkdir()
        for n in sorted(previous.verification_names(root)):
            data=safe(root,archive(n) if n in MODIFIED and n!=REPAIR else n).read_bytes()
            p=shadow/n
            p.parent.mkdir(parents=True,exist_ok=True)
            p.write_bytes(data[:OLD_AUDIT_BYTES] if n==AUDIT else data)
        old=previous.verify(shadow)
        require(old.get('status')=='PASS' and old.get('historical_6572_shadow')=='PASS' and old.get('frozen_contract')=='PASS','historical_6572_1_replay_failed')
    return dict(cut=CUT,status='PASS',verified_files=len(manifest),historical_6572_1_shadow='PASS_AFTER_AUTHENTICATED_IMPORT_REPAIR',
                historical_6572_shadow=old['historical_6572_shadow'], historical_6571_1_non_audit=old['historical_6571_1_non_audit'],
                historical_6571_1_original_audit=old['historical_6571_1_original_audit'],base_audit_prefix='PASS',
                frozen_contract='PASS',remote_side_effects=False)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6573',action='store_true',required=True)
    parser.add_argument('--repo',default=str(ROOT))
    args=parser.parse_args()
    try:
        result,rc=verify(args.repo),0
    except Exception as exc:
        result,rc=dict(cut=CUT,status='FAIL',diagnostic=getattr(exc,'details',dict(condition='verification_failed',type=type(exc).__name__,reason=str(exc)))),1
    print(json.dumps(result,sort_keys=True,indent=2))
    return rc

if __name__ == '__main__':
    sys.exit(main())
