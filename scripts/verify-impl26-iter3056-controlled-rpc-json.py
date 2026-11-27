#!/usr/bin/env python3
"""Impl26/3056: certify named controlled-RPC Go witnesses, never a regex-only PASS.

A successful `go test -run` exit can mean that zero tests matched. This parser
requires explicit RUN/PASS lifecycles for every named witness and a package PASS.
It is a controlled-RPC witness only, not external EVM or PhaseX E2E certification.
"""
import argparse
import json
import pathlib
import sys

PACKAGE = 'scavium-netgen/cmd/scavium-faucet/internal/store/sqlite'
WITNESSES = {
    'canonical': ('TestCanonicalRPC2977HTTPReceiptAndHeader',
                  'TestCanonicalRPC2978HTTPReorgAndRecoveryCycle',
                  'TestCanonicalRPC2979OutageKeepsCursorAndRetries',
                  'TestCanonicalCycle2942CursorAndRetry',
                  'TestCanonical3013DanglingCheckpointFailsClosed',
                  'TestCanonical3019ProofChangesDuringRPC'),
    'pipeline': ('TestSender2983SQLiteJournalHTTPRPCAndDurableAck',
                 'TestWatcher2999SQLiteAckHTTPRPCFinalityAndReorg',
                 'TestWatcher3000HTTPReorgThenCanonicalRecovery',
                 'TestWorker2986SQLiteSenderHTTPRPCDurableAck',
                 'TestFullCycle3002WorkerJournalAckWatcherReorgRestart'),
}


def verify(data: str, stage: str) -> dict:
    expected = set(WITNESSES[stage])
    states = {name: [] for name in expected}
    repetitions = 3
    pkg = []
    terminal = False
    for line_no, line in enumerate(data.splitlines(), 1):
        if not line.strip():
            continue
        try:
            event = json.loads(line)
        except (ValueError, TypeError) as exc:
            raise ValueError(f'line {line_no}: malformed JSON: {exc}') from exc
        if not isinstance(event, dict) or event.get('Package') != PACKAGE:
            raise ValueError(f'line {line_no}: foreign package or invalid event')
        action = event.get('Action')
        if action not in ('start', 'run', 'pass', 'output'):
            raise ValueError(f'line {line_no}: failing or unexpected action {action!r}')
        test = event.get('Test')
        if terminal:
            raise ValueError(f'line {line_no}: events after terminal package PASS')
        if test is None:
            if action != 'output':
                pkg.append(action)
                if action == 'pass':
                    terminal = True
        else:
            root = test.split('/', 1)[0]
            if root not in expected:
                raise ValueError(f'line {line_no}: unexpected test {test}')
            if action != 'output' and test == root:
                states[root].append(action)
    if pkg not in (['start', 'pass'], ['start', 'run', 'pass'], ['run', 'pass'], ['pass']):
        raise ValueError(f'incomplete package lifecycle: {pkg}')
    missing = [name for name, state in sorted(states.items()) if state != ['run', 'pass'] * repetitions]
    if missing:
        raise ValueError(f'missing or incomplete witnesses: {missing}')
    return {'stage': stage, 'package': PACKAGE, 'witnesses': sorted(expected),
            'count': len(expected), 'repetitions': repetitions, 'scope': 'controlled-rpc-offline-only', 'result': 'PASS'}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('jsonl', type=pathlib.Path)
    parser.add_argument('--stage', choices=sorted(WITNESSES), required=True)
    parser.add_argument('--output', type=pathlib.Path)
    args = parser.parse_args()
    try:
        result = verify(args.jsonl.read_text(encoding='utf-8'), args.stage)
    except (OSError, ValueError) as exc:
        print(f'FAIL controlled-RPC {args.stage}: {exc}', file=sys.stderr)
        return 1
    if args.output:
        args.output.write_text(json.dumps(result, indent=2, sort_keys=True) + '\n', encoding='utf-8')
    print(f'PASS controlled-RPC {args.stage}: {result["count"]} named witnesses; not E2E certified')
    return 0


if __name__ == '__main__':
    sys.exit(main())
