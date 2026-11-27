#!/usr/bin/env python3
"""Impl26/3057 adversarial tests for named controlled-RPC evidence."""
import importlib.util
import json
from pathlib import Path

script = Path(__file__).with_name('verify-impl26-iter3056-controlled-rpc-json.py')
spec = importlib.util.spec_from_file_location('controlled_rpc_3056', script)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


def event(action, test=None, package=None):
    value = {'Action': action, 'Package': package or module.PACKAGE}
    if test is not None:
        value['Test'] = test
    return json.dumps(value)


def valid(stage):
    lines = [event('start')]
    for _ in range(3):
        for name in module.WITNESSES[stage]:
            lines.extend((event('run', name), event('output', name), event('pass', name)))
    lines.append(event('pass'))
    return lines


for stage in module.WITNESSES:
    baseline = valid(stage)
    assert module.verify('\n'.join(baseline), stage)['count'] == len(module.WITNESSES[stage])
    cases = []
    cases.append(baseline[:3] + baseline[4:])  # missing first PASS
    cases.append(baseline[:-1])  # missing package PASS
    cases.append(baseline + [event('pass')])  # duplicate terminal
    cases.append(baseline + ['{broken'])  # malformed/trailing event
    cases.append([event('start'), event('pass')])  # go test -run matched zero
    cases.append([event('start'), event('run', 'TestUnrelated'), event('pass')])
    cases.append([event('start', package='spoofed/sqlite')] + baseline[1:])
    cases.append(baseline[:-1] + [event('fail')])
    cases.append(baseline[:-1] + [event('pass', package='foreign/package')])
    for idx, lines in enumerate(cases):
        try:
            module.verify('\n'.join(lines), stage)
        except ValueError:
            continue
        raise AssertionError(f'{stage} adversarial case {idx} accepted')
print('PASS 3057: 2 stages and 18 adversarial cases')
