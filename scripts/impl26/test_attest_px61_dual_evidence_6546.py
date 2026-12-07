"""Focal tests for private evidence attestation; synthetic report, no external RPC."""
import copy
import importlib.util
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest import mock

SPEC = importlib.util.spec_from_file_location('attest6546', Path(__file__).with_name('attest_px61_dual_evidence_6546.py'))
attest = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(attest)


def valid():
    return {
        'status': 'PASS', 'scope': 'two-RPC read-only pinned QBFT observation',
        'chain_id': attest.CHAIN_ID, 'canonical_recheck': 'PASS',
        'genesis_hash': '0x' + '1'*64, 'common_head_hash': '0x' + '2'*64,
        'shared_block': 9029356, 'primary_head': 9029356, 'secondary_head': 9029356,
        'anchor_confirmations_min': 49134,
        'observations': {'payout_anchor': {'block': attest.ANCHOR_NUMBER,
                                           'validator_count': 11, 'validator_set_agreement': True},
                         'common_head': {'block': 9029356,
                                         'validator_count': 11, 'validator_set_agreement': True}},
        'historical_receipt': {'tx_hash': attest.PAYOUT_TX, 'block': attest.ANCHOR_NUMBER,
                               'status': 1, 'two_rpc_agreement': True},
        'historical_native_transfer': {'recipient': attest.PAYOUT_TO,
                                       'amount_wei': attest.PAYOUT_WEI, 'two_rpc_agreement': True},
        'limitations': ['not proof of finality']}


class EvidenceTests(unittest.TestCase):
    def test_record_accepts_pinned_historical_observation_and_two_vps_declaration(self):
        r = attest.verified(valid(), True)
        self.assertEqual(r['status'], 'PASS')
        self.assertEqual(r['anchor_confirmations_min'], 49134)
        self.assertEqual(r['rpc_vps_separation'], 'OPERATOR_DECLARED_TWO_VPS')
        self.assertIn('NOT_CRYPTOGRAPHICALLY_VERIFIED', r['qbft_finality'])

    def test_vps_declaration_not_assumed(self):
        self.assertEqual(attest.verified(valid())['rpc_vps_separation'], 'NOT_ATTESTED')

    def test_reject_reconciled_header_mismatch_and_receipt_forgery(self):
        mutations = [
            ('chain_id', 1), ('canonical_recheck', 'FAIL'), ('shared_block', 9029000),
            ('anchor_confirmations_min', 999), ('common_head_hash', '0xno'),
            ('primary_head', 8980223), ('status', 'FAIL'),
        ]
        for key, bad in mutations:
            with self.subTest(key=key):
                report = valid()
                report[key] = bad
                with self.assertRaises(attest.EvidenceError):
                    attest.verified(report)
        cases = [
            ('historical_receipt', 'status', 0),
            ('historical_receipt', 'tx_hash', '0x' + '3'*64),
            ('historical_receipt', 'two_rpc_agreement', False),
            ('historical_native_transfer', 'amount_wei', '9999'),
            ('historical_native_transfer', 'recipient', '0x' + '0'*40),
            ('observations', 'payout_anchor', None),
        ]
        for section, key, bad in cases:
            with self.subTest(section=section, key=key):
                report = valid()
                report[section][key] = bad
                with self.assertRaises((attest.EvidenceError, TypeError)):
                    attest.verified(report)

    def test_reject_wrong_validator_count_and_boolean_numeric_fields(self):
        for key, bad in [('validator_count', 3), ('validator_count', True), ('validator_set_agreement', 1)]:
            report = valid()
            report['observations']['common_head'][key] = bad
            with self.assertRaises(attest.EvidenceError):
                attest.verified(report)

    def test_private_file_and_symlink_are_checked(self):
        with tempfile.TemporaryDirectory() as tmp:
            base = Path(tmp)
            base.chmod(0o700)
            f = base / 'evidence.json'
            f.write_text(json.dumps(valid()))
            f.chmod(0o600)
            report, digest = attest.private_report(str(f))
            self.assertEqual(report['status'], 'PASS')
            self.assertEqual(len(digest), 64)
            f.chmod(0o644)
            with self.assertRaises(attest.EvidenceError):
                attest.private_report(str(f))
            f.chmod(0o600)
            link = base / 'alias.json'
            link.symlink_to(f)
            with self.assertRaises(attest.EvidenceError):
                attest.private_report(str(link))

    def test_bad_directory_and_duplicate_json_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            base = Path(tmp)
            f = base / 'evidence.json'
            f.write_text('{"status":"PASS","status":"FAIL"}')
            f.chmod(0o600)
            with self.assertRaises(attest.EvidenceError):
                attest.private_report(str(f))
            base.chmod(0o700)
            with self.assertRaises(attest.EvidenceError):
                attest.private_report(str(f))


if __name__ == '__main__':
    unittest.main()
