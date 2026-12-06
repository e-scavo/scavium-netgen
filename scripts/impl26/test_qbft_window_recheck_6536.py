"""PX6.1 re-read canonical anchors after validator/receipt observation."""
import importlib.util
from pathlib import Path
import unittest

p = Path(__file__).with_name('test-qbft-observation-6500.py')
spec = importlib.util.spec_from_file_location('fixture6536', p)
f = importlib.util.module_from_spec(spec)
spec.loader.exec_module(f)


class WindowRecheck6536(f.Tests):
    def test_stable_common_head_is_rechecked(self):
        result = self.run_pair()
        self.assertEqual(result['canonical_recheck'], 'PASS')
        self.assertEqual(result['common_head_hash'], '0x' + 'b' * 64)

    def test_provider_reorging_during_observation_is_rejected(self):
        with self.assertRaisesRegex(f.qbft.ObservationError, 'moved during observation'):
            self.run_pair({}, {'reorg_common_after_first': '0x' + 'd' * 64})


if __name__ == '__main__':
    unittest.main()
