#!/usr/bin/env python3
"""Read-only PX5.2/PX5.4 acceptance for an EXISTING confirmed native payment.

Does not sign, submit, requeue, migrate or update SQLite. An optional SECOND
RPC compares canonical identity and depth; two RPC endpoints are not themselves
a proof of validator finality or independence. Intended for repeatable staging QA.
"""
import argparse
import json
import os
import re
import sqlite3
import sys
import urllib.error
import urllib.parse
import urllib.request

HEX_HASH = re.compile(r"0x[0-9a-fA-F]{64}\Z")
HEX_ADDRESS = re.compile(r"0x[0-9a-fA-F]{40}\Z")
CLAIM_ID = re.compile(r"claim_[a-zA-Z0-9_-]{1,100}\Z")


class AcceptanceError(Exception):
    pass


def require(ok, message):
    if not ok:
        raise AcceptanceError(message)


def hex_number(s, field):
    require(isinstance(s, str) and s.startswith('0x'), field + ': missing hex quantity')
    try:
        n = int(s[2:], 16)
    except ValueError:
        raise AcceptanceError(field + ': invalid hex quantity') from None
    require(n >= 0, field + ': negative value')
    return n


def same_address(a, b):
    return isinstance(a, str) and a.lower() == b.lower()


def same_hash(a, b):
    return isinstance(a, str) and a.lower() == b.lower()


def sqlite_checks(opts):
    require(os.path.isfile(opts.database), 'database file missing')
    # sqlite mode=ro rejects DB writes; query_only is defense in depth.
    url = 'file:' + urllib.parse.quote(os.path.abspath(opts.database), safe='/') + '?mode=ro'
    connection = sqlite3.connect(url, uri=True, timeout=5)
    connection.row_factory = sqlite3.Row
    try:
        connection.execute('PRAGMA query_only=ON')
        connection.execute('BEGIN')
        row = connection.execute('SELECT id,address,amount_wei,status FROM requests WHERE id=?', (opts.claim_id,)).fetchone()
        require(row is not None, 'claim missing in SQLite')
        require(row['status'] == 'confirmed', 'SQLite claim not confirmed')
        require(same_address(row['address'], opts.expected_recipient), 'SQLite recipient mismatch')
        require(row['amount_wei'] == str(opts.expected_amount_wei), 'SQLite claim amount mismatch')
        rows = connection.execute('SELECT tx_hash,from_address,to_address,value_wei,status,block_number FROM transactions WHERE request_id=?', (opts.claim_id,)).fetchall()
        require(len(rows) == 1, 'SQLite requires exactly one transaction for claim')
        tx = rows[0]
        require(tx['status'] == 'confirmed', 'SQLite transaction not confirmed')
        require(same_hash(tx['tx_hash'], opts.expected_tx_hash), 'SQLite transaction hash mismatch')
        require(same_address(tx['from_address'], opts.expected_sender), 'SQLite sender mismatch')
        require(same_address(tx['to_address'], opts.expected_recipient), 'SQLite transaction recipient mismatch')
        require(tx['value_wei'] == str(opts.expected_amount_wei), 'SQLite transaction amount mismatch')
        require(tx['block_number'] == opts.expected_block, 'SQLite block mismatch')
        unresolved = connection.execute('SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL', (opts.claim_id,)).fetchone()[0]
        require(unresolved == 0, 'unresolved signed attempt remains for confirmed claim')
        qrows = connection.execute('''SELECT q.claim_id,q.recipient,q.decision,q.chain_id,
                                              q.evidence_sha256,q.backup_sha256,
                                              r.status,r.address
                                       FROM operator_sending_quarantine_6488_16 q
                                       JOIN requests r ON r.id=q.claim_id''').fetchall()
        require(len(qrows) == opts.expect_quarantines, 'quarantine count differs from operator baseline')
        actual_quarantines = {}
        for q in qrows:
            require(q['claim_id'] != opts.claim_id and q['status'] == 'paused', 'quarantine status/identity mismatch')
            require(CLAIM_ID.fullmatch(q['claim_id']) is not None, 'invalid quarantine claim ID')
            require(HEX_ADDRESS.fullmatch(q['recipient']) is not None and
                    same_address(q['recipient'], q['address']), 'quarantine recipient mismatch')
            require(q['decision'] == 'quarantine_unknown_broadcast_no_journal', 'quarantine decision mismatch')
            require(q['chain_id'] == opts.expected_chain_id, 'quarantine chain mismatch')
            require(all(isinstance(q[name], str) and re.fullmatch('[0-9a-f]{64}', q[name])
                        for name in ('evidence_sha256', 'backup_sha256')), 'quarantine evidence digest missing')
            require(not same_address(q['recipient'], opts.expected_recipient), 'confirmed recipient is quarantined')
            require(q['claim_id'] not in actual_quarantines, 'duplicate quarantine claim ID')
            actual_quarantines[q['claim_id']] = q['recipient'].lower()
        if opts.expected_quarantine:
            require(actual_quarantines == opts.expected_quarantine,
                    'original operator quarantines changed or were replaced')
        # A concurrent write cannot contaminate the read snapshot used above.
        connection.rollback()
    finally:
        connection.close()
    return {'claim_status': 'confirmed', 'transaction_status': 'confirmed',
            'block_number': opts.expected_block, 'quarantines': len(qrows), 'unresolved_signed': 0}


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise AcceptanceError('HTTP redirect refused')


