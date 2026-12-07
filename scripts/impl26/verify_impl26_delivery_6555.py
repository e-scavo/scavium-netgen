#!/usr/bin/env python3
"""6555: SHA, completeness, append-only historical anchor of implementation ZIP.

No network, SQLite production, environment files or secrets are inspected.
"""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import sys

BASE_AUDIT_BYTES = 2730544
BASE_AUDIT_SHA256 = '901bbaa3ebc6292edd9b40dd5b5d1c77a2e2abc4a1bf662b1ff53cc3b6684fac'
REQUIRED = (
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_TESTNET_MAINNET_Corte6552.json',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_GUIA_FLUTTER_TESTNET_Corte6555.md',
    'scripts/impl26/test_acceptance_policy_6552.py',
    'scripts/impl26/check_flutter_testnet_public_6553.py',
    'scripts/impl26/test_check_flutter_testnet_public_6553.py',
    'scripts/impl26/verify_px1_first_install_snapshot_6554.py',
    'scripts/impl26/test_verify_px1_first_install_snapshot_6554.py',
    'scripts/impl26/verify_impl26_delivery_6555.py',
    'scripts/impl26/test_verify_impl26_delivery_6555.py',
    'scripts/check-impl26-functional-6552-6555.sh',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6555.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6555.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6555.md',
    'docs/scavium-faucet/phasex-impl26-static-implementation-audit.md',
)


def load_previous():
    path = Path(__file__).with_name('verify_impl26_delivery_6551.py')
    spec = importlib.util.spec_from_file_location('verifier6551for6555', path)
    if spec is None or spec.loader is None:
        raise ValueError('previous delivery verifier unavailable')
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def verify(repo, manifest):
    mod = load_previous()
    root = Path(repo).absolute()
    result = mod.load_previous().verify(root, manifest)
    audit = root / 'docs/scavium-faucet/phasex-impl26-static-implementation-audit.md'
    with audit.open('rb') as fd:
        historical = fd.read(BASE_AUDIT_BYTES)
        appended = fd.read()
    if hashlib.sha256(historical).hexdigest() != BASE_AUDIT_SHA256 or not appended.strip():
        raise ValueError('append-only historical audit anchor was changed or not extended')
    if b'6552-6555' not in appended:
        raise ValueError('6552-6555 audit append missing')
    with Path(manifest).open(encoding='utf-8') as fd:
        entries = set()
        for line in fd:
            if line.startswith('#') or not line.strip():
                continue
            match = mod.load_previous().SHA.fullmatch(line.rstrip('\n'))
            if match is None:
                raise ValueError('invalid SHA manifest entry')
            entries.add(match.group(2))
    if any('scavium-netgen/' + name not in entries for name in REQUIRED):
        raise ValueError('6555 required files missing from manifest')
    # Verify mandatory historical 6551 tools were not mistakenly removed from
    # the complete applied repository. The current manifest authenticates only
    # *new/modified* files; the old manifest authenticates original 6551 cut.
    old_keys = mod.REQUIRED
    if any(not (root/name).is_file() for name in old_keys):
        raise ValueError('historical 6551 capability missing from full base')
    return result


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--check-cut-6555', action='store_true', required=True)
    ap.add_argument('--repo', default=str(Path(__file__).resolve().parents[2]))
    ap.add_argument('--manifest')
    args = ap.parse_args(argv)
    manifest = args.manifest or str(Path(args.repo)/'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6555.txt')
    try:
        result = verify(args.repo, manifest)
        result['cut'] = 6555
        result['historical_audit_prefix'] = 'PASS'
    except Exception:
        result = {'status': 'FAIL', 'reason': 'local 6555 completeness/append-only gate rejected',
                  'remote_side_effects': False}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
