#!/usr/bin/env python3
"""Negative controls: incomplete/duplicated/skipped Go JSON evidence must fail."""
import json
import pathlib
import subprocess
import sys

source, output = map(pathlib.Path, sys.argv[1:])
records = [json.loads(line) for line in source.read_text().splitlines()]
script = pathlib.Path(__file__).with_name('attest-impl26-iter1231.py')

def rejected(name, items):
    candidate = output / (name + '.jsonl')
    candidate.write_text(''.join(json.dumps(item) + '\n' for item in items))
    result = subprocess.run([sys.executable, str(script), str(candidate), str(output / (name + '.md'))], capture_output=True, text=True)
    assert result.returncode != 0, f'fail-open attestation for {name}'
    candidate.unlink()

# Each corruption is based on a real passing full test log.
tests = [i for i, e in enumerate(records) if e.get('Test') and '/' not in e['Test'] and e.get('Action') == 'run']
assert len(tests) >= 569
rejected('missing-run', [e for i, e in enumerate(records) if i != tests[0]])
rejected('missing-package', [e for e in records if not (e.get('Action') == 'pass' and not e.get('Test') and e.get('Package', '').endswith('/httpapi'))])
rejected('duplicate-run', records + [records[tests[0]]])
rejected('skip', records + [dict(records[tests[0]], Action='skip')])
rejected('missing-evidence-pass', [e for e in records if not (e.get('Action') == 'pass' and e.get('Test') == 'TestValidateChainIDMatch')])
rejected('truncated-inventory', [e for e in records if not e.get('Test') or e['Test'] not in {records[i]['Test'] for i in tests[:5]}])
# Remove an unmapped test, then duplicate a different successful test under a new
# identity. A count-only check would pass; the exact manifest must reject it.
required = json.loads(pathlib.Path(__file__).with_name('impl26-iter1237-required-tests.json').read_text())
mapped = {'TestValidateChainIDMatch', 'TestValidateChainIDMismatch'}
removed = next(x for x in required if x['test'] not in mapped)
replacement = dict(records[tests[0]])
replacement['Test'] = 'TestSyntheticInventoryPadding1237'
changed = [e for e in records if not (e.get('Package') == removed['package'] and e.get('Test') == removed['test'])]
for action in ('run', 'pass'):
    changed.append(dict(replacement, Action=action))
rejected('missing-unmapped-test-with-padding', changed)
print('PASS 7 negative attestation controls')
