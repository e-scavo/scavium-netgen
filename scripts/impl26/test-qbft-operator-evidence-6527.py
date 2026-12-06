#!/usr/bin/env python3
"""Synthetic operator provenance/evidence tests; no remote RPC or TESTNET."""
import contextlib
import importlib.util
import io
from pathlib import Path
import tempfile
import unittest
from unittest import mock

p = Path(__file__).resolve().parents[1] / 'accept-impl26-px61-qbft-6500.py'
spec = importlib.util.spec_from_file_location('qbft6527', p)
qbft = importlib.util.module_from_spec(spec)
spec.loader.exec_module(qbft)


class OperatorEvidence6527(unittest.TestCase):
    def test_operator_assertions_are_not_finality_proof(self):
        prov = qbft.operator_provenance('scavium-node', 'external-operator')
        self.assertEqual(prov['status'], 'OPERATOR_DECLARED')
        self.assertEqual(prov['independence'], 'DECLARED_ONLY_NOT_EXTERNALLY_VERIFIED')
        self.assertEqual(qbft.operator_provenance(None, None)['status'], 'NOT_DOCUMENTED')
        for a,b in [('same', 'SAME'), ('wallet-secret:X', 'external'), ('admin', ''), ('', 'viewer')]:
            with self.subTest(a=a,b=b), self.assertRaises(qbft.ObservationError):
                qbft.operator_provenance(a,b)

    def test_evidence_keeps_rpc_urls_secret_and_is_exclusive(self):
        with tempfile.TemporaryDirectory() as tmp:
            evidence = Path(tmp) / 'px61-observation.json'
            fixture = {'status': 'PASS', 'primary_head': 9021331, 'historical_receipt': {'two_rpc_agreement': True},
                       'limitations': ['not a finality proof']}
            output = io.StringIO()
            with mock.patch.object(qbft, 'observe', return_value=fixture), \
                 mock.patch.dict(qbft.os.environ, {'FAUCET_ACCEPTANCE_RPC_URL': 'https://private-primary.example/secret-key',
                                                   'FAUCET_ACCEPTANCE_SECONDARY_RPC_URL': 'https://private-secondary.example/secret-key'}), \
                 contextlib.redirect_stdout(output):
                code = qbft.main(['--primary-operator', 'scavium-node', '--secondary-operator', 'external-operator',
                                  '--evidence-file', str(evidence)])
            self.assertEqual(code, 0)
            self.assertEqual(evidence.stat().st_mode & 0o777, 0o600)
            self.assertNotIn('secret-key', evidence.read_text() + output.getvalue())
            self.assertNotIn('https://', evidence.read_text() + output.getvalue())
            self.assertIn('NOT_ESTABLISHED_BY_RPC_OBSERVATION', evidence.read_text())
            with self.assertRaises(qbft.ObservationError):
                qbft.write_local_evidence(evidence, fixture)

    def test_mismatched_labels_fail_before_any_rpc(self):
        with mock.patch.object(qbft, 'observe') as observe, contextlib.redirect_stdout(io.StringIO()) as out:
            code = qbft.main(['--primary-operator', 'foo', '--secondary-operator', 'foo'])
        self.assertEqual(code, 1)
        observe.assert_not_called()
        self.assertIn('FAIL', out.getvalue())

    def test_evidence_failure_will_not_relabel_rpc_fail_as_pass(self):
        with tempfile.TemporaryDirectory() as tmp:
            evidence = Path(tmp) / 'report.json'
            with mock.patch.object(qbft, 'observe', side_effect=qbft.ObservationError('RPC mismatch')), \
                 contextlib.redirect_stdout(io.StringIO()) as out:
                code = qbft.main(['--evidence-file', str(evidence)])
            self.assertEqual(code, 1)
            self.assertIn('FAIL', evidence.read_text())
            self.assertIn('RPC mismatch', out.getvalue())


if __name__ == '__main__':
    unittest.main()
