"""Focused PX5.1/PX5.2 public RPC and PX5.3 approver deployment cutover contracts."""
import hashlib
import contextlib
import tempfile
from unittest.mock import patch
import importlib.util
import io
import json
from pathlib import Path
import unittest
from urllib.error import URLError

ROOT = Path(__file__).resolve().parents[1]
modpath = Path(__file__).with_name('scavium-faucet-deployment-preflight.py')
spec = importlib.util.spec_from_file_location('preflight_cutover_6471', modpath)
preflight = importlib.util.module_from_spec(spec)
spec.loader.exec_module(preflight)
DEPLOY = ROOT / 'docs/scavium-faucet/deployment'


class Response(io.BytesIO):
    def getcode(self): return 200


class PublicWalletRPCProbe(unittest.TestCase):
    genesis = '0x' + 'ab' * 32
    url = 'https://public-rpc.example.org/provider'

    def reply(self, request, timeout=5):
        self.assertEqual(request.full_url, self.url)
        self.assertEqual(request.get_method(), 'POST')
        self.assertEqual(timeout, 5)
        self.assertIsNone(request.get_header('Authorization'))
        body = json.loads(request.data)
        self.assertEqual(body['jsonrpc'], '2.0')
        self.assertIn(body['method'], ('eth_chainId', 'eth_getBlockByNumber'))
        if body['method'] == 'eth_chainId':
            value = '0x7a69' if not getattr(self, 'wrong_chain', False) else '0x1'
        else:
            self.assertEqual(body['params'], ['0x0', False])
            value = {'hash': getattr(self, 'genesis_value', self.genesis)}
        return Response(json.dumps({'jsonrpc':'2.0', 'id':1, 'result':value}).encode())

    def test_matching_chain_and_pinned_genesis(self):
        result = preflight.probe_wallet_rpc(self.url, '31337', self.genesis, self.reply)
        self.assertEqual(result['status'], 'PASS', result)
        self.assertTrue(result['genesis_pin_match'])
        self.assertNotIn(self.url, json.dumps(result))

    def test_chain_mismatch_blocks_genesis_lookup(self):
        self.wrong_chain = True
        result = preflight.probe_wallet_rpc(self.url, '31337', self.genesis, self.reply)
        self.assertEqual(result['status'], 'FAIL')
        self.assertFalse(result['genesis_observed'])

    def test_genesis_fork_rejected(self):
        self.genesis_value = '0x' + 'ef' * 32
        result = preflight.probe_wallet_rpc(self.url, '31337', self.genesis, self.reply)
        self.assertEqual(result['status'], 'FAIL', result)
        self.assertFalse(result['genesis_pin_match'])

    def test_canonical_identity_without_pin_is_observation_only(self):
        result = preflight.probe_wallet_rpc(self.url, '31337', opener=self.reply)
        self.assertEqual(result['status'], 'PASS')
        self.assertIsNone(result['genesis_pin_match'])
        self.assertIn('no browser', result['scope'])

    def test_provider_errors_fail_without_leaking(self):
        def failed(_request, timeout=5):
            raise URLError('secret-provider-error')
        result = preflight.probe_wallet_rpc(self.url, '31337', self.genesis, failed)
        self.assertEqual(result['status'], 'FAIL')
        self.assertNotIn('secret-provider', str(result))
        def too_large(_request, timeout=5): return Response(b' ' * 65537)
        self.assertEqual(preflight.probe_wallet_rpc(self.url, '31337', opener=too_large)['status'], 'FAIL')
        def malformed(_request, timeout=5): return Response(b'{"jsonrpc":"2.0","id":1,"error":{"code":1}}')
        self.assertEqual(preflight.probe_wallet_rpc(self.url, '31337', opener=malformed)['status'], 'FAIL')


