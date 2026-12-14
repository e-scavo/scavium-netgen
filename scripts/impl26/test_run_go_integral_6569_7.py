"""The 6569.7 runner must expose concrete inventory errors to operators."""
import json
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from scripts.impl26 import run_go_integral_6569_7 as runner


class InventoryFailure65697(unittest.TestCase):
    def test_inventory_error_cannot_hide_behind_generic_status(self):
        with TemporaryDirectory() as folder:
            path = Path(folder)
            (path / "inventory.stderr.log").write_text("cmd/x: compile failure example\n")
            (path / "inventory.jsonl").write_text(json.dumps({
                "Action": "output", "Package": "example/pkg",
                "Output": "undefined: MissingFixture\n",
            }) + "\n")
            self.assertIn("compile failure example", runner.diagnostic_tail(path / "inventory.stderr.log"))
            self.assertIn("undefined: MissingFixture", runner.diagnostic_tail(path / "inventory.jsonl"))

    def test_missing_and_empty_files_are_safe(self):
        with TemporaryDirectory() as folder:
            self.assertEqual(runner.diagnostic_tail(Path(folder) / "absent.jsonl"), "")
            path = Path(folder) / "empty.log"
            path.write_text("")
            self.assertEqual(runner.diagnostic_tail(path), "")

    def test_diagnostic_tail_is_bounded(self):
        with TemporaryDirectory() as folder:
            path = Path(folder) / "inventory.stderr.log"
            path.write_text("first\n" + "x" * 5000 + "\nlast\n")
            actual = runner.diagnostic_tail(path, lines=2, characters=40)
            self.assertLessEqual(len(actual), 40)
            self.assertTrue(actual.endswith("last"))


if __name__ == "__main__":
    unittest.main()
