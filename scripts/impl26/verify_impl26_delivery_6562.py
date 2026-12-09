#!/usr/bin/env python3
"""Impl26 / 6562: exact delivered-file SHA256, archived preimage, historical verifier.

Uses isolated byte copies (never hardlinks) to verify prior cuts when new Go
sources legitimately supersede their former exact SHA256. No remote effects.
"""
import argparse
import hashlib
import json
import re
from pathlib import Path
import shutil
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6561_1 as previous

CUT = '6562'
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6562.txt'
DELTA = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_DELTA_Corte6562.json'
OLD_MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6561_1.txt'
OLD_MANIFEST_SHA = '084c6473e053e33396ed7d27fdfcf5d61141f1ff697fc060540086a624f02d23'
AUDIT = 'docs/scavium-faucet/phasex-impl26-static-implementation-audit.md'
OLD_AUDIT_BYTES = 2752879
OLD_AUDIT_SHA = '5eaeaeb13d61435d1915795fddab10f6b8f2533a9fc4f141ece295111ccce94a'
ROOT_PART = 'scavium-netgen/'

# Exact bounded list, embedded before the manifest is generated. New names
# cannot be invented by changing the manifest or the delta file alone.
REQUIRED = {
    'cmd/scavium-faucet/internal/app/app.go',
    'cmd/scavium-faucet/internal/chain/chain.go',
    'cmd/scavium-faucet/internal/chain/erc20_receipt_6562.go',
    'cmd/scavium-faucet/internal/chain/erc20_receipt_iter6562_test.go',
    'cmd/scavium-faucet/internal/chain/sender.go',
    'cmd/scavium-faucet/internal/chain/watcher.go',
    'cmd/scavium-faucet/internal/faucet/persistent_service.go',
    'cmd/scavium-faucet/internal/funding/models.go',
    'cmd/scavium-faucet/internal/funding/service.go',
    'cmd/scavium-faucet/internal/funding/verify.go',
    'cmd/scavium-faucet/internal/funding/verify_iter6562_test.go',
    'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go',
    'cmd/scavium-faucet/internal/httpapi/campaign_funding_iter6562_test.go',
    'cmd/scavium-faucet/internal/httpapi/handler.go',
    'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go',
    'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_iter6562_test.go',
    'cmd/scavium-faucet/internal/store/sqlite/store.go',
    'cmd/scavium-faucet/migrations/112_owner_campaign_funding_6562.sql',
    'cmd/scavium-faucet/migrations/113_owner_campaign_funding_gate_6562.sql',
    'scripts/check-impl26-functional-6562.sh',
    'scripts/impl26/verify_impl26_delivery_6562.py',
    'scripts/impl26/test_verify_impl26_delivery_6562.py',
    DELTA,
    AUDIT,
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_FUNDING_WALLET_API_Corte6562.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6562.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6562.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6562.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6562.log',
    # Exactly seven overwritten 6561.1 Go sources are archived byte-for-byte.
    'docs/scavium-faucet/historical-cuts/6562/cmd/scavium-faucet/internal/app/app.go.original.txt',
    'docs/scavium-faucet/historical-cuts/6562/cmd/scavium-faucet/internal/chain/chain.go.original.txt',
    'docs/scavium-faucet/historical-cuts/6562/cmd/scavium-faucet/internal/chain/sender.go.original.txt',
    'docs/scavium-faucet/historical-cuts/6562/cmd/scavium-faucet/internal/chain/watcher.go.original.txt',
    'docs/scavium-faucet/historical-cuts/6562/cmd/scavium-faucet/internal/faucet/persistent_service.go.original.txt',
    'docs/scavium-faucet/historical-cuts/6562/cmd/scavium-faucet/internal/httpapi/handler.go.original.txt',
    'docs/scavium-faucet/historical-cuts/6562/cmd/scavium-faucet/internal/store/sqlite/store.go.original.txt',
}

class IntegrityError(Exception):
    pass

def require(ok):
    if not ok:
        raise IntegrityError('impl26 6562 SHA256/append-only verification failed')

def sha_bytes(content):
    return hashlib.sha256(content).hexdigest()

def secure_path(root, relative):
    require(isinstance(relative, str) and relative and not relative.startswith('/')
            and '..' not in Path(relative).parts and '\\' not in relative)
    target = root / relative
    require(target.is_file() and not target.is_symlink() and
            target.resolve().is_relative_to(root.resolve()))
    return target

