#!/usr/bin/env python3
"""Read-only dual-RPC QBFT validator-set and pinned-block observation.

This is NOT proof of QBFT finality, fault tolerance or operator independence.
It neither submits transactions nor updates a service or database. Both URLs
are obtained from operator environment variables, never echoed to output.
"""
import argparse
import json
import os
from pathlib import Path
import re
import sys
import tempfile
import urllib.error
import urllib.parse
import urllib.request

CHAIN_ID = 1987374788
ANCHOR_NUMBER = 8980223
ANCHOR_HASH = '0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f'
PAYOUT_TX = '0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497'
# Operator-accepted historical native SCAV payout identity, not a new transfer.
PAYOUT_TO = '0xc59cb44013b6671fe4d11a4257053d944caa5abb'
PAYOUT_VALUE_WEI = 1000000000000000000
HEX32 = re.compile(r'0x[0-9a-fA-F]{64}\Z')
ADDRESS = re.compile(r'0x[0-9a-fA-F]{40}\Z')
QUANTITY = re.compile(r'0x(?:0|[1-9a-fA-F][0-9a-fA-F]*)\Z')
METHODS = frozenset(('eth_chainId', 'eth_blockNumber', 'eth_getBlockByNumber',
                     'qbft_getValidatorsByBlockNumber', 'eth_getTransactionReceipt',
                     'eth_getTransactionByHash'))


class ObservationError(Exception):
    pass


def require(condition, reason):
    if not condition:
        raise ObservationError(reason)


def quantity(value, label):
    require(isinstance(value, str) and QUANTITY.fullmatch(value) is not None,
            label + ' invalid hex quantity')
    return int(value, 16)


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise ObservationError('RPC redirect not allowed')


OPENER = urllib.request.build_opener(NoRedirect())


def validate_endpoint(value, allow_http):
    require(isinstance(value, str) and value, 'two RPC endpoints required')
    try:
        u = urllib.parse.urlsplit(value)
        require(u.scheme == 'https' or (allow_http and u.scheme == 'http'),
                'RPC endpoints require HTTPS unless explicitly trusted HTTP')
        require(bool(u.hostname) and u.username is None and u.password is None and
                not u.fragment, 'RPC URL malformed or embedded credentials')
    except ValueError:
        raise ObservationError('RPC URL malformed') from None
    return u


def rpc(url, method, params=None):
    require(method in METHODS, 'method is not read-only/allowlisted')
    payload = json.dumps({'jsonrpc': '2.0', 'id': 1, 'method': method,
                          'params': [] if params is None else params}).encode('utf-8')
    request = urllib.request.Request(url, data=payload, method='POST',
                                     headers={'Content-Type': 'application/json', 'Accept': 'application/json'})
    try:
        with OPENER.open(request, timeout=12) as res:
            require(res.status == 200, 'RPC HTTP status not 200')
            body = res.read(1024 * 1024 + 1)
    except (OSError, urllib.error.URLError, ValueError):
        raise ObservationError('RPC unavailable or HTTPS validation failed') from None
    require(len(body) <= 1024 * 1024, 'oversized RPC response')
    try:
        data = json.loads(body)
    except (ValueError, UnicodeDecodeError):
        raise ObservationError('malformed RPC JSON') from None
    require(isinstance(data, dict) and data.get('jsonrpc') == '2.0' and
            data.get('id') == 1 and data.get('error') is None and 'result' in data,
            'RPC response ID, method or error invalid')
    return data['result']


def canonical_block(url, number):
    block = rpc(url, 'eth_getBlockByNumber', [hex(number), False])
    require(isinstance(block, dict), 'block unavailable')
    require(quantity(block.get('number'), 'block number') == number, 'wrong block number')
    hash_value = block.get('hash')
    require(isinstance(hash_value, str) and HEX32.fullmatch(hash_value) is not None,
            'missing canonical block hash')
    return hash_value.lower()


def verified_payout_receipt6523(url):
    """Require both RPCs to report the SAME successful canonical payout.

    This is an Ethereum read-only receipt observation, NOT a proof of amount,
    sender custody, independent validators or economic/QBFT finality.
    """
    receipt = rpc(url, 'eth_getTransactionReceipt', [PAYOUT_TX])
    require(isinstance(receipt, dict), 'historical payout receipt not found')
    tx_hash = receipt.get('transactionHash')
    block_hash = receipt.get('blockHash')
    require(isinstance(tx_hash, str) and HEX32.fullmatch(tx_hash) is not None and
            tx_hash.lower() == PAYOUT_TX, 'historical receipt tx hash mismatch')
    require(isinstance(block_hash, str) and HEX32.fullmatch(block_hash) is not None and
            block_hash.lower() == ANCHOR_HASH, 'historical receipt canonical block mismatch')
    require(quantity(receipt.get('blockNumber'), 'receipt block number') == ANCHOR_NUMBER,
            'historical receipt block number mismatch')
    require(quantity(receipt.get('status'), 'receipt status') == 1,
            'historical payout receipt not successful')
    return (tx_hash.lower(), block_hash.lower(), ANCHOR_NUMBER, 1)


