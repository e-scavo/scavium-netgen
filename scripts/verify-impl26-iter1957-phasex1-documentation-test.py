#!/usr/bin/env python3
"""Adversarial fixtures: a document witness must reject missing/duplicated scopes."""
import importlib.util
from pathlib import Path
import shutil
import tempfile

root = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location('phase1956', root / 'scripts/verify-impl26-iter1956-phasex1-documentation.py')
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
with tempfile.TemporaryDirectory(prefix='scavium-1957-') as tmp:
    base = Path(tmp)
    for rel in (module.ROADMAP, module.MATRIX):
        (base / rel).parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(root / rel, base / rel)
    assert module.inspect(base)['formal_e2e_certified'] == 0
    original = (base / module.ROADMAP).read_text()
    for changed in (original.replace('## PhaseX.7', '## PhaseX.8', 1),
                    original.replace('## PhaseX.2', '## PhaseX.1', 1),
                    original.replace('## PhaseX invariants', '## Removed invariants', 1)):
        (base / module.ROADMAP).write_text(changed)
        try:
            module.inspect(base)
        except ValueError:
            pass
        else:
            raise AssertionError('invalid PhaseX document passed')
    (base / module.ROADMAP).write_text(original)
    (base / module.MATRIX).write_text((base / module.MATRIX).read_text().replace('PX1.2', 'PX1.1', 1))
    try:
        module.inspect(base)
    except ValueError:
        pass
    else:
        raise AssertionError('duplicate contract passed')
print('PASS 1957 adversarial documentation witnesses')
