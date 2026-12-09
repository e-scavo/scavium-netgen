#!/usr/bin/env python3
"""Impl26 PhaseX cut 6563: exact source, historical SHA256, audit append-only.

This validator intentionally uses byte copies instead of hardlinks, so it
works when /tmp and the source tree reside on different filesystems. It never
changes source, tests, SQLite, network state, wallets or TESTNET services.
"""

import argparse
import hashlib
import json
from pathlib import Path
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6562_1 as previous
from scripts.impl26 import verify_impl26_delivery_6562 as core

CUT = '6563'
ROOT_PART = core.ROOT_PART
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6563.txt'
PRIOR_MANIFEST = previous.MANIFEST
PRIOR_MANIFEST_SHA = '376f43e2e9cec6573087f7f8ce89f5ae30af67e22af7786ff7a5fb0e68daabc6'
AUDIT = core.AUDIT
PRIOR_AUDIT_SIZE = 2759833
PRIOR_AUDIT_SHA = 'db56e01c1d9b509683b613a561e2368e0f8aad890c4e102f70127e1cfbbacfd5'
ARCHIVE_PREFIX = 'docs/scavium-faucet/historical-cuts/6563/'

REPLACED = {
    'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go',
    'scripts/impl26/verify_impl26_delivery_6562_1.py',
    'scripts/impl26/test_verify_impl26_delivery_6562_1.py',
}


def archive_name(name):
    return ARCHIVE_PREFIX + name + '.original.txt'


def overrides():
    return {name: archive_name(name) for name in REPLACED}


REQUIRED = {
    *REPLACED,
    *(archive_name(name) for name in REPLACED),
    'cmd/scavium-faucet/internal/httpapi/campaign_funding_diagnostic_iter6563_test.go',
    'cmd/scavium-faucet/internal/httpapi/campaign_funding_owner_isolation_iter6563_test.go',
    'scripts/check-impl26-functional-6563.sh',
    'scripts/impl26/inspect_distributor_6563_readonly.py',
    'scripts/impl26/test_verify_impl26_delivery_6563.py',
    'scripts/impl26/verify_impl26_delivery_6563.py',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6563.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6563.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6563.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6563.log',
    AUDIT,
}


def secure_path(root, name):
    return core.secure_path(root, name)


def require(ok):
    core.require(ok)


def sha_bytes(blob):
    return hashlib.sha256(blob).hexdigest()


def check_history(root):
    require(core.sha_file(secure_path(root, PRIOR_MANIFEST)) == PRIOR_MANIFEST_SHA)
    old = core.read_manifest(root, PRIOR_MANIFEST)
    require(set(old) == {ROOT_PART + key for key in previous.REQUIRED})
    require(old[ROOT_PART + AUDIT] == PRIOR_AUDIT_SHA)
    for key, expected in old.items():
        name = key.removeprefix(ROOT_PART)
        if name == AUDIT:
            continue
        actual = archive_name(name) if name in REPLACED else name
        require(core.sha_file(secure_path(root, actual)) == expected)
    audit = secure_path(root, AUDIT)
    require(audit.stat().st_size > PRIOR_AUDIT_SIZE)
    with audit.open('rb') as f:
        require(sha_bytes(f.read(PRIOR_AUDIT_SIZE)) == PRIOR_AUDIT_SHA)
        require(b'6563' in f.read())
    names = (core.historical_filenames(root) | core.REQUIRED | previous.REQUIRED |
             {core.MANIFEST, previous.MANIFEST, AUDIT})
    with tempfile.TemporaryDirectory(prefix='scavium-6563-history-') as tmp:
        shadow = Path(tmp) / 'scavium-netgen'
        shadow.mkdir()
        core.copy_tree(root, shadow, names, overrides(), PRIOR_AUDIT_SIZE)
        require(previous.verify(shadow)['status'] == 'PASS')
    return True


def verify(repo):
    root = Path(repo).resolve()
    # The current 6563.1 cut seals an import-only regrouping of one Go test.
    # The historical 6563 shadow does not contain this newer manifest.
    if (root / 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6563_1.txt').is_file():
        from scripts.impl26 import verify_impl26_delivery_6563_1 as successor
        return successor.verify(root)
    require(root.is_dir())
    manifest = core.read_manifest(root, MANIFEST)
    require(set(manifest) == {ROOT_PART + name for name in REQUIRED})
    for name, expected in manifest.items():
        require(core.sha_file(secure_path(root, name.removeprefix(ROOT_PART))) == expected)
    check_history(root)
    return {
        'cut': CUT,
        'status': 'PASS',
        'verified_files': len(manifest),
        'archived_historical_preimages': len(REPLACED),
        'historical_6562_1_shadow': 'PASS',
        'historical_audit_prefix': 'PASS',
        'cross_filesystem_safe': True,
        'remote_side_effects': False,
    }


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--check-cut-6563', action='store_true', required=True)
    p.add_argument('--repo', default=str(ROOT))
    args = p.parse_args(argv)
    try:
        result = verify(args.repo)
    except (OSError, ValueError, UnicodeError, KeyError, TypeError,
            core.IntegrityError, AssertionError):
        result = {'cut': CUT, 'status': 'FAIL',
                  'reason': '6563 SHA256/historical audit verification failed',
                  'remote_side_effects': False}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1


if __name__ == '__main__':
    raise SystemExit(main())
