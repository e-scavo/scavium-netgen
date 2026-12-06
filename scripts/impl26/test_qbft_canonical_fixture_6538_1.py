"""Regression: the *canonical* 6500 fixture must support the 6533/6536 RPC contract.

Uses localhost synthetic servers only. No wallet, write RPC or external network.
"""
import importlib.util
from pathlib import Path
import unittest

FIXTURE_PATH = Path(__file__).with_name('test-qbft-observation-6500.py')
SPEC = importlib.util.spec_from_file_location('fixture6538_1', FIXTURE_PATH)
fixture = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(fixture)
qbft = fixture.qbft


class CanonicalFixture6538_1(fixture.Tests):
    def test_native_transaction_supported_by_canonical_fixture(self):
        url = self.start()
        transfer = qbft.verified_payout_transaction6533(url)
        self.assertEqual(transfer[0], qbft.PAYOUT_TX)
        self.assertEqual(transfer[3], qbft.PAYOUT_TO)
        self.assertEqual(transfer[4], qbft.PAYOUT_VALUE_WEI)

    def test_canonical_fixture_rejects_changed_native_transfer(self):
        for field, altered in (
            ('tx_to', '0x' + '9' * 40),
            ('tx_value', hex(qbft.PAYOUT_VALUE_WEI + 1)),
        ):
            with self.subTest(field=field), self.assertRaises(qbft.ObservationError):
                self.run_pair({field: altered}, {field: altered})

    def test_canonical_fixture_detects_mid_observation_reorg(self):
        with self.assertRaisesRegex(qbft.ObservationError, 'moved during observation'):
            self.run_pair({}, {'reorg_common_after_first': '0x' + 'd' * 64})

    def test_fixture_name_is_canonical_not_copy(self):
        self.assertEqual(FIXTURE_PATH.name, 'test-qbft-observation-6500.py')
        self.assertTrue(FIXTURE_PATH.is_file())


if __name__ == '__main__':
    unittest.main()
