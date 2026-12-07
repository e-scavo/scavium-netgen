#!/usr/bin/env python3
"""6547: read-only structural inspection of Besu QBFT committed seals on two RPCs.

Does NOT verify ECDSA signatures, block proposer, validator key ownership, or
formal finality. This is supplementary evidence, not proof of finality.
Uses existing protected Faucet RPC configuration, with HTTPS/explicit-private
HTTP restrictions delegated to the 6542 bridge.
"""
import argparse
import importlib.util
import json
from pathlib import Path
import sys

CONFIRM = 'INSPECT_QBFT_SEALS_6547'
ANCHOR = 8980223
MAX_EXTRA = 32768


class SealError(Exception):
    pass


def require(ok, reason):
    if not ok:
        raise SealError(reason)


def load_bridge():
    path = Path(__file__).with_name('accept_px61_configured_rpc_6542.py')
    spec = importlib.util.spec_from_file_location('bridge6547', path)
    if spec is None or spec.loader is None:
        raise SealError('protected RPC bridge not installed side by side')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def rlp_read(data, pos=0, depth=0):
    """Strict bounded RLP reader: returns item and offset after item."""
    require(depth <= 4 and pos < len(data), 'RLP truncated or nesting limit exceeded')
    head = data[pos]
    if head < 0x80:
        return bytes([head]), pos + 1
    is_list = head >= 0xc0
    if head <= 0xb7 or 0xc0 <= head <= 0xf7:
        base = 0xc0 if is_list else 0x80
        size = head - base
        start = pos + 1
    else:
        base = 0xf7 if is_list else 0xb7
        length_of_length = head - base
        require(1 <= length_of_length <= 4 and pos + 1 + length_of_length <= len(data),
                'RLP length prefix invalid')
        nbytes = data[pos + 1:pos + 1 + length_of_length]
        require(nbytes[0] != 0, 'RLP nonminimal length')
        size = int.from_bytes(nbytes, 'big')
        require(size >= 56, 'RLP long form for short value')
        start = pos + 1 + length_of_length
    end = start + size
    require(end <= len(data), 'RLP item exceeds payload')
    if not is_list:
        chunk = data[start:end]
        require(not (size == 1 and chunk[0] < 0x80), 'RLP encoded single byte noncanonically')
        return chunk, end
    children = []
    at = start
    while at < end:
        child, at = rlp_read(data, at, depth + 1)
        children.append(child)
        require(len(children) <= 64, 'too many RLP list elements')
    require(at == end, 'RLP list size mismatch')
    return children, end


def decode_qbft_extra(hex_extra):
    require(isinstance(hex_extra, str) and hex_extra.startswith('0x') and
            len(hex_extra) % 2 == 0 and 2 < len(hex_extra) <= 2 + 2 * MAX_EXTRA,
            'extraData missing or oversized')
    try:
        raw = bytes.fromhex(hex_extra[2:])
    except ValueError:
        raise SealError('extraData not hexadecimal') from None
    obj, end = rlp_read(raw)
    require(end == len(raw) and isinstance(obj, list) and len(obj) == 5,
            'QBFT extraData must be one five-field RLP list')
    vanity, validators, vote, round_encoded, seals = obj
    require(isinstance(vanity, bytes) and len(vanity) == 32, 'QBFT vanity data invalid')
    require(isinstance(validators, list) and len(validators) <= 32 and
            all(isinstance(v, bytes) and len(v) == 20 for v in validators),
            'QBFT embedded validators malformed')
    require(isinstance(vote, list) and len(vote) in (0, 2), 'QBFT vote field malformed')
    require(isinstance(round_encoded, bytes) and len(round_encoded) <= 4 and
            (not round_encoded or round_encoded[0] != 0), 'QBFT round invalid')
    require(isinstance(seals, list) and len(seals) <= 32 and
            all(isinstance(s, bytes) and len(s) == 65 for s in seals),
            'QBFT commit seals malformed')
    require(len(set(seals)) == len(seals), 'duplicate QBFT commit seal bytes')
    return {'embedded_validator_count': len(validators),
            'embedded_validators': tuple(sorted('0x' + v.hex() for v in validators)),
            'round': int.from_bytes(round_encoded, 'big'), 'seal_count': len(seals)}


