#!/usr/bin/env python3
"""Adversarial tests for individual offline witness attestation."""
from importlib.machinery import SourceFileLoader
from pathlib import Path
import json
p = Path(__file__).with_name('verify-impl26-iter1461-contract-evidence.py')
m = SourceFileLoader('evidence', str(p)).load_module()
tests = ['TestA', 'TestB']
def event(action, test=None):
    e = {'Action': action, 'Package': 'scavium-netgen/cmd/scavium-faucet/internal/chain'}
    if test is not None: e['Test'] = test
    return json.dumps(e)
base = '\n'.join([event('run', t) + '\n' + event('pass', t) for t in tests] + [event('pass')])
assert m.validate_events(base, tests, m.PACKAGE)
for bad in [base.replace(event('pass', 'TestB'), event('skip', 'TestB')),
            base.replace(event('pass', 'TestB'), ''),
            base.replace(event('run', 'TestA'), ''),
            base + '\n' + event('pass', 'TestA'),
            base.replace(event('pass'), event('fail')),
            base.replace(event('pass'), ''),
            base + '\n' + event('pass')]:
    try: m.validate_events(bad, tests, m.PACKAGE)
    except (ValueError, json.JSONDecodeError): continue
    raise AssertionError('malformed witness JSON accepted')
print('PASS 7 adversarial witness cases')
