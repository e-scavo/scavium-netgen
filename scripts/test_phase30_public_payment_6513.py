#!/usr/bin/env python3
"""Adversarial read-only HTTP release gate tests; no external connections."""
import importlib.util
import unittest
from pathlib import Path
from unittest.mock import patch

SOURCE = Path(__file__).parent / 'impl26' / 'verify-phase30-public-payment-6513.py'
spec = importlib.util.spec_from_file_location('release_gate_6513', SOURCE)
gate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gate)
CID = 'claim_e982cdf56e6c1377e70b66174e33d115'
ADDR = '0xC59cb44013B6671fe4d11A4257053d944Caa5aBB'
TX = '0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497'
AMOUNT = '1000000000000000000'
URL = 'https://faucet.testnet.scavium.network'


def payment():
    return {'id': CID, 'address': ADDR, 'status': 'confirmed',
            'amount_wei': AMOUNT, 'tx_hash': TX}


def records():
    return [{'chain_id': 1987374788}, payment(),
            {'address': ADDR, 'claims': [payment()],
             'pagination': {'limit': 50, 'offset': 0, 'count': 1, 'has_more': False}}]


class ReleaseGate6513(unittest.TestCase):
    def run_case(self, responses, **kwargs):
        with patch.object(gate, 'read_json', side_effect=responses) as reader:
            result = gate.accept(kwargs.get('origin', URL), CID, ADDR, TX, AMOUNT,
                                 kwargs.get('chain', 1987374788))
        return result, [c.args[0] for c in reader.call_args_list]

    def test_existing_confirmed_payment_detail_and_history(self):
        report, urls = self.run_case(records())
        self.assertEqual(report['status'], 'PASS')
        self.assertEqual(len(urls), 3)
        self.assertTrue(urls[0].endswith('/api/v1/config'))
        self.assertIn('/history?limit=50&offset=0', urls[-1])

    def test_wrong_chain_id_fails_before_payment(self):
        with self.assertRaisesRegex(gate.GateError, 'chain ID'):
            self.run_case([{'chain_id': 4}])

    def test_wrong_recipient_claim_fails(self):
        response = records()
        response[1]['address'] = '0x' + '1'*40
        with self.assertRaisesRegex(gate.GateError, 'recipient mismatch'):
            self.run_case(response)

    def test_hash_missing_or_changed_fails(self):
        for field in (None, '0x' + 'f'*64):
            with self.subTest(field=field):
                response = records()
                response[1]['tx_hash'] = field
                with self.assertRaisesRegex(gate.GateError, 'tx hash mismatch'):
                    self.run_case(response)

    def test_hash_corrupt_in_history_fails(self):
        response = records()
        response[2]['claims'][0]['tx_hash'] = ''
        with self.assertRaisesRegex(gate.GateError, 'address history: tx hash mismatch'):
            self.run_case(response)

    def test_amount_mismatch_fails(self):
        response = records()
        response[2]['claims'][0]['amount_wei'] = '2'
        with self.assertRaisesRegex(gate.GateError, 'amount mismatch'):
            self.run_case(response)

    def test_missing_history_fails(self):
        response = records()
        response[2]['claims'] = []
        response[2]['pagination']['count'] = 0
        with self.assertRaisesRegex(gate.GateError, 'not found'):
            self.run_case(response)

    def test_invalid_pagination_fails(self):
        response = records()
        response[2]['pagination']['count'] = 2
        with self.assertRaisesRegex(gate.GateError, 'pagination malformed'):
            self.run_case(response)

    def test_http_and_embedded_credentials_rejected(self):
        for origin in ('http://faucet.testnet.scavium.network',
                       'https://user:pass@faucet.testnet.scavium.network',
                       'https://faucet.testnet.scavium.network/path'):
            with self.subTest(origin=origin):
                with patch.object(gate, 'read_json') as reader:
                    with self.assertRaisesRegex(gate.GateError, 'bare HTTPS'):
                        gate.accept(origin, CID, ADDR, TX, AMOUNT, 1987374788)
                    reader.assert_not_called()

    def test_transport_failure_blocks_success(self):
        with self.assertRaises(OSError):
            self.run_case([OSError('TLS failure')])

    def test_only_read_only_http_get_method_used(self):
        import urllib.request
        with patch.object(gate.OPENER, 'open') as fn:
            class Response:
                status = 200
                def __enter__(self): return self
                def __exit__(self, *_): return False
                def read(self, n): return b'{"chain_id":1987374788}'
            fn.return_value = Response()
            gate.read_json(URL + '/api/v1/config')
            self.assertEqual(fn.call_args.args[0].get_method(), 'GET')
            self.assertFalse(fn.call_args.args[0].data)


if __name__ == '__main__':
    unittest.main()