def inspect_pair(primary, secondary, number, qbft):
    require(type(number) is int and number >= 1, 'positive block required')
    result = []
    for url in (primary, secondary):
        require(qbft.quantity(qbft.rpc(url, 'eth_chainId'), 'chain id') == qbft.CHAIN_ID,
                'wrong TESTNET chain ID')
        header = qbft.rpc(url, 'eth_getBlockByNumber', [hex(number), False])
        require(isinstance(header, dict), 'block unavailable')
        require(qbft.quantity(header.get('number'), 'block number') == number,
                'block number mismatch')
        block_hash = header.get('hash')
        require(isinstance(block_hash, str) and qbft.HEX32.fullmatch(block_hash),
                'canonical block hash invalid')
        decoded = decode_qbft_extra(header.get('extraData'))
        vals = qbft.validator_set(url, number)
        require(decoded['embedded_validator_count'] == 0 or
                decoded['embedded_validators'] == vals,
                'header validator list and QBFT RPC validators differ')
        # Structural, NOT signature-verification quorum check.
        quorum = (2 * len(vals) + 2) // 3
        require(decoded['seal_count'] >= quorum and decoded['seal_count'] <= len(vals),
                'QBFT committed-seal structural quorum absent')
        result.append({'block_hash': block_hash.lower(), 'seal_count': decoded['seal_count'],
                       'validator_count': len(vals), 'quorum': quorum,
                       'round': decoded['round']})
    require(result[0] == result[1], 'two RPCs report different QBFT block/seal structures')
    for url in (primary, secondary):
        require(qbft.canonical_block(url, number) == result[0]['block_hash'],
                'block hash changed during structural inspection')
    return {'status': 'PASS', 'scope': 'two-RPC structural QBFT committed-seal observation',
            'chain_id': qbft.CHAIN_ID, 'block': number,
            'block_hash': result[0]['block_hash'],
            'validator_count': result[0]['validator_count'],
            'quorum_minimum': result[0]['quorum'], 'commit_seal_count': result[0]['seal_count'],
            'two_rpc_agreement': True, 'canonical_recheck': 'PASS',
            'commit_seals': 'STRUCTURAL_QUORUM_OBSERVED',
            'signature_authentication': 'NOT_PERFORMED',
            'qbft_finality_proof': 'NOT_CRYPTOGRAPHICALLY_ESTABLISHED',
            'limitations': ['seal count does not prove distinct validator signers',
                            'signature authenticity and consensus configuration not cryptographically verified',
                            'does not attest operator independence, sender, or Faucet failover']}


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    mode = ap.add_mutually_exclusive_group(required=True)
    mode.add_argument('--plan', action='store_true')
    mode.add_argument('--execute', action='store_true')
    ap.add_argument('--confirm')
    ap.add_argument('--env-file', default='/etc/scavium-faucet/scavium-faucet.env')
    ap.add_argument('--secondary-index', type=int, default=0)
    ap.add_argument('--allow-http-rpc', action='store_true')
    ap.add_argument('--block', type=int, default=ANCHOR)
    ap.add_argument('--evidence-file')
    args = ap.parse_args(argv)
    bridge = None
    qbft = None
    try:
        bridge = load_bridge()
        qbft = bridge.load_qbft()
        primary, secondaries = bridge.read_protected_config(args.env_file)
        a, b = bridge.choose_endpoints(qbft, primary, secondaries, args.secondary_index)
        from urllib.parse import urlsplit
        http_needed = urlsplit(a).scheme == 'http' or urlsplit(b).scheme == 'http'
        if args.plan:
            report = {'status': 'PASS', 'mode': 'PLAN_ONLY', 'network_access': False,
                      'two_distinct_urls': True, 'private_http_requires_explicit_opt_in': http_needed,
                      'block': args.block}
        else:
            require(args.confirm == CONFIRM, 'confirmation token required for read-only inspection')
            require(bool(args.evidence_file), 'private evidence file required')
            bridge.validate_private_evidence_destination(args.evidence_file)
            require(not http_needed or args.allow_http_rpc, 'private HTTP requires explicit opt-in')
            report = inspect_pair(a, b, args.block, qbft)
    except (SealError, OSError, ValueError) as err:
        report = {'status': 'FAIL', 'reason': str(err) if isinstance(err, SealError)
                  else 'secure QBFT inspection could not complete'}
    except Exception as err:
        # e.g. bridge.ReviewError or qbft.ObservationError; do not print URL.
        report = {'status': 'FAIL', 'reason': 'RPC/configuration inspection rejected'}
    if args.execute and args.confirm == CONFIRM and args.evidence_file and qbft is not None:
        try:
            qbft.write_local_evidence(args.evidence_file, report)
        except (OSError, qbft.ObservationError):
            report = {'status': 'FAIL', 'reason': 'private evidence creation failed'}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
