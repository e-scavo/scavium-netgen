#!/usr/bin/env python3
"""Verify 6570 and replay the exact operator 6569.7 history independently."""
import argparse
import hashlib
import json
from pathlib import Path
import sys
import tempfile
import re
ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6569_7 as previous
CUT = '6570'
AUDIT = previous.AUDIT
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6570.txt'
DELTA = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6570.json'
ARCHIVE_PREFIX = 'docs/scavium-faucet/historical-cuts/6570/'
OLD_MANIFEST_SHA = 'abec409f87ba0fec985944bea1de510f94376b770437e8f8a9b2f55d8d1910fa'
OLD_AUDIT_BYTES = 2801552
OLD_AUDIT_SHA = '8b69986a261507ce5213e1666c4a39ca463975e732c17671d3bdaa18f2b5ee27'
MODIFIED = {'cmd/scavium-faucet/internal/app/app.go': 'f8cbf26a7e6344caf33b13a9bd4d7deb42fc989acc374b37a0a7a85e6648ba22', 'cmd/scavium-faucet/internal/chain/chain.go': '1689e713702c12af7b7e6ce6eddddc2d6acc403aaace2c952263e0ef6b4b4981', 'cmd/scavium-faucet/internal/domain/owner_catalog_iter6569.go': 'cadfb105043d702fad36a90002db954ee2ee41953cea7283d9524e80d063a518', 'cmd/scavium-faucet/internal/faucet/persistent_service.go': '2409c426d84953d72284b97d94be65724ff0cdda97164c6da916a68723c110d2', 'cmd/scavium-faucet/internal/httpapi/handler.go': 'd113bc1b3abc291ea53f9ae433ff2423ffb0e587855d87452cffd2c579f60bce', 'cmd/scavium-faucet/internal/store/sqlite/owner_catalog_iter6569.go': 'aa0f14eb74780baa27b6fe3efdb9bd83e030a996d9c298e701d9147741e6b2b0', 'cmd/scavium-faucet/internal/store/sqlite/store.go': 'be749c7c6e5fd1514a31077a556249772554c0c1d4ccd0c30bb538ca34e2b222'}
NEW_FILES = ['cmd/scavium-faucet/internal/app/registration_binding_iter6570_test.go', 'cmd/scavium-faucet/internal/domain/registration_failure_iter6570.go', 'cmd/scavium-faucet/internal/faucet/registration_trace_iter6570.go', 'cmd/scavium-faucet/internal/httpapi/registration_diagnostic_iter6570.go', 'cmd/scavium-faucet/internal/httpapi/wallet_registration_iter6570_test.go', 'cmd/scavium-faucet/internal/store/sqlite/registration_writer_iter6570_test.go', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6570.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6570.log', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_REGISTRATION_Corte6570.md', 'scripts/check-impl26-functional-6570.sh', 'scripts/impl26/focused_go_runner_6570.py', 'scripts/impl26/focused_go_selection_6570.json', 'scripts/impl26/test_verify_impl26_delivery_6570.py', 'scripts/impl26/verify_impl26_delivery_6570.py']

NEW_FILES = set(NEW_FILES)
PREIMAGES = {ARCHIVE_PREFIX + name + '.original.txt' for name in MODIFIED}
REQUIRED = set(MODIFIED) | NEW_FILES | PREIMAGES | {AUDIT, DELTA}
IntegrityError = previous.IntegrityError
require = previous.require
digest = previous.digest
safe = previous.safe
check_sha = previous.check_sha


def archive_name(name):
    return ARCHIVE_PREFIX + name + '.original.txt'


def historical_names(root):
    return previous.previous.all_verification_names(root) | previous.REQUIRED | {previous.MANIFEST, previous.REFORMATTED_BASE}


def all_verification_names(root):
    return historical_names(root) | REQUIRED | {MANIFEST}


