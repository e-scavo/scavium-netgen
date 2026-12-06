"""PX6.1 two-RPC native payout data identity, local synthetic HTTP only."""
import importlib.util
from pathlib import Path
import unittest

src = Path(__file__).with_name('test-qbft-payout-receipt-6524.py')
spec = importlib.util.spec_from_file_location('fixture6533', src)
fixture = importlib.util.module_from_spec(spec)
spec.loader.exec_module(fixture)
qbft = fixture.qbft


class HistoricalNativeTransfer6533(fixture.HistoricalReceipt6524):
    def test_pinned_payout_recipient_and_value_on_both_nodes(self):
        report = self.observe()
        self.assertEqual(report['historical_native_transfer']['recipient'], qbft.PAYOUT_TO)
        self.assertEqual(report['historical_native_transfer']['amount_wei'], str(qbft.PAYOUT_VALUE_WEI))
        self.assertTrue(report['historical_native_transfer']['two_rpc_agreement'])

    def test_other_payout_amount_or_recipient_cannot_pass_even_on_both(self):
        for field, value in (('tx_to', '0x' + 'b' * 40),
                             ('tx_value', hex(qbft.PAYOUT_VALUE_WEI + 1)),
                             ('tx_block_hash', '0x' + 'c' * 64),
                             ('tx_block_number', hex(qbft.ANCHOR_NUMBER + 1)),
                             ('tx_hash', '0x' + 'd' * 64)):
            with self.subTest(field=field):
                with self.assertRaises(qbft.ObservationError):
                    self.observe({field: value}, {field: value})

    def test_second_rpc_disagreement_and_invalid_sender_fail(self):
        with self.assertRaises(qbft.ObservationError):
            self.observe({}, {'tx_from': '0x' + 'b' * 40})
        with self.assertRaises(qbft.ObservationError):
            self.observe({}, {'tx_from': 'invalid'})

    def test_method_is_read_only_allowlisted(self):
        url = self.rpc()
        tx = qbft.verified_payout_transaction6533(url)
        self.assertEqual(tx[3], qbft.PAYOUT_TO)
        with self.assertRaises(qbft.ObservationError):
            qbft.rpc(url, 'eth_sendRawTransaction', ['0x1234'])


if __name__ == '__main__':
    unittest.main()
