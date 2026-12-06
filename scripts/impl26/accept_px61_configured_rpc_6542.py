#!/usr/bin/env python3
"""PX6.1: root-only read-only QBFT acceptance using EXISTING Faucet RPC configuration.

Reads only the primary/secondary RPC keys from the protected service env file,
never prints or records RPC URLs, credentials, or the rest of the environment.
--plan performs no network access; --execute performs allowlisted JSON-RPC
reads via the existing QBFT verifier (HTTP POST transport, NO RPC writes).
Two configured endpoints are NOT proof of independent operators or QBFT finality.
"""
import argparse
import importlib.util
import ipaddress
import json
import os
from pathlib import Path
import shlex
import stat
import sys

DEFAULT_ENV = '/etc/scavium-faucet/scavium-faucet.env'
CONFIRM = 'OBSERVE_PX61_6542'
KEY_PRIMARY = 'SCAVIUM_FAUCET_RPC_URL'
KEY_SECONDARIES = 'SCAVIUM_FAUCET_RPC_SECONDARY_URLS'
ALLOWED_KEYS = frozenset((KEY_PRIMARY, KEY_SECONDARIES))
PRIVATE_NETS = tuple(ipaddress.ip_network(n) for n in (
    '127.0.0.0/8', '10.0.0.0/8', '172.16.0.0/12', '192.168.0.0/16',
    '100.64.0.0/10', '::1/128', 'fc00::/7'))


def load_qbft():
    # In DEV the verifier lives in scripts/; on VPS both files are installed
    # side by side under a root-only tools directory.
    sibling = Path(__file__).resolve().parent / 'accept-impl26-px61-qbft-6500.py'
    target = sibling if sibling.is_file() else Path(__file__).resolve().parents[1] / 'accept-impl26-px61-qbft-6500.py'
    spec = importlib.util.spec_from_file_location('qbft6542', target)
    if spec is None or spec.loader is None:
        raise ReviewError('QBFT verifier module unavailable')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class ReviewError(Exception):
    pass


def require(value, message):
    if not value:
        raise ReviewError(message)


def parse_relevant_assignments(lines):
    """Interpret simple systemd EnvironmentFile assignments, fail closed on ambiguity."""
    found = {}
    for raw in lines:
        stripped = raw.strip()
        if not stripped or stripped.startswith(('#', ';')):
            continue
        key, sep, val = stripped.partition('=')
        key = key.strip()
        if not sep or key not in ALLOWED_KEYS:
            continue
        require(key not in found, 'duplicate RPC key in service environment')
        try:
            tokens = shlex.split(val.strip(), comments=False, posix=True)
        except ValueError:
            raise ReviewError('RPC environment quoting invalid') from None
        require(len(tokens) <= 1, 'RPC environment assignment ambiguous')
        found[key] = tokens[0] if tokens else ''
    require(bool(found.get(KEY_PRIMARY)), 'primary RPC not configured in protected service environment')
    raw_secondaries = found.get(KEY_SECONDARIES, '')
    require(bool(raw_secondaries), 'secondary RPC list not configured in protected service environment')
    secondaries = [s.strip() for s in raw_secondaries.split(',')]
    require(all(secondaries), 'secondary RPC list contains empty entry')
    require(len(secondaries) <= 16, 'secondary RPC list exceeds review limit')
    return found[KEY_PRIMARY], secondaries


def read_protected_config(env_path):
    """Open the root-owned file securely, without following a symlink at either leaf."""
    require(os.geteuid() == 0, 'protected RPC acceptance requires root')
    path = Path(env_path).absolute()
    require(path.name not in ('.', '..') and str(path) != DEFAULT_ENV + '/', 'invalid environment path')
    dirfd = os.open(str(path.parent), os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW | os.O_CLOEXEC)
    try:
        ds = os.fstat(dirfd)
        require(stat.S_ISDIR(ds.st_mode) and ds.st_uid == 0 and not ds.st_mode & 0o022,
                'environment directory must be root-owned and non-writable by others')
        fd = os.open(path.name, os.O_RDONLY | os.O_NOFOLLOW | os.O_CLOEXEC, dir_fd=dirfd)
        try:
            fs = os.fstat(fd)
            require(stat.S_ISREG(fs.st_mode) and fs.st_uid == 0 and not fs.st_mode & 0o077,
                    'service environment must be root-owned and mode 0600')
            require(0 < fs.st_size <= 1024 * 1024, 'service environment file invalid size')
            with os.fdopen(fd, 'r', encoding='utf-8') as stream:
                fd = -1
                return parse_relevant_assignments(stream)
        finally:
            if fd >= 0:
                os.close(fd)
    except (OSError, UnicodeError) as err:
        raise ReviewError('cannot securely read service environment') from None
    finally:
        os.close(dirfd)


