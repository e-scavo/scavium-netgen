#!/usr/bin/env python3
"""PhaseX contract inventory: structural audit, never a substitute for certification.

Reads the historical 46-row matrix, checks unique IDs, phase distribution,
expected source paths, and emits a machine-readable pending certification ledger.
The ledger intentionally does not promote historical PASS into impl26 PASS.
"""
import argparse
import json
import pathlib
import re
import sys

EXPECTED = {1: 4, 2: 3, 3: 6, 4: 6, 5: 5, 6: 4, 7: 18}
MATRIX = 'docs/scavium-faucet/phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md'
PATTERN = re.compile(r'^\| PhaseX\.(\d+) \| (PX(\d+)\.(\d+)) \| ([^|]+) \| ([^|]+) \| ([^|]+) \| ([^|]+) \|$')


def audit(root):
    source = root / MATRIX
    rows = []
    for line in source.read_text(encoding='utf-8').splitlines():
        match = PATTERN.fullmatch(line)
        if not match:
            continue
        phase, key, keyphase, ordinal, contract, historical, evidence, current = match.groups()
        if int(phase) != int(keyphase):
            raise ValueError(f'{key}: phase mismatch')
        if historical.strip() != 'PASS' or current.strip() != 'PENDIENTE':
            raise ValueError(f'{key}: unexpected matrix state; manual reconciliation required')
        rows.append({'id': key, 'phase': int(phase), 'contract': contract.strip(),
                     'historical_impl25': historical.strip(), 'historical_evidence': evidence.strip(),
                     'impl26_certification': 'PENDIENTE', 'impl26_evidence': []})
    counts = {phase: sum(r['phase'] == phase for r in rows) for phase in EXPECTED}
    if counts != EXPECTED or len(rows) != 46:
        raise ValueError(f'incomplete PhaseX inventory: expected {EXPECTED}, got {counts}')
    ids = [r['id'] for r in rows]
    if len(ids) != len(set(ids)):
        raise ValueError('duplicate contract identifiers')
    for phase, count in EXPECTED.items():
        if {r['id'] for r in rows if r['phase'] == phase} != {f'PX{phase}.{n}' for n in range(1, count + 1)}:
            raise ValueError(f'missing or unexpected contract in X.{phase}')
    return {'schema': 'scavium-impl26-phaseX-contract-ledger-v1', 'source': MATRIX,
            'total': 46, 'certified': 0, 'pending': 46, 'contracts': rows}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=pathlib.Path, default=pathlib.Path(__file__).resolve().parent.parent)
    parser.add_argument('--output', type=pathlib.Path)
    args = parser.parse_args()
    try:
        result = audit(args.root)
    except (OSError, ValueError) as exc:
        print(f'FAIL contract inventory: {exc}', file=sys.stderr)
        return 1
    payload = json.dumps(result, indent=2, ensure_ascii=False) + '\n'
    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(payload, encoding='utf-8')
    else:
        sys.stdout.write(payload)
    print('PASS structural inventory: 46 contracts; certification still pending', file=sys.stderr)
    return 0


if __name__ == '__main__':
    sys.exit(main())
