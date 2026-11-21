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

# Iter1470: genuine Go subtests must be accepted only under selected roots.
sub = '\n'.join([event('run', 'TestA'), event('run', 'TestA/case'),
                  event('pass', 'TestA/case'), event('pass', 'TestA'),
                  event('run', 'TestB'), event('pass', 'TestB'), event('pass')])
assert m.validate_events(sub, tests, m.PACKAGE)
for bad in [sub.replace('TestA/case', 'TestC/case'),
            sub.replace(event('pass', 'TestA/case'), ''),
            sub.replace(event('run', 'TestA/case'), ''),
            sub.replace(event('pass', 'TestA/case'), event('skip', 'TestA/case')),
            sub.replace(event('run', 'TestA/case'), event('run', 'TestA/case/deep'))]:
    try: m.validate_events(bad, tests, m.PACKAGE)
    except (ValueError, json.JSONDecodeError): continue
    raise AssertionError('invalid subtest evidence accepted')
print('PASS iter1470 subtest lifecycle: 1 positive + 5 adversarial cases')

# Iter1471: t.Run names may contain literal slashes without intermediate events.
slash = '\n'.join([event('run', 'TestA'), event('run', 'TestA/case/variant'),
                   event('pass', 'TestA/case/variant'), event('pass', 'TestA'),
                   event('run', 'TestB'), event('pass', 'TestB'), event('pass')])
assert m.validate_events(slash, tests, m.PACKAGE)
for bad in [slash.replace(event('run', 'TestA'), ''),
            slash.replace(event('pass', 'TestA'), ''),
            slash.replace(event('run', 'TestA/case/variant'), ''),
            slash.replace(event('pass', 'TestA/case/variant'), ''),
            slash.replace(event('pass', 'TestA/case/variant') + '\n' + event('pass', 'TestA'),
                          event('pass', 'TestA') + '\n' + event('pass', 'TestA/case/variant'))]:
    try: m.validate_events(bad, tests, m.PACKAGE)
    except (ValueError, json.JSONDecodeError): continue
    raise AssertionError('invalid slash-subtest evidence accepted')
print('PASS iter1471 slash-label lifecycle: 1 positive + 5 adversarial cases')
