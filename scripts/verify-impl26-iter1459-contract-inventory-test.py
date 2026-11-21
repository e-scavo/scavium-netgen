#!/usr/bin/env python3
"""Adversarial checks: missing, duplicated, reordered and promoted contracts fail closed."""
import importlib.util
import pathlib
import tempfile

script = pathlib.Path(__file__).with_name('verify-impl26-iter1458-contract-inventory.py')
spec = importlib.util.spec_from_file_location('contract_inventory_1458', script)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
root = script.parent.parent
source = (root / module.MATRIX).read_text(encoding='utf-8')
assert module.audit(root)['pending'] == 46
with tempfile.TemporaryDirectory() as directory:
    scratch = pathlib.Path(directory)
    target = scratch / module.MATRIX
    target.parent.mkdir(parents=True)
    row = next(line for line in source.splitlines() if line.startswith('| PhaseX.7 | PX7.18 |'))
    scenarios = {
        'missing row': source.replace(row, ''),
        'duplicate row': source + '\n' + row + '\n',
        'phase mismatch': source.replace('| PhaseX.7 | PX7.18 |', '| PhaseX.6 | PX7.18 |'),
        'false certification': source.replace(row, row.replace('| PENDIENTE |', '| PASS |')),
        'missing ordinal': source.replace('PX7.18', 'PX7.19'),
    }
    for name, content in scenarios.items():
        target.write_text(content, encoding='utf-8')
        try:
            module.audit(scratch)
        except ValueError:
            continue
        raise AssertionError(f'{name}: malformed matrix accepted')
print('PASS adversarial contract inventory: 5 corruptions rejected')
