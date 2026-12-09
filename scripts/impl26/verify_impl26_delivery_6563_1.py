#!/usr/bin/env python3
"""Impl26 cut 6563.1: exact import-group reconciliation on operator ZIP.

Does not use hardlinks, mutate working files, or contact the service/network.
Replays original 6563 verifier on independent byte-copy shadow with archived
preimages and the exactly preserved historical audit prefix.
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
from scripts.impl26 import verify_impl26_delivery_6563 as old
from scripts.impl26 import verify_impl26_delivery_6562_1 as prior
from scripts.impl26 import verify_impl26_delivery_6562 as core

CUT = '6563.1'
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6563_1.txt'
RECONCILIATION = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_RECONCILIACION_Corte6563_1.json'
OLD_MANIFEST = old.MANIFEST
OLD_MANIFEST_SHA = '2309276e6594235b5b975ca19a9bf904b17303cf8a2ee95e8ef28bf529a845fd'
AUDIT = core.AUDIT
OLD_AUDIT_BYTES = 2763470
OLD_AUDIT_SHA = 'cef431fa79efb87d12f1c0846fc6173811026d27136980c1084281c0ff160318'
GO = 'cmd/scavium-faucet/internal/httpapi/campaign_funding_diagnostic_iter6563_test.go'
OLD_VERIFIER = 'scripts/impl26/verify_impl26_delivery_6563.py'
OLD_TEST = 'scripts/impl26/test_verify_impl26_delivery_6563.py'
OLD_GO_SHA = '434a5f6c905c33dda54ed62c05386a0e6241c6f9ad8624735f788102d5a2887e'
NEW_GO_SHA = 'ca4714f06ab150b85fa35617ceb622d44e954c58555fb007f634315aec241021'
OLD_VERIFIER_SHA = '90454b719ee3c91963fc17058cb7aac483ccf790e416329707be2988fed56eed'
ARCHIVE_PREFIX = 'docs/scavium-faucet/historical-cuts/6563-1/'
REPLACED = {GO, OLD_VERIFIER, OLD_TEST}


def archive_name(name):
    return ARCHIVE_PREFIX + name + '.original.txt'


def overrides():
    return {name: archive_name(name) for name in REPLACED}


REQUIRED = {
    *REPLACED,
    *(archive_name(name) for name in REPLACED),
    'scripts/impl26/verify_impl26_delivery_6563_1.py',
    'scripts/impl26/test_verify_impl26_delivery_6563_1.py',
    'scripts/check-impl26-functional-6563-1.sh',
    RECONCILIATION,
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6563_1.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6563_1.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6563_1.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6563_1.log',
    AUDIT,
}


def require(ok):
    core.require(ok)


def secure_path(root, name):
    return core.secure_path(root, name)


def sha_bytes(blob):
    return hashlib.sha256(blob).hexdigest()


def check_history(root):
    require(core.sha_file(secure_path(root, OLD_MANIFEST)) == OLD_MANIFEST_SHA)
    manifest = core.read_manifest(root, OLD_MANIFEST)
    require(set(manifest) == {core.ROOT_PART + f for f in old.REQUIRED})
    require(manifest[core.ROOT_PART + AUDIT] == OLD_AUDIT_SHA)
    require(manifest[core.ROOT_PART + GO] == OLD_GO_SHA)
    require(manifest[core.ROOT_PART + OLD_VERIFIER] == OLD_VERIFIER_SHA)
    change = json.loads(secure_path(root, RECONCILIATION).read_text('utf-8'))
    require(change['cut'] == CUT and change['previous_manifest_sha256'] == OLD_MANIFEST_SHA)
    require(change['previous_audit_bytes'] == OLD_AUDIT_BYTES)
    require(change['previous_audit_sha256'] == OLD_AUDIT_SHA)
    require(set(change['changed']) == REPLACED)
    for name in sorted(REPLACED):
        archived = secure_path(root, archive_name(name)).read_bytes()
        current = secure_path(root, name).read_bytes()
        require(sha_bytes(archived) == manifest[core.ROOT_PART + name])
        require(change['changed'][name] == {'previous': sha_bytes(archived), 'current': sha_bytes(current)})
        require(archived != current)
    require(sha_bytes(secure_path(root, GO).read_bytes()) == NEW_GO_SHA)
    require(prior.verify_imports_only(secure_path(root, archive_name(GO)).read_bytes(),
                                      secure_path(root, GO).read_bytes()))
    # All other files from original manifest remain unchanged, no SHA bypass.
    for name, digest in manifest.items():
        relative = name.removeprefix(core.ROOT_PART)
        if relative in REPLACED or relative == AUDIT:
            continue
        require(core.sha_file(secure_path(root, relative)) == digest)
    with secure_path(root, AUDIT).open('rb') as f:
        prefix = f.read(OLD_AUDIT_BYTES)
        suffix = f.read()
    require(sha_bytes(prefix) == OLD_AUDIT_SHA and b'6563.1' in suffix)
    names = (core.historical_filenames(root) | core.REQUIRED | prior.REQUIRED |
             old.REQUIRED | {core.MANIFEST, prior.MANIFEST, old.MANIFEST, AUDIT})
    with tempfile.TemporaryDirectory(prefix='scavium-6563-1-history-') as tmp:
        shadow = Path(tmp) / 'scavium-netgen'
        shadow.mkdir()
        core.copy_tree(root, shadow, names, overrides(), OLD_AUDIT_BYTES)
        require(old.verify(shadow)['status'] == 'PASS')
    return True


def verify(repo):
    root = Path(repo).resolve()
    require(root.is_dir())
    values = core.read_manifest(root, MANIFEST)
    require(set(values) == {core.ROOT_PART + name for name in REQUIRED})
    for name, digest in values.items():
        require(core.sha_file(secure_path(root, name.removeprefix(core.ROOT_PART))) == digest)
    check_history(root)
    return {
        'cut': CUT,
        'status': 'PASS',
        'verified_files': len(values),
        'import_group_only_reconciled_files': 1,
        'historical_6563_shadow': 'PASS',
        'historical_6562_1_chain': 'PASS',
        'historical_audit_prefix': 'PASS',
        'cross_filesystem_safe': True,
        'remote_side_effects': False,
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6563-1', required=True, action='store_true')
    parser.add_argument('--repo', default=str(ROOT))
    args = parser.parse_args(argv)
    try:
        result = verify(args.repo)
    except (OSError, ValueError, UnicodeError, KeyError, TypeError,
            core.IntegrityError, AssertionError):
        result = {'cut': CUT, 'status': 'FAIL',
                  'reason': '6563.1 SHA256/reconciliation/append-only verification failed',
                  'remote_side_effects': False}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1


if __name__ == '__main__':
    raise SystemExit(main())