def read_manifest(root):
    path = safe(root, MANIFEST)
    require(path.stat().st_size <= 1024*1024, 'manifest_oversize', MANIFEST)
    values = {}
    for line in path.read_text('utf-8').splitlines():
        if not line.strip() or line.startswith('#'):
            continue
        match = re.fullmatch(r'([0-9a-f]{64})  scavium-netgen/([A-Za-z0-9_./-]+)', line)
        require(match is not None, 'manifest_invalid', MANIFEST)
        value, name = match.groups()
        require(name not in values, 'manifest_duplicate', MANIFEST)
        values[name] = value
    require(set(values) == REQUIRED, 'manifest_inventory_mismatch', MANIFEST)
    return values


def unique_pairs(pairs):
    out = {}
    for k, v in pairs:
        require(k not in out, 'duplicate_delta_key', DELTA)
        out[k] = v
    return out


def expected_delta(manifest):
    return dict(cut=CUT, base='6569.7', base_manifest_sha256=OLD_MANIFEST_SHA,
                base_audit_bytes=OLD_AUDIT_BYTES, base_audit_sha256=OLD_AUDIT_SHA,
                modified={n:dict(previous=h, current=manifest[n], archive=archive_name(n)) for n,h in sorted(MODIFIED.items())},
                new_files=sorted(NEW_FILES))


def copy_history(root, history):
    for name in sorted(historical_names(root)):
        source = safe(root, archive_name(name) if name in MODIFIED else name)
        target = history / name
        target.parent.mkdir(parents=True, exist_ok=True)
        data = source.read_bytes()
        target.write_bytes(data[:OLD_AUDIT_BYTES] if name == AUDIT else data)


def verify(root=ROOT):
    root = Path(root).resolve()
    check_sha(root, previous.MANIFEST, OLD_MANIFEST_SHA)
    content = safe(root, AUDIT).read_bytes()
    require(digest(content[:OLD_AUDIT_BYTES]) == OLD_AUDIT_SHA, 'historical_audit_changed', AUDIT)
    require(content[OLD_AUDIT_BYTES:].startswith(b'\n\n## Corte 6570'), 'audit_append_missing', AUDIT)
    manifest = read_manifest(root)
    for name, value in sorted(manifest.items()):
        check_sha(root, name, value)
    for name, value in sorted(MODIFIED.items()):
        check_sha(root, archive_name(name), value)
        require(manifest[name] != value, 'modified_file_unchanged', name)
    path = safe(root, DELTA)
    require(path.stat().st_size <= 1024*1024, 'delta_oversize', DELTA)
    delta = json.loads(path.read_text('utf-8'), object_pairs_hook=unique_pairs)
    require(delta == expected_delta(manifest), 'delta_scope_invalid', DELTA)
    with tempfile.TemporaryDirectory(prefix='scavium-6570-shadow-') as tmp:
        history = Path(tmp)/'scavium-netgen'
        history.mkdir()
        copy_history(root, history)
        result = previous.verify(history)
        require(result.get('status') == 'PASS' and result.get('historical_6569_6_shadow') == 'PASS' and result.get('historical_chain') == 'PASS', 'historical_6569_7_replay_failed')
    return dict(cut=CUT,status='PASS',verified_files=len(manifest),historical_6569_7_shadow='PASS',historical_chain='PASS',historical_audit_prefix='PASS',cross_filesystem_safe=True,hardlinks_used=False,remote_side_effects=False,go_timeout_scope='one_top_level_and_all_subtests',payload_scope='wallet_registration_atomic_writer_and_production_authority_binding')


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6570',action='store_true',required=True)
    parser.add_argument('--repo',default=str(ROOT))
    args=parser.parse_args()
    try:
        result=verify(args.repo)
        rc=0
    except IntegrityError as err:
        result=dict(cut=CUT,status='FAIL',diagnostic=err.details)
        rc=1
    except Exception as err:
        result=dict(cut=CUT,status='FAIL',diagnostic=dict(condition='verification_failed',type=type(err).__name__))
        rc=1
    print(json.dumps(result,sort_keys=True,indent=2))
    return rc

if __name__ == '__main__':
    raise SystemExit(main())