HTTP = urllib.request.build_opener(NoRedirect())


def get_json(url, payload=None):
    headers = {'Accept': 'application/json'}
    if payload is not None:
        headers['Content-Type'] = 'application/json'
        payload = json.dumps(payload).encode('utf-8')
    try:
        with HTTP.open(urllib.request.Request(url, data=payload, headers=headers,
                                              method='POST' if payload is not None else 'GET'), timeout=12) as res:
            require(res.status == 200, 'unexpected HTTP response')
            raw = res.read(1024 * 1024 + 1)
    except (urllib.error.URLError, OSError, ValueError) as err:
        # Never echo URLs: an RPC endpoint may carry private credentials.
        raise AcceptanceError('HTTP/RPC endpoint unavailable or refused') from err
    require(len(raw) <= 1024 * 1024, 'HTTP response too large')
    try:
        return json.loads(raw)
    except (ValueError, UnicodeDecodeError):
        raise AcceptanceError('HTTP response is not JSON') from None


def rpc(url, method, params):
    response = get_json(url, {'jsonrpc': '2.0', 'id': 1, 'method': method, 'params': params})
    require(isinstance(response, dict) and response.get('jsonrpc') == '2.0' and response.get('id') == 1,
            method + ': malformed RPC envelope')
    require('error' not in response and response.get('result') is not None, method + ': missing/failed RPC result')
    return response['result']


