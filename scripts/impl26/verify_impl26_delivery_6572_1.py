#!/usr/bin/env python3
"""Verify the 6572.1 delta and BOTH branches carried by the applied 6572 ZIP."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6572 as previous
from scripts.impl26 import verify_impl26_delivery_6571_1 as sibling
from scripts.impl26 import focused_go_runner_6572_1 as focal

CUT = '6572.1'
DOC = 'docs/scavium-faucet/'
AUDIT = previous.AUDIT
MANIFEST = DOC+'SCAVIUM_Faucet_Impl26_SHA256_Corte6572.1.txt'
DELTA = DOC+'SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6572.1.json'
ARCHIVE_PREFIX = DOC+'historical-cuts/6572.1/'
BASE_ZIP_SHA = '04a1e8a6403e095e8830577d6051f4ba885941c8f4e37cdc998f781d7b390fc2'
OLD_MANIFEST_SHA = '69e98ec10a6a96baa3480f136ab559223d91055174ccdf7ebe87a2a961604eb6'
OLD_AUDIT_BYTES = 2808725
OLD_AUDIT_SHA = '5ad34e3287178310a855694b9e71ec7150914b97f39b7be04829516abc392464'
SIBLING_MANIFEST_SHA = '92536a6de7208fdf76fa13fdf11dda060294d98466ad7020c21cc9412e591e10'
SIBLING_AUDIT_SHA = '47703414bb330b555ed5f3cb6be47952eff3e268490ecba19777ba556624d679'
MODIFIED = {
    'cmd/scavium-faucet/.agent/rules.md': '85215bd4a4d3b9771259080878d065ce61d2f24e3972ea6b01922ebfbffaad09',
    'cmd/scavium-faucet/.agent/commands.md': '40bec90a6e00e1da54304f1490b58d26f314c869ffe6d9da8563b1063a8b3efc',
    'cmd/scavium-faucet/internal/httpapi/logging.go': '200bb85a11df67976df5f134347e65630cbd0debd054296cd6598b970bdb8ccd',
    'cmd/scavium-faucet/internal/worker/worker.go': '64b1dbcdebeb7c816e7616b85a2ad6c7a056dd3a036011ff1de220d6f9eccbc2',
    'cmd/scavium-faucet/internal/store/sqlite/store.go': '151ab8eb1648ddb73121d263b87e435bedcb92a5215f884e0936882cc364d406',
    'cmd/scavium-faucet/internal/store/sqlite/exclusive_payout_reservation_iter95.go': 'ff9de4c430f2ec5b050a8e291c7f749bbd4a2a943c9b49cf7cef1f031ced51a9',
}
NEW_FILES = {
    'cmd/scavium-faucet/internal/domain/queue_contention_iter6572_1.go',
    'cmd/scavium-faucet/internal/worker/queue_contention_iter6572_1.go',
    'cmd/scavium-faucet/internal/worker/queue_contention_iter6572_1_test.go',
    'cmd/scavium-faucet/internal/store/sqlite/queue_contention_iter6572_1.go',
    'cmd/scavium-faucet/internal/store/sqlite/queue_contention_iter6572_1_test.go',
    'cmd/scavium-faucet/internal/store/sqlite/worker_queue_contention_iter6572_1_test.go',
    'cmd/scavium-faucet/internal/app/worker_queue_contention_iter6572_1_test.go',
    'cmd/scavium-faucet/internal/httpapi/campaign_compatibility_log_iter6572_1_test.go',
    'scripts/check-impl26-functional-6572.1.sh',
    'scripts/impl26/focused_go_runner_6572_1.py',
    'scripts/impl26/focused_go_selection_6572_1.json',
    'scripts/impl26/verify_impl26_delivery_6572_1.py',
    'scripts/impl26/test_verify_impl26_delivery_6572_1.py',
    *{DOC+f'SCAVIUM_Faucet_Impl26_{kind}_Corte6572.1.md' for kind in (
        'ENTREGA','AUDITORIA_SQLITE','PROMPT_MAESTRO','HANDOFF','PROXIMA_TAREA','X5','WALLET_ACEPTACION')},
    DOC+'SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6572.1.log',
}
PREIMAGES = {ARCHIVE_PREFIX+n+'.original.txt' for n in MODIFIED}
REQUIRED = set(MODIFIED)|NEW_FILES|PREIMAGES|{AUDIT, DELTA}
safe, require, digest, check_sha = previous.safe, previous.require, previous.digest, previous.check_sha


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


def archive(name):
    return ARCHIVE_PREFIX+name+'.original.txt'


def expected_delta(manifest):
    return dict(cut=CUT, base='6572', base_zip_sha256=BASE_ZIP_SHA,
                base_manifest_sha256=OLD_MANIFEST_SHA,
                base_audit_bytes=OLD_AUDIT_BYTES, base_audit_sha256=OLD_AUDIT_SHA,
                modified={n:dict(previous=h,current=manifest[n],archive=archive(n))
                          for n,h in sorted(MODIFIED.items())},
                new_files=sorted(NEW_FILES), sibling_6571_1_manifest_sha256=SIBLING_MANIFEST_SHA,
                sibling_6571_1_original_audit_sha256=SIBLING_AUDIT_SHA,
                sibling_6571_1_original_audit_available=False)


def verification_names(root):
    return previous.all_verification_names(root)|sibling.all_verification_names(root)|REQUIRED|{MANIFEST}


def verify(root=ROOT):
    root=Path(root).resolve()
    check_sha(root,previous.MANIFEST,OLD_MANIFEST_SHA)
    check_sha(root,sibling.MANIFEST,SIBLING_MANIFEST_SHA)
    audit=safe(root,AUDIT).read_bytes()
    require(digest(audit[:OLD_AUDIT_BYTES])==OLD_AUDIT_SHA,'base_audit_prefix_changed',AUDIT)
    require(audit[OLD_AUDIT_BYTES:].startswith(b'\n\n## Corte 6572.1'),'audit_append_missing',AUDIT)

    manifest=read_manifest(root)
    for n,h in sorted(manifest.items()):
        check_sha(root,n,h)
    for n,h in sorted(MODIFIED.items()):
        check_sha(root,archive(n),h)
        require(manifest[n]!=h,'unchanged_modified_file',n)
    require(json.loads(safe(root,DELTA).read_text('utf-8'),object_pairs_hook=previous.strict_json.unique_pairs)==expected_delta(manifest),'delta_scope_invalid',DELTA)
    for n in sorted(n for n in REQUIRED if n.endswith('.go')):
        data=safe(root,n).read_bytes()
        require(previous.imports.normalize_import_groups(data,n)==data,'import_group_drift',n)

    # This operator ZIP merges two siblings originally sealed against 6571.
    # Prove every 6571.1 manifest entry except the missing original audit file.
    # Neither its 15 current tests nor its original manifest are modified.
    sm=sibling.read_manifest(root)
    require(sm[AUDIT]==SIBLING_AUDIT_SHA,'sibling_audit_seal_changed',AUDIT)
    for n,h in sorted(sm.items()):
        if n!=AUDIT:
            check_sha(root,n,h)
    require(json.loads(safe(root,sibling.DELTA).read_text('utf-8'),object_pairs_hook=previous.strict_json.unique_pairs)==sibling.expected_delta(sm),'sibling_delta_scope_invalid')
    for n,h in sibling.MODIFIED.items():
        check_sha(root,sibling.archive_name(n),h)

    # Replay 6572 exactly as sealed: use the applied 6572 prefix and our own
    # preimages; for ONLY the 15 sibling tests use the authenticated 6571.1
    # preimages. The old verifier then recursively validates the earlier cuts.
    with tempfile.TemporaryDirectory(prefix='scavium-6572-1-shadow-') as tmp:
        shadow=Path(tmp)/'scavium-netgen'
        shadow.mkdir()
        for n in sorted(previous.all_verification_names(root)):
            source=archive(n) if n in MODIFIED else sibling.archive_name(n) if n in sibling.MODIFIED else n
            data=safe(root,source).read_bytes()
            p=shadow/n
            p.parent.mkdir(parents=True,exist_ok=True)
            p.write_bytes(data[:OLD_AUDIT_BYTES] if n==AUDIT else data)
        result=previous.verify(shadow)
        require(result.get('status')=='PASS' and result.get('historical_chain')=='PASS' and result.get('frozen_contract')=='PASS','historical_6572_replay_failed')

    groups=focal.selection(safe(root,'scripts/impl26/focused_go_selection_6572_1.json'))
    require(sum(len(g['expected']) for g in groups)==99,'focal_inventory_drift')
    return dict(cut=CUT,status='PASS',verified_files=len(manifest),historical_6572_shadow='PASS',
                historical_6571_1_non_audit_entries=len(sm)-1,historical_6571_1_non_audit='PASS',
                historical_6571_1_original_audit='UNAVAILABLE_IN_OPERATOR_BASE',
                historical_6571_1_original_audit_sha256=SIBLING_AUDIT_SHA,
                base_audit_prefix='PASS',frozen_contract='PASS',focal_inventory=99,remote_side_effects=False)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6572.1',action='store_true',required=True)
    parser.add_argument('--repo',default=str(ROOT))
    args=parser.parse_args()
    try:
        result,rc=verify(args.repo),0
    except Exception as exc:
        result,rc=dict(cut=CUT,status='FAIL',diagnostic=getattr(exc,'details',dict(condition='verification_failed',type=type(exc).__name__,reason=str(exc)))),1
    print(json.dumps(result,sort_keys=True,indent=2))
    return rc

if __name__=='__main__':
    sys.exit(main())
