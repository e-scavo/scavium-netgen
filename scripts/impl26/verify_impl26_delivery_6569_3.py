#!/usr/bin/env python3
"""Sealed Impl26 cut 6569.3: SHA, append-only audit, precise preimages, historical replay."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6569_2 as previous

CUT = "6569.3"
AUDIT = 'docs/scavium-faucet/phasex-impl26-static-implementation-audit.md'
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.3.txt'
DELTA = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.3.json'
OLD_MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.2.txt'
OLD_MANIFEST_SHA = 'c930394043ce05462384a85a2e1c7e9ce2881dffc43a29a6734556f0d87f086d'
OLD_AUDIT_BYTES = 2791126
OLD_AUDIT_SHA = 'd5e0b85aac678998b3d5c5da1af23954ff4c19c7cf5de48f9c984b2096d3d3b4'
ARCHIVE_PREFIX = 'docs/scavium-faucet/historical-cuts/6569.3/'
EXPECTED_BASE_SHA = {'cmd/scavium-faucet/internal/admin/claim_snapshot_iter5573_test.go': '63a90cf085b9381573ac6daa2b96fb3a63e5bffa41583d22ff15f741b08e94e7',
 'cmd/scavium-faucet/internal/admin/claim_snapshot_iter5574_test.go': 'f0d4e1795067daa9d999392e775a37eba83065b150a2c73ddffdf4e48692e3d7',
 'cmd/scavium-faucet/internal/admin/token_atomic_iter4665_test.go': '49c0471beb3718fb1736b046ada481f859cc5a1e2bce035e1a8b50697c5e9178',
 'cmd/scavium-faucet/internal/chain/nonce.go': 'e344261b9dbefd44625408c768623b3b855aa11d58ab41b830f8f3be2413bbe7',
 'cmd/scavium-faucet/internal/chain/signed_reconciliation_iter80.go': '7f3dac38303dbbb70b47b7d0350930c49b84691a91e4eb47c51c20a988ddb6eb',
 'cmd/scavium-faucet/internal/chain/signed_reconciliation_report_iter81.go': '4de7761ae9c54a79dfd2acf50a6999f8b9399104c2ac0008ce0769f2e004ab93',
 'cmd/scavium-faucet/internal/store/sqlite/reconciliation_observation_audit_iter309.go': '417435c62af740628c6305c2d59d37727279bdb38454003f7a6806d04c9cdef3'}
NEW_FILES = set(('docs/scavium-faucet/SCAVIUM_Faucet_Impl26_AUDITORIA_WARNINGS_Corte6569.3.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6569.3.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6569.3.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.3.log',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.3.json',
 'scripts/check-impl26-functional-6569.3.sh',
 'scripts/impl26/verify_impl26_delivery_6569_3.py',
 'scripts/impl26/test_verify_impl26_delivery_6569_3.py'))
MODIFIED = set(EXPECTED_BASE_SHA)
REQUIRED = MODIFIED | NEW_FILES | {AUDIT} | {ARCHIVE_PREFIX + n + '.original.txt' for n in MODIFIED}

class IntegrityError(Exception):
    pass

def require(value, message):
    if not value:
        raise IntegrityError(message)

def sha_bytes(data):
    return hashlib.sha256(data).hexdigest()

def safe(root, name):
    require(isinstance(name, str) and re.fullmatch(r'[A-Za-z0-9_./-]+', name)
            and not name.startswith('/') and all(p not in ('', '.', '..') for p in name.split('/')),
            'invalid sealed path: ' + str(name))
    result = root
    for part in name.split('/'):
        result = result / part
        require(not result.is_symlink(), 'symlink forbidden: ' + name)
    require(result.is_file() and result.resolve().is_relative_to(root), 'missing file: ' + name)
    return result

def archive_name(name):
    return ARCHIVE_PREFIX + name + '.original.txt'

def read_manifest(root):
    values = {}
    require(safe(root, MANIFEST).stat().st_size < 1024 * 1024, 'oversize manifest')
    for row in safe(root, MANIFEST).read_text('utf-8').splitlines():
        if not row.strip() or row.startswith('#'):
            continue
        m = re.fullmatch(r'([0-9a-f]{64})  (scavium-netgen/[A-Za-z0-9_./-]+)', row)
        require(m is not None, 'invalid manifest row')
        digest, prefixed = m.groups()
        require(prefixed not in values, 'duplicate manifest row')
        values[prefixed] = digest
    require(set(values) == {'scavium-netgen/' + n for n in REQUIRED}, 'sealed inventory mismatch')
    return values

def shadow_previous(root, directory, check_historical=True):
    shadow = directory / 'scavium-netgen'
    shadow.mkdir(parents=True)
    # Copy only the previous sealed historical inventory, never os.link.
    for name in sorted(previous.all_verification_names(root)):
        target = shadow / name
        target.parent.mkdir(parents=True, exist_ok=True)
        source = safe(root, name)
        if name == AUDIT:
            with source.open('rb') as src, target.open('wb') as dst:
                dst.write(src.read(OLD_AUDIT_BYTES))
        else:
            # In case a new cut modifies an old sealed file, reconstruct its
            # previous bytes from the archived preimage; no shared inodes.
            if name in MODIFIED:
                source = safe(root, archive_name(name))
            shutil.copyfile(source, target)
    if check_historical:
        previous.verify(shadow)
    return shadow

def verify(root=ROOT, with_shadow=True):
    root = Path(root).resolve()
    require(root.is_dir(), 'repository missing')
    # Check previous published seals on the new tree (they must not be rewritten).
    # Previous verifier seals the complete historical audit; replay it on a
    # reconstructed shadow because the current cut appends to that file.
    require(sha_bytes(safe(root, OLD_MANIFEST).read_bytes()) == OLD_MANIFEST_SHA,
            'previous manifest changed')
    for path, digest in EXPECTED_BASE_SHA.items():
        require(sha_bytes(safe(root, archive_name(path)).read_bytes()) == digest,
                'preimage digest mismatch: ' + path)
        require(sha_bytes(safe(root, path).read_bytes()) != digest,
                'modified file left unchanged: ' + path)
    with safe(root, AUDIT).open('rb') as stream:
        prefix = stream.read(OLD_AUDIT_BYTES)
        extra = stream.read()
    require(sha_bytes(prefix) == OLD_AUDIT_SHA and extra.startswith(b'\n\n## Corte 6569.3'),
            'historical audit mutated or append missing')
    values = read_manifest(root)
    for name, digest in values.items():
        path = name.removeprefix('scavium-netgen/')
        require(sha_bytes(safe(root, path).read_bytes()) == digest, 'file digest mismatch: ' + path)
    pairs = json.loads(safe(root, DELTA).read_text('utf-8'),
                       object_pairs_hook=lambda rows: _unique_json(rows))
    require(set(pairs) == {'cut','base','base_manifest_sha256','base_audit_bytes',
                           'base_audit_sha256','changed','new_files'}, 'delta schema mismatch')
    require(pairs['cut'] == CUT and pairs['base'] == '6569.2' and
            pairs['base_manifest_sha256'] == OLD_MANIFEST_SHA and
            pairs['base_audit_bytes'] == OLD_AUDIT_BYTES and pairs['base_audit_sha256'] == OLD_AUDIT_SHA,
            'historical delta mismatch')
    require(set(pairs['changed']) == MODIFIED and pairs['new_files'] == sorted(NEW_FILES),
            'changed file set mismatch')
    for name, prev in EXPECTED_BASE_SHA.items():
        require(pairs['changed'][name] == {'previous':prev, 'current':values['scavium-netgen/'+name],
                                            'archive':archive_name(name)}, 'delta mismatch: ' + name)
    if with_shadow:
        with tempfile.TemporaryDirectory(prefix='scavium-6569.3-shadow-') as td:
            shadow_previous(root, Path(td))
    return {'cut':CUT,'status':'PASS','verified_files':len(REQUIRED),
            'historical_6569_2_shadow':'PASS' if with_shadow else 'SKIPPED',
            'historical_chain':'PASS','historical_audit_prefix':'PASS',
            'hardlinks_used':False,'cross_filesystem_safe':True,'remote_side_effects':False}

def _unique_json(rows):
    d = {}
    for key, value in rows:
        require(key not in d, 'duplicate delta JSON key')
        d[key] = value
    return d

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--check-cut-6569.3', action='store_true', required=True)
    args = parser.parse_args()
    try:
        print(json.dumps(verify(), indent=2, sort_keys=True))
    except (IntegrityError, ValueError, OSError, previous.IntegrityError) as err:
        print(json.dumps({'cut':CUT, 'status':'FAIL','reason':str(err)}, sort_keys=True))
        return 1
    return 0

if __name__ == '__main__':
    sys.exit(main())