def verified_payout_transaction6533(url):
    """Pin native transfer recipient and amount on both independent observations.

    This complements (does not replace) receipt confirmation and does not prove
    QBFT finality, independent custody or absence of another transaction.
    """
    tx = rpc(url, 'eth_getTransactionByHash', [PAYOUT_TX])
    require(isinstance(tx, dict), 'historical payout transaction not found')
    tx_hash, block_hash = tx.get('hash'), tx.get('blockHash')
    target, sender = tx.get('to'), tx.get('from')
    require(isinstance(tx_hash, str) and HEX32.fullmatch(tx_hash) is not None and
            tx_hash.lower() == PAYOUT_TX, 'historical transaction hash mismatch')
    require(isinstance(block_hash, str) and HEX32.fullmatch(block_hash) is not None and
            block_hash.lower() == ANCHOR_HASH, 'historical transaction block hash mismatch')
    require(quantity(tx.get('blockNumber'), 'transaction block number') == ANCHOR_NUMBER,
            'historical transaction block number mismatch')
    require(isinstance(target, str) and ADDRESS.fullmatch(target) is not None and
            target.lower() == PAYOUT_TO, 'historical native payout recipient mismatch')
    require(quantity(tx.get('value'), 'transaction value') == PAYOUT_VALUE_WEI,
            'historical native payout amount mismatch')
    require(isinstance(sender, str) and ADDRESS.fullmatch(sender) is not None,
            'historical transaction sender invalid')
    return (tx_hash.lower(), block_hash.lower(), ANCHOR_NUMBER,
            target.lower(), PAYOUT_VALUE_WEI, sender.lower())


def validator_set(url, number):
    validators = rpc(url, 'qbft_getValidatorsByBlockNumber', [hex(number)])
    require(isinstance(validators, list) and bool(validators), 'QBFT validator set absent')
    require(all(isinstance(v, str) and ADDRESS.fullmatch(v) is not None for v in validators),
            'QBFT validator entry invalid')
    canonical = [v.lower() for v in validators]
    require(len(set(canonical)) == len(canonical), 'QBFT validator set contains duplicates')
    return tuple(sorted(canonical))


def observe(primary, secondary, min_depth=12, allow_http=False):
    p = validate_endpoint(primary, allow_http)
    s = validate_endpoint(secondary, allow_http)
    require(p.geturl() != s.geturl(), 'two distinct RPC endpoints required')
    require(isinstance(min_depth, int) and min_depth >= 1, 'minimum depth invalid')
    seen = []
    receipts = []
    transactions = []
    for url in (primary, secondary):
        require(quantity(rpc(url, 'eth_chainId'), 'chain ID') == CHAIN_ID,
                'RPC chain ID differs from pinned TESTNET')
        height = quantity(rpc(url, 'eth_blockNumber'), 'head')
        require(height >= ANCHOR_NUMBER + min_depth - 1,
                'RPC does not have required anchor confirmations')
        require(canonical_block(url, 0) != '0x' + '0' * 64, 'zero genesis hash')
        require(canonical_block(url, ANCHOR_NUMBER) == ANCHOR_HASH,
                'historical payout anchor block hash mismatch')
        receipts.append(verified_payout_receipt6523(url))
        transactions.append(verified_payout_transaction6533(url))
        seen.append(height)
    require(receipts[0] == receipts[1], 'two-RPC historical payout receipt mismatch')
    require(transactions[0] == transactions[1], 'two-RPC historical payout transaction mismatch')
    shared = min(seen)
    genesis = canonical_block(primary, 0)
    require(genesis == canonical_block(secondary, 0),
            'RPC genesis hash mismatch')
    common_hash = canonical_block(primary, shared)
    require(common_hash == canonical_block(secondary, shared),
            'RPC common-head hash mismatch')
    result = {}
    for label, number in (('payout_anchor', ANCHOR_NUMBER), ('common_head', shared)):
        a, b = validator_set(primary, number), validator_set(secondary, number)
        require(a == b, 'QBFT validator sets diverge at ' + label)
        result[label] = {'block': number, 'validator_count': len(a), 'validator_set_agreement': True}
    # Iter6536: close the observation window by re-reading both canonical
    # anchors. A provider reorging mid-observation must not yield PASS solely
    # because the first reads agreed. This remains an observation, not finality.
    for url in (primary, secondary):
        require(canonical_block(url, ANCHOR_NUMBER) == ANCHOR_HASH,
                'historical payout anchor moved during observation')
        require(canonical_block(url, shared) == common_hash,
                'common-head block moved during observation')
    return {'status': 'PASS', 'scope': 'two-RPC read-only pinned QBFT observation',
            'common_head_hash': common_hash, 'genesis_hash': genesis,
            'canonical_recheck': 'PASS',
            'chain_id': CHAIN_ID, 'primary_head': seen[0], 'secondary_head': seen[1],
            'shared_block': shared, 'anchor_confirmations_min': shared - ANCHOR_NUMBER + 1,
            'observations': result,
            'historical_receipt': {'tx_hash': PAYOUT_TX, 'block': ANCHOR_NUMBER,
                                   'status': 1, 'two_rpc_agreement': True},
            'historical_native_transfer': {'recipient': PAYOUT_TO,
                                           'amount_wei': str(PAYOUT_VALUE_WEI),
                                           'two_rpc_agreement': True},
            'limitations': ['distinct RPC URLs do not demonstrate independent operators',
                            'matching receipt, transaction, validator sets and blocks do not by themselves prove QBFT finality',
                            'does not exercise sender, failover, reorg or new payout']}


