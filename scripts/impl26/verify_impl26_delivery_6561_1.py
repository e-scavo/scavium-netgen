#!/usr/bin/env python3
"""Impl26 / 6561.1: cross-device temporary copy repair with sealed 6561 history.

Never modify live files. The original 6561 verifier and tests are archived
byte-for-byte; only their exact approved replacements are accepted. Every
other 6561 source remains checked against the immutable original manifest.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6560 as base
from scripts.impl26 import verify_impl26_delivery_6561 as prior

CUT = '6561.1'
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6561_1.txt'
ORIGINAL_MANIFEST = prior.MANIFEST
ORIGINAL_MANIFEST_SHA = '3a86656a4d8bf561cfbc08638bccec89dab1a9d6912bb9181c6f5d271831f9ef'
ORIGINAL_AUDIT_BYTES = 2751082
ORIGINAL_AUDIT_SHA = '85ca1c1312dde05b2272bc5f9967a3b7466d159aa6c7a476d530e5952e5270cc'

# Fully explicit, fixed allowlist of the only two altered original 6561 files.
REPAIRS = {
    'scripts/impl26/verify_impl26_delivery_6561.py': (
        'docs/scavium-faucet/historical-cuts/verify_impl26_delivery_6561_original.py.txt',
        'b029ed36be7332180892c3439c49a0827d4be9d4855a028b5f01da7b463ddffe',
        '1d32460f216ab2b2c8a6bdcbf44780ded36097a86c33aeccbc08e9b49e9d3713',
    ),
    'scripts/impl26/test_verify_impl26_delivery_6561.py': (
        'docs/scavium-faucet/historical-cuts/test_verify_impl26_delivery_6561_original.py.txt',
        'd6ecf34bf0db12569a82be80d141f1821777c8de2a95355e4af46b2d29d0fd52',
        'b74100b532f61f3deec88dcb04b08baa30c76eb0cac633b2c6e49bb38ccbe0dc',
    ),
}
REQUIRED = {
    *REPAIRS,
    *(entry[0] for entry in REPAIRS.values()),
    'scripts/impl26/verify_impl26_delivery_6561_1.py',
    'scripts/impl26/test_verify_impl26_delivery_6561_1.py',
    'scripts/check-impl26-functional-6561-1.sh',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6561_1.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6561_1.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6561_1.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6561_1.log',
    prior.AUDIT,
}


def require_file(root, name):
    """Reject absent, symlink or path-escape even for archival evidence."""
    path = root / name
    base.require(path.is_file() and not path.is_symlink() and
                 path.resolve().is_relative_to(root))
    return path


def check_history(repo):
    root = Path(repo).resolve()
    base.require(root.is_dir())
    base.require(base.sha(require_file(root, ORIGINAL_MANIFEST)) == ORIGINAL_MANIFEST_SHA)
    old = base.parse_manifest(root / ORIGINAL_MANIFEST)
    base.require(set(old) == {base.ROOT_PART + key for key in prior.REQUIRED})
    old_audit_key = base.ROOT_PART + prior.AUDIT
    base.require(old[old_audit_key] == ORIGINAL_AUDIT_SHA)
    for key, (archive, old_sha, current_sha) in REPAIRS.items():
        base.require(old[base.ROOT_PART + key] == old_sha)
        base.require(base.sha(require_file(root, archive)) == old_sha)
        base.require(base.sha(require_file(root, key)) == current_sha)
    # Audit is append-only. Reject even one changed historical byte.
    audit = require_file(root, prior.AUDIT)
    base.require(audit.stat().st_size > ORIGINAL_AUDIT_BYTES)
    with audit.open('rb') as stream:
        prefix = stream.read(ORIGINAL_AUDIT_BYTES)
        suffix = stream.read()
    base.require(hashlib.sha256(prefix).hexdigest() == ORIGINAL_AUDIT_SHA)
    base.require(b'6561.1' in suffix)
    excluded = {old_audit_key, *(base.ROOT_PART + key for key in REPAIRS)}
    base.check_entries(root, {name: digest for name, digest in old.items()
                              if name not in excluded})
    # The former 6560.2 history is still checked using the exact archived
    # handler and the original sealed audit prefix. The shadow is byte-copied
    # and thus works even when /tmp and the source are on different devices.
    prior.check_prior(root)
    return True


def verify(repo):
    root = Path(repo).resolve()
    check_history(root)
    entries = base.parse_manifest(require_file(root, MANIFEST))
    base.require(set(entries) == {base.ROOT_PART + item for item in REQUIRED})
    base.check_entries(root, entries)
    return {
        'cut': CUT,
        'status': 'PASS',
        'verified_files': len(entries),
        'historical_6561_original_manifest_sealed': True,
        'historical_6561_original_scripts_archived': True,
        'historical_6560_2_shadow_verification': 'PASS',
        'audit_append_only': 'PASS',
        'cross_filesystem_safe': True,
        'remote_side_effects': False,
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6561-1', required=True, action='store_true')
    parser.add_argument('--repo', default=str(ROOT))
    args = parser.parse_args(argv)
    try:
        result = verify(args.repo)
    except (OSError, ValueError, UnicodeError, KeyError, TypeError,
            base.IntegrityError):
        result = {'cut': CUT, 'status': 'FAIL',
                  'reason': '6561.1 SHA256 or sealed-history verification failed',
                  'remote_side_effects': False}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
