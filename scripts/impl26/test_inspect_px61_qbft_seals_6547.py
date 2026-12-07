"""Offline structural Besu QBFT seal tests; synthetic RLP/JSON-RPC responses."""
import importlib.util
import contextlib
import io
import json
from pathlib import Path
import unittest
from unittest import mock

SPEC = importlib.util.spec_from_file_location('seals6547', Path(__file__).with_name('inspect_px61_qbft_seals_6547.py'))
seals = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(seals)


def enc(s):
    if isinstance(s, list):
        raw = b''.join(enc(x) for x in s)
        if len(raw) <= 55:
            return bytes([0xc0 + len(raw)]) + raw
        length = len(raw).to_bytes((len(raw).bit_length() + 7) // 8, 'big')
        return bytes([0xf7 + len(length)]) + length + raw
    if len(s) == 1 and s[0] < 0x80:
        return s
    if len(s) <= 55:
        return bytes([0x80 + len(s)]) + s
    length = len(s).to_bytes((len(s).bit_length() + 7) // 8, 'big')
    return bytes([0xb7 + len(length)]) + length + s


VALS = ['0x' + f'{i:040x}' for i in range(1, 12)]


def extra(count=8, embedded=True, duplicates=False):
    sigs = [bytes([i + 1])*65 for i in range(count)]
    if duplicates and count > 1:
        sigs[-1] = sigs[0]
    data = [bytes(32), [bytes.fromhex(v[2:]) for v in VALS] if embedded else [],
            [], b'', sigs]
    return '0x' + enc(data).hex()


class FakeQBFT:
    CHAIN_ID = 1987374788
    HEX32 = __import__('re').compile(r'0x[0-9a-f]{64}\Z')
    def __init__(self, value=None, mismatch=False):
        self.value = value or extra()
        self.mismatch = mismatch
    def rpc(self, url, method, params=None):
        if method == 'eth_chainId':
            return hex(self.CHAIN_ID)
        if method == 'eth_getBlockByNumber':
            return {'number': params[0], 'hash': '0x' + ('3' if not self.mismatch or url == 'a' else '4')*64,
                    'extraData': self.value}
        raise RuntimeError('unexpected RPC call')
    def validator_set(self, url, number):
        return tuple(sorted(VALS))
    def quantity(self, v, label):
        return int(v, 16)
    def canonical_block(self, url, number):
        return '0x' + '3'*64


class SealTests(unittest.TestCase):
    def test_eight_of_eleven_structural_seals_pass(self):
        r = seals.inspect_pair('a', 'b', 8980223, FakeQBFT())
        self.assertEqual(r['quorum_minimum'], 8)
        self.assertEqual(r['commit_seal_count'], 8)
        self.assertEqual(r['signature_authentication'], 'NOT_PERFORMED')

    def test_more_than_quorum_passes(self):
        r = seals.inspect_pair('a', 'b', 8980223, FakeQBFT(extra(11)))
        self.assertEqual(r['commit_seal_count'], 11)

    def test_contract_selection_empty_validator_list(self):
        r = seals.inspect_pair('a', 'b', 8980223, FakeQBFT(extra(8, embedded=False)))
        self.assertEqual(r['validator_count'], 11)

    def test_refuse_too_few_seals(self):
        with self.assertRaisesRegex(seals.SealError, 'quorum'):
            seals.inspect_pair('a', 'b', 8980223, FakeQBFT(extra(7)))

    def test_refuse_duplicate_seals(self):
        with self.assertRaisesRegex(seals.SealError, 'duplicate'):
            seals.decode_qbft_extra(extra(8, duplicates=True))

    def test_refuse_invalid_headers_and_rlp(self):
        for raw in ('0x', '0xzz', '0xc0', '0x00', '0xff', '0xb80100',
                    '0x' + '00'*32769, '0x80'):
            with self.subTest(raw=raw[:12]), self.assertRaises(seals.SealError):
                seals.decode_qbft_extra(raw)

    def test_refuse_tampered_validator_membership(self):
        wrong = ['0x'+'0'*40]*11
        body = '0x' + enc([bytes(32), [bytes.fromhex(v[2:]) for v in wrong], [], b'', [bytes([i])*65 for i in range(8)]]).hex()
        with self.assertRaisesRegex(seals.SealError, 'validator list'):
            seals.inspect_pair('a', 'b', 8980223, FakeQBFT(body))

    def test_refuse_provider_disagreement(self):
        with self.assertRaises(seals.SealError):
            seals.inspect_pair('a', 'b', 8980223, FakeQBFT(mismatch=True))

    def test_plan_and_execute_only_after_confirmation(self):
        from types import SimpleNamespace
        q = FakeQBFT()
        q.write_local_evidence = mock.Mock()
        bridge = SimpleNamespace(
            load_qbft=lambda: q,
            read_protected_config=lambda path: ('https://r01.invalid', ['https://r02.invalid']),
            choose_endpoints=lambda qbft, p, secondaries, index: (p, secondaries[index]),
            validate_private_evidence_destination=mock.Mock(),
        )
        with mock.patch.object(seals, 'load_bridge', return_value=bridge), \
                mock.patch.object(seals, 'inspect_pair', wraps=seals.inspect_pair) as observation:
            with contextlib.redirect_stdout(io.StringIO()) as buffer:
                self.assertEqual(seals.main(['--plan']), 0)
            self.assertEqual(json.loads(buffer.getvalue())['network_access'], False)
            observation.assert_not_called()
            with contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(seals.main(['--execute', '--evidence-file', '/tmp/unsafe']), 1)
            observation.assert_not_called()
            with contextlib.redirect_stdout(io.StringIO()) as buffer:
                self.assertEqual(seals.main(['--execute', '--confirm', seals.CONFIRM,
                                             '--evidence-file', '/root/private/new.json']), 0)
            self.assertIn('STRUCTURAL_QUORUM_OBSERVED', buffer.getvalue())
            self.assertEqual(observation.call_count, 1)
            q.write_local_evidence.assert_called_once()

    def test_no_private_credentials_and_no_live_rpc_in_plan(self):
        with mock.patch.object(seals, 'load_bridge') as get_bridge:
            # The plan tests separately in integration; ensure decoder never does I/O.
            self.assertEqual(seals.decode_qbft_extra(extra())['seal_count'], 8)
            get_bridge.assert_not_called()


if __name__ == '__main__':
    unittest.main()