def private_http_host(host):
    try:
        addr = ipaddress.ip_address(host)
    except ValueError:
        return False
    return any(addr in net for net in PRIVATE_NETS)


def choose_endpoints(qbft, primary, secondaries, index):
    require(0 <= index < len(secondaries), 'secondary index outside configured list')
    secondary = secondaries[index]
    for url in (primary, secondary):
        try:
            parsed = qbft.validate_endpoint(url, allow_http=True)
        except qbft.ObservationError as exc:
            raise ReviewError(str(exc)) from None
        require(parsed.scheme != 'http' or private_http_host(parsed.hostname),
                'plain HTTP RPC must use explicit private address')
    require(primary != secondary, 'primary and chosen secondary are identical')
    return primary, secondary


def validate_private_evidence_destination(path):
    target = Path(path).absolute()
    parent = target.parent
    require(parent.is_dir() and not parent.is_symlink() and not target.exists(),
            'evidence destination must be new in an existing private directory')
    info = parent.stat()
    require(info.st_uid == 0 and not info.st_mode & 0o077,
            'evidence directory must be root-owned and mode 0700')


def run(args, qbft):
    primary, secondaries = read_protected_config(args.env_file)
    first, second = choose_endpoints(qbft, primary, secondaries, args.secondary_index)
    from urllib.parse import urlsplit
    http_opt_in_needed = any(urlsplit(url).scheme == 'http' for url in (first, second))
    if not args.execute:
        return {'status': 'PASS', 'mode': 'PLAN_ONLY', 'scope': 'protected RPC configuration only',
                'rpc_entries': {'primary': 'CONFIGURED', 'secondary_count': len(secondaries),
                                'selected_secondary_index': args.secondary_index,
                                'two_distinct_urls': True},
                'private_http_requires_explicit_opt_in': http_opt_in_needed,
                'network_access': False, 'operator_independence': 'NOT_PROVEN',
                'qbft_finality': 'NOT_PROVEN'}
    require(args.confirm == CONFIRM, 'explicit read-only observation confirmation required')
    require(bool(args.evidence_file), 'private evidence file required for real observation')
    validate_private_evidence_destination(args.evidence_file)
    require(not http_opt_in_needed or args.allow_http_rpc,
            'private HTTP RPC requires --allow-http-rpc')
    try:
        prov = qbft.operator_provenance(args.primary_operator, args.secondary_operator)
        report = qbft.observe(first, second, min_depth=args.min_confirmations,
                              allow_http=args.allow_http_rpc)
    except qbft.ObservationError as exc:
        raise ReviewError(str(exc)) from None
    report['operator_provenance'] = prov
    report['finality_evidence'] = 'NOT_ESTABLISHED_BY_RPC_OBSERVATION'
    report['configuration_source'] = 'existing protected Faucet service environment'
    report['secondary_index'] = args.secondary_index
    report['limitations'].append('not a test of two Faucet servers or of sender failover')
    return report


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    mode = ap.add_mutually_exclusive_group(required=True)
    mode.add_argument('--plan', action='store_true')
    mode.add_argument('--execute', action='store_true')
    ap.add_argument('--confirm')
    ap.add_argument('--env-file', default=DEFAULT_ENV)
    ap.add_argument('--secondary-index', type=int, default=0)
    ap.add_argument('--min-confirmations', type=int, default=12)
    ap.add_argument('--allow-http-rpc', action='store_true')
    ap.add_argument('--evidence-file')
    ap.add_argument('--primary-operator')
    ap.add_argument('--secondary-operator')
    args = ap.parse_args(argv)
    qbft = None
    try:
        qbft = load_qbft()
        require(args.min_confirmations >= 12, 'historical payout minimum confirmations must be >=12')
        report = run(args, qbft)
    except (ReviewError, OSError, UnicodeError, ValueError) as exc:
        # Errors are from fixed, non-secret messages. NEVER render exception paths/URLs.
        message = str(exc) if isinstance(exc, ReviewError) else 'configuration or execution error'
        report = {'status': 'FAIL', 'reason': message,
                  'scope': 'protected dual RPC configuration and observation'}
    if args.execute and args.evidence_file and qbft is not None:
        try:
            qbft.write_local_evidence(args.evidence_file, report)
        except (qbft.ObservationError, OSError):
            report = {'status': 'FAIL', 'reason': 'cannot safely create exclusive evidence file'}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report.get('status') == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
