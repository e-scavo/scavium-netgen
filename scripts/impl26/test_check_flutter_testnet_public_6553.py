"""6553 read-only Flutter/Testnet public contract preflight: synthetic payloads."""
import contextlib
import importlib.util
import io
from pathlib import Path
import unittest
from unittest import mock

spec = importlib.util.spec_from_file_location('public6553', Path(__file__).with_name('check_flutter_testnet_public_6553.py'))
app = importlib.util.module_from_spec(spec)
spec.loader.exec_module(app)


def sample():
    return {
        '/health': {'status': 'ok'},
        '/ready': {'status': 'ok'},
        '/api/v1/config': {'chain_id': app.CHAIN_ID, 'network_name': 'SCAVIUM Testnet',
                           'symbol': 'SCAV', 'dry_run': False,
                           'wallet_public_rpc_url': 'https://rpc.testnet.scavium.network'},
        '/api/v1/status': {'status': 'active', 'network_name': 'SCAVIUM Testnet',
                           'symbol': 'SCAV', 'dry_run': False},
        '/api/v1/tokens': {'tokens': [{'id': 'native', 'symbol': 'SCAV', 'amount_wei': '1000000000000000000',
                                      'decimals': 18}]},
    }


class PublicTestnetWalletContractTests(unittest.TestCase):
    def test_valid_read_only_snapshot(self):
        r = app.validate_snapshot(sample())
        self.assertEqual(r['status'], 'PASS')
        self.assertEqual(r['http_get_count'], 5)
        self.assertFalse(r['flutter_build_tested'])

    def test_chain_mismatch_fails_closed(self):
        data = sample()
        data['/api/v1/config']['chain_id'] = '1987374788'
        with self.assertRaises(app.PreflightError):
            app.validate_snapshot(data)

    def test_wrong_chain_fails(self):
        data = sample()
        data['/api/v1/config']['chain_id'] = 1
        with self.assertRaises(app.PreflightError):
            app.validate_snapshot(data)

    def test_dry_run_rejected(self):
        data = sample()
        data['/api/v1/status']['dry_run'] = True
        with self.assertRaises(app.PreflightError):
            app.validate_snapshot(data)

    def test_degraded_rejected(self):
        data = sample()
        data['/ready']['status'] = 'degraded'
        with self.assertRaises(app.PreflightError):
            app.validate_snapshot(data)

    def test_duplicate_tokens_rejected(self):
        data = sample()
        data['/api/v1/tokens']['tokens'].append(dict(data['/api/v1/tokens']['tokens'][0]))
        with self.assertRaises(app.PreflightError):
            app.validate_snapshot(data)

    def test_bad_public_rpc_rejected(self):
        data = sample()
        data['/api/v1/config']['wallet_public_rpc_url'] = 'https://alice:password@rpc.example/'
        with self.assertRaises(app.PreflightError):
            app.validate_snapshot(data)

    def test_no_nonlisted_paths(self):
        with self.assertRaises(app.PreflightError):
            app.public_get('/api/v1/claim')

    def test_plan_never_invokes_network(self):
        buf = io.StringIO()
        with contextlib.redirect_stdout(buf):
            rc = app.main(['--plan'], get=lambda _: self.fail('unexpected GET in PLAN'))
        self.assertEqual(rc, 0)
        self.assertIn('"network_access": false', buf.getvalue())

    def test_execute_needs_operator_confirmation(self):
        buf = io.StringIO()
        with contextlib.redirect_stdout(buf):
            rc = app.main(['--execute'], get=lambda _: self.fail('unexpected GET without confirmation'))
        self.assertEqual(rc, 1)

    def test_confirmed_execute_only_five_public_gets(self):
        paths = []
        buf = io.StringIO()
        sample_data = sample()
        with contextlib.redirect_stdout(buf):
            rc = app.main(['--execute', '--confirm', app.CONFIRM],
                          get=lambda path: paths.append(path) or sample_data[path])
        self.assertEqual(rc, 0)
        self.assertEqual(tuple(paths), app.PATHS)
        self.assertNotIn('https://rpc.', buf.getvalue())

    def test_server_error_does_not_leak_details(self):
        buf = io.StringIO()
        with contextlib.redirect_stdout(buf):
            rc = app.main(['--execute', '--confirm', app.CONFIRM],
                          get=lambda path: (_ for _ in ()).throw(Exception('TOKEN=PRIVATE-SECRET')))
        self.assertEqual(rc, 1)
        self.assertNotIn('PRIVATE-SECRET', buf.getvalue())


if __name__ == '__main__':
    unittest.main()
