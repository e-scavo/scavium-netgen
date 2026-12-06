#!/usr/bin/env python3
"""Focal synthetic RPC tests: canonical payout receipt from both endpoints.

No network beyond local 127.0.0.1 test servers, no real RPC or live service.
"""
import importlib.util
from pathlib import Path
import unittest

SOURCE = Path(__file__).with_name('test-qbft-observation-6500.py')
SPEC = importlib.util.spec_from_file_location('fixture_qbft6500_6524', SOURCE)
fixture = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(fixture)
qbft = fixture.qbft


class HistoricalReceipt6524(unittest.TestCase):
    def setUp(self):
        self.servers = []

    def tearDown(self):
        for server in self.servers:
            server.shutdown()
            server.server_close()

    def rpc(self, config=None):
        server = fixture.ThreadingHTTPServer(('127.0.0.1', 0), fixture.Handler)
        server.cfg = config or {}
        thread = fixture.threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        self.servers.append(server)
        return 'http://127.0.0.1:' + str(server.server_address[1])

    def observe(self, a=None, b=None):
        return qbft.observe(self.rpc(a), self.rpc(b), 12, True)

    def test_receipt_matches_pinned_transaction_on_both_nodes(self):
        report = self.observe()
        receipt = report['historical_receipt']
        self.assertEqual(receipt['status'], 1)
        self.assertEqual(receipt['tx_hash'], qbft.PAYOUT_TX)
        self.assertEqual(receipt['block'], qbft.ANCHOR_NUMBER)
        self.assertTrue(receipt['two_rpc_agreement'])
        self.assertTrue(any('not by themselves prove' in x for x in report['limitations']))

    def test_second_provider_cannot_forge_different_receipt(self):
        for field, value in (
            ('receipt_hash', '0x' + '1' * 64),
            ('receipt_block_hash', '0x' + '2' * 64),
            ('receipt_block_number', hex(qbft.ANCHOR_NUMBER + 1)),
            ('receipt_status', '0x0'),
            ('receipt_status', 'bad'),
            ('receipt_block_number', 'invalid'),
            ('receipt_hash', None),
            ('receipt_block_hash', None),
        ):
            with self.subTest(field=field, value=value):
                with self.assertRaises(qbft.ObservationError):
                    self.observe({}, {field: value})

    def test_both_providers_must_pin_the_same_historical_fact(self):
        # Even two mutually consistent but wrong observations are never PASS.
        bogus = {'receipt_hash': '0x' + '3' * 64}
        with self.assertRaises(qbft.ObservationError):
            self.observe(bogus, bogus)
        with self.assertRaises(qbft.ObservationError):
            self.observe({'receipt_status': '0x0'}, {'receipt_status': '0x0'})

    def test_receipt_rpc_is_allowlisted_but_writes_are_not(self):
        u = self.rpc()
        self.assertIsInstance(qbft.verified_payout_receipt6523(u), tuple)
        for method in ('eth_sendTransaction', 'eth_sendRawTransaction', 'personal_unlockAccount'):
            with self.subTest(method=method), self.assertRaises(qbft.ObservationError):
                qbft.rpc(u, method, [])


if __name__ == '__main__':
    unittest.main()
