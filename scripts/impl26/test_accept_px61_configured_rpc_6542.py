#!/usr/bin/env python3
"""Offline PX6.1 tests; only synthetic local HTTP JSON-RPC is contacted."""
import contextlib
import importlib.util
import io
import shutil
from pathlib import Path
import tempfile
import unittest
from unittest import mock

PATH = Path(__file__).with_name('accept_px61_configured_rpc_6542.py')
SPEC = importlib.util.spec_from_file_location('configured6542', PATH)
bridge = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(bridge)
QBFT = bridge.load_qbft()

FIXTURE_PATH = Path(__file__).with_name('test-qbft-observation-6500.py')
FIXTURE_SPEC = importlib.util.spec_from_file_location('fixture6542', FIXTURE_PATH)
fixture = importlib.util.module_from_spec(FIXTURE_SPEC)
FIXTURE_SPEC.loader.exec_module(fixture)


class Bridge6542(unittest.TestCase):
    def test_select_known_service_keys_and_quoted_values(self):
        a, b = bridge.parse_relevant_assignments([
            '# ignored\n', 'SCAVIUM_FAUCET_PRIVATE_KEY=DO_NOT_LOG_ME\n',
            'SCAVIUM_FAUCET_RPC_URL="http://127.0.0.1:18545"\n',
            'SCAVIUM_FAUCET_RPC_SECONDARY_URLS="http://100.101.5.200:8545,https://rpc.example.invalid/?key=secret"\n'])
        self.assertEqual(a, 'http://127.0.0.1:18545')
        self.assertEqual(b[0], 'http://100.101.5.200:8545')
        self.assertEqual(len(b), 2)

    def test_missing_duplicate_broken_and_empty_entries_rejected(self):
        cases = [
            ['SCAVIUM_FAUCET_RPC_URL=https://a/'],
            ['SCAVIUM_FAUCET_RPC_SECONDARY_URLS=https://b/'],
            ['SCAVIUM_FAUCET_RPC_URL=https://a/', 'SCAVIUM_FAUCET_RPC_URL=https://a/',
             'SCAVIUM_FAUCET_RPC_SECONDARY_URLS=https://b/'],
            ['SCAVIUM_FAUCET_RPC_URL="broken', 'SCAVIUM_FAUCET_RPC_SECONDARY_URLS=https://b/'],
            ['SCAVIUM_FAUCET_RPC_URL=https://a/', 'SCAVIUM_FAUCET_RPC_SECONDARY_URLS=https://b/,'],
        ]
        for lines in cases:
            with self.subTest(lines=len(lines)), self.assertRaises(bridge.ReviewError):
                bridge.parse_relevant_assignments(lines)

    def test_http_only_trusted_literal_private_ip(self):
        for addr in ('127.0.0.1', '10.1.1.2', '172.18.1.8', '192.168.10.2',
                     '100.101.5.200', '::1', 'fd00::10'):
            self.assertTrue(bridge.private_http_host(addr))
        for addr in ('8.8.8.8', '169.254.169.254', 'example.com', '0.0.0.0', '2001:4860:4860::8888'):
            self.assertFalse(bridge.private_http_host(addr))

    def test_refuse_public_http_duplicate_and_bad_secondary_index(self):
        with self.assertRaises(bridge.ReviewError):
            bridge.choose_endpoints(QBFT, 'http://8.8.8.8:8545', ['https://b.invalid/'], 0)
        with self.assertRaises(bridge.ReviewError):
            bridge.choose_endpoints(QBFT, 'https://a.invalid/', ['https://a.invalid/'], 0)
        with self.assertRaises(bridge.ReviewError):
            bridge.choose_endpoints(QBFT, 'https://a.invalid/', ['https://b.invalid/'], 1)

    def test_root_only_before_open(self):
        with mock.patch.object(bridge.os, 'geteuid', return_value=1000):
            with self.assertRaisesRegex(bridge.ReviewError, 'requires root'):
                bridge.read_protected_config('/etc/scavium-faucet/scavium-faucet.env')

    def test_reject_symlink_and_insecure_files_even_when_root_mocked(self):
        with tempfile.TemporaryDirectory() as tmp:
            env = Path(tmp) / 'config'
            env.write_text('SCAVIUM_FAUCET_RPC_URL=https://a.invalid/\nSCAVIUM_FAUCET_RPC_SECONDARY_URLS=https://b.invalid/\n')
            env.chmod(0o644)
            with mock.patch.object(bridge.os, 'geteuid', return_value=0):
                with self.assertRaises(bridge.ReviewError):
                    bridge.read_protected_config(env)
            link = Path(tmp) / 'symlink'
            link.symlink_to(env)
            with mock.patch.object(bridge.os, 'geteuid', return_value=0):
                with self.assertRaises(bridge.ReviewError):
                    bridge.read_protected_config(link)

    def test_plan_no_network(self):
        with mock.patch.object(bridge, 'read_protected_config', return_value=(
                'http://127.0.0.1:18545', ['http://100.101.5.200:28545'])) , \
                mock.patch.object(QBFT, 'observe') as obs, \
                mock.patch.object(bridge, 'load_qbft', return_value=QBFT), \
                contextlib.redirect_stdout(io.StringIO()) as output:
            code = bridge.main(['--plan'])
        self.assertEqual(code, 0)
        self.assertIn('private_http_requires_explicit_opt_in', output.getvalue())
        obs.assert_not_called()

    def test_execute_needs_confirm_and_evidence_and_private_http_optin(self):
        with mock.patch.object(bridge, 'read_protected_config', return_value=(
                'http://127.0.0.1:18545', ['http://127.0.0.1:28545'])), \
                mock.patch.object(bridge, 'load_qbft', return_value=QBFT), \
                mock.patch.object(QBFT, 'observe') as obs, \
                contextlib.redirect_stdout(io.StringIO()):
            for opts in ([ '--execute'], ['--execute', '--confirm', bridge.CONFIRM],
                         ['--execute', '--confirm', bridge.CONFIRM, '--evidence-file', '/fake']):
                self.assertEqual(bridge.main(opts), 1)
            obs.assert_not_called()

    def test_two_live_synthetic_rpc_servers_and_private_evidence(self):
        servers = fixture.Tests()
        servers.setUp()
        try:
            a = servers.start()
            b = servers.start()
            with tempfile.TemporaryDirectory() as tmp:
                output = io.StringIO()
                Path(tmp).chmod(0o700)
                path = Path(tmp) / 'evidence.json'
                with mock.patch.object(bridge, 'read_protected_config', return_value=(a, [b])), \
                     mock.patch.object(bridge, 'validate_private_evidence_destination'), \
                     contextlib.redirect_stdout(output):
                    code = bridge.main(['--execute', '--confirm', bridge.CONFIRM,
                                        '--evidence-file', str(path), '--allow-http-rpc',
                                        '--primary-operator', 'rpc-one', '--secondary-operator', 'rpc-two'])
                self.assertEqual(code, 0, output.getvalue())
                raw = output.getvalue() + path.read_text()
                self.assertNotIn(a, raw)
                self.assertNotIn(b, raw)
                self.assertNotIn('http://', raw)
                self.assertIn('NOT_ESTABLISHED_BY_RPC_OBSERVATION', raw)
                self.assertIn('DECLARED_ONLY_NOT_EXTERNALLY_VERIFIED', raw)
                self.assertEqual(path.stat().st_mode & 0o777, 0o600)
                with mock.patch.object(bridge, 'read_protected_config', return_value=(a, [b])), \
                     mock.patch.object(bridge, 'validate_private_evidence_destination'), \
                     contextlib.redirect_stdout(io.StringIO()):
                    self.assertEqual(bridge.main(['--execute', '--confirm', bridge.CONFIRM,
                                                  '--evidence-file', str(path), '--allow-http-rpc']), 1)
        finally:
            servers.tearDown()


    def test_verifier_can_be_installed_side_by_side_with_bridge(self):
        with tempfile.TemporaryDirectory() as tmp:
            src = Path(__file__).with_name('accept_px61_configured_rpc_6542.py')
            target = Path(tmp) / src.name
            shutil.copyfile(src, target)
            shutil.copyfile(Path(__file__).resolve().parents[1] / 'accept-impl26-px61-qbft-6500.py',
                            Path(tmp) / 'accept-impl26-px61-qbft-6500.py')
            spec = importlib.util.spec_from_file_location('remote_bridge6542', target)
            module = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(module)
            self.assertEqual(module.load_qbft().CHAIN_ID, QBFT.CHAIN_ID)

    def test_private_evidence_directory_required(self):
        with tempfile.TemporaryDirectory() as tmp:
            parent = Path(tmp)
            parent.chmod(0o755)
            with self.assertRaises(bridge.ReviewError):
                bridge.validate_private_evidence_destination(str(parent / 'evidence.json'))

    def test_synthetic_chain_mismatch_fails_and_keeps_failure_evidence(self):
        servers = fixture.Tests()
        servers.setUp()
        try:
            a = servers.start()
            b = servers.start({'chain': 123})
            with tempfile.TemporaryDirectory() as tmp:
                Path(tmp).chmod(0o700)
                path = Path(tmp) / 'failed.json'
                with mock.patch.object(bridge, 'read_protected_config', return_value=(a, [b])), \
                     mock.patch.object(bridge, 'validate_private_evidence_destination'), \
                     contextlib.redirect_stdout(io.StringIO()):
                    code = bridge.main(['--execute', '--confirm', bridge.CONFIRM,
                                        '--evidence-file', str(path), '--allow-http-rpc'])
                self.assertEqual(code, 1)
                self.assertIn('"status": "FAIL"', path.read_text())
        finally:
            servers.tearDown()


if __name__ == '__main__':
    unittest.main()
