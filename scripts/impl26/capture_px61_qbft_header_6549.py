#!/usr/bin/env python3
"""6549: capture a pinned historic QBFT header + validators on two existing RPCs.

Read-only RPC calls. Captures *new* header data required for an OFFLINE ECDSA
commit certificate verifier; does not repeat the already-accepted payment test.
No URLs, credentials or private environment values are written to evidence.
The output remains a private, root-owned JSON on the Faucet VPS. Does not
modify the Faucet service, nginx, claims, SQLite or network configuration.
"""
import argparse
import importlib.util
import json
from pathlib import Path
import sys

CONFIRM = 'CAPTURE_QBFT_PROOF_6549'
FORMAT = 'SCAVIUM_PX61_QBFT_PROOF_6549_V1'
ANCHOR = 8980223
ANCHOR_HASH = '0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f'


class CaptureError(Exception):
    pass


def require(ok, message):
    if not ok:
        raise CaptureError(message)


def load_bridge():
    path = Path(__file__).with_name('accept_px61_configured_rpc_6542.py')
    spec = importlib.util.spec_from_file_location('bridge6549', path)
    require(spec is not None and spec.loader is not None, 'RPC bridge 6542 not installed')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def inspect_pair(primary, secondary, qbft):
    items = []
    for url in (primary, secondary):
        require(qbft.quantity(qbft.rpc(url, 'eth_chainId'), 'chain id') == qbft.CHAIN_ID,
                'unexpected chain id')
        block = qbft.rpc(url, 'eth_getBlockByNumber', [hex(ANCHOR), False])
        require(isinstance(block, dict), 'historical block unavailable')
        require(qbft.quantity(block.get('number'), 'block number') == ANCHOR,
                'historical block number changed')
        require(isinstance(block.get('hash'), str) and
                block['hash'].lower() == ANCHOR_HASH, 'historical pinned block hash changed')
        validators = qbft.validator_set(url, ANCHOR)
        require(isinstance(validators, (tuple, list)) and 4 <= len(validators) <= 64,
                'invalid validator set')
        # Avoid arbitrary additional RPC keys in the output (e.g. unknown URLs or
        # client metadata). Header-only Ethereum fields are public chain data.
        keys = ('parentHash', 'sha3Uncles', 'miner', 'stateRoot',
                'transactionsRoot', 'receiptsRoot', 'logsBloom', 'difficulty',
                'number', 'gasLimit', 'gasUsed', 'timestamp', 'extraData',
                'mixHash', 'nonce', 'baseFeePerGas', 'withdrawalsRoot',
                'blobGasUsed', 'excessBlobGas', 'parentBeaconBlockRoot',
                'requestsHash', 'hash')
        header = {k: block[k] for k in keys if k in block and block[k] is not None}
        require(all(k in header for k in ('hash', 'extraData', 'parentHash', 'sha3Uncles', 'miner', 'stateRoot',
                'transactionsRoot', 'receiptsRoot', 'logsBloom', 'difficulty',
                'number', 'gasLimit', 'gasUsed', 'timestamp', 'mixHash', 'nonce')),
                'essential block header field absent')
        require(isinstance(header['extraData'], str) and
                2 < len(header['extraData']) <= 2 + 2 * 32768,
                'QBFT extraData oversized or absent')
        items.append({'chain_id': qbft.CHAIN_ID,
                      'validators': list(validators), 'header': header})
    require(items[0]['validators'] == items[1]['validators'],
            'different validator sets across two RPCs')
    for url in (primary, secondary):
        require(qbft.canonical_block(url, ANCHOR) == ANCHOR_HASH,
                'historical canonical block recheck failed')
    report = {'format': FORMAT, 'chain_id': qbft.CHAIN_ID, 'block': ANCHOR,
              'canonical_recheck': 'PASS', 'rpc': items}
    require(len(json.dumps(report, separators=(',', ':')).encode()) <= 192 * 1024,
            'snapshot exceeds offline verifier input budget')
    return report


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    mode = ap.add_mutually_exclusive_group(required=True)
    mode.add_argument('--plan', action='store_true')
    mode.add_argument('--execute', action='store_true')
    ap.add_argument('--confirm')
    ap.add_argument('--env-file', default='/etc/scavium-faucet/scavium-faucet.env')
    ap.add_argument('--secondary-index', type=int, default=0)
    ap.add_argument('--allow-http-rpc', action='store_true')
    ap.add_argument('--evidence-file')
    args = ap.parse_args(argv)
    try:
        require(args.plan or args.confirm == CONFIRM,
                'explicit confirmation required before evidence is produced')
        if args.execute:
            require(bool(args.evidence_file), 'private destination required')
        bridge = load_bridge()
        qbft = bridge.load_qbft()
        primary, secondaries = bridge.read_protected_config(args.env_file)
        a, b = bridge.choose_endpoints(qbft, primary, secondaries, args.secondary_index)
        from urllib.parse import urlsplit
        http_needed = urlsplit(a).scheme == 'http' or urlsplit(b).scheme == 'http'
        if args.plan:
            output = {'status': 'PASS', 'mode': 'PLAN_ONLY', 'network_access': False,
                      'block': ANCHOR, 'pinned_block_hash': ANCHOR_HASH,
                      'private_http_requires_explicit_opt_in': http_needed}
        else:
            bridge.validate_private_evidence_destination(args.evidence_file)
            require(not http_needed or args.allow_http_rpc,
                    'private HTTP requires explicit opt-in')
            report = inspect_pair(a, b, qbft)
            qbft.write_local_evidence(args.evidence_file, report)
            output = {'status': 'PASS', 'mode': 'CAPTURE_ONLY', 'block': ANCHOR,
                      'two_rpc_headers': 2, 'canonical_recheck': 'PASS',
                      'evidence_private': True,
                      'signature_authentication': 'NOT_PERFORMED_RUN_OFFLINE_6550'}
    except (CaptureError, OSError, ValueError):
        output = {'status': 'FAIL', 'reason': 'capture or protected configuration rejected'}
    except Exception:
        # No exceptions with RPC URLs or env snippets leave the process.
        output = {'status': 'FAIL', 'reason': 'RPC/header observation rejected'}
    print(json.dumps(output, sort_keys=True, indent=2))
    return 0 if output['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
