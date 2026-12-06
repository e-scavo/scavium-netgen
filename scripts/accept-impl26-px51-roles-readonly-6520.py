#!/usr/bin/env python3
"""PX5.1: accept authenticated roles via loopback GET without printing tokens.

Run on TESTNET only after deploying the 6519 /admin/whoami endpoint:
  sudo python3 /tmp/accept-impl26-px51-roles-readonly-6520.py

Reads the RUNNING service process environment, not the source env file. All
HTTP requests are GET against 127.0.0.1; no write, transfer, SQLite or RPC.
Optional operator/viewer credentials remain optional and are not provisioned.
This verifies role identity, NOT effective denial of POST on the live service;
the latter must be covered by isolated Go policy tests, not live mutations.
"""

import argparse
import json
import re
import secrets
import subprocess
import sys
import urllib.error
import urllib.request

ENV_TO_ROLE = (
    ('SCAVIUM_FAUCET_ADMIN_TOKEN', 'admin'),
    ('SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN', 'operator'),
    ('SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN', 'viewer'),
)
MAX_ENV = 1024 * 1024
MAX_BODY = 4096


class ProbeFailure(Exception):
    pass


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, request, fp, code, message, headers, new_url):
        return None


# No proxy inherited from root's shell; never leak Authorization off loopback.
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())


def process_env(pid):
    if not isinstance(pid, int) or pid <= 1:
        raise ProbeFailure('running service process not found')
    try:
        with open('/proc/{}/environ'.format(pid), 'rb') as stream:
            raw = stream.read(MAX_ENV + 1)
    except OSError:
        raise ProbeFailure('cannot read running service process environment') from None
    if len(raw) > MAX_ENV:
        raise ProbeFailure('service environment exceeds safety limit')
    found = {}
    allowed = {name.encode('ascii') for name, _ in ENV_TO_ROLE}
    for item in raw.split(b'\x00'):
        key, sep, value = item.partition(b'=')
        if sep and key in allowed:
            if key.decode('ascii') in found:
                raise ProbeFailure('duplicate service credential environment key')
            try:
                found[key.decode('ascii')] = value.decode('utf-8').strip()  # match config.FromEnv
            except UnicodeDecodeError:
                raise ProbeFailure('service role credential not UTF-8') from None
    return found


def current_service_pid():
    try:
        proc = subprocess.run(
            ['systemctl', 'show', '-p', 'MainPID', '--value', 'scavium-faucet.service'],
            capture_output=True, text=True, check=True, timeout=5,
        )
        pid = proc.stdout.strip()
        if not re.fullmatch(r'[1-9][0-9]{0,9}', pid):
            raise ProbeFailure('systemd did not return a running MainPID')
        return int(pid)
    except (OSError, ValueError, subprocess.SubprocessError):
        raise ProbeFailure('cannot resolve running service MainPID') from None


def loopback_get(port, token):
    req = urllib.request.Request(
        'http://127.0.0.1:{}/api/v1/admin/whoami'.format(port),
        method='GET', headers={'Accept': 'application/json'},
    )
    if token is not None:
        req.add_header('Authorization', 'Bearer ' + token)
    try:
        with OPENER.open(req, timeout=5) as response:
            status = response.status
            body = response.read(MAX_BODY + 1)
    except urllib.error.HTTPError as error:
        status = error.code
        error.close()
        body = b''
    except (OSError, ValueError, urllib.error.URLError):
        raise ProbeFailure('loopback role endpoint unavailable') from None
    if len(body) > MAX_BODY:
        raise ProbeFailure('role response exceeds safety limit')
    if status != 200:
        return status, None
    try:
        document = json.loads(body)
    except (UnicodeDecodeError, ValueError):
        raise ProbeFailure('role response malformed') from None
    if not isinstance(document, dict) or set(document) != {'role'} or document['role'] not in ('admin', 'operator', 'viewer'):
        raise ProbeFailure('role response invalid')
    return status, document['role']


def verify(env, get):
    report = {'status': 'PASS', 'scope': 'loopback read-only role authentication', 'roles': {},
              'mutation_authorization': 'NOT_TESTED_LIVE'}
    try:
        # Fail closed if anonymous or an invalid random bearer is accepted.
        for label, credential in (('anonymous', None), ('invalid', secrets.token_urlsafe(32))):
            status, role = get(credential)
            if status != 401 or role is not None:
                raise ProbeFailure(label + ' request did not return HTTP 401')
        for key, role in ENV_TO_ROLE:
            credential = env.get(key, '')
            if not credential:
                report['roles'][role] = 'NOT_CONFIGURED'
                if role == 'admin':
                    raise ProbeFailure('administrator credential missing in running process')
                continue
            status, identity = get(credential)
            if status != 200 or identity != role:
                raise ProbeFailure(role + ' credential did not authenticate with its own role')
            report['roles'][role] = 'AUTHENTICATED'
        if any(report['roles'][role] == 'NOT_CONFIGURED' for role in ('operator', 'viewer')):
            report['status'] = 'PARTIAL'
            report['separation_of_roles'] = 'NOT_EXERCISED_FOR_UNCONFIGURED_ROLES'
        else:
            report['separation_of_roles'] = 'IDENTITY_VERIFIED_READ_ONLY'
    except ProbeFailure as error:
        report['status'] = 'FAIL'
        report['reason'] = str(error)
    return report


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--port', type=int, default=18080, help='loopback-only service port')
    args = parser.parse_args(argv)
    if not 1 <= args.port <= 65535:
        parser.error('port must be 1..65535')
    try:
        env = process_env(current_service_pid())
        result = verify(env, lambda credential: loopback_get(args.port, credential))
    except ProbeFailure as error:
        result = {'status': 'FAIL', 'reason': str(error), 'scope': 'loopback read-only role authentication'}
    print(json.dumps(result, indent=2, sort_keys=True))
    return {'PASS': 0, 'PARTIAL': 2, 'FAIL': 1}[result['status']]


if __name__ == '__main__':
    sys.exit(main())