def rpc_checks(opts, url=None):
    url = url or opts.rpc_url
    require(hex_number(rpc(url, 'eth_chainId', []), 'chain ID') == opts.expected_chain_id, 'RPC chain ID mismatch')
    tx = rpc(url, 'eth_getTransactionByHash', [opts.expected_tx_hash])
    receipt = rpc(url, 'eth_getTransactionReceipt', [opts.expected_tx_hash])
    require(isinstance(tx, dict) and isinstance(receipt, dict), 'missing transaction or receipt')
    require(same_hash(tx.get('hash'), opts.expected_tx_hash), 'RPC transaction hash mismatch')
    require(same_hash(receipt.get('transactionHash'), opts.expected_tx_hash), 'RPC receipt hash mismatch')
    require(same_address(tx.get('from'), opts.expected_sender), 'RPC sender mismatch')
    require(same_address(receipt.get('from'), opts.expected_sender), 'RPC receipt sender mismatch')
    require(same_address(tx.get('to'), opts.expected_recipient), 'RPC recipient mismatch')
    require(same_address(receipt.get('to'), opts.expected_recipient), 'RPC receipt recipient mismatch')
    require(hex_number(tx.get('value'), 'transfer amount') == opts.expected_amount_wei, 'RPC transfer amount mismatch')
    require(hex_number(receipt.get('status'), 'receipt status') == 1, 'receipt is not successful')
    block_hash = receipt.get('blockHash')
    require(isinstance(block_hash, str) and HEX_HASH.fullmatch(block_hash), 'invalid receipt block hash')
    require(hex_number(tx.get('blockNumber'), 'tx height') == opts.expected_block, 'tx block height mismatch')
    require(hex_number(receipt.get('blockNumber'), 'receipt height') == opts.expected_block, 'receipt block height mismatch')
    require(same_hash(tx.get('blockHash'), block_hash), 'tx/receipt block hash mismatch')
    height = hex(opts.expected_block)
    for _ in range(2):
        block = rpc(url, 'eth_getBlockByNumber', [height, False])
        require(isinstance(block, dict), 'missing canonical block')
        require(hex_number(block.get('number'), 'canonical block height') == opts.expected_block, 'canonical block height mismatch')
        require(same_hash(block.get('hash'), block_hash), 'canonical block hash differs from receipt')
        require(any(same_hash(h, opts.expected_tx_hash) for h in block.get('transactions', [])),
                'transaction absent from canonical block')
    head = hex_number(rpc(url, 'eth_blockNumber', []), 'chain head')
    require(head >= opts.expected_block, 'chain head below confirmed block')
    confirmations = head - opts.expected_block + 1
    require(confirmations >= opts.min_confirmations, 'insufficient confirmations')
    return {'receipt_status': 1, 'block_hash': block_hash, 'head': head,
            'confirmations': confirmations, 'rpc_consistency': 'two-canonical-block-reads'}



def canonical_anchor(opts, url, height):
    """Fetch only published canonical block identity; never a guessed header hash."""
    block = rpc(url, 'eth_getBlockByNumber', [hex(height), False])
    require(isinstance(block, dict), 'cross-RPC canonical anchor block missing')
    require(hex_number(block.get('number'), 'cross-RPC anchor height') == height,
            'cross-RPC canonical anchor height mismatch')
    block_hash = block.get('hash')
    require(isinstance(block_hash, str) and HEX_HASH.fullmatch(block_hash),
            'cross-RPC canonical anchor hash malformed')
    require(block_hash.lower() != '0x' + '0' * 64, 'cross-RPC canonical anchor hash is zero')
    return block_hash.lower()


def compare_rpc_anchors(opts):
    """Compare genesis and a mature historical block on both RPCs.

    This is consistency evidence, NOT proof the endpoints are independent,
    validator-finality evidence or a safe authorization to broadcast.
    """
    require(bool(opts.secondary_rpc_url), 'secondary RPC is required for anchors')
    mature_height = max(0, opts.expected_block - opts.min_confirmations)
    heights = (0,) if mature_height == 0 else (0, mature_height)
    matched = {}
    for height in heights:
        primary = canonical_anchor(opts, opts.rpc_url, height)
        secondary = canonical_anchor(opts, opts.secondary_rpc_url, height)
        require(primary == secondary, 'cross-RPC canonical anchor hash mismatch')
        matched[str(height)] = primary
    return {'genesis_hash': matched['0'], 'anchor_height': mature_height,
            'anchor_hash': matched[str(mature_height)],
            'comparison': 'two-endpoint-genesis-and-historical-anchor'}


def public_checks(opts):
    if not opts.base_url:
        return {'public_api': 'not_requested'}
    origin = opts.base_url.rstrip('/')
    cfg = get_json(origin + '/api/v1/config')
    require(isinstance(cfg, dict) and cfg.get('chain_id') == opts.expected_chain_id,
            'public API chain ID mismatch')
    claim = get_json(origin + '/api/v1/claim/' + opts.claim_id)
    require(isinstance(claim, dict) and claim.get('id') == opts.claim_id, 'public claim ID mismatch')
    require(claim.get('status') == 'confirmed', 'public claim status not confirmed')
    require(same_address(claim.get('address'), opts.expected_recipient), 'public recipient mismatch')
    require(same_hash(claim.get('tx_hash'), opts.expected_tx_hash), 'public tx hash mismatch')
    require(claim.get('amount_wei') == str(opts.expected_amount_wei), 'public amount mismatch')
    return {'public_api': 'confirmed'}