def sha_file(path):
    with path.open('rb') as f:
        h = hashlib.sha256()
        for chunk in iter(lambda: f.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()

def read_manifest(root, name):
    # The 6560 parser deliberately allowed only old package locations. New
    # funding/chain/app paths require a distinct canonical parser, while
    # historical manifests are still replayed by their exact old verifier.
    raw = secure_path(root, name)
    require(raw.stat().st_size <= 1024 * 1024)
    pattern = re.compile(r'^([0-9a-f]{64})  (scavium-netgen/[A-Za-z0-9_.\-/]+)$')
    values = {}
    for line in raw.read_text('utf-8').splitlines():
        if not line.strip() or line.startswith('#'):
            continue
        found = pattern.fullmatch(line)
        require(found is not None)
        digest, key = found.groups()
        require(key not in values and '..' not in Path(key).parts)
        values[key] = digest
    require(bool(values))
    return values

def historical_filenames(root):
    # Source-controlled manifest names are fixed by prior deliveries, and
    # each listed file is checked for non-symlink identity before use.
    base = root / 'docs/scavium-faucet'
    relevant = ('Corte6559', 'Corte6560', 'Corte6561')
    manifest_names = [p.relative_to(root).as_posix() for p in base.glob('*SHA256_Corte*.txt')
                      if p.is_file() and not p.is_symlink()
                      and any(cut in p.name for cut in relevant)
                      and not p.name.endswith('Corte6562.txt')]
    names = {OLD_MANIFEST, AUDIT, *manifest_names}
    for name in sorted(manifest_names):
        values = read_manifest(root, name)
        names.update(key.removeprefix(ROOT_PART) for key in values if key.startswith(ROOT_PART))
    # Prior check_prior also uses these source files and archival originals.
    names.update({'scripts/impl26/verify_impl26_delivery_6561.py',
                  'scripts/impl26/verify_impl26_delivery_6560.py',
                  'scripts/impl26/verify_impl26_delivery_6560_1.py',
                  'scripts/impl26/verify_impl26_delivery_6560_2.py',
                  'scripts/impl26/verify_impl26_delivery_6561_1.py'})
    return names

def copy_tree(root, out, names, overrides=None, audit_limit=None):
    overrides = overrides or {}
    for name in sorted(names):
        source = secure_path(root, overrides.get(name, name))
        target = out / name
        target.parent.mkdir(parents=True, exist_ok=True)
        if name == AUDIT and audit_limit is not None:
            with source.open('rb') as inp, target.open('wb') as dst:
                dst.write(inp.read(audit_limit))
        else:
            shutil.copyfile(source, target)  # safe on different devices

def verify_history(root, delta):
    require(sha_file(secure_path(root, OLD_MANIFEST)) == OLD_MANIFEST_SHA)
    old_audit = secure_path(root, AUDIT)
    require(old_audit.stat().st_size > OLD_AUDIT_BYTES)
    with old_audit.open('rb') as f:
        require(sha_bytes(f.read(OLD_AUDIT_BYTES)) == OLD_AUDIT_SHA)
        require(b'6562' in f.read())
    require(delta['base_manifest'] == OLD_MANIFEST and
            delta['base_manifest_sha256'] == OLD_MANIFEST_SHA and
            delta['base_audit_prefix_bytes'] == OLD_AUDIT_BYTES and
            delta['base_audit_prefix_sha256'] == OLD_AUDIT_SHA)
    mod = delta['modified_sources']
    expected_modified = {name for name in REQUIRED if name.startswith('cmd/')
                         and name in mod}
    require(len(expected_modified) == 7 and set(mod) == expected_modified)
    overrides = {}
    for original, info in sorted(mod.items()):
        archive = info['archive']
        require(archive in REQUIRED and archive.endswith(original+'.original.txt'))
        require(sha_file(secure_path(root, archive)) == info['original_sha256'])
        require(sha_file(secure_path(root, original)) == info['new_sha256'])
        overrides[original] = archive
    original_manifest = read_manifest(root, OLD_MANIFEST)
    for name, old_sha in original_manifest.items():
        local = name.removeprefix(ROOT_PART)
        if local == AUDIT:
            require(old_sha == OLD_AUDIT_SHA)
            continue
        require(sha_file(secure_path(root, overrides.get(local, local))) == old_sha)
    # Replay the exact 6561.1 verifier on a temporary *byte-copy* shadow with
    # historical source preimages and audit prefix; this catches regressions
    # across previous migration/manifest/handler chains.
    names = historical_filenames(root) | set(overrides) | {OLD_MANIFEST, AUDIT}
    with tempfile.TemporaryDirectory(prefix='scavium-6562-history-') as tmp:
        shadow = Path(tmp) / ROOT_PART.strip('/')
        shadow.mkdir()
        copy_tree(root, shadow, names, overrides, OLD_AUDIT_BYTES)
        require(previous.verify(shadow)['status'] == 'PASS')
    return True

def verify(repo):
    root = Path(repo).resolve()
    # Active 6562.1 is an exact-byte, closed-allowlist reconciliation. Keep
    # original 6562 verification for a historical shadow without this file.
    if (root / 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6562_1.txt').is_file():
        from scripts.impl26 import verify_impl26_delivery_6562_1 as repair
        return repair.verify(root)
    require(root.is_dir())
    manifest = read_manifest(root, MANIFEST)
    require(set(manifest) == {ROOT_PART + item for item in REQUIRED})
    for name, expected in manifest.items():
        require(sha_file(secure_path(root, name.removeprefix(ROOT_PART))) == expected)
    delta = json.loads(secure_path(root, DELTA).read_text('utf-8'))
    require(delta['cut'] == CUT)
    verify_history(root, delta)
    return {'cut': CUT, 'status': 'PASS', 'verified_files': len(manifest),
            'historical_6561_1_shadow': 'PASS', 'historical_audit_prefix': 'PASS',
            'archived_original_go_sources': 7, 'remote_side_effects': False}

def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--check-cut-6562', required=True, action='store_true')
    p.add_argument('--repo', default=str(ROOT))
    args = p.parse_args(argv)
    try:
        result = verify(args.repo)
    except (OSError, ValueError, UnicodeError, KeyError, TypeError, IntegrityError, AssertionError) as err:
        result = {'cut': CUT, 'status': 'FAIL',
                  'reason': '6562 SHA256/historical audit verification failed',
                  'remote_side_effects': False}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1

if __name__ == '__main__':
    raise SystemExit(main())
