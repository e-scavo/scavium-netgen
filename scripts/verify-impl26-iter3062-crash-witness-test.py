#!/usr/bin/env python3
"""Adversarial self-test for impl26/3060 witness parser."""
import importlib.util
import json
from pathlib import Path

source = Path(__file__).with_name('verify-impl26-iter3060-crash-witness.py')
spec = importlib.util.spec_from_file_location('crash_witness', source)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)

def ev(action, name=None):
    item = {'Package': module.PACKAGE, 'Action': action}
    if name is not None:
        item['Test'] = name
    return json.dumps(item)

def valid():
    rows = [ev('start')]
    for name in module.NAMES:
        rows += [ev('run', name), ev('pass', name)]
    rows.append(ev('pass'))
    return rows

assert module.verify(valid(), 1)['result'] == 'PASS'
for description, mutate in [
    ('missing', lambda x: x.pop(2)),
    ('failed', lambda x: x.__setitem__(2, ev('fail', module.NAMES[0]))),
    ('duplicate', lambda x: x.insert(2, ev('pass', module.NAMES[0]))),
    ('unknown', lambda x: x.insert(2, ev('run', 'TestUnknown'))),
    ('missing-package-pass', lambda x: x.pop()),
    ('trailing-event', lambda x: x.append(ev('output'))),
    ('invalid-json', lambda x: x.insert(2, '{bad')),
    ('foreign-package', lambda x: x.insert(2, json.dumps({'Package':'foreign', 'Action':'output'}))),
]:
    rows = valid()
    mutate(rows)
    try:
        module.verify(rows, 1)
    except ValueError:
        pass
    else:
        raise AssertionError(f'accepted {description}')
# Subtest events are permitted but never counted as top-level passes.
rows = valid()
rows[2:2] = [ev('run', module.NAMES[0] + '/child'), ev('pass', module.NAMES[0] + '/child')]
assert module.verify(rows, 1)['result'] == 'PASS'
try:
    module.verify(valid(), 2)
except ValueError:
    pass
else:
    raise AssertionError('accepted insufficient repetitions')
print('PASS: 10 adversarial and positive parser scenarios')

# Impl26/3066: reject ambiguous event records and invalid lifecycle ordering.
for description, mutate in [
    ('pass-before-run', lambda x: x.__setitem__(1, ev('pass', module.NAMES[0]))),
    ('duplicate-run', lambda x: x.insert(2, ev('run', module.NAMES[0]))),
    ('output-before-run', lambda x: x.insert(1, ev('output', module.NAMES[0]))),
    ('package-pass-early', lambda x: x.insert(2, ev('pass'))),
    ('missing-package-start', lambda x: x.pop(0)),
    ('repeated-package-start', lambda x: x.insert(1, ev('start'))),
    ('duplicate-json-key', lambda x: x.__setitem__(1, '{"Package":"'+module.PACKAGE+'","Action":"run","Action":"pass","Test":"'+module.NAMES[0]+'"}')),
]:
    rows = valid()
    mutate(rows)
    try:
        module.verify(rows, 1)
    except ValueError:
        pass
    else:
        raise AssertionError(f'accepted {description}')
print('PASS: 7 additional lifecycle and JSON ambiguity scenarios')

# Impl26/3070: subtests must not mask failed/partial execution.
for description, extra in [
    ('orphan-pass', [ev('pass', module.NAMES[0] + '/child')]),
    ('orphan-output', [ev('output', module.NAMES[0] + '/child')]),
    ('missing-child-pass', [ev('run', module.NAMES[0] + '/child')]),
    ('duplicate-child-run', [ev('run', module.NAMES[0] + '/child'), ev('run', module.NAMES[0] + '/child')]),
    ('unknown-child', [ev('run', 'TestUnknown/child')]),
]:
    rows = valid()
    rows[2:2] = extra
    try:
        module.verify(rows, 1)
    except ValueError:
        pass
    else:
        raise AssertionError(f'accepted {description}')
print('PASS: 5 subtest lifecycle adversarial scenarios')

# Impl26/3075: the extended profile must reject core-only and partial evidence.
def extended_valid():
    rows = [ev('start')]
    for name in module.EXTENDED_NAMES:
        rows.extend([ev('run', name), ev('pass', name)])
    rows.append(ev('pass'))
    return rows
assert module.verify(extended_valid(), 1, module.EXTENDED_NAMES)['result'] == 'PASS'
for description, rows in [('core-only', valid()), ('missing', extended_valid()[:-3] + [ev('pass')]), ('duplicate', extended_valid()[:-1] + [ev('run', module.EXTENDED_NAMES[0]), ev('pass', module.EXTENDED_NAMES[0]), ev('pass')])]:
    try:
        module.verify(rows, 1, module.EXTENDED_NAMES)
    except ValueError:
        pass
    else:
        raise AssertionError('extended accepted ' + description)
print('PASS: extended profile isolation and negative scenarios')

# Impl26/3079: combined mode must prove both groups in a single Go package run.
combined = [ev('start')]
for name in module.ALL_NAMES:
    combined.extend([ev('run', name), ev('pass', name)])
combined.append(ev('pass'))
assert len(module.ALL_NAMES) == len(set(module.ALL_NAMES)) == 12
assert len(module.verify(combined, 1, module.ALL_NAMES)['witnesses']) == 12
for description, rows in [('core-only', valid()), ('extended-only', extended_valid()),
                          ('missing-extended', combined[:-3] + [ev('pass')])]:
    try:
        module.verify(rows, 1, module.ALL_NAMES)
    except ValueError:
        pass
    else:
        raise AssertionError('combined accepted ' + description)
print('PASS: combined twelve-witness profile isolation')
