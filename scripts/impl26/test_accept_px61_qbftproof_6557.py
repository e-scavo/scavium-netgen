"""6557 protected two-step run, synthetic process responses only."""
from contextlib import redirect_stdout
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest import mock
from scripts.impl26 import accept_px61_qbftproof_6557 as app


class Completed:
    def __init__(self, value=None, rc=0):
        self.returncode = rc
        self.stdout = json.dumps(value or {'status':'PASS'}).encode()


class ProofWorkflowTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.evidence = self.root/'new-proof.json'
        self.executable = self.root/'qbftproof'
        self.executable.write_text('fixture')
        self.executable.chmod(0o700)
        self.plan = {'status': 'PASS', 'mode': 'PLAN_ONLY', 'network_access': False}
        self.capture = {'status':'PASS', 'mode':'CAPTURE_ONLY', 'block':app.ANCHOR,
                        'two_rpc_headers':2,'canonical_recheck':'PASS'}
        self.proof = {'status':'PASS', 'block':app.ANCHOR, 'chain_id':app.CHAIN_ID,
                      'block_hash':app.HASH, 'distinct_verified_signers':9,
                      'quorum':8, 'validator_count':11, 'two_rpcs_agree':True,
                      'signature_authentication':app.SIG_STATUS}
        self.trust = mock.patch.object(app, 'trusted_tool', side_effect=lambda p: str(p))
        self.private = mock.patch.object(app, 'private_new_evidence', return_value=str(self.evidence))
        self.root_user = mock.patch.object(app.os, 'geteuid', return_value=0)
        self.trust.start(); self.private.start(); self.root_user.start()
        self.addCleanup(self.trust.stop); self.addCleanup(self.private.stop); self.addCleanup(self.root_user.stop)

    def run_fake(self, values):
        calls = []
        def runner(args, **kw):
            calls.append(args)
            return Completed(values[len(calls)-1])
        return runner, calls

    def test_plan_produces_no_rpc_execution(self):
        runner, calls = self.run_fake([self.plan])
        result = app.run_workflow(mode='plan', runner=runner)
        self.assertEqual(result['mode'], 'PLAN_ONLY')
        self.assertEqual(len(calls), 1)
        self.assertIn('--plan', calls[0])

    def test_successful_capture_and_proof_is_only_subcriterion(self):
        runner, calls = self.run_fake([self.capture,self.proof])
        result = app.run_workflow(mode='execute',confirm=app.CONFIRM,
           evidence=str(self.evidence),verifier_bin=str(self.executable),runner=runner)
        self.assertEqual(result['distinct_verified_signers'],9)
        self.assertFalse(result['general_milestone_closed'])
        self.assertEqual(len(calls),2)
        self.assertIn('--execute',calls[0])
        self.assertIn('--evidence-file',calls[1])
        self.assertNotIn(str(self.evidence),str(result))

    def test_no_execution_without_confirm(self):
        runner,calls=self.run_fake([])
        with self.assertRaises(app.AcceptanceError):
            app.run_workflow(mode='execute',evidence=str(self.evidence),
                verifier_bin=str(self.executable),runner=runner)
        self.assertEqual(calls, [])

    def test_rejects_bad_quorum(self):
        proof=dict(self.proof,distinct_verified_signers=7)
        runner,_=self.run_fake([self.capture,proof])
        with self.assertRaises(app.AcceptanceError):
            app.run_workflow(mode='execute',confirm=app.CONFIRM,evidence=str(self.evidence),
                verifier_bin=str(self.executable),runner=runner)

    def test_rejects_wrong_pinned_hash(self):
        proof=dict(self.proof,block_hash='0x'+'0'*64)
        runner,_=self.run_fake([self.capture,proof])
        with self.assertRaises(app.AcceptanceError):
            app.run_workflow(mode='execute',confirm=app.CONFIRM,evidence=str(self.evidence),
                verifier_bin=str(self.executable),runner=runner)

    def test_rejects_wrong_crypto_status(self):
        proof=dict(self.proof,signature_authentication='NOT_PROVEN')
        runner,_=self.run_fake([self.capture,proof])
        with self.assertRaises(app.AcceptanceError):
            app.run_workflow(mode='execute',confirm=app.CONFIRM,evidence=str(self.evidence),
                verifier_bin=str(self.executable),runner=runner)

    def test_rejects_capture_failure_without_running_verifier(self):
        capture=dict(self.capture,status='FAIL')
        runner,calls=self.run_fake([capture])
        with self.assertRaises(app.AcceptanceError):
            app.run_workflow(mode='execute',confirm=app.CONFIRM,evidence=str(self.evidence),
                verifier_bin=str(self.executable),runner=runner)
        self.assertEqual(len(calls),1)

    def test_rejects_failure_or_giant_output(self):
        with self.assertRaises(app.AcceptanceError):
            app.subprocess_json(['fake'],1,lambda *a, **k:Completed({'status':'PASS'},rc=1))
        with self.assertRaises(app.AcceptanceError):
            app.subprocess_json(['fake'],1,lambda *a, **k:type('B',(),{'returncode':0,'stdout':b'X'*10000})())

    def test_non_root_rejected(self):
        runner,calls=self.run_fake([])
        with mock.patch.object(app.os,'geteuid',return_value=1000):
            with self.assertRaises(app.AcceptanceError):
                app.run_workflow(mode='plan',runner=runner)
        self.assertEqual(calls, [])

    def test_cli_failure_does_not_leak_private_inputs(self):
        output=io.StringIO()
        with redirect_stdout(output):
            rc=app.main(['--execute','--evidence-file','/root/private/token=secret'])
        self.assertEqual(rc,1)
        self.assertNotIn('secret',output.getvalue())


if __name__ == '__main__':
    unittest.main()