def public_history_checks(opts):
    """Verify historical payment visibility on public address history pages.

    This is an opt-in acceptance of the browser-facing API, not a way to
    submit payments or infer on-chain finality. Search is bounded to 20 pages.
    """
    origin = opts.base_url.rstrip('/')
    page_size = 50
    for page_index in range(20):
        offset = page_index * page_size
        url = (origin + '/api/v1/address/' + opts.expected_recipient +
               '/history?limit=' + str(page_size) + '&offset=' + str(offset))
        data = get_json(url)
        require(isinstance(data, dict) and same_address(data.get('address'), opts.expected_recipient),
                'public address history recipient mismatch')
        claims = data.get('claims')
        pagination = data.get('pagination')
        require(isinstance(claims, list) and isinstance(pagination, dict),
                'public address history malformed')
        require(pagination.get('limit') == page_size and pagination.get('offset') == offset and
                pagination.get('count') == len(claims) and
                isinstance(pagination.get('has_more'), bool) and len(claims) <= page_size,
                'public address history pagination invalid')
        for claim in claims:
            require(isinstance(claim, dict), 'public history claim malformed')
            if claim.get('id') != opts.claim_id:
                continue
            require(claim.get('status') == 'confirmed', 'public history payment not confirmed')
            require(same_address(claim.get('address'), opts.expected_recipient),
                    'public history claim address mismatch')
            require(claim.get('amount_wei') == str(opts.expected_amount_wei),
                    'public history amount mismatch')
            require(same_hash(claim.get('tx_hash'), opts.expected_tx_hash),
                    'public history tx hash mismatch')
            return {'public_history': 'confirmed', 'history_page_offset': offset}
        if not pagination['has_more']:
            break
        require(len(claims) == page_size, 'public history has_more with short page')
    raise AcceptanceError('confirmed claim not found in bounded public address history')


def public_eligibility_parity_6490(opts):
    """Two public, read-only wallet address endpoints must agree.

    Compare stable eligibility facts but not timestamps / remaining seconds:
    a cooldown may tick over during two legitimate HTTPS reads.
    No historical payment implies an address is permanently ineligible.
    """
    origin = opts.base_url.rstrip('/')
    paths = ('/api/v1/address/' + opts.expected_recipient + '/status',
             '/api/v1/faucet/address/' + opts.expected_recipient + '/eligibility')
    statuses = [get_json(origin + path) for path in paths]
    for status in statuses:
        require(isinstance(status, dict) and same_address(status.get('address'), opts.expected_recipient),
                'public eligibility address mismatch')
        require(type(status.get('eligible')) is bool and
                isinstance(status.get('reason'), str) and bool(status['reason']) and
                isinstance(status.get('default_token_id'), str) and bool(status['default_token_id']),
                'public eligibility status malformed')
        for number in ('cooldown_seconds', 'cooldown_remaining_seconds',
                       'rate_limit_ip_per_hour', 'rate_limit_addr_per_day'):
            require(type(status.get(number)) is int and status[number] >= 0,
                    'public eligibility numeric field invalid')
        tokens = status.get('tokens', [])
        require(isinstance(tokens, list) and len(tokens) <= 100,
                'public eligibility token catalog malformed')
        ids = set()
        for token in tokens:
            require(isinstance(token, dict) and isinstance(token.get('token_id'), str) and
                    bool(token['token_id']) and type(token.get('eligible')) is bool and
                    isinstance(token.get('reason'), str) and isinstance(token.get('amount_wei'), str) and
                    token['amount_wei'].isdecimal() and token['token_id'] not in ids,
                    'public eligibility token entry malformed')
            ids.add(token['token_id'])
    first, second = statuses
    for field in ('eligible', 'reason', 'default_token_id', 'cooldown_seconds',
                  'rate_limit_ip_per_hour', 'rate_limit_addr_per_day'):
        require(first[field] == second[field], 'public wallet eligibility endpoint mismatch')
    require([(t['token_id'], t['eligible'], t['reason'], t['amount_wei']) for t in first.get('tokens', [])] ==
            [(t['token_id'], t['eligible'], t['reason'], t['amount_wei']) for t in second.get('tokens', [])],
            'public wallet token eligibility mismatch')
    return {'public_eligibility': 'matched',
            'scope': 'two read-only public address endpoints; no new claim or future eligibility certification'}


