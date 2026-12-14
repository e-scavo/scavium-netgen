"""The 6569.7 warning inventory preserves all reviewed negative contexts."""
import unittest
from scripts.impl26 import verify_warnings_6569_7 as audit


class Warnings65697(unittest.TestCase):
    def test_exact_source_inventory(self):
        result = audit.verify(audit.Path(__file__).resolve().parents[2])
        self.assertEqual(result["status"], "PASS")
        self.assertEqual(result["source_check"]["reviewed_negative_diagnostics"], 108)
        self.assertFalse(result["analyzers_executed"])
        self.assertFalse(result["analyzer_reports_checked"])


if __name__ == "__main__":
    unittest.main()
