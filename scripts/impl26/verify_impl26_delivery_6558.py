#!/usr/bin/env python3
"""6558: SHA, historical 6555 preservation and append-only gate for cut 6556-6558.

No network, private evidence, SQLite or environment variables are inspected.
"""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import sys

OLD_AUDIT_BYTES = 2735859
OLD_AUDIT_SHA256 = '6f494e5e5f5039831e2ffb722b9ab4c83c10ebd5448f2fb04b40651ab55988c5'
AUDIT_PATH = 'docs/scavium-faucet/phasex-impl26-static-implementation-audit.md'
REQUIRED = (
    'scripts/impl26/rehearse_px1_first_install_restore_6556.py',
    'scripts/impl26/test_rehearse_px1_first_install_restore_6556.py',
    'scripts/impl26/accept_px61_qbftproof_6557.py',
    'scripts/impl26/test_accept_px61_qbftproof_6557.py',
    'scripts/impl26/verify_impl26_delivery_6558.py',
    'scripts/impl26/test_verify_impl26_delivery_6558.py',
    'scripts/check-impl26-functional-6556-6558.sh',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PX1_RESTORE_Corte6556.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PX61_PROCEDIMIENTO_Corte6557.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6558.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6558.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6558.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_COMENZAR_NUEVO_CHAT_Corte6558.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6558.log',
    AUDIT_PATH,
)


class IntegrityError(Exception):
    pass


def require(ok):
    if not ok:
        raise IntegrityError('historical preservation or cut integrity rejected')


def digest(path):
    h = hashlib.sha256()
    with Path(path).open('rb') as fd:
        for chunk in iter(lambda: fd.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()


def previous():
    path = Path(__file__).with_name('verify_impl26_delivery_6548.py')
    spec = importlib.util.spec_from_file_location('sha6548for6558', path)
    require(spec is not None and spec.loader is not None)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def read_entries(path, old):
    require(path.is_file() and not path.is_symlink() and path.stat().st_size <= 1024 * 1024)
    entries = {}
    for line in path.read_text(encoding='utf-8').splitlines():
        if line.startswith('#') or not line.strip():
            continue
        match = old.SHA.fullmatch(line)
        require(match is not None)
        hexdigest, key = match.groups()
        require(key not in entries)
        entries[key] = hexdigest
    require(bool(entries))
    return entries


def verify(repo, manifest):
    root = Path(repo).absolute()
    old = previous()
    result = old.verify(root, manifest)
    current = read_entries(Path(manifest), old)
    require(all('scavium-netgen/'+f in current for f in REQUIRED))
    # Source files of 6555 must remain byte-for-byte identical; its audit file
    # is the sole allowed change, and only by appending bytes after a fixed hash.
    prior = root/'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6555.txt'
    old_entries = read_entries(prior, old)
    require(len(old_entries) == 16)
    for key, expected in old_entries.items():
        if key == 'scavium-netgen/'+AUDIT_PATH:
            continue
        path = root.joinpath(*Path(key).parts[1:])
        require(path.is_file() and not path.is_symlink() and digest(path) == expected)
    audit = root/AUDIT_PATH
    with audit.open('rb') as stream:
        prefix = stream.read(OLD_AUDIT_BYTES)
        appended = stream.read()
    require(hashlib.sha256(prefix).hexdigest() == OLD_AUDIT_SHA256)
    require(b'6556-6558' in appended and len(appended) > 100)
    result['historical_6555_files_unchanged'] = True
    result['historical_audit_prefix'] = 'PASS'
    return result


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--check-cut-6558', action='store_true', required=True)
    ap.add_argument('--repo', default=str(Path(__file__).resolve().parents[2]))
    ap.add_argument('--manifest')
    args = ap.parse_args(argv)
    manifest = args.manifest or str(Path(args.repo)/'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6558.txt')
    try:
        result = verify(args.repo, manifest)
        result['cut'] = 6558
    except Exception:
        result = {'status': 'FAIL', 'reason': 'local 6558 SHA/append-only gate rejected',
                  'remote_side_effects': False}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
