#!/usr/bin/env python3
"""Adversarial checks of the static 46-contract crosswalk."""
import importlib.util
from pathlib import Path
from unittest.mock import patch

source = Path(__file__).with_name('verify-impl26-iter2513-contract-crosswalk.py')
spec = importlib.util.spec_from_file_location('crosswalk2513', source)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
result = module.audit()
assert result['total'] == 46
assert result['mapped_present'] == 42
assert result['unmapped'] == ['PX1.1', 'PX1.2', 'PX1.3', 'PX6.1']
assert result['certified'] == 0
original = module.witness_maps

def corrupt(mode):
    maps = original(module.WITNESS_SOURCE)
    maps = {key: dict(value) for key, value in maps.items()}
    if mode == 'unknown':
        maps['EXTRA_WITNESSES']['PX9.1'] = maps['EXTRA_WITNESSES']['PX2.1']
    elif mode == 'duplicate':
        maps['WITNESSES']['PX2.1'] = ('TestVerifyERC20Role',)
    elif mode == 'stale':
        maps['EXTRA_WITNESSES']['PX2.1'] = ('./cmd/scavium-faucet/internal/httpapi', ('TestNonexistent2514',))
    elif mode == 'missing package':
        maps['EXTRA_WITNESSES']['PX2.1'] = ('./cmd/absent2514', ('TestAdminRequiresToken',))
    return maps

for mode in ('unknown', 'duplicate', 'stale', 'missing package'):
    with patch.object(module, 'witness_maps', return_value=corrupt(mode)):
        try:
            module.audit()
        except ValueError:
            pass
        else:
            raise AssertionError(f'fail-closed check did not reject {mode}')
print('PASS: 46 normative IDs, 42 mapped witnesses, 4 unmapped; 4 adversarial corruptions rejected')
