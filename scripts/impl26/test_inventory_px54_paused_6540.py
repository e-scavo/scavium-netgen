"""Tests for private paused-claims review register: never operate on real DB."""
from contextlib import closing, redirect_stdout
from io import StringIO
import importlib.util
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest

p = Path(__file__).with_name('inventory_px54_paused_6540.py')
spec = importlib.util.spec_from_file_location('paused6540', p)
paused = importlib.util.module_from_spec(spec)
spec.loader.exec_module(paused)


class PausedInventory6540(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.root.chmod(0o700)
        self.db = self.root / 'copy.sqlite'
        self.out = self.root / 'paused-review.json'
        with closing(sqlite3.connect(self.db)) as db:
            db.executescript('''
                CREATE TABLE requests(id TEXT PRIMARY KEY, status TEXT);
                INSERT INTO requests VALUES('claim_a','paused');
                INSERT INTO requests VALUES('claim_b','confirmed');
                INSERT INTO requests VALUES('claim_c','paused');
            ''')

    def test_private_report_and_aggregated_stdout(self):
        stream = StringIO()
        with redirect_stdout(stream):
            rc = paused.main(['--database', str(self.db), '--output', str(self.out)])
        self.assertEqual(rc, 2)
        stdout = json.loads(stream.getvalue())
        self.assertEqual(stdout['status'], 'REVIEW_REQUIRED')
        self.assertEqual(stdout['paused_count'], 2)
        self.assertNotIn('claim_a', stream.getvalue())
        self.assertEqual(self.out.stat().st_mode & 0o777, 0o600)
        register = json.loads(self.out.read_text())
        self.assertEqual([x['claim_id'] for x in register['items']], ['claim_a', 'claim_c'])
        self.assertTrue(all(x['review'] == 'PENDING_HUMAN_DECISION' for x in register['items']))

    def test_no_paused_is_pass_and_empty_private_report(self):
        with closing(sqlite3.connect(self.db)) as db:
            db.execute("UPDATE requests SET status='failed' WHERE status='paused'")
            db.commit()
        stream = StringIO()
        with redirect_stdout(stream):
            rc = paused.main(['--database', str(self.db), '--output', str(self.out)])
        self.assertEqual(rc, 0)
        self.assertEqual(json.loads(stream.getvalue())['status'], 'PASS')
        self.assertEqual(json.loads(self.out.read_text())['items'], [])

    def test_report_never_overwritten(self):
        self.out.write_text('old artifact')
        stream = StringIO()
        with redirect_stdout(stream):
            rc = paused.main(['--database', str(self.db), '--output', str(self.out)])
        self.assertEqual(rc, 1)
        self.assertEqual(self.out.read_text(), 'old artifact')

    def test_private_directory_enforced(self):
        self.root.chmod(0o755)
        with self.assertRaisesRegex(paused.compare.Difference, 'private output directory'):
            paused.save({'items': []}, self.out)

    def test_active_database_path_refused(self):
        with self.assertRaisesRegex(paused.compare.Difference, 'live service directory'):
            paused.scan(paused.compare.ACTIVE)

    def test_symlink_copy_refused(self):
        symlink = self.root / 'link.sqlite'
        symlink.symlink_to(self.db)
        with self.assertRaisesRegex(paused.compare.Difference, 'SQLite COPY'):
            paused.scan(symlink)


if __name__ == '__main__':
    unittest.main()
