#!/usr/bin/env python3
"""Adversarial mutation tests for PX1 semantic verifier."""
import importlib.util
import tempfile
from pathlib import Path

here = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('px1', here / 'verify-impl26-iter2906-px1-semantic.py')
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)
root = here.parent
roadmap = (root / mod.ROADMAP).read_text(encoding='utf-8')
matrix = (root / mod.MATRIX).read_text(encoding='utf-8')
assert mod.inspect(root)['PX1.1'].startswith('PASS')
cases = [
    ('missing phase', roadmap.replace('## PhaseX.7 —', '## PhaseX.8 —', 1), matrix),
    ('missing auth boundary', roadmap.replace('Bearer-token based access', 'Anonymous access', 1), matrix),
    ('missing invariant', roadmap.replace('legacy/native claims', 'obsolete claims', 1), matrix),
    ('missing runtime scope', roadmap.replace('No secret editing from the browser.', 'Secrets editable from browser.', 1), matrix),
    ('missing matrix contract', roadmap, matrix.replace('| PX1.2 |', '| PX1.9 |', 1)),
    ('duplicate contract', roadmap, matrix + '\n' + next(x for x in matrix.splitlines() if '| PX1.1 |' in x)),
]
with tempfile.TemporaryDirectory() as tmp:
    dest = Path(tmp)
    for name, doc, tab in cases:
        (dest / mod.ROADMAP).parent.mkdir(parents=True, exist_ok=True)
        (dest / mod.ROADMAP).write_text(doc, encoding='utf-8')
        (dest / mod.MATRIX).write_text(tab, encoding='utf-8')
        try:
            mod.inspect(dest)
        except ValueError:
            print('PASS rejected:', name)
        else:
            raise AssertionError('accepted adversarial case: ' + name)
print('PASS semantic verifier: 6 adversarial cases and valid baseline')
