#!/usr/bin/env python3
"""Fail-closed verification of complete go test -json streams (impl26/1397).

Unlike a grep for PASS, this checks expected package coverage, nested subtests,
package terminal events, duplicate terminal events and empty/incomplete logs.
"""
import argparse
import collections
import json
import pathlib
import sys


def verify(path, expected, allow_no_tests=False):
    started = collections.Counter()
    terminal = collections.Counter()
    packages = collections.Counter()
    seen = set()
    errors = []
    closed = set()
    active = set()
    no_test_files = set()
    with pathlib.Path(path).open(encoding='utf-8') as stream:
        for lineno, raw in enumerate(stream, 1):
            try:
                event = json.loads(raw)
            except json.JSONDecodeError as exc:
                raise ValueError(f'line {lineno}: invalid JSON: {exc}') from exc
            action, pkg, name = event.get('Action'), event.get('Package'), event.get('Test')
            if not pkg:
                raise ValueError(f'line {lineno}: missing Package')
            if pkg in closed:
                raise ValueError(f'line {lineno}: event after terminal package result for {pkg}')
            seen.add(pkg)
            if action == 'output' and not name and '[no test files]' in event.get('Output', ''):
                no_test_files.add(pkg)
            if name:
                key = (pkg, name)
                if action == 'run':
                    if key in active or terminal[key]:
                        raise ValueError(f'line {lineno}: duplicate or late test start: {key}')
                    active.add(key)
                    started[key] += 1
                elif action in ('pass', 'fail', 'skip'):
                    if key not in active:
                        raise ValueError(f'line {lineno}: terminal test without active run: {key}')
                    active.remove(key)
                    terminal[key] += 1
                    if action != 'pass':
                        errors.append((pkg, name, action))
            elif action in ('pass', 'fail', 'skip'):
                if any(p == pkg for p, _ in active):
                    raise ValueError(f'line {lineno}: package finished with active tests: {pkg}')
                closed.add(pkg)
                packages[(pkg, action)] += 1
                if action != 'pass' and not (action == 'skip' and pkg in no_test_files):
                    errors.append((pkg, action))
    if not seen:
        raise ValueError('empty test stream')
    if expected is not None and seen != expected:
        raise ValueError(f'package coverage mismatch: missing={sorted(expected-seen)} extra={sorted(seen-expected)}')
    if any((packages[(pkg, 'pass')] != 1 if pkg not in no_test_files
            else packages[(pkg, 'skip')] != 1 or packages[(pkg, 'pass')] != 0)
           for pkg in seen):
        raise ValueError(f'incomplete or duplicate package terminals: {packages}')
    if not started and not (allow_no_tests and seen == no_test_files):
        raise ValueError('no tests executed')
    if any(pkg in no_test_files for pkg, _ in started):
        raise ValueError('no-test-files package unexpectedly ran tests')
    if started != terminal:
        raise ValueError(f'run/terminal mismatch: {started-terminal}; extra={terminal-started}')
    if errors:
        raise ValueError(f'failed or skipped tests/packages: {errors[:20]}')
    return len(seen), sum(started.values())


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('jsonl')
    parser.add_argument('--packages-file', help='go list ./... output; required for full-suite coverage')
    parser.add_argument('--allow-no-tests', action='store_true', help='only for single-package validation of [no test files] packages')
    args = parser.parse_args()
    expected = None
    if args.packages_file:
        expected = set(pathlib.Path(args.packages_file).read_text().splitlines())
        if not expected:
            parser.error('empty expected package list')
    try:
        count, tests = verify(args.jsonl, expected, allow_no_tests=args.allow_no_tests)
    except (OSError, ValueError) as exc:
        print(f'FAIL {args.jsonl}: {exc}', file=sys.stderr)
        return 1
    print(f'PASS {args.jsonl}: {count} packages; {tests} tests/subtests')
    return 0


if __name__ == '__main__':
    sys.exit(main())
