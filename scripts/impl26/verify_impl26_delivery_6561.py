#!/usr/bin/env python3
"""Impl26 / 6561: exact cumulative SHA256 and immutable legacy verification.

The 6560.2 delivery sealed handler.go. 6561 legitimately edits that file.
Verify the previous cut on a tiny read-only *logical shadow* built from the
sealed prior handler and audit prefix; never modify live working files.
"""
import argparse
import hashlib
import json
import shutil
from pathlib import Path
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0,str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6560 as base
from scripts.impl26 import verify_impl26_delivery_6560_1 as cut1
from scripts.impl26 import verify_impl26_delivery_6560_2 as cut2

CUT = '6561'
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6561.txt'
AUDIT = base.AUDIT
LEGACY_HANDLER = 'docs/scavium-faucet/historical-cuts/handler_corte6560_2_original.go.txt'
HANDLER = 'cmd/scavium-faucet/internal/httpapi/handler.go'
LEGACY_HANDLER_SHA = 'f6db1b8dd6f600dbd7680e31e8336aa11ba7c0e93c18f6806ead6c724fd5a1d4'
LEGACY_MANIFEST_SHA = '75e410e1f8a26c08b70822d4e85535962b280c12a1b12125acbee3894f71a837'
AUDIT_PREFIX_BYTES = 2748898
AUDIT_PREFIX_SHA = 'd6db8aee689a1f377c4cd42454161754491166672455df1b05c48137761ab9a4'
REQUIRED = {
    'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_wallet_atomic_iter5801.go',
    'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_snapshot_iter6561_test.go',
    'cmd/scavium-faucet/internal/httpapi/handler.go',
    'cmd/scavium-faucet/internal/httpapi/owner_campaign_wallet_atomic_iter5801.go',
    'cmd/scavium-faucet/internal/httpapi/owner_campaign_diagnostic_iter6561.go',
    'cmd/scavium-faucet/internal/httpapi/owner_campaign_diagnostic_iter6561_test.go',
    'scripts/impl26/inspect_owner_campaign_6561_readonly.py',
    'scripts/impl26/test_inspect_owner_campaign_6561_readonly.py',
    'scripts/impl26/verify_impl26_delivery_6561.py',
    'scripts/impl26/test_verify_impl26_delivery_6561.py',
    'scripts/check-impl26-functional-6561.sh',
    LEGACY_HANDLER,
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6561.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6561.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6561.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_POST_CAMPAIGN_503_Corte6561.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6561.log',
    AUDIT,
}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def check_prior(root):
    root = Path(root).resolve()
    base.require(base.sha(root/LEGACY_HANDLER) == LEGACY_HANDLER_SHA)
    base.require(base.sha(root/cut2.NEW) == LEGACY_MANIFEST_SHA)
    audit = root/AUDIT
    base.require(audit.is_file() and not audit.is_symlink() and audit.stat().st_size > AUDIT_PREFIX_BYTES)
    with audit.open('rb') as f:
        prefix = f.read(AUDIT_PREFIX_BYTES)
        suffix = f.read()
    base.require(digest(prefix)==AUDIT_PREFIX_SHA and b'6561' in suffix)
    # Every old manifest is interpreted by its original verifier. Only two
    # historical inputs are represented by their byte-exact sealed versions:
    # handler.go and the audit prefix. The shadow is never deployed or written
    # back to the real tree. All other paths are checked against real bytes.
    legacy_manifests = (base.OLD,base.NEW,cut1.NEW,cut2.NEW,cut1.SEALED_ORIGINAL,
                        cut2.M1_ARCH,cut2.V1_ARCH)
    names = {HANDLER, AUDIT, *legacy_manifests}
    for name in legacy_manifests[:4]:
        manifest = base.parse_manifest(root/name)
        names.update(k.removeprefix(base.ROOT_PART) for k in manifest)
    with tempfile.TemporaryDirectory(prefix='scavium-6561-history-') as tmp:
        shadow = Path(tmp)/'scavium-netgen'
        shadow.mkdir()
        for name in sorted(names):
            target = shadow / name
            target.parent.mkdir(parents=True,exist_ok=True)
            if name == HANDLER:
                target.write_bytes((root/LEGACY_HANDLER).read_bytes())
            elif name == AUDIT:
                target.write_bytes(prefix)
            else:
                source = root/name
                base.require(source.is_file() and not source.is_symlink() and source.resolve().is_relative_to(root))
                shutil.copyfile(source, target)  # independent across filesystems
        base.require(cut2.verify(shadow)['status']=='PASS')
    return True


def verify(repo):
    root = Path(repo).resolve()
    base.require(root.is_dir())
    # A newer sealed maintenance cut may replace this cut's own validator and
    # audit footer. It must validate that reconciliation instead of comparing
    # its files against a manifest intentionally frozen at 6561.
    if (root / 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6561_1.txt').is_file():
        from scripts.impl26 import verify_impl26_delivery_6561_1 as repair
        return repair.verify(root)
    check_prior(root)
    entries = base.parse_manifest(root/MANIFEST)
    base.require(set(entries)=={base.ROOT_PART+x for x in REQUIRED})
    base.check_entries(root,entries)
    return {'cut':CUT,'status':'PASS','verified_files':len(entries),
            'historical_6560_2_shadow_verification':'PASS',
            'historical_handler_original_sealed':True,
            'audit_append_only':'PASS', 'remote_side_effects':False}


def main(argv=None):
    ap=argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--check-cut-6561',required=True,action='store_true')
    ap.add_argument('--repo',default=str(ROOT))
    a=ap.parse_args(argv)
    try:
        result=verify(a.repo)
    except (OSError,ValueError,UnicodeError,base.IntegrityError,KeyError,TypeError) as err:
        result={'cut':CUT,'status':'FAIL','reason':'6561 SHA256 or sealed-history verification failed','remote_side_effects':False}
    print(json.dumps(result,sort_keys=True,indent=2))
    return 0 if result['status']=='PASS' else 1

if __name__=='__main__':
    sys.exit(main())
