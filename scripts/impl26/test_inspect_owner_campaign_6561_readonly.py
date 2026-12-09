import os
from pathlib import Path
import sqlite3
import tempfile
import unittest
from scripts.impl26.inspect_owner_campaign_6561_readonly import inspect


class ReadOnlyOwnerCampaign6561(unittest.TestCase):
    def test_absence_and_exact_persisted_disabled_pilot(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / 'faucet.db'
            db = sqlite3.connect(str(path))
            try:
                db.execute('PRAGMA journal_mode=WAL')
                db.executescript('''
                    CREATE TABLE campaigns(id TEXT,token_id TEXT,scope TEXT,budget_wei TEXT,enabled INTEGER,created_at TEXT,updated_at TEXT);
                    CREATE TABLE faucet_tokens(id TEXT,enabled INTEGER,owner_address TEXT);
                    CREATE TABLE admin_audit_logs(action TEXT,target TEXT);
                    CREATE TABLE owner_campaign_request_results(owner_address TEXT,request_key TEXT,result_json TEXT);
                    INSERT INTO faucet_tokens VALUES('sctest1',1,'0xPRIVATE');
                ''')
                absent=inspect(path,os.getpid(),'sctest1-pilot-01','sctest1')
                self.assertTrue(absent['definitively_absent_in_snapshot'])
                self.assertEqual(absent['campaign_count'],0)
                self.assertEqual(absent['campaign_create_audit_count'],0)
                db.execute("INSERT INTO campaigns VALUES ('sctest1-pilot-01','sctest1','public','2000000000000000000',0,'now','now')")
                db.execute("INSERT INTO admin_audit_logs VALUES('campaign_create','sctest1-pilot-01')")
                db.commit()
                created=inspect(path,os.getpid(),'sctest1-pilot-01','sctest1')
                self.assertEqual(created['campaign_count'],1)
                self.assertFalse(created['campaign'][0]['enabled'])
                self.assertEqual(created['campaign'][0]['budget_wei'],'2000000000000000000')
                self.assertEqual(created['campaign_create_audit_count'],1)
                self.assertFalse(created['definitively_absent_in_snapshot'])
            finally:
                db.close()

    def test_fails_closed_without_live_db_identity(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'not-open.db'
            sqlite3.connect(path).close()
            with self.assertRaises(RuntimeError):
                inspect(path,os.getpid(),'sctest1-pilot-01','sctest1')

if __name__ == '__main__':
    unittest.main()
