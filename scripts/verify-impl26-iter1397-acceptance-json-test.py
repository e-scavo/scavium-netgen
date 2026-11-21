#!/usr/bin/env python3
"""Adversarial self-test of the offline acceptance evidence parser."""
import importlib.util
import json
import pathlib
import tempfile

source = pathlib.Path(__file__).with_name('verify-impl26-iter1397-acceptance-json.py')
spec = importlib.util.spec_from_file_location('acceptance1397', source)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


def event(action, test=None, pkg='example/pkg'):
    result = {'Action': action, 'Package': pkg}
    if test:
        result['Test'] = test
    return result


valid = [event('start'), event('run', 'TestA'), event('run', 'TestA/sub'),
         event('pass', 'TestA/sub'), event('pass', 'TestA'), event('pass')]
scenarios = {
    'missing package': (valid, {'example/pkg', 'missing/pkg'}),
    'missing terminal': (valid[:-1], {'example/pkg'}),
    'missing subtest pass': ([e for e in valid if e != event('pass', 'TestA/sub')], {'example/pkg'}),
    'skipped subtest': ([event('skip', 'TestA/sub') if e == event('pass', 'TestA/sub') else e for e in valid], {'example/pkg'}),
    'duplicate terminal': (valid + [event('pass')], {'example/pkg'}),
    'failed package': (valid[:-1] + [event('fail')], {'example/pkg'}),
    'empty': ([], {'example/pkg'}),
    'terminal before run': ([event('pass', 'TestA'), event('run', 'TestA'), event('pass')], {'example/pkg'}),
    'event after package terminal': (valid + [event('output')], {'example/pkg'}),
    'duplicate run before pass': ([event('start'), event('run', 'TestA'), event('run', 'TestA'), event('pass', 'TestA'), event('pass')], {'example/pkg'}),
    'skip without no-test-files evidence': ([event('start', pkg='empty/pkg'), event('skip', pkg='empty/pkg')], {'empty/pkg'}),
    'package pass with active subtest': ([event('start'), event('run', 'TestA'), event('pass')], {'example/pkg'}),
}
with tempfile.TemporaryDirectory() as folder:
    file = pathlib.Path(folder) / 'events.jsonl'
    file.write_text(''.join(json.dumps(e)+'\n' for e in valid))
    assert module.verify(file, {'example/pkg'}) == (1, 2)
    empty = [event('start', pkg='empty/pkg'),
             {**event('output', pkg='empty/pkg'), 'Output': '?\tempty/pkg\t[no test files]\n'},
             event('skip', pkg='empty/pkg')]
    # Impl26/1571: a single package with no test files is valid for a
    # resumable shard, but not as the only evidence for full acceptance.
    file.write_text(''.join(json.dumps(e)+'\n' for e in empty))
    try:
        module.verify(file, {'empty/pkg'})
    except ValueError:
        pass
    else:
        raise AssertionError('accepted test-free full-suite evidence')
    assert module.verify(file, {'empty/pkg'}, allow_no_tests=True) == (1, 0)
    malformed_empty = [empty[0], empty[-1]]
    file.write_text(''.join(json.dumps(e)+'\n' for e in malformed_empty))
    try:
        module.verify(file, {'empty/pkg'}, allow_no_tests=True)
    except ValueError:
        pass
    else:
        raise AssertionError('accepted missing no-test-files marker')
    file.write_text(''.join(json.dumps(e)+'\n' for e in valid + empty))
    assert module.verify(file, {'example/pkg', 'empty/pkg'}) == (2, 2)

    for label, (events, expected) in scenarios.items():
        file.write_text(''.join(json.dumps(e)+'\n' for e in events))
        try:
            module.verify(file, expected)
        except ValueError:
            continue
        raise AssertionError(f'accepted corrupt evidence: {label}')
print(f'PASS acceptance JSON parser: {len(scenarios)} adversarial scenarios')
