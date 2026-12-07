#!/usr/bin/env python3
"""6553: explicit, bounded GET-only preflight of the public Faucet API for Flutter.

No wallet, personal address, claim, login, POST, RPC or mutable action is used.
Plan is offline. Execute requires a literal operator confirmation and accesses
only the pinned HTTPS Testnet Faucet origin, with redirects and proxies disabled.
The report intentionally contains no response bodies, token IDs or RPC URLs.
"""
import argparse
import json
import re
import ssl
import sys
import urllib.error
import urllib.request
from urllib.parse import urlsplit

BASE_URL = 'https://faucet.testnet.scavium.network'
CHAIN_ID = 1987374788
CONFIRM = 'READ_PUBLIC_TESTNET_FLUTTER_6553'
PATHS = ('/health', '/ready', '/api/v1/config', '/api/v1/status', '/api/v1/tokens')
MAX_BODY_BYTES = 65536


class PreflightError(Exception):
    pass


def require(value, message):
    if not value:
        raise PreflightError(message)


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise PreflightError('HTTP redirect is not permitted')


def public_get(path):
    require(path in PATHS, 'non-allowlisted HTTP path')
    opener = urllib.request.build_opener(
        urllib.request.ProxyHandler({}),
        urllib.request.HTTPSHandler(context=ssl.create_default_context()),
        NoRedirect(),
    )
    request = urllib.request.Request(BASE_URL + path, headers={
        'Accept': 'application/json', 'User-Agent': 'scavium-impl26-public-preflight-6553',
    }, method='GET')
    with opener.open(request, timeout=6) as response:
        require(response.status == 200, 'public endpoint not HTTP 200')
        require('application/json' in response.headers.get('Content-Type', '').lower(),
                'public endpoint is not JSON')
        size = response.headers.get('Content-Length')
        require(size is None or (size.isdecimal() and int(size) <= MAX_BODY_BYTES),
                'response exceeds public preflight size limit')
        data = response.read(MAX_BODY_BYTES + 1)
    require(len(data) <= MAX_BODY_BYTES, 'response exceeds public preflight size limit')
    try:
        return json.loads(data)
    except (ValueError, UnicodeDecodeError):
        raise PreflightError('public response is not valid JSON') from None


def validate_snapshot(snapshot):
    require(isinstance(snapshot, dict) and set(snapshot) == set(PATHS),
            'incomplete read-only public snapshot')
    health, ready, cfg, status, tokens = (snapshot[p] for p in PATHS)
    require(all(isinstance(x, dict) for x in (health, ready, cfg, status, tokens)),
            'public response JSON root is not an object')
    require(health.get('status') == 'ok', 'health not OK')
    require(ready.get('status') == 'ok', 'ready not OK')
    require(status.get('status') == 'active', 'faucet not in active mode')
    require(type(cfg.get('chain_id')) is int and cfg['chain_id'] == CHAIN_ID,
            'chain ID differs from SCAVIUM Testnet')
    require(isinstance(cfg.get('network_name'), str) and cfg['network_name'].strip(),
            'network name missing')
    require(isinstance(cfg.get('symbol'), str) and cfg['symbol'].strip(), 'symbol missing')
    require(cfg.get('dry_run') is False and status.get('dry_run') is False,
            'faucet is in dry-run mode or field is missing')
    require(status.get('network_name') == cfg['network_name'] and
            status.get('symbol') == cfg['symbol'], 'status and config disagree')
    require(isinstance(tokens.get('tokens'), list) and tokens['tokens'],
            'empty or invalid token list')
    seen = set()
    for token in tokens['tokens']:
        require(isinstance(token, dict), 'invalid token entry')
        identifier = token.get('id')
        require(isinstance(identifier, str) and 0 < len(identifier) <= 128,
                'invalid token identity')
        require(identifier not in seen, 'duplicate token identity')
        seen.add(identifier)
        require(isinstance(token.get('symbol'), str) and token['symbol'],
                'invalid token symbol')
        require(isinstance(token.get('amount_wei'), str) and
                re.fullmatch(r'\d{1,78}', token['amount_wei']) is not None,
                'invalid token amount encoding')
        require(type(token.get('decimals')) is int and 0 <= token['decimals'] <= 36,
                'invalid token decimals')
    public_rpc = cfg.get('wallet_public_rpc_url', '')
    if public_rpc:
        require(isinstance(public_rpc, str) and len(public_rpc) <= 2048,
                'invalid public wallet RPC URL')
        parsed = urlsplit(public_rpc)
        require(parsed.scheme == 'https' and bool(parsed.hostname) and
                not parsed.username and not parsed.password and not parsed.fragment,
                'non-HTTPS or credentialed public wallet RPC URL')
    return {
        'status': 'PASS', 'mode': 'READ_ONLY_PUBLIC_API', 'http_get_count': len(PATHS),
        'chain_id': CHAIN_ID, 'faucet_active': True, 'ready': True,
        'tokens_available_count': len(seen),
        'wallet_public_rpc_advertised': bool(public_rpc),
        'no_claims_or_addresses_queried': True,
        'flutter_build_tested': False, 'testnet_faucet_service_modified': False,
    }


def main(argv=None, get=public_get):
    ap = argparse.ArgumentParser(description=__doc__)
    modes = ap.add_mutually_exclusive_group(required=True)
    modes.add_argument('--plan', action='store_true')
    modes.add_argument('--execute', action='store_true')
    ap.add_argument('--confirm')
    args = ap.parse_args(argv)
    try:
        if args.plan:
            report = {'status': 'PASS', 'mode': 'PLAN_ONLY', 'network_access': False,
                      'target': BASE_URL, 'method': 'GET', 'paths': list(PATHS),
                      'requires_confirmation': CONFIRM}
        else:
            require(args.confirm == CONFIRM, 'explicit operator confirmation missing')
            snapshot = {p: get(p) for p in PATHS}
            report = validate_snapshot(snapshot)
    except Exception:
        # Do not echo URLs other than pinned public host, raw server errors, or bodies.
        report = {'status': 'FAIL', 'reason': 'public API preflight rejected',
                  'operations_performed': 'GET-only if confirmed'}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
