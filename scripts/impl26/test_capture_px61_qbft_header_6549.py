"""Synthetic, offline acceptance checks: no RPC, root env or TESTNET used."""
import contextlib
import importlib.util
import io
import json
from pathlib import Path
import unittest
from unittest import mock

SPEC = importlib.util.spec_from_file_location('capture6549', Path(__file__).with_name('capture_px61_qbft_header_6549.py'))
capture = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(capture)


def fake_header():
    return {'parentHash': '0x' + '1'*64, 'sha3Uncles': '0x'+'2'*64,
            'miner': '0x'+'0'*40, 'stateRoot':'0x'+'2'*64,
            'transactionsRoot':'0x'+'3'*64, 'receiptsRoot':'0x'+'4'*64,
            'logsBloom':'0x'+'0'*512, 'difficulty':'0x1',
            'number':hex(capture.ANCHOR), 'gasLimit':'0x100000',
            'gasUsed':'0x5000', 'timestamp':'0x100',
            'extraData':'0xc0', 'mixHash':'0x'+'0'*64,
            'nonce':'0x0000000000000000', 'hash': capture.ANCHOR_HASH,
            'rpcUrl':'https://secret-host.example/?token=PRIVATE',
            'transactions':[{'hash':'unsafe'}]}

class FakeQBFT:
    CHAIN_ID = 1987374788
    def __init__(self):
        self.calls = []
        self.different = False
        self.changed = False
        self.omit = None
        self.oversized = False
    def rpc(self, url, method, params=None):
        self.calls.append(method)
        if method == 'eth_chainId': return hex(self.CHAIN_ID)
        if method == 'eth_getBlockByNumber':
            h = fake_header()
            if self.different and url == 'b': h['hash'] = '0x'+'a'*64
            if self.omit: h.pop(self.omit)
            if self.oversized: h['extraData'] = '0x' + 'aa'*32769
            return h
        raise AssertionError('unexpected RPC '+method)
    def quantity(self, val, name):
        return int(val,16)
    def validator_set(self, url, number):
        self.calls.append('qbft_getValidatorsByBlockNumber')
        return ['0x'+f'{i:040x}' for i in range(1,12)]
    def canonical_block(self, url, number):
        self.calls.append('canonical_block')
        return ('0x'+'9'*64) if self.changed else capture.ANCHOR_HASH

class CaptureTests(unittest.TestCase):
    def test_pinned_header_collection_and_privacy(self):
        q = FakeQBFT()
        report = capture.inspect_pair('a','b',q)
        self.assertEqual(len(report['rpc']), 2)
        self.assertEqual(report['format'], capture.FORMAT)
        self.assertEqual(report['canonical_recheck'],'PASS')
        self.assertNotIn('secret-host',json.dumps(report))
        self.assertNotIn('rpcUrl',json.dumps(report))
        self.assertNotIn('transactions',report['rpc'][0]['header'])
        self.assertEqual(q.calls.count('eth_chainId'),2)
        self.assertEqual(q.calls.count('eth_getBlockByNumber'),2)
        self.assertEqual(q.calls.count('qbft_getValidatorsByBlockNumber'),2)
        self.assertTrue(set(q.calls) <= {'eth_chainId','eth_getBlockByNumber',
                                           'qbft_getValidatorsByBlockNumber','canonical_block'})
    def test_fails_on_different_block_hash(self):
        q = FakeQBFT(); q.different = True
        with self.assertRaises(capture.CaptureError): capture.inspect_pair('a','b',q)
    def test_fails_on_reorg(self):
        q = FakeQBFT(); q.changed = True
        with self.assertRaisesRegex(capture.CaptureError, 'recheck'):
            capture.inspect_pair('a','b',q)
    def test_fails_if_required_header_field_missing(self):
        q = FakeQBFT(); q.omit='miner'
        with self.assertRaisesRegex(capture.CaptureError,'essential'):
            capture.inspect_pair('a','b',q)
    def test_fails_if_large_extra_data(self):
        q = FakeQBFT(); q.oversized = True
        with self.assertRaisesRegex(capture.CaptureError, 'oversized'):
            capture.inspect_pair('a','b',q)
    def test_requires_confirmation_before_rpc(self):
        from types import SimpleNamespace
        q=FakeQBFT(); q.write_local_evidence=mock.Mock()
        bridge=SimpleNamespace(
            load_qbft=lambda:q,
            read_protected_config=lambda path: ('https://rpc-a.invalid', ['https://rpc-b.invalid']),
            choose_endpoints=lambda qbft,p,others,i: (p,others[i]),
            validate_private_evidence_destination=mock.Mock())
        with mock.patch.object(capture, 'load_bridge',return_value=bridge):
            with contextlib.redirect_stdout(io.StringIO()) as buff:
                self.assertEqual(capture.main(['--plan']),0)
            self.assertFalse(q.calls)
            self.assertFalse(json.loads(buff.getvalue())['network_access'])
            with contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(capture.main(['--execute', '--evidence-file','/root/private/report.json']),1)
            self.assertFalse(q.calls)
            q.write_local_evidence.assert_not_called()
            with contextlib.redirect_stdout(io.StringIO()) as buff:
                self.assertEqual(capture.main(['--execute','--confirm',capture.CONFIRM,
                                               '--evidence-file','/root/private/report.json']),0)
            self.assertEqual(json.loads(buff.getvalue())['signature_authentication'],
                             'NOT_PERFORMED_RUN_OFFLINE_6550')
            q.write_local_evidence.assert_called_once()
            self.assertTrue(bridge.validate_private_evidence_destination.called)
    def test_rejects_http_without_opt_in(self):
        from types import SimpleNamespace
        q=FakeQBFT()
        bridge=SimpleNamespace(load_qbft=lambda:q,
            read_protected_config=lambda path:('http://10.2.0.10', ['https://rpc-b.invalid']),
            choose_endpoints=lambda qbft,p,others,i:(p,others[i]),
            validate_private_evidence_destination=lambda p:None)
        with mock.patch.object(capture, 'load_bridge',return_value=bridge):
            with contextlib.redirect_stdout(io.StringIO()) as buff:
                self.assertEqual(capture.main(['--execute','--confirm',capture.CONFIRM,
                                               '--evidence-file','/root/private/report.json']),1)
            self.assertFalse(q.calls)
            self.assertNotIn('10.2.0.10',buff.getvalue())

if __name__ == '__main__':
    unittest.main()