def parse_args(args):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--database', required=True)
    ap.add_argument('--claim-id', required=True)
    ap.add_argument('--expected-tx-hash', required=True)
    ap.add_argument('--expected-recipient', required=True)
    ap.add_argument('--expected-sender', required=True)
    ap.add_argument('--expected-block', type=int, required=True)
    ap.add_argument('--expected-chain-id', type=int, required=True)
    ap.add_argument('--expected-amount-wei', type=int, required=True)
    ap.add_argument('--expect-quarantines', type=int, required=True)
    ap.add_argument('--expected-quarantine', action='append', default=[], metavar='CLAIM_ID:ADDRESS',
                    help='repeat to bind the exact pre-existing operator quarantine recipients')
    ap.add_argument('--min-confirmations', type=int, default=12)
    ap.add_argument('--base-url', default='')
    ap.add_argument('--require-public-history', action='store_true',
                    help='require confirmed transaction hash in public address history pages')
    ap.add_argument('--require-public-eligibility-parity', action='store_true',
                    help='require both public wallet address status/eligibility GET routes to agree')
    ap.add_argument('--require-public-api', action='store_true',
                    help='fail closed if no public HTTPS claim API was supplied')
    ap.add_argument('--require-secondary-rpc', action='store_true',
                    help='fail closed unless a second, distinct RPC endpoint is supplied')
    ap.add_argument('--rpc-url', default='', help='prefer FAUCET_ACCEPTANCE_RPC_URL env to avoid shell history/ps')
    ap.add_argument('--secondary-rpc-url', default='',
                    help='prefer FAUCET_ACCEPTANCE_SECONDARY_RPC_URL env to avoid shell history/ps')
    ap.add_argument('--allow-loopback-http', action='store_true', help='only for tests')
    ap.add_argument('--allow-http-rpc', action='store_true', help='explicitly permit trusted private HTTP RPC (not public API)')
    o = ap.parse_args(args)
    require(CLAIM_ID.fullmatch(o.claim_id), 'invalid claim ID')
    require(HEX_HASH.fullmatch(o.expected_tx_hash), 'invalid expected transaction hash')
    require(HEX_ADDRESS.fullmatch(o.expected_recipient) and HEX_ADDRESS.fullmatch(o.expected_sender),
            'invalid expected EVM address')
    require(o.expected_recipient.lower() != o.expected_sender.lower(), 'recipient and sender equal')
    require(o.expected_block > 0 and o.expected_chain_id > 0 and o.expected_amount_wei > 0 and
            o.expect_quarantines >= 0 and o.min_confirmations > 0, 'invalid acceptance bounds')
    o.rpc_url = o.rpc_url or os.environ.get('FAUCET_ACCEPTANCE_RPC_URL', '')
    o.secondary_rpc_url = o.secondary_rpc_url or os.environ.get('FAUCET_ACCEPTANCE_SECONDARY_RPC_URL', '')
    exact_quarantines = {}
    for value in o.expected_quarantine:
        claim_id, separator, address = value.partition(':')
        require(separator and CLAIM_ID.fullmatch(claim_id) is not None and
                HEX_ADDRESS.fullmatch(address) is not None,
                'invalid --expected-quarantine (requires CLAIM_ID:ADDRESS)')
        require(claim_id not in exact_quarantines and claim_id != o.claim_id,
                'duplicate/confirmed quarantine claim ID')
        exact_quarantines[claim_id] = address.lower()
    require(not exact_quarantines or len(exact_quarantines) == o.expect_quarantines,
            'expected quarantine identities must match the quarantine count')
    o.expected_quarantine = exact_quarantines
    require(bool(o.rpc_url), 'FAUCET_ACCEPTANCE_RPC_URL is required')
    require(not o.require_public_api or bool(o.base_url),
            '--require-public-api requires --base-url')
    require(not o.require_public_history or bool(o.base_url),
            '--require-public-history requires --base-url')
    require(not o.require_public_eligibility_parity or bool(o.base_url),
            '--require-public-eligibility-parity requires --base-url')
    require(not o.require_secondary_rpc or bool(o.secondary_rpc_url),
            '--require-secondary-rpc requires FAUCET_ACCEPTANCE_SECONDARY_RPC_URL')
    for url, label in [(o.rpc_url, 'RPC'), (o.secondary_rpc_url, 'RPC'), (o.base_url, 'public')]:
        if not url:
            continue
        parsed = urllib.parse.urlsplit(url)
        require(parsed.scheme == 'https' or (label == 'RPC' and o.allow_http_rpc and parsed.scheme == 'http') or
                (o.allow_loopback_http and parsed.scheme == 'http' and
                parsed.hostname in ('localhost', '127.0.0.1', '::1')),
                label + ': HTTPS required (except explicit loopback test)')
        require(bool(parsed.netloc) and parsed.username is None and parsed.password is None and
                parsed.fragment == '' and (label != 'public' or (parsed.path in ('', '/') and not parsed.query)),
                label + ': invalid URL')
    if o.secondary_rpc_url:
        primary = urllib.parse.urlsplit(o.rpc_url)
        secondary = urllib.parse.urlsplit(o.secondary_rpc_url)
        require((primary.scheme, primary.netloc.lower(), primary.path.rstrip('/'), primary.query) !=
                (secondary.scheme, secondary.netloc.lower(), secondary.path.rstrip('/'), secondary.query),
                'secondary RPC is identical to primary endpoint')
    return o


