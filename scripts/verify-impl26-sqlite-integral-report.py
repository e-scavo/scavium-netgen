#!/usr/bin/env python3
"""Audit an incomplete or complete SQLite integral JSONL log without implying PASS.

Reads only a local run's inventory and JSONL. Does not execute Go or modify data.
"""
import argparse
import json
from pathlib import Path


def report(directory):
    expected = set(json.loads((directory / 'inventory.json').read_text()))
    if not expected or any(not name.startswith('Test') for name in expected):
        raise ValueError('invalid or empty inventory')
    terminal = {}
    started = set()
    subtest_skips = []
    package_terminal = None
    malformed = 0
    subtest_failures = []
    unknown_failures = []
    package_terminals = []
    for line in (directory / 'test.jsonl').read_text().splitlines():
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            malformed += 1
            continue
        action = event.get('Action')
        name = event.get('Test', '')
        if name in expected:
            if action == 'run':
                started.add(name)
            elif action in ('pass', 'fail', 'skip'):
                terminal[name] = action
        elif name and '/' in name and action == 'skip':
            subtest_skips.append(name)
        if name and action == 'fail' and name not in expected:
            if '/' in name:
                subtest_failures.append(name)
            else:
                unknown_failures.append(name)
        if not name and action in ('pass', 'fail'):
            package_terminals.append(action)
            package_terminal = action
    passed = sorted(name for name, result in terminal.items() if result == 'pass')
    failed = sorted(name for name, result in terminal.items() if result == 'fail')
    skipped = sorted(name for name, result in terminal.items() if result == 'skip')
    unfinished = sorted(started - terminal.keys())
    not_started = sorted(expected - started - terminal.keys())
    certified = (package_terminal == 'pass' and len(passed) == len(expected)
                 and not failed and not skipped and not unfinished and not subtest_skips
                 and not subtest_failures and not unknown_failures and not malformed
                 and package_terminals == ['pass'])
    return {'expected_top_level': len(expected), 'passed_top_level': len(passed),
            'failed_top_level': failed, 'skipped_top_level': skipped,
            'unfinished_top_level': unfinished, 'not_started_top_level': not_started,
            'skipped_subtests': subtest_skips, 'failed_subtests': subtest_failures,
            'unknown_failed_tests': unknown_failures, 'malformed_lines': malformed,
            'package_terminal_events': package_terminals,
            'package_terminal': package_terminal, 'certified': certified,
            'note': 'Incomplete JSONL is never a PASS; subtest SKIP prevents strict certification.'}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('directory', type=Path)
    args = parser.parse_args()
    result = report(args.directory)
    path = args.directory / 'postmortem.json'
    path.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({key: (len(value) if isinstance(value, list) else value)
                      for key, value in result.items()}))
    return 0 if result['certified'] else 1


if __name__ == '__main__':
    try:
        raise SystemExit(main())
    except (OSError, ValueError, json.JSONDecodeError) as exc:
        parser_error = f'ERROR: {exc}'
        raise SystemExit(parser_error)
