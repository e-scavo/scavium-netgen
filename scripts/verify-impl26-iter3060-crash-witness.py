#!/usr/bin/env python3
"""Verify exact top-level crash/commit test lifecycles from Go JSON events.

Child helper tests must not be counted as witnesses. This does not certify
actual power-loss, filesystem durability, or external EVM behavior.
"""
import argparse
import hashlib
import os
import tempfile
import json
import pathlib
import sys

NAMES = (
    'TestVersionedPrepare2596And2597CrashBoundary',
    'TestJournal2661And2662KilledPrepareCommitBoundaries',
    'TestBroadcast2915SIGKILLRetainsDurableBarrierAcrossProcesses',
    'TestFence2913MultiProcessSingleWinner',
    'TestFence2914CrossProcessReleaseAndSuccessor',
    'TestAck2425CrashBeforeAndAfterCommitConverges',
)
EXTENDED_NAMES = (
    'TestAck2427IndependentRecoveryAfterUncommittedWriterSIGKILL',
    'TestAck2602VersionedCrashInsideCommitBoundaries',
    'TestAck2301To2303RealSIGKILLAfterProductionAckCommit',
    'TestAck2304To2306SIGKILLInsideProductionAck',
    'TestBroadcast2720SIGKILLBeforeAndAfterConfirmationCommit',
    'TestBroadcast2932SIGKILLFencedReconcilerAndIndependentObserver',
)
ALL_NAMES = NAMES + EXTENDED_NAMES
PACKAGE = 'scavium-netgen/cmd/scavium-faucet/internal/store/sqlite'


def unique_pairs(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f'duplicate JSON key: {key}')
        result[key] = value
    return result


def verify(lines, repetitions, names=NAMES):
    states = {name: [] for name in names}
    package_events = []
    finished = False
    started = False
    active = set()
    active_children = set()
    for number, raw in enumerate(lines, 1):
        if not raw.strip():
            continue
        try:
            e = json.loads(raw, object_pairs_hook=unique_pairs)
        except (TypeError, ValueError) as exc:
            raise ValueError(f'line {number}: invalid JSON: {exc}') from exc
        if not isinstance(e, dict) or e.get('Package') != PACKAGE:
            raise ValueError(f'line {number}: unexpected package')
        action = e.get('Action')
        if action not in ('start', 'run', 'pass', 'output'):
            raise ValueError(f'line {number}: unexpected action {action}')
        if finished:
            raise ValueError(f'line {number}: event after package PASS')
        if not started:
            if action != 'start' or e.get('Test') is not None:
                raise ValueError(f'line {number}: package must start first')
            started = True
            continue
        name = e.get('Test')
        if name is None:
            if action == 'start' or action == 'run':
                raise ValueError(f'line {number}: unexpected package lifecycle')
            if action == 'pass':
                if active or active_children:
                    raise ValueError(f'line {number}: package passed with active tests')
                package_events.append(action)
                finished = True
        elif name in states:
            if action == 'run':
                if name in active:
                    raise ValueError(f'line {number}: duplicate active test {name}')
                active.add(name)
                states[name].append(action)
            elif action == 'pass':
                if name not in active:
                    raise ValueError(f'line {number}: PASS without RUN {name}')
                if any(child.startswith(name + '/') for child in active_children):
                    raise ValueError(f'line {number}: parent passed with active subtests {name}')
                active.remove(name)
                states[name].append(action)
            elif action == 'output' and name not in active:
                raise ValueError(f'line {number}: output outside RUN/PASS {name}')
        elif '/' in name and name.split('/', 1)[0] in states:
            # Subtests do not count as top-level witnesses, but their lifecycle
            # must be complete and attached to an active parent. Otherwise a
            # forged or failed child could be silently ignored.
            parent = name.rsplit('/', 1)[0]
            if parent not in active and parent not in active_children:
                raise ValueError(f'line {number}: subtest outside parent {name}')
            if action == 'run':
                if name in active_children:
                    raise ValueError(f'line {number}: duplicate subtest RUN {name}')
                active_children.add(name)
            elif action == 'pass':
                if name not in active_children:
                    raise ValueError(f'line {number}: subtest PASS without RUN {name}')
                if any(child.startswith(name + '/') for child in active_children):
                    raise ValueError(f'line {number}: subtest passed with active descendants {name}')
                active_children.remove(name)
            elif action == 'output' and name not in active_children:
                raise ValueError(f'line {number}: subtest output outside RUN/PASS {name}')
        else:
            raise ValueError(f'line {number}: unexpected test {name}')
    if not finished or package_events != ['pass']:
        raise ValueError(f'package not passed: {package_events}')
    for name, actions in states.items():
        if actions != ['run', 'pass'] * repetitions:
            raise ValueError(f'{name}: expected {repetitions} RUN/PASS, got {actions}')
    return {'scope': 'offline-sqlite-process-crash-simulation', 'certification': 'focused-only',
            'repetitions': repetitions, 'witnesses': list(names), 'result': 'PASS'}


