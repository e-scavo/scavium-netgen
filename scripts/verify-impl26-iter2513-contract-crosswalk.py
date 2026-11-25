#!/usr/bin/env python3
"""Crosswalk 46 normative requirements to explicitly selected offline witnesses.

Presence is NOT execution, and execution is NOT E2E certification. Fail closed
on stale names or duplicate mappings rather than inferring success from history.
"""
import argparse
import ast
import importlib.util
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parent.parent
INVENTORY = ROOT / 'scripts/verify-impl26-iter1458-contract-inventory.py'
WITNESS_SOURCE = ROOT / 'scripts/verify-impl26-iter1461-contract-evidence.py'


def load_inventory():
    spec = importlib.util.spec_from_file_location('impl26_inventory_2513', INVENTORY)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module.audit(ROOT)['contracts']


def witness_maps(source):
    tree = ast.parse(source.read_text(encoding='utf-8'))
    maps = {}
    for node in tree.body:
        if isinstance(node, ast.Assign):
            for target in node.targets:
                if isinstance(target, ast.Name) and target.id in ('WITNESSES', 'EXTRA_WITNESSES'):
                    maps[target.id] = ast.literal_eval(node.value)
    if set(maps) != {'WITNESSES', 'EXTRA_WITNESSES'}:
        raise ValueError('witness mappings missing')
    return maps


def audit():
    contracts = load_inventory()
    maps = witness_maps(WITNESS_SOURCE)
    mapped = {}
    for contract, (package, names) in maps['EXTRA_WITNESSES'].items():
        mapped[contract] = (package, names)
    for contract, names in maps['WITNESSES'].items():
        if contract in mapped:
            raise ValueError('duplicate contract witness mapping: ' + contract)
        mapped[contract] = ('./cmd/scavium-faucet/internal/chain', names)
    known = {c['id'] for c in contracts}
    if set(mapped) - known:
        raise ValueError('unknown contract mapping: ' + repr(set(mapped) - known))
    output = []
    for contract in contracts:
        key = contract['id']
        item = {'id': key, 'contract': contract['contract'], 'impl26_certified': False,
                'offline_witness': 'NOT_MAPPED', 'test_names': []}
        if key in mapped:
            package, names = mapped[key]
            directory = ROOT / package.removeprefix('./')
            if not directory.is_dir():
                raise ValueError(f'{key}: package missing: {package}')
            if not names or len(names) != len(set(names)):
                raise ValueError(f'{key}: missing/duplicate tests')
            files = list(directory.glob('*_test.go'))
            declarations = set()
            for file in files:
                declarations.update(re.findall(r'^func\s+(Test\w+)\s*\(', file.read_text(encoding='utf-8'), re.M))
            absent = sorted(set(names) - declarations)
            if absent:
                raise ValueError(f'{key}: stale test names: {absent}')
            item.update({'offline_witness': 'MAPPED_PRESENT_NOT_EXECUTED',
                         'package': package, 'test_names': list(names)})
        output.append(item)
    return {'source': str(WITNESS_SOURCE.relative_to(ROOT)), 'total': len(output),
            'mapped_present': sum(c['offline_witness'] == 'MAPPED_PRESENT_NOT_EXECUTED' for c in output),
            'unmapped': [c['id'] for c in output if c['offline_witness'] == 'NOT_MAPPED'],
            'certified': 0, 'contracts': output}


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--output', type=Path)
    args = parser.parse_args()
    result = audit()
    payload = json.dumps(result, indent=2, ensure_ascii=False) + '\n'
    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(payload, encoding='utf-8')
    else:
        print(payload, end='')
    print(f"PASS structural crosswalk: {result['mapped_present']}/46 mapped; 0 certified")
