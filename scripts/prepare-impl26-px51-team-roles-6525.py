#!/usr/bin/env python3
"""Impl26 PX5.1: safely stage and activate team role tokens on the TESTNET VPS.

No network/DB/signer changes. --plan has no writes. --prepare writes a root-only
candidate but does NOT restart or activate it. --activate needs explicit consent,
creates a root-only backup, restarts the running service, and verifies all
three identities with loopback GET; failed verification rolls back ENV + restart.

Run only on the service host with sudo, after reviewing the deployment document.
Never paste role tokens into a chat, a log, a command line or the Git repository.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import stat
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request

ENV = Path('/etc/scavium-faucet/scavium-faucet.env')
CANDIDATE = ENV.with_name(ENV.name + '.px51-roles-6525.candidate')
META = ENV.with_name(ENV.name + '.px51-roles-6525.metadata')
ROLE_KEYS = {
    'admin': 'SCAVIUM_FAUCET_ADMIN_TOKEN',
    'operator': 'SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN',
    'viewer': 'SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN',
}
ENV_LINE = re.compile(r'^\s*(SCAVIUM_FAUCET_ADMIN_(?:OPERATOR_|VIEWER_)?TOKEN)\s*=')
MAX_ENV = 1024 * 1024


class Refuse(Exception):
    pass


def require(ok, message):
    if not ok:
        raise Refuse(message)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def is_root_owned(file_stat):
    """Production invariant: administrative environment files belong to root.

    Unit tests replace this predicate *only inside their temporary fixtures* so
    the suite can run as an unprivileged DEV user. No CLI/env override exists.
    """
    return file_stat.st_uid == 0


def read_secure(path):
    require(path.is_absolute() and path.parent.is_dir(), 'environment path invalid')
    try:
        st = path.lstat()
        require(stat.S_ISREG(st.st_mode) and not path.is_symlink(), 'environment must be a regular file, not a symlink')
        require(is_root_owned(st) and not (st.st_mode & 0o077), 'environment must be root-owned and mode 0600')
        require(st.st_size <= MAX_ENV, 'environment file exceeds safety limit')
        content = path.read_bytes()
        require(len(content) <= MAX_ENV and b'\x00' not in content, 'environment file invalid')
        content.decode('utf-8')
        return content
    except (OSError, UnicodeError) as exc:
        raise Refuse('cannot securely read environment file') from exc


def credentials(document):
    result = {}
    for line in document.decode('utf-8').splitlines():
        if line.lstrip().startswith('#'):
            continue
        match = ENV_LINE.match(line)
        if not match:
            continue
        key = match.group(1)
        require(key not in result, 'duplicate administrative role variable')
        value = line[match.end():].strip()
        # systemd EnvironmentFile accepts single/double quotes; do not strip
        # arbitrary comments or expand shell expressions.
        if len(value) >= 2 and value[0] == value[-1] and value[0] in "'\"":
            value = value[1:-1]
        require(not any(c in value for c in ('\r', '\n', '\x00')), 'unsafe role variable format')
        result[key] = value
    return result


def ensure_distinct(env):
    values = [env.get(key, '') for key in ROLE_KEYS.values() if env.get(key)]
    require(len(values) == len(set(values)), 'role credentials must be distinct')
    require(bool(env.get(ROLE_KEYS['admin'])), 'existing admin token must be configured')


def atomic_root_write(path, data):
    require(path.parent.is_dir() and not path.exists(), 'destination must not already exist')
    fd, temp = tempfile.mkstemp(prefix='.px51-roles-', dir=str(path.parent))
    try:
        os.fchmod(fd, 0o600)
        with os.fdopen(fd, 'wb') as out:
            out.write(data)
            out.flush()
            os.fsync(out.fileno())
        os.replace(temp, path)
    finally:
        if os.path.exists(temp):
            os.unlink(temp)


def inspect(path=ENV):
    src = read_secure(path)
    env = credentials(src)
    ensure_distinct(env)
    return src, env


def plan(path=ENV):
    _, env = inspect(path)
    return {'status': 'PASS', 'mode': 'PLAN_ONLY', 'scope': 'role configuration, no changes',
            'roles': {role: ('CONFIGURED' if env.get(key) else 'NOT_CONFIGURED') for role, key in ROLE_KEYS.items()},
            'live_mutation_test': 'NOT_RUN'}


def prepare(path=ENV, candidate=CANDIDATE, metadata=META):
    src, env = inspect(path)
    require(not candidate.exists() and not metadata.exists(), 'staged candidate already exists; review before proceeding')
    require(candidate.parent == path.parent and metadata.parent == path.parent, 'staging must be in environment directory')
    require(not env.get(ROLE_KEYS['operator']) or not env.get(ROLE_KEYS['viewer']), 'both optional roles already configured')
    additions = []
    for role in ('operator', 'viewer'):
        key = ROLE_KEYS[role]
        if not env.get(key):
            new = secrets.token_urlsafe(48)
            require(re.fullmatch(r'[A-Za-z0-9_-]{64,}', new) is not None, 'generated token invalid')
            # Replace blank declarations in-place; do not leave duplicates.
            lines = src.decode('utf-8').splitlines(keepends=True)
            replaced = False
            for i, line in enumerate(lines):
                match = ENV_LINE.match(line)
                if match and match.group(1) == key:
                    require(not replaced, 'duplicate optional role declaration')
                    newline = '\r\n' if line.endswith('\r\n') else '\n'
                    lines[i] = key + '=' + new + newline
                    replaced = True
            src = ''.join(lines).encode('utf-8')
            if not replaced:
                additions.append((key, new))
    if additions:
        src += (b'' if src.endswith(b'\n') else b'\n')
        src += ''.join(key + '=' + value + '\n' for key, value in additions).encode('ascii')
    final_env = credentials(src)
    ensure_distinct(final_env)
    require(all(final_env.get(k) for k in ROLE_KEYS.values()), 'three roles not configured in candidate')
    old = read_secure(path)
    require(final_env[ROLE_KEYS['admin']] == credentials(old)[ROLE_KEYS['admin']], 'admin token changed unexpectedly')
    manifest = {'source_sha256': digest(old), 'candidate_sha256': digest(src), 'version': 6525}
    atomic_root_write(candidate, src)
    try:
        atomic_root_write(metadata, json.dumps(manifest, sort_keys=True).encode('utf-8'))
    except Exception:
        candidate.unlink(missing_ok=True)
        raise
    return {'status': 'PASS', 'mode': 'PREPARED_NOT_ACTIVE', 'scope': 'root-only staged config',
            'candidate': str(candidate), 'metadata': str(metadata),
            'roles': {'admin': 'UNCHANGED', 'operator': 'STAGED', 'viewer': 'STAGED'},
            'instructions': 'Copy role credentials individually to a secure team vault; do not paste them into logs or chats'}


def run_service(*args):
    try:
        return subprocess.run(['systemctl', *args], stdout=subprocess.DEVNULL,
                              stderr=subprocess.DEVNULL, check=False, timeout=30).returncode == 0
    except (OSError, subprocess.SubprocessError):
        return False


def running_pid():
    try:
        p = subprocess.run(['systemctl', 'show', '-p', 'MainPID', '--value', 'scavium-faucet.service'],
                           capture_output=True, timeout=5, check=True, text=True)
        pid = p.stdout.strip()
        require(re.fullmatch(r'[1-9][0-9]{0,9}', pid) is not None, 'running PID unavailable')
        return int(pid)
    except (OSError, subprocess.SubprocessError):
        raise Refuse('cannot identify running service process') from None


def running_role_env():
    pid = running_pid()
    try:
        with open('/proc/{}/environ'.format(pid), 'rb') as stream:
            raw = stream.read(MAX_ENV + 1)
    except OSError:
        raise Refuse('cannot read running role environment') from None
    require(len(raw) <= MAX_ENV, 'running environment too large')
    result = {}
    for value in raw.split(b'\0'):
        key, sep, token = value.partition(b'=')
        if sep and key.decode('utf-8', errors='replace') in ROLE_KEYS.values():
            name = key.decode('ascii')
            require(name not in result, 'duplicate running role variable')
            result[name] = token.decode('utf-8').strip()
    return result


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())


def role_probe(token):
    request = urllib.request.Request('http://127.0.0.1:18080/api/v1/admin/whoami',
                                     headers={'Authorization': 'Bearer ' + token}, method='GET')
    try:
        with OPENER.open(request, timeout=5) as response:
            body = response.read(4097)
            require(response.status == 200 and len(body) <= 4096, 'role endpoint failed')
            obj = json.loads(body)
            require(isinstance(obj, dict) and set(obj) == {'role'}, 'role response invalid')
            return obj['role']
    except (OSError, ValueError, urllib.error.URLError):
        raise Refuse('role verification HTTP failed') from None


def verify_active(expected, wait_seconds=90):
    """Allow bounded service startup before treating auth as failed."""
    deadline = time.monotonic() + wait_seconds
    while True:
        try:
            require(run_service('is-active', '--quiet', 'scavium-faucet.service'), 'service inactive')
            actual = running_role_env()
            for role, key in ROLE_KEYS.items():
                require(actual.get(key) == expected[key], 'running service credential does not match staged configuration')
                require(role_probe(expected[key]) == role, 'running role does not match staged authorization')
            return True
        except Refuse:
            if time.monotonic() >= deadline:
                raise Refuse('service identity not ready or unexpected after restart') from None
            time.sleep(1)


def activate(path=ENV, candidate=CANDIDATE, metadata=META, readiness_seconds=90):
    src, active = inspect(path)
    staged = read_secure(candidate)
    desired = credentials(staged)
    ensure_distinct(desired)
    require(all(desired.get(key) for key in ROLE_KEYS.values()), 'candidate does not contain all roles')
    require(desired[ROLE_KEYS['admin']] == active[ROLE_KEYS['admin']], 'admin credential changed in candidate')
    try:
        manifest = json.loads(read_secure(metadata))
    except (ValueError, UnicodeError):
        raise Refuse('staging metadata malformed') from None
    require(manifest == {'source_sha256': digest(src), 'candidate_sha256': digest(staged), 'version': 6525},
            'environment drift or modified candidate; prepare a new staging set')
    require(run_service('is-active', '--quiet', 'scavium-faucet.service'), 'service not active; refuse activation')
    # Detect a divergent systemd EnvironmentFile (for example overrides in a drop-in).
    running = running_role_env()
    for key in ROLE_KEYS.values():
        require(running.get(key, '') == active.get(key, ''), 'running role token differs from the environment file')
    backup = path.with_name(path.name + '.pre-px51-6525-' + secrets.token_hex(8) + '.bak')
    atomic_root_write(backup, src)
    replaced = False
    try:
        os.replace(candidate, path)
        replaced = True
        if not run_service('restart', 'scavium-faucet.service'):
            raise Refuse('service restart failed')
        verify_active(desired, readiness_seconds)
    except Exception:
        if replaced:
            # Backup is retained for recovery; restored file is a new root-only copy.
            restore = path.with_name(path.name + '.px51-restore-' + secrets.token_hex(8))
            atomic_root_write(restore, src)
            os.replace(restore, path)
            run_service('restart', 'scavium-faucet.service')
        raise Refuse('role activation failed; original config restored and restart attempted; inspect service state') from None
    metadata.unlink()
    return {'status': 'PASS', 'mode': 'ACTIVE_VERIFIED', 'backup': str(backup),
            'roles': {role: 'AUTHENTICATED' for role in ROLE_KEYS},
            'scope': 'loopback GET identity only; admin POST authorization not tested live'}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument('--plan', action='store_true')
    mode.add_argument('--prepare', action='store_true')
    mode.add_argument('--activate', action='store_true')
    parser.add_argument('--confirm', default='', help='explicit PREPARE_ROLES_6525 or ACTIVATE_ROLES_6525')
    opts = parser.parse_args(argv)
    if os.geteuid() != 0:
        parser.error('run with sudo on TESTNET; do not use a local development .env')
    try:
        if opts.plan:
            report = plan()
        elif opts.prepare:
            require(opts.confirm == 'PREPARE_ROLES_6525', 'explicit prepare confirmation required')
            report = prepare()
        else:
            require(opts.confirm == 'ACTIVATE_ROLES_6525', 'explicit activation confirmation required')
            report = activate()
    except Refuse as exc:
        report = {'status': 'FAIL', 'reason': str(exc)}
    except (OSError, UnicodeError, ValueError):
        report = {'status': 'FAIL', 'reason': 'local filesystem or metadata error; inspect state securely'}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
