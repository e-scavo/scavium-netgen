#!/usr/bin/env python3
"""Iter1465: fail-closed cross-package evidence verifier regression."""
from importlib.machinery import SourceFileLoader
from pathlib import Path
import json
m = SourceFileLoader('evidence1465', str(Path(__file__).with_name('verify-impl26-iter1461-contract-evidence.py'))).load_module()
pkg = './cmd/scavium-faucet/internal/store/sqlite'
name = 'TestVerifiedTokenRegistrationAtomicAndDisabled'
def e(action, test=None, package=pkg):
    event = {'Action': action, 'Package': 'scavium-netgen/' + package.removeprefix('./')}
    if test: event['Test'] = test
    return json.dumps(event)
base = '\n'.join((e('run', name), e('pass', name), e('pass')))
assert m.validate_events(base, (name,), pkg)
bad = [
    base.replace(e('pass', name), e('skip', name)),
    base.replace(e('pass', name), e('fail', name)),
    base.replace(e('run', name), ''),
    base.replace(e('pass', name), ''),
    base + '\n' + e('pass', name),
    base + '\n' + e('run', name),
    base + '\n' + e('pass'),
    base.replace(e('pass'), e('fail')),
    base.replace(e('pass'), ''),
    base.replace(e('run', name), e('run', name, './cmd/scavium-faucet/internal/chain')),
    base.replace(e('pass', name), e('pass', name, './cmd/scavium-faucet/internal/chain')),
    base + '\n' + e('skip', 'TestUnexpected'),
]
for idx, lines in enumerate(bad, 1):
    try: m.validate_events(lines, (name,), pkg)
    except (ValueError, json.JSONDecodeError): continue
    raise AssertionError(f'cross-package evidence forgery accepted: {idx}')
# Iter1474: the original twelve remain mandatory; later individually mapped
# witnesses may extend the inventory without invalidating this regression.
assert len(m.WITNESSES) + len(m.EXTRA_WITNESSES) >= 12
assert not set(m.WITNESSES).intersection(m.EXTRA_WITNESSES)
print(f'PASS {len(bad)} adversarial cross-package evidence cases + 2 mapping invariants')