def main():
    p = argparse.ArgumentParser()
    p.add_argument('events', type=pathlib.Path)
    p.add_argument('--repetitions', type=int, default=1)
    p.add_argument('--profile', choices=('core', 'extended', 'combined'), default='core')
    p.add_argument('--output', type=pathlib.Path)
    p.add_argument('--race', choices=('0', '1'), default='0', help='Go race instrumentation used by the runner')
    p.add_argument('--check-manifest', type=pathlib.Path, help='Verify a published witness against exact JSONL bytes')
    args = p.parse_args()
    if args.repetitions < 1:
        p.error('repetitions must be positive')
    try:
        names = {'core': NAMES, 'extended': EXTENDED_NAMES, 'combined': ALL_NAMES}[args.profile]
        # Impl26/3083: bind a witness to the exact Go JSONL evidence and
        # execution mode. A copied witness cannot silently attest another run.
        # Impl26/3089: never attest an evidence file redirected through a
        # symlink. The same applies to the saved manifest and output target.
        for path in (args.events, args.check_manifest, args.output):
            if path is not None and path.is_symlink():
                raise ValueError(f'symlink is not valid evidence: {path}')
        evidence = args.events.read_bytes()
        result = verify(evidence.decode('utf-8').splitlines(), args.repetitions, names)
        result['evidence_sha256'] = hashlib.sha256(evidence).hexdigest()
        result['race'] = args.race == '1'
        result['profile'] = args.profile
        if args.check_manifest:
            # Impl26/3085: revalidate the original evidence before trusting a
            # saved PASS. Reject altered hashes, profile, count or race mode.
            stored = json.loads(args.check_manifest.read_text(encoding='utf-8'), object_pairs_hook=unique_pairs)
            if not isinstance(stored, dict) or stored != result:
                raise ValueError('published witness does not match current evidence and execution mode')
        if args.output:
            if not args.output.parent.is_dir() or args.output.parent.is_symlink():
                raise ValueError('manifest output parent must be a real directory')
            # Impl26/3084: publish only a complete manifest, never a partial
            # file that a concurrent reader could mistake for success.
            fd, temporary = tempfile.mkstemp(prefix='.crash-witness-', dir=args.output.parent)
            try:
                with os.fdopen(fd, 'w', encoding='utf-8') as stream:
                    stream.write(json.dumps(result, indent=2, sort_keys=True) + '\n')
                    stream.flush()
                    os.fsync(stream.fileno())
                os.replace(temporary, args.output)
            finally:
                if os.path.exists(temporary):
                    os.unlink(temporary)
    except (OSError, ValueError) as exc:
        print(f'FAIL crash witnesses: {exc}', file=sys.stderr)
        return 1
    print(f'PASS {len(names)} {args.profile} crash/commit witnesses x {args.repetitions}; focused-only')
    return 0


if __name__ == '__main__':
    sys.exit(main())
