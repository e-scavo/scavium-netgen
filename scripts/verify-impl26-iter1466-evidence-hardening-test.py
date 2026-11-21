#!/usr/bin/env python3
"""Iter1466-1468: adversarial transcript validation without network dependencies."""
import importlib.machinery
import json
from pathlib import Path
m = importlib.machinery.SourceFileLoader('ev1466', str(Path(__file__).with_name('verify-impl26-iter1461-contract-evidence.py'))).load_module()
pkg = './cmd/scavium-faucet/internal/chain'
full = 'scavium-netgen/' + pkg[2:]
name = 'TestVerifyERC20Owner'
def ev(action, test=None, package=full):
    item = {'Action':action,'Package':package}
    if test is not None: item['Test']=test
    return item
base = [ev('run'), ev('run',name),ev('output',name),ev('pass',name),ev('pass')]
def check(events, expected=True, names=(name,)):
    try: result=m.validate_events('\n'.join(map(json.dumps,events)), names, pkg)
    except (ValueError, TypeError, json.JSONDecodeError):
        if expected: raise
        return
    if not expected: raise AssertionError('forged transcript accepted: '+repr(events))
    assert result
check(base)
check([ev('start')] + base)  # Go test -json emits package-level start
check([e for e in base if e['Action']!='output'])
variants = [
    [ev('start'), ev('start')] + base,
    base + [ev('start')],
    [ev('start',name)] + base,
    [dict(e,Package='evil/'+full) for e in base],
    base + [ev('run','TestUnselected'),ev('pass','TestUnselected')],
    base + [ev('skip','TestUnselected')],
    base + [ev('run',name+'/child')],
    [e for e in base if e != ev('run',name)],
    [e for e in base if e != ev('pass',name)],
    base + [ev('pass',name)],
    base + [ev('pass')],
    [ev('pass',name),ev('run',name),ev('pass')],
    [ev('run',name),ev('pass',name)],
    base + [ev('output',name, 'other/'+full)],
    base + [{'Action':'fail','Package':full}],
]
for variant in variants: check(variant,False)
check(base,False,())
check(base,False,(name,name))
print(f'PASS iter1466-1468: {len(variants)+2} adversarial cases + 2 positive controls')
