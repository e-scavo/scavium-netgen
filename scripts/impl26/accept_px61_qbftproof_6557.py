#!/usr/bin/env python3
"""6557: supervised one-shot PX6.1 historical QBFT capture + offline ECDSA check.

RUNS only explicitly approved read-only RPC calls via the existing 6549 tool,
then verifies the private snapshot with the 6550 Go binary. Raw evidence stays
private and no URLs, credentials, headers, raw process errors or addresses are
printed. The PASS is a crypto subcriterion, NOT administrative independence or
full historical validator provenance/finality acceptance.
"""
import argparse
import json
import os
from pathlib import Path
import stat
import subprocess
import sys

CONFIRM = 'ACCEPT_QBFT_CRYPTO_6557'
CAPTURE_CONFIRM = 'CAPTURE_QBFT_PROOF_6549'
ANCHOR = 8980223
CHAIN_ID = 1987374788
HASH = '0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f'
SIG_STATUS = 'ECDSA_SECP256K1_VERIFIED_BOTH_RPC_SNAPSHOTS'


class AcceptanceError(Exception):
    pass


def require(ok, message):
    if not ok:
        raise AcceptanceError(message)


def trusted_tool(path):
    p = Path(path).absolute()
    require(str(p) == str(Path(path)) and not p.is_symlink() and p.is_file(),
            'tool path must be absolute regular file')
    info = p.stat()
    parent = p.parent
    di = parent.stat()
    require(not parent.is_symlink() and di.st_uid == 0 and
            not di.st_mode & 0o077 and info.st_uid == 0 and
            not info.st_mode & 0o022 and stat.S_ISREG(info.st_mode),
            'tool must be root-controlled inside a private directory')
    return str(p)


def private_new_evidence(path):
    p = Path(path).absolute()
    require(str(p) == str(Path(path)) and not p.exists() and not p.is_symlink(),
            'new absolute evidence file required')
    parent = p.parent
    require(parent.is_dir() and not parent.is_symlink(), 'evidence parent absent')
    ds = parent.stat()
    require(ds.st_uid == 0 and not ds.st_mode & 0o077,
            'evidence destination must be in a root-private directory')
    return str(p)


def subprocess_json(argv, limit_seconds, runner=subprocess.run):
    completed = runner(argv, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
                       timeout=limit_seconds, check=False)
    require(completed.returncode == 0 and len(completed.stdout) < 8192,
            'subprocess returned failure or excessive output')
    try:
        obj = json.loads(completed.stdout)
    except (ValueError, UnicodeDecodeError, TypeError):
        raise AcceptanceError('subprocess output rejected') from None
    require(isinstance(obj, dict) and obj.get('status') == 'PASS',
            'subprocess did not attest PASS')
    return obj


def run_workflow(*, mode, confirm=None, evidence=None, verifier_bin=None,
                 env_file='/etc/scavium-faucet/scavium-faucet.env',
                 secondary_index=0, runner=subprocess.run):
    require(os.geteuid() == 0, 'VPS acceptance must be run as root')
    require(isinstance(secondary_index, int) and 0 <= secondary_index < 16,
            'secondary index out of range')
    here = Path(__file__).resolve().parent
    capture = trusted_tool(here/'capture_px61_qbft_header_6549.py')
    trusted_tool(here/'accept_px61_configured_rpc_6542.py')
    trusted_tool(here/'accept-impl26-px61-qbft-6500.py')
    command = [sys.executable, capture]
    if mode == 'plan':
        report = subprocess_json(command + ['--plan', '--env-file', env_file,
                                            '--secondary-index', str(secondary_index)], 15, runner)
        require(report.get('mode') == 'PLAN_ONLY' and report.get('network_access') is False,
                'capture plan changed scope')
        return {'status': 'PASS', 'mode': 'PLAN_ONLY', 'network_access': False,
                'chain_id': CHAIN_ID, 'block': ANCHOR,
                'requires_operator_confirmation': CONFIRM,
                'independence_and_full_finality': 'NOT_CERTIFIED'}
    require(mode == 'execute' and confirm == CONFIRM,
            'explicit operator confirmation missing')
    require(bool(evidence) and bool(verifier_bin), 'private evidence and verifier required')
    target = private_new_evidence(evidence)
    executable = trusted_tool(verifier_bin)
    require(os.access(executable, os.X_OK), 'verifier not executable')
    capture_result = subprocess_json(command + ['--execute', '--confirm', CAPTURE_CONFIRM,
        '--env-file', env_file, '--secondary-index', str(secondary_index),
        '--evidence-file', target], 110, runner)
    require(capture_result.get('mode') == 'CAPTURE_ONLY' and
            capture_result.get('block') == ANCHOR and
            capture_result.get('two_rpc_headers') == 2 and
            capture_result.get('canonical_recheck') == 'PASS',
            'historical capture not accepted')
    proof = subprocess_json([executable, '--evidence-file', target], 25, runner)
    count, q, n = (proof.get('distinct_verified_signers'), proof.get('quorum'),
                   proof.get('validator_count'))
    require(all(type(x) is int for x in (count, q, n)) and
            4 <= n <= 64 and q == (2*n + 2)//3 and q <= count <= n,
            'verified signer quorum inconsistent')
    require(proof.get('block') == ANCHOR and proof.get('chain_id') == CHAIN_ID and
            proof.get('block_hash', '').lower() == HASH and
            proof.get('signature_authentication') == SIG_STATUS and
            proof.get('two_rpcs_agree') is True,
            'cryptographic proof summary inconsistent')
    return {'status': 'PASS', 'mode': 'CAPTURE_AND_OFFLINE_ECDSA',
            'block': ANCHOR, 'chain_id': CHAIN_ID, 'validator_count': n,
            'quorum': q, 'distinct_verified_signers': count,
            'two_rpcs_agree': True, 'signature_authentication': SIG_STATUS,
            'evidence_private_on_vps': True, 'rpc_mutations': False,
            'administrative_independence': 'NOT_PROVEN',
            'complete_historical_finality': 'NOT_CERTIFIED',
            'general_milestone_closed': False}


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    modes = ap.add_mutually_exclusive_group(required=True)
    modes.add_argument('--plan', action='store_true')
    modes.add_argument('--execute', action='store_true')
    ap.add_argument('--confirm')
    ap.add_argument('--env-file', default='/etc/scavium-faucet/scavium-faucet.env')
    ap.add_argument('--secondary-index', type=int, default=0)
    ap.add_argument('--evidence-file')
    ap.add_argument('--verifier-bin')
    args = ap.parse_args(argv)
    try:
        output = run_workflow(mode='plan' if args.plan else 'execute',
            confirm=args.confirm, evidence=args.evidence_file, verifier_bin=args.verifier_bin,
            env_file=args.env_file, secondary_index=args.secondary_index)
    except Exception:
        output = {'status': 'FAIL', 'reason': 'private PX6.1 capture/crypto acceptance rejected',
                  'production_faucet_mutated': False, 'general_milestone_closed': False}
    print(json.dumps(output, sort_keys=True, indent=2))
    return 0 if output['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
