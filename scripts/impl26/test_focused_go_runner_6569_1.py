"""Regression tests for the sealed 6569 package-to-test selection."""
import copy
import json
from pathlib import Path
import re
import tempfile
import unittest

from . import focused_go_runner_6569_1 as runner

class Selection65691(unittest.TestCase):
    def setUp(self):
        self.data = json.loads(runner.SELECTION.read_text())

    def check_rejected(self, change):
        data = copy.deepcopy(self.data)
        change(data)
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp)/"selection.json"
            path.write_text(json.dumps(data))
            with self.assertRaises(runner.engine.FocalError):
                runner.selection(path)

    def test_exact_original_patterns_and_counts(self):
        groups, additional = runner.selection()
        text = (runner.ROOT/"scripts/check-impl26-functional-6569.sh").read_text()
        original = dict((pkg, pattern) for pattern, pkg in re.findall(
            r"-run '([^']+)' (\./[^\s]+)", text))
        self.assertEqual(original, {x["package"]: x["pattern"] for x in groups})
        self.assertEqual(sum(len(x["expected"]) for x in groups), 63)
        self.assertEqual(len(additional[0]["expected"]), 4)
        self.assertEqual(len(additional[1]["expected"]), 8)

    def test_missing_and_duplicate_names_rejected(self):
        self.check_rejected(lambda d: d["packages"][0]["expected"].pop())
        self.check_rejected(lambda d: d["packages"][0]["expected"].__setitem__(1,d["packages"][0]["expected"][0]))

    def test_pattern_and_package_drift_rejected(self):
        self.check_rejected(lambda d: d["packages"][0].__setitem__("pattern","^Test"))
        self.check_rejected(lambda d: d["packages"][0].__setitem__("package",d["packages"][1]["package"]))

    def test_additional_cannot_overlap_original(self):
        self.check_rejected(lambda d: d["additional"][0]["expected"].__setitem__(0,d["packages"][0]["expected"][0]))

    def test_actual_compiled_inventory_mismatch_rejected(self):
        group = self.data["packages"][0]
        names = group["expected"]
        with self.assertRaises(runner.engine.FocalError):
            runner.engine.validate_discovered("\n".join(names[1:]), names, group["package"])

if __name__ == "__main__":
    unittest.main()
