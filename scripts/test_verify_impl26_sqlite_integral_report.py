#!/usr/bin/env python3
"""Fail-closed synthetic regression tests for integral JSONL postmortem."""
import importlib.util
import json
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).with_name('verify-impl26-sqlite-integral-report.py')
spec = importlib.util.spec_from_file_location('integral_report', SCRIPT)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class IntegralReportTests(unittest.TestCase):
    def evaluate(self, events, malformed=False):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d)
            (path / 'inventory.json').write_text(json.dumps(['TestOne', 'TestTwo']))
            lines = [json.dumps(event) for event in events]
            if malformed:
                lines.append('{not-json')
            (path / 'test.jsonl').write_text('\n'.join(lines) + '\n')
            return module.report(path)

    def baseline(self):
        return [{'Action': 'run', 'Test': 'TestOne'},
                {'Action': 'pass', 'Test': 'TestOne'},
                {'Action': 'run', 'Test': 'TestTwo'},
                {'Action': 'pass', 'Test': 'TestTwo'},
                {'Action': 'pass'}]

    def test_complete_pass(self):
        self.assertTrue(self.evaluate(self.baseline())['certified'])

    def test_missing_and_skip_fail_closed(self):
        for events in (self.baseline()[:-2] + [{'Action': 'pass'}],
                       self.baseline()[:3] + [{'Action': 'skip', 'Test': 'TestTwo'}, {'Action': 'pass'}],
                       self.baseline()[:-1]):
            with self.subTest(events=events):
                self.assertFalse(self.evaluate(events)['certified'])

    def test_subtest_skip_and_failure_fail_closed(self):
        for action in ('skip', 'fail'):
            with self.subTest(action=action):
                events = self.baseline()
                events.insert(1, {'Action': action, 'Test': 'TestOne/child'})
                self.assertFalse(self.evaluate(events)['certified'])

    def test_malformed_and_duplicate_package_terminal_fail_closed(self):
        self.assertFalse(self.evaluate(self.baseline(), malformed=True)['certified'])
        self.assertFalse(self.evaluate(self.baseline() + [{'Action': 'pass'}])['certified'])

    def test_unknown_failure_fail_closed(self):
        events = self.baseline()
        events.insert(0, {'Action': 'fail', 'Test': 'TestUnexpected'})
        result = self.evaluate(events)
        self.assertFalse(result['certified'])
        self.assertEqual(result['unknown_failed_tests'], ['TestUnexpected'])


if __name__ == '__main__':
    unittest.main()
