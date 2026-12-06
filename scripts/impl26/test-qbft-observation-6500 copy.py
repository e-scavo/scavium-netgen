#!/usr/bin/env python3
"""Synthetic two-node QBFT JSON-RPC drill; no external chain calls."""
import importlib.util
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
import threading
import unittest

SPEC = importlib.util.spec_from_file_location('qbft6500', Path(__file__).resolve().parents[1] / 'accept-impl26-px61-qbft-6500.py')
qbft = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(qbft)


class Handler(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        pass

    def do_POST(self):
        length = int(self.headers.get('Content-Length', 0))
        body = json.loads(self.rfile.read(length))
        method, params = body['method'], body.get('params', [])
        cfg = self.server.cfg
        anchor = qbft.ANCHOR_NUMBER
        if method == 'eth_chainId':
            value = hex(cfg.get('chain', qbft.CHAIN_ID))
        elif method == 'eth_blockNumber':
            value = hex(cfg.get('head', anchor + 100))
        elif method == 'eth_getBlockByNumber':
            number = int(params[0], 16)
            if number == 0:
                value = {'number': hex(number), 'hash': cfg.get('genesis', '0x' + 'a' * 64)}
            elif number == anchor:
                value = {'number': hex(number), 'hash': cfg.get('anchor', qbft.ANCHOR_HASH)}
            else:
                seen = getattr(self.server, 'common_reads', 0)
                self.server.common_reads = seen + 1
                value = {'number': hex(number), 'hash': (
                    cfg['reorg_common_after_first'] if seen >= 1 and
                    'reorg_common_after_first' in cfg else cfg.get('common', '0x' + 'b' * 64))}
        elif method == 'eth_getTransactionByHash':
            value = {'hash': cfg.get('tx_hash', qbft.PAYOUT_TX),
                     'blockHash': cfg.get('tx_block_hash', qbft.ANCHOR_HASH),
                     'blockNumber': cfg.get('tx_block_number', hex(anchor)),
                     'from': cfg.get('tx_from', '0x' + 'a' * 40),
                     'to': cfg.get('tx_to', qbft.PAYOUT_TO),
                     'value': cfg.get('tx_value', hex(qbft.PAYOUT_VALUE_WEI))}
        elif method == 'eth_getTransactionReceipt':
            value = {'transactionHash': cfg.get('receipt_hash', qbft.PAYOUT_TX),
                     'blockHash': cfg.get('receipt_block_hash', qbft.ANCHOR_HASH),
                     'blockNumber': cfg.get('receipt_block_number', hex(anchor)),
                     'status': cfg.get('receipt_status', '0x1')}
        elif method == 'qbft_getValidatorsByBlockNumber':
            number = int(params[0], 16)
            key = 'anchor_validators' if number == anchor else 'head_validators'
            value = cfg.get(key, ['0x' + '1' * 40, '0x' + '2' * 40])
        else:
            self.send_response(400)
            self.end_headers()
            return
        encoded = json.dumps({'jsonrpc': '2.0', 'id': body['id'], 'result': value}).encode('utf-8')
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(encoded)))
        self.end_headers()
        self.wfile.write(encoded)


class Tests(unittest.TestCase):
    def setUp(self):
        self.servers = []

    def tearDown(self):
        for server in self.servers:
            server.shutdown()
            server.server_close()

    def start(self, cfg=None):
        server = ThreadingHTTPServer(('127.0.0.1', 0), Handler)
        server.cfg = cfg or {}
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        self.servers.append(server)
        return 'http://127.0.0.1:' + str(server.server_address[1])

    def run_pair(self, first=None, second=None, depth=12):
        return qbft.observe(self.start(first), self.start(second), depth, True)

    def test_two_matching_qbft_nodes_pass_observation_only(self):
        report = self.run_pair({'head': qbft.ANCHOR_NUMBER + 100}, {'head': qbft.ANCHOR_NUMBER + 101})
        self.assertEqual(report['status'], 'PASS')
        self.assertEqual(report['observations']['payout_anchor']['validator_count'], 2)
        self.assertEqual(report['shared_block'], qbft.ANCHOR_NUMBER + 100)
        self.assertTrue(report['historical_receipt']['two_rpc_agreement'])
        self.assertTrue(any('not by themselves prove' in text for text in report['limitations']))

    def test_mismatched_anchor_and_validator_sets_fail(self):
        for field, value in (('anchor', '0x' + 'c' * 64),
                             ('anchor_validators', ['0x' + '3' * 40]),
                             ('head_validators', ['0x' + '3' * 40]),
                             ('common', '0x' + 'f' * 64),
                             ('genesis', '0x' + '0' * 64),
                             ('chain', 12345)):
            with self.subTest(field=field):
                with self.assertRaises(qbft.ObservationError):
                    self.run_pair({}, {field: value})

    def test_undersynchronized_node_and_invalid_set_fail(self):
        with self.assertRaises(qbft.ObservationError):
            self.run_pair({}, {'head': qbft.ANCHOR_NUMBER + 2}, 12)
        with self.assertRaises(qbft.ObservationError):
            self.run_pair({}, {'head_validators': ['0x' + '1' * 40] * 2})

    def test_missing_duplicate_or_untrusted_urls_and_non_readonly_rpc_fail(self):
        a = self.start()
        for p, s, allow in ((a, a, True), (a, '', True), (a, self.start(), False)):
            with self.assertRaises(qbft.ObservationError):
                qbft.observe(p, s, allow_http=allow)
        with self.assertRaises(qbft.ObservationError):
            qbft.rpc(a, 'eth_sendRawTransaction', ['0xdead'])


if __name__ == '__main__':
    unittest.main()
