#!/usr/bin/env python3
"""6499 wrapper acceptance contracts with subprocesses mocked, no live RPC."""
import os
import pathlib
import subprocess
import tempfile
import unittest

SCRIPT = pathlib.Path(__file__).resolve().parents[1] / 'accept-impl26-px51-px52-live-6499.sh'


class OperatorScriptTests(unittest.TestCase):
    def run_script(self, mode='--vps', *, rpc='https://rpc.example.invalid', origin=None, first_fail=False):
        with tempfile.TemporaryDirectory() as tmp:
            bin_dir = pathlib.Path(tmp) / 'bin'
            bin_dir.mkdir()
            log = pathlib.Path(tmp) / 'invoked'
            fake_python = bin_dir / 'python3'
            fake_python.write_text('''#!/bin/sh
printf '%s\\n' "$*" >> "$ACCEPTANCE_LOG"
case "$*" in
 *accept-impl26-px51-public-boundary-6489.py*) if [ "$FAIL_FIRST" = yes ]; then exit 7; fi ;;
esac
exit 0
''')
            fake_python.chmod(0o755)
            env = dict(os.environ, PATH=str(bin_dir) + ':' + os.environ.get('PATH', ''),
                       ACCEPTANCE_LOG=str(log), FAIL_FIRST='yes' if first_fail else 'no',
                       FAUCET_ACCEPTANCE_RPC_URL=rpc)
            if origin is not None:
                env['FAUCET_ACCEPTANCE_BASE_URL'] = origin
            result = subprocess.run(['bash', str(SCRIPT), mode], env=env, text=True, capture_output=True)
            return result, log.read_text().splitlines() if log.exists() else []

    def test_vps_mode_history_and_eligibility_without_admin_probe(self):
        result, calls = self.run_script()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(len(calls), 1)
        self.assertIn('--require-public-history', calls[0])
        self.assertIn('--require-public-eligibility-parity', calls[0])
        self.assertIn('--require-public-api', calls[0])
        self.assertIn('--database', calls[0])
        self.assertNotIn('--allow-http-rpc', calls[0])
        self.assertNotIn('private', result.stdout)

    def test_external_mode_anonymous_boundary_without_rpc_or_sqlite(self):
        result, calls = self.run_script('--external', rpc='')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(len(calls), 1)
        self.assertIn('--expected-chain-id 1987374788', calls[0])
        self.assertNotIn('--database', calls[0])

    def test_no_rpc_or_wrong_https_origin_fails_before_network(self):
        result, calls = self.run_script(rpc='')
        self.assertEqual(result.returncode, 2)
        self.assertEqual(calls, [])
        result, calls = self.run_script(origin='http://faucet.testnet.scavium.network')
        self.assertEqual(result.returncode, 2)
        self.assertEqual(calls, [])

    def test_boundary_failure_prevents_payment_check(self):
        result, calls = self.run_script('--external', first_fail=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(len(calls), 1)

    def test_unknown_mode_is_refused(self):
        result, calls = self.run_script('--both')
        self.assertEqual(result.returncode, 2)
        self.assertEqual(calls, [])


if __name__ == '__main__':
    unittest.main()
