#!/usr/bin/env python3
"""6551: local SHA256 cut-integrity gate including the new QBFT proof components.

Uses the historic 6548 verified parser, with an explicit 6551 REQUIRED set.
No external RPC, secrets, SQLite or network activity is performed.
"""
import argparse
import importlib.util
import json
from pathlib import Path
import sys

REQUIRED = (
    'scripts/impl26/capture_px61_qbft_header_6549.py',
    'scripts/impl26/test_capture_px61_qbft_header_6549.py',
    'scripts/impl26/qbftproof/verify.go',
    'scripts/impl26/qbftproof/verify_test.go',
    'scripts/impl26/verify_impl26_delivery_6551.py',
    'scripts/impl26/test_verify_impl26_delivery_6551.py',
    'scripts/check-impl26-functional-6549-6551.sh',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6551.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6551.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6551.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ACEPTACION_PX61_Corte6551.md',
    'docs/scavium-faucet/phasex-impl26-static-implementation-audit.md',
)


def load_previous():
    path = Path(__file__).with_name('verify_impl26_delivery_6548.py')
    spec = importlib.util.spec_from_file_location('verifier6548for6551', path)
    if spec is None or spec.loader is None:
        raise ValueError('previous delivery integrity verifier absent')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def verify(repo, manifest):
    old = load_previous()
    r = old.verify(repo, manifest)
    lines = Path(manifest).read_text(encoding='utf-8').splitlines()
    entries = set()
    for line in lines:
        if line.startswith('#') or not line.strip():
            continue
        match = old.SHA.fullmatch(line)
        if match is None:
            raise old.DeliveryError('invalid manifest')
        entries.add(match.group(2))
    if not all('scavium-netgen/' + key in entries for key in REQUIRED):
        raise old.DeliveryError('required 6551 files missing from manifest')
    return r


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--check-cut-6551', action='store_true', required=True)
    ap.add_argument('--repo', default=str(Path(__file__).resolve().parents[2]))
    ap.add_argument('--manifest')
    args = ap.parse_args(argv)
    manifest = args.manifest or str(Path(args.repo)/'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6551.txt')
    try:
        result = verify(args.repo, manifest)
        result['cut'] = 6551
    except Exception:
        result = {'status': 'FAIL', 'reason': 'local manifest integrity/completeness failed',
                  'remote_side_effects': False}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