def run(opts):
    # No operation can modify the DB. Endpoints are limited to eth_get*/eth_blockNumber/eth_chainId.
    sqlite_report = sqlite_checks(opts)
    rpc_report = rpc_checks(opts)
    secondary_report = None
    anchor_report = 'not_requested'
    if opts.secondary_rpc_url:
        secondary_report = rpc_checks(opts, opts.secondary_rpc_url)
        require(same_hash(secondary_report['block_hash'], rpc_report['block_hash']),
                'secondary RPC canonical payment block hash mismatch')
        anchor_report = compare_rpc_anchors(opts)
    public_report = public_checks(opts)
    if opts.require_public_history:
        public_report.update(public_history_checks(opts))
    if opts.require_public_eligibility_parity:
        public_report.update(public_eligibility_parity_6490(opts))
    return {'status': 'PASS', 'scope': 'existing-native-payment-read-only',
            'claim_id': opts.claim_id, 'tx_hash': opts.expected_tx_hash,
            'sqlite': sqlite_report, 'rpc': rpc_report,
            'secondary_rpc': secondary_report or 'not_configured', 'cross_rpc_anchors': anchor_report,
            'public': public_report,
            'limitations': ['RPC provider agreement is not validator finality or guaranteed independence',
                            'no replay/restart/failover/reorg behavior exercised',
                            'no new claim or transfer was submitted']}


def main(argv=None):
    try:
        opts = parse_args(argv)
        print(json.dumps(run(opts), indent=2, sort_keys=True))
        return 0
    except (AcceptanceError, sqlite3.Error) as err:
        print(json.dumps({'status': 'FAIL', 'reason': str(err)}, sort_keys=True), file=sys.stderr)
        return 1


if __name__ == '__main__':
    sys.exit(main())