# Impl26 6527: provenance is a human assertion, not an RPC-verifiable fact.
OPERATOR_LABEL = re.compile(r'[A-Za-z0-9][A-Za-z0-9_.-]{1,63}\Z')


def operator_provenance(primary, secondary):
    require(bool(primary) == bool(secondary), 'both operator labels required together')
    if not primary:
        return {'status': 'NOT_DOCUMENTED', 'independence': 'NOT_VERIFIED'}
    require(OPERATOR_LABEL.fullmatch(primary) is not None and
            OPERATOR_LABEL.fullmatch(secondary) is not None,
            'operator identifiers must be short non-secret labels')
    require(primary.lower() != secondary.lower(), 'operator labels must differ')
    return {'status': 'OPERATOR_DECLARED', 'primary': primary, 'secondary': secondary,
            'independence': 'DECLARED_ONLY_NOT_EXTERNALLY_VERIFIED'}


def write_local_evidence(path, report):
    """One confidential, no-overwrite JSON result, never storing RPC URLs."""
    target = Path(path).absolute()
    require(target.parent.is_dir() and not target.exists(),
            'evidence path must be new with existing parent directory')
    require(len(str(target)) < 4096, 'invalid evidence path')
    fd, staging = tempfile.mkstemp(prefix='.px61-evidence-', dir=str(target.parent))
    try:
        os.fchmod(fd, 0o600)
        with os.fdopen(fd, 'w', encoding='utf-8') as stream:
            json.dump(report, stream, indent=2, sort_keys=True)
            stream.write('\n')
            stream.flush()
            os.fsync(stream.fileno())
        # Exclusive destination; never overwrite existing proof.
        os.link(staging, target)
    except (OSError, ValueError):
        raise ObservationError('cannot safely create local evidence file') from None
    finally:
        os.unlink(staging)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--min-confirmations', type=int, default=12)
    ap.add_argument('--allow-http-rpc', action='store_true',
                    help='opt in only for trusted private RPC transport')
    ap.add_argument('--primary-operator', help='non-secret independent operator label, not a URL')
    ap.add_argument('--secondary-operator', help='non-secret independent operator label, not a URL')
    ap.add_argument('--evidence-file', help='new local root/private JSON evidence file, never overwritten')
    args = ap.parse_args(argv)
    try:
        provenance = operator_provenance(args.primary_operator, args.secondary_operator)
        report = observe(os.environ.get('FAUCET_ACCEPTANCE_RPC_URL'),
                         os.environ.get('FAUCET_ACCEPTANCE_SECONDARY_RPC_URL'),
                         args.min_confirmations, args.allow_http_rpc)
        report['operator_provenance'] = provenance
        report['finality_evidence'] = 'NOT_ESTABLISHED_BY_RPC_OBSERVATION'
    except ObservationError as exc:
        report = {'status': 'FAIL', 'reason': str(exc),
                  'scope': 'two-RPC read-only pinned QBFT observation'}
    if args.evidence_file:
        try:
            write_local_evidence(args.evidence_file, report)
        except ObservationError as exc:
            report = {'status': 'FAIL', 'reason': str(exc),
                      'scope': 'local evidence file; remote RPC settings unchanged'}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
