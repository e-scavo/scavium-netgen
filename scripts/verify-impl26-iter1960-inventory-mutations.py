#!/usr/bin/env python3
"""Adversarial regression of full 46-contract PhaseX matrix validation."""
import importlib.util
from pathlib import Path
import shutil
import tempfile

root = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location('witness1956', root / 'scripts/verify-impl26-iter1956-phasex1-documentation.py')
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
with tempfile.TemporaryDirectory(prefix='scavium-1960-') as directory:
    base = Path(directory)
    for rel in (module.ROADMAP, module.MATRIX):
        (base / rel).parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(root / rel, base / rel)
    assert module.inspect(base)['formal_e2e_certified'] == 0
    original = (base / module.MATRIX).read_text()
    lines = original.splitlines(keepends=True)
    target = next(line for line in lines if line.startswith('| PhaseX.7 | PX7.18 |'))
    mutations = [
        original.replace(target, '', 1),
        original.replace(target, target + target, 1),
        original.replace('PX7.18', 'PX6.18', 1),
        original.replace('PX7.18', 'PX7.INVALID', 1),
        original.replace(target, target.replace(' | PASS | ', ' |  | '), 1),
    ]
    for index, mutant in enumerate(mutations):
        (base / module.MATRIX).write_text(mutant)
        try:
            module.inspect(base)
        except ValueError:
            continue
        raise AssertionError(f'matrix corruption {index} incorrectly accepted')
    (base / module.MATRIX).write_text(original)
    roadmap = (base / module.ROADMAP).read_text()
    mutant = roadmap.replace('Goal: define the long-lived PhaseX scope', 'Purpose: define the long-lived PhaseX scope', 1)
    (base / module.ROADMAP).write_text(mutant)
    try:
        module.inspect(base)
    except ValueError:
        pass
    else:
        raise AssertionError('missing PhaseX.1 goal incorrectly accepted')
print('PASS 1960: 6 adversarial inventory and scope mutations rejected')
