#!/usr/bin/env python3
"""Adversarial Go JSON chronology: a terminal PASS cannot precede test completion."""
import json
from importlib.machinery import SourceFileLoader
from pathlib import Path
root = Path(__file__).resolve().parent.parent
m = SourceFileLoader('evidence1602', str(root / 'scripts/verify-impl26-iter1461-contract-evidence.py')).load_module()
pkg = './cmd/scavium-faucet/internal/httpapi'
full = 'scavium-netgen/' + pkg.removeprefix('./')
def event(action, test=None):
    result = {'Action': action, 'Package': full}
    if test is not None: result['Test'] = test
    return result
valid = [event('start'), event('run'), event('run','TestHealth'), event('pass','TestHealth'), event('pass')]
def check(events, ok):
    data = '\n'.join(json.dumps(x) for x in events)
    try: m.validate_events(data, ('TestHealth',), pkg)
    except ValueError:
        assert not ok, events
    else:
        assert ok, events
check(valid, True)
check([valid[0], valid[1], valid[2], valid[4], valid[3]], False)
check(valid + [event('output')], False)
check([valid[0], valid[2], valid[1], valid[3], valid[4]], False)
check([valid[0], valid[1], valid[3], valid[2], valid[4]], False)
print('PASS 1602: package/test JSON chronology adversarial cases')