class ApproverCutoverDeployment(unittest.TestCase):
    def setUp(self):
        self.env = preflight.env_file(DEPLOY / 'scavium-faucet.env.example')
        self.env.update({
            'SCAVIUM_FAUCET_CHAIN_ID': '31337',
            'SCAVIUM_FAUCET_ADMIN_TOKEN': 'admin-secret-6342-example',
            'SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN': 'operator-secret-6342-example',
            'SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN': 'viewer-secret-6342-example',
            'SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY': 'a' * 64,
            'SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY': 'b' * 64,
        })
        self.nginx = (DEPLOY/'scavium-faucet.nginx.conf.template').read_text()
        self.service = (DEPLOY/'scavium-faucet.service.template').read_text()
        self.old = hashlib.sha256(bytes.fromhex('a'*64)).hexdigest()
        self.new = hashlib.sha256(bytes.fromhex('b'*64)).hexdigest()

    def check(self, **kw): return preflight.validate(self.env, self.nginx, self.service, **kw)

    def test_overlap_then_promotion_with_public_fingerprint_pin(self):
        self.assertEqual(self.check(rollover_phase='overlap')['status'], 'PASS')
        self.env['SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY'] = 'b'*64
        self.env['SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY'] = ''
        self.assertEqual(self.check(rollover_phase='promoted', expected_active_sha256=self.new,
                                    retired_sha256=self.old)['status'], 'PASS')
        self.assertEqual(self.check(rollover_phase='overlap')['status'], 'FAIL')

    def test_retired_old_key_still_configured_cannot_pass_promotion(self):
        self.env['SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY'] = ''
        self.assertEqual(self.check(rollover_phase='promoted', expected_active_sha256=self.new,
                                    retired_sha256=self.old)['status'], 'FAIL')
        self.env['SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY'] = 'b'*64
        self.assertEqual(self.check(rollover_phase='promoted', expected_active_sha256=self.new,
                                    retired_sha256=self.old)['status'], 'FAIL')

    def test_promoted_requires_both_pins_and_disallows_same(self):
        self.env['SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY'] = 'b'*64
        self.env['SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY'] = ''
        self.assertEqual(self.check(rollover_phase='promoted', expected_active_sha256=self.new)['status'], 'FAIL')
        self.assertEqual(self.check(rollover_phase='promoted', expected_active_sha256=self.new,
                                    retired_sha256=self.new)['status'], 'FAIL')

    def test_cli_cutover_and_public_rpc_probe_opt_in(self):
        self.env['SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY'] = 'b'*64
        self.env['SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY'] = ''
        self.env['SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL'] = 'https://public-rpc.example.org/provider'
        with tempfile.TemporaryDirectory() as td:
            path = Path(td)/'faucet.env'
            path.write_text('\n'.join(f'{key}={value}' for key,value in self.env.items())+'\n')
            args = ['--env',str(path),'--nginx',str(DEPLOY/'scavium-faucet.nginx.conf.template'),
                    '--service',str(DEPLOY/'scavium-faucet.service.template'),
                    '--rollover-phase','promoted','--expected-active-key-sha256',self.new,
                    '--retired-key-sha256',self.old,'--probe-wallet-rpc',
                    '--expect-wallet-genesis','0x'+'ab'*32]
            output = io.StringIO()
            with patch.object(preflight, 'probe_wallet_rpc', return_value={'status':'PASS'}) as mock_probe:
                with contextlib.redirect_stdout(output):
                    status = preflight.main(args)
            self.assertEqual(status, 0, output.getvalue())
            self.assertEqual(json.loads(output.getvalue())['wallet_rpc_probe']['status'], 'PASS')
            mock_probe.assert_called_once_with(self.env['SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL'],
                                              '31337','0x'+'ab'*32)
            # Without opt-in, no remote RPC can be triggered.
            output = io.StringIO()
            with patch.object(preflight, 'probe_wallet_rpc', side_effect=AssertionError('unexpected network call')):
                with contextlib.redirect_stdout(output):
                    self.assertEqual(preflight.main(args[:-3]), 0)
            self.assertNotIn('wallet_rpc_probe', output.getvalue())
            # An invalid genesis pin never initiates a remote probe and fails closed.
            output = io.StringIO()
            with patch.object(preflight, 'probe_wallet_rpc', side_effect=AssertionError('unexpected network call')):
                with contextlib.redirect_stdout(output):
                    self.assertEqual(preflight.main(args[:-1]+['not-a-hash']), 1)
            self.assertEqual(json.loads(output.getvalue())['status'],'FAIL')

if __name__ == '__main__':
    unittest.main()
