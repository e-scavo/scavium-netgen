#!/usr/bin/env python3
"""Read-only PX5.2 release gate for an already paid claim over public HTTPS.

No new claims, tokens, signatures, credentials or RPC requests are issued. The
operator must supply an independent expected identity; nothing is inferred from
an untrusted public response. This is not on-chain finality certification.
"""
import argparse
import json
import re
import sys
import urllib.error
import urllib.parse
import urllib.request

HEX32 = re.compile(r'0x[0-9a-fA-F]{64}\Z')
ADDRESS = re.compile(r'0x[0-9a-fA-F]{40}\Z')
CLAIM = re.compile(r'claim_[0-9a-f]{32}\Z')


class GateError(Exception):
    pass


def require(condition, reason):
    if not condition:
        raise GateError(reason)


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise GateError('HTTP redirect prohibited')


OPENER = urllib.request.build_opener(NoRedirect())


def read_json(url):
    request = urllib.request.Request(url, headers={'Accept': 'application/json'}, method='GET')
    try:
        with OPENER.open(request, timeout=15) as response:
            require(response.status == 200, 'public API not HTTP 200')
            raw = response.read(1024 * 1024 + 1)
    except (OSError, urllib.error.URLError, ValueError) as exc:
        raise GateError('public HTTPS request failed') from exc
    require(len(raw) <= 1024 * 1024, 'public response exceeds size limit')
    try:
        return json.loads(raw)
    except (ValueError, UnicodeDecodeError) as exc:
        raise GateError('malformed public JSON') from exc


def accept(base_url, claim_id, recipient, tx_hash, amount_wei, chain_id, max_pages=20):
    parsed = urllib.parse.urlsplit(base_url)
    require(parsed.scheme == 'https' and bool(parsed.hostname) and parsed.username is None and
            parsed.password is None and not parsed.path.rstrip('/') and not parsed.query and
            not parsed.fragment, 'public base URL must be a bare HTTPS origin')
    require(bool(CLAIM.fullmatch(claim_id)), 'claim ID malformed')
    require(bool(ADDRESS.fullmatch(recipient)), 'recipient malformed')
    require(bool(HEX32.fullmatch(tx_hash)), 'transaction hash malformed')
    require(isinstance(amount_wei, str) and amount_wei.isascii() and amount_wei.isdecimal() and
            len(amount_wei) <= 78 and int(amount_wei) > 0 and not amount_wei.startswith('0'),
            'expected amount malformed')
    require(type(chain_id) is int and chain_id > 0, 'expected chain ID malformed')
    require(type(max_pages) is int and 1 <= max_pages <= 20, 'page limit invalid')
    origin = parsed.geturl().rstrip('/')
    config = read_json(origin + '/api/v1/config')
    require(isinstance(config, dict) and type(config.get('chain_id')) is int and
            config['chain_id'] == chain_id, 'public chain ID differs')

    def compare_claim(value, where):
        require(isinstance(value, dict) and value.get('id') == claim_id,
                where + ': claim ID mismatch')
        require(value.get('status') == 'confirmed', where + ': claim not confirmed')
        require(isinstance(value.get('address'), str) and
                value['address'].lower() == recipient.lower(), where + ': recipient mismatch')
        require(isinstance(value.get('tx_hash'), str) and
                value['tx_hash'].lower() == tx_hash.lower(), where + ': tx hash mismatch')
        require(value.get('amount_wei') == amount_wei, where + ': payment amount mismatch')

    compare_claim(read_json(origin + '/api/v1/claim/' + claim_id), 'claim detail')
    address_part = urllib.parse.quote(recipient, safe='')
    for index in range(max_pages):
        offset = index * 50
        page = read_json(origin + '/api/v1/address/' + address_part +
                         '/history?limit=50&offset=' + str(offset))
        require(isinstance(page, dict) and isinstance(page.get('address'), str) and
                page['address'].lower() == recipient.lower(), 'history address mismatch')
        claims, pagination = page.get('claims'), page.get('pagination')
        require(isinstance(claims, list) and isinstance(pagination, dict) and
                len(claims) <= 50 and type(pagination.get('limit')) is int and
                pagination['limit'] == 50 and type(pagination.get('offset')) is int and
                pagination['offset'] == offset and type(pagination.get('count')) is int and
                pagination['count'] == len(claims) and type(pagination.get('has_more')) is bool,
                'history pagination malformed')
        for entry in claims:
            require(isinstance(entry, dict), 'history entry malformed')
            if entry.get('id') == claim_id:
                compare_claim(entry, 'address history')
                return {'status': 'PASS', 'scope': 'public HTTPS claim and history read-only',
                        'claim_id': claim_id, 'history_offset': offset,
                        'limitations': ['no SQLite/RPC validation', 'no browser interaction',
                                        'no new payment or finality evidence']}
        if not pagination['has_more']:
            break
        require(len(claims) == 50, 'history has_more with short page')
    raise GateError('expected confirmed payment not found within bounded history')


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--base-url', required=True)
    parser.add_argument('--claim-id', required=True)
    parser.add_argument('--expected-recipient', required=True)
    parser.add_argument('--expected-tx-hash', required=True)
    parser.add_argument('--expected-amount-wei', required=True)
    parser.add_argument('--expected-chain-id', type=int, required=True)
    args = parser.parse_args(argv)
    try:
        result = accept(args.base_url, args.claim_id, args.expected_recipient,
                        args.expected_tx_hash, args.expected_amount_wei,
                        args.expected_chain_id)
    except (GateError, ValueError) as exc:
        # Avoid echoing HTTPS URL/query contents or raw API bodies in reports.
        print(json.dumps({'status': 'FAIL', 'reason': str(exc)}, sort_keys=True), file=sys.stderr)
        return 1
    print(json.dumps(result, sort_keys=True))
    return 0


if __name__ == '__main__':
    sys.exit(main())
