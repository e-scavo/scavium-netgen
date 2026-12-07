#!/usr/bin/env python3
"""6546: offline acceptance gate for a pre-existing, confidential dual-QBFT report.

Read-only: does not contact RPC, fetch production data, or establish QBFT
finality.  A two-VPS declaration is OPERATOR-SUPPLIED, not independently proven.
Only fixed, non-secret result fields are printed.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import sys

CHAIN_ID = 1987374788
ANCHOR_NUMBER = 8980223
ANCHOR_HASH = '0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f'
PAYOUT_TX = '0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497'
PAYOUT_TO = '0xc59cb44013b6671fe4d11a4257053d944caa5abb'
PAYOUT_WEI = '1000000000000000000'
HEX32 = re.compile(r'0x[0-9a-f]{64}\Z')


class EvidenceError(Exception):
    pass


def require(ok, message):
    if not ok:
        raise EvidenceError(message)


def unique_pairs(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, 'duplicate evidence keys')
        result[key] = value
    return result


def private_report(path):
    """Strictly owner-private file in owner-private directory, no symlinks."""
    p = Path(path)
    require(p.is_absolute() and p.name not in ('.', '..'), 'absolute evidence path required')
    fd_dir = -1
    fd = -1
    try:
        fd_dir = os.open(str(p.parent), os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW | os.O_CLOEXEC)
        ds = os.fstat(fd_dir)
        require(stat.S_ISDIR(ds.st_mode) and ds.st_uid == os.geteuid() and
                not ds.st_mode & 0o077, 'evidence directory must be private and owner-controlled')
        fd = os.open(p.name, os.O_RDONLY | os.O_NOFOLLOW | os.O_CLOEXEC, dir_fd=fd_dir)
        fs = os.fstat(fd)
        require(stat.S_ISREG(fs.st_mode) and fs.st_uid == os.geteuid() and
                not fs.st_mode & 0o077 and 0 < fs.st_size <= 256 * 1024,
                'evidence must be a private regular file within size limit')
        with os.fdopen(fd, 'rb') as input_file:
            fd = -1
            raw = input_file.read(256 * 1024 + 1)
        require(len(raw) <= 256 * 1024, 'evidence file too large')
        report = json.loads(raw.decode('utf-8'), object_pairs_hook=unique_pairs)
        require(isinstance(report, dict), 'evidence must be a JSON object')
        return report, hashlib.sha256(raw).hexdigest()
    except (OSError, UnicodeError, ValueError):
        raise EvidenceError('cannot securely read dual-RPC evidence') from None
    finally:
        if fd != -1:
            os.close(fd)
        if fd_dir != -1:
            os.close(fd_dir)


def normalized_hash(text, label):
    require(isinstance(text, str) and HEX32.fullmatch(text.lower()) is not None,
            label + ' missing or malformed')
    return text.lower()


def actual_int(value, label):
    require(type(value) is int and value >= 0, label + ' invalid')
    return value


def verified(report, two_vps_declared=False):
    require(report.get('status') == 'PASS' and
            report.get('scope') == 'two-RPC read-only pinned QBFT observation',
            'dual observation not accepted')
    require(actual_int(report.get('chain_id'), 'chain ID') == CHAIN_ID,
            'wrong TESTNET chain ID')
    require(report.get('canonical_recheck') == 'PASS', 'canonical recheck missing')
    require(normalized_hash(report.get('genesis_hash'), 'genesis hash') != '0x' + '0'*64,
            'zero genesis hash')
    normalized_hash(report.get('common_head_hash'), 'common head hash')
    shared = actual_int(report.get('shared_block'), 'shared block')
    phead = actual_int(report.get('primary_head'), 'primary head')
    shead = actual_int(report.get('secondary_head'), 'secondary head')
    require(shared == min(phead, shead) and shared >= ANCHOR_NUMBER + 11,
            'head or minimum confirmation mismatch')
    depth = actual_int(report.get('anchor_confirmations_min'), 'anchor confirmations')
    require(depth == shared - ANCHOR_NUMBER + 1, 'historical confirmation depth inconsistent')
    seen = report.get('observations')
    require(isinstance(seen, dict), 'missing block/validator observations')
    for name, height in (('payout_anchor', ANCHOR_NUMBER), ('common_head', shared)):
        item = seen.get(name)
        require(isinstance(item, dict), 'missing ' + name + ' observation')
        require(actual_int(item.get('block'), name + ' height') == height, 'observation height differs')
        require(item.get('validator_set_agreement') is True, 'validator sets do not agree')
        require(actual_int(item.get('validator_count'), 'validator count') >= 4,
                'QBFT validator set too small')
    receipt = report.get('historical_receipt')
    require(isinstance(receipt, dict), 'missing historical receipt')
    require(receipt.get('two_rpc_agreement') is True and
            normalized_hash(receipt.get('tx_hash'), 'transaction hash') == PAYOUT_TX and
            actual_int(receipt.get('block'), 'receipt block') == ANCHOR_NUMBER and
            type(receipt.get('status')) is int and receipt['status'] == 1,
            'historical receipt does not match pinned payment')
    transfer = report.get('historical_native_transfer')
    require(isinstance(transfer, dict), 'missing native transfer')
    require(transfer.get('two_rpc_agreement') is True and
            isinstance(transfer.get('recipient'), str) and
            transfer['recipient'].lower() == PAYOUT_TO and
            transfer.get('amount_wei') == PAYOUT_WEI,
            'historical native transfer differs from pinned payment')
    return {
        'status': 'PASS',
        'scope': 'offline verification of captured dual-RPC observation',
        'chain_id': CHAIN_ID, 'shared_block': shared, 'anchor_confirmations_min': depth,
        'validators_at_anchor': seen['payout_anchor']['validator_count'],
        'validators_at_head': seen['common_head']['validator_count'],
        'dual_rpc_observation': 'ACCEPTED_FROM_LOCAL_EVIDENCE',
        'rpc_vps_separation': 'OPERATOR_DECLARED_TWO_VPS' if two_vps_declared else 'NOT_ATTESTED',
        'qbft_finality': 'PROTOCOL_PROPERTY_NOT_CRYPTOGRAPHICALLY_VERIFIED',
        'limitations': ['report is not a cryptographic signature/provenance attestation',
                        'different RPC hosts or VPS do not prove separate administrators',
                        'does not attest validator signatures or actual sender failover',
                        'does not reproduce historical network observation'],
    }


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--evidence-file', required=True)
    ap.add_argument('--operator-confirms-two-vps', action='store_true',
                    help='record the operator declaration; not independent cryptographic proof')
    args = ap.parse_args(argv)
    try:
        data, checksum = private_report(args.evidence_file)
        report = verified(data, args.operator_confirms_two_vps)
        report['evidence_sha256'] = checksum
    except (EvidenceError, KeyError, TypeError) as exc:
        report = {'status': 'FAIL', 'reason': str(exc) if isinstance(exc, EvidenceError)
                  else 'invalid dual observation structure'}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
