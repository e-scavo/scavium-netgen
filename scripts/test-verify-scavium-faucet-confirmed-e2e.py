#!/usr/bin/env python3
"""Pure-stdlib isolated regressions for the read-only existing-payment gate."""
import importlib.util
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import threading
import os
import sqlite3
import tempfile
import unittest
from unittest.mock import patch

ROOT = os.path.dirname(__file__)
spec = importlib.util.spec_from_file_location('e2e', os.path.join(ROOT, 'verify-scavium-faucet-confirmed-e2e.py'))
e2e = importlib.util.module_from_spec(spec)
spec.loader.exec_module(e2e)

CLAIM = 'claim_e982cdf56e6c1377e70b66174e33d115'
HASH = '0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497'
BLOCK_HASH = '0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f'
SENDER = '0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4'
RECIPIENT = '0xC59cb44013B6671fe4d11A4257053d944Caa5aBB'
AMOUNT = 10**18
BLOCK = 8980223
CHAIN = 1987374788
QUARANTINE_IDS = ('claim_quarantine_0', 'claim_quarantine_1')


def rpc_fixture(url, method, params):
    tx = {'hash': HASH, 'from': SENDER, 'to': RECIPIENT,
          'value': hex(AMOUNT), 'blockNumber': hex(BLOCK), 'blockHash': BLOCK_HASH}
    receipt = {'transactionHash': HASH, 'status': '0x1', 'from': SENDER,
               'to': RECIPIENT, 'blockNumber': hex(BLOCK), 'blockHash': BLOCK_HASH}
    block = {'hash': BLOCK_HASH, 'number': hex(BLOCK), 'transactions': [HASH]}
    return {'eth_chainId': hex(CHAIN), 'eth_getTransactionByHash': tx,
            'eth_getTransactionReceipt': receipt, 'eth_getBlockByNumber': block,
            'eth_blockNumber': hex(BLOCK + 25)}[method]


class ExistingPaymentAcceptance(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.db = os.path.join(self.temp.name, 'faucet.db')
        con = sqlite3.connect(self.db)
        con.executescript('''
            CREATE TABLE requests (id TEXT PRIMARY KEY, address TEXT, amount_wei TEXT, status TEXT);
            CREATE TABLE transactions (request_id TEXT, tx_hash TEXT, from_address TEXT,
                to_address TEXT, value_wei TEXT, status TEXT, block_number INTEGER);
            CREATE TABLE signed_transaction_attempts (claim_id TEXT, resolved_at TEXT);
            CREATE TABLE operator_sending_quarantine_6488_16 (claim_id TEXT, recipient TEXT,
                decision TEXT,chain_id INTEGER,evidence_sha256 TEXT,backup_sha256 TEXT);
        ''')
        con.execute('INSERT INTO requests VALUES(?,?,?,?)', (CLAIM, RECIPIENT, str(AMOUNT), 'confirmed'))
        con.execute('INSERT INTO transactions VALUES(?,?,?,?,?,?,?)', (CLAIM, HASH, SENDER, RECIPIENT,
                                                                      str(AMOUNT), 'confirmed', BLOCK))
        for i in range(2):
            qid = f'claim_quarantine_{i}'
            con.execute('INSERT INTO requests VALUES(?,?,?,?)', (qid, f'0x{i+1:040x}', '1', 'paused'))
            con.execute('INSERT INTO operator_sending_quarantine_6488_16 VALUES(?,?,?,?,?,?)',
                        (qid, f'0x{i+1:040x}', 'quarantine_unknown_broadcast_no_journal',
                         CHAIN, 'a'*64, 'b'*64))
        con.commit()
        con.close()
        args = ['--database', self.db, '--claim-id', CLAIM, '--expected-tx-hash', HASH,
                '--expected-recipient', RECIPIENT, '--expected-sender', SENDER,
                '--expected-block', str(BLOCK), '--expected-chain-id', str(CHAIN),
                '--expected-amount-wei', str(AMOUNT), '--expect-quarantines', '2',
                '--rpc-url', 'https://test.invalid/rpc']
        self.opts = e2e.parse_args(args)

    def mutate(self, statement, params=()):
        con = sqlite3.connect(self.db)
        con.execute(statement, params)
        con.commit()
        con.close()

    def test_json_rpc_http_transport_is_read_only(self):
        calls = []
        class Handler(BaseHTTPRequestHandler):
            def do_POST(self):
                content = self.rfile.read(int(self.headers['Content-Length']))
                packet = json.loads(content)
                calls.append(packet['method'])
                result = rpc_fixture(None, packet['method'], packet['params'])
                body = json.dumps({'jsonrpc': '2.0', 'id': packet['id'], 'result': result}).encode()
                self.send_response(200)
                self.send_header('Content-Type', 'application/json')
                self.send_header('Content-Length', str(len(body)))
                self.end_headers()
                self.wfile.write(body)
            def do_GET(self):
                self.send_error(405)
            def log_message(self, fmt, *args):
                pass
        server = ThreadingHTTPServer(('127.0.0.1', 0), Handler)
        worker = threading.Thread(target=server.serve_forever, daemon=True)
        worker.start()
        try:
            self.opts.rpc_url = f'http://127.0.0.1:{server.server_port}'
            report = e2e.run(self.opts)
            self.assertEqual(report['status'], 'PASS')
            self.assertEqual(calls, ['eth_chainId', 'eth_getTransactionByHash',
                'eth_getTransactionReceipt', 'eth_getBlockByNumber',
                'eth_getBlockByNumber', 'eth_blockNumber'])
        finally:
            server.shutdown()
            server.server_close()
            worker.join(timeout=3)

    def test_explicit_private_http_rpc_opt_in(self):
        argv = ['--database', self.db, '--claim-id', CLAIM, '--expected-tx-hash', HASH,
                '--expected-recipient', RECIPIENT, '--expected-sender', SENDER,
                '--expected-block', str(BLOCK), '--expected-chain-id', str(CHAIN),
                '--expected-amount-wei', str(AMOUNT), '--expect-quarantines', '2',
                '--rpc-url', 'http://private-rpc.invalid']
        with self.assertRaisesRegex(e2e.AcceptanceError, 'HTTPS required'):
            e2e.parse_args(argv)
        opts = e2e.parse_args(argv + ['--allow-http-rpc'])
        self.assertEqual(opts.rpc_url, 'http://private-rpc.invalid')
        with self.assertRaisesRegex(e2e.AcceptanceError, 'HTTPS required'):
            e2e.parse_args(argv + ['--allow-http-rpc', '--base-url', 'http://public.invalid'])

    def test_confirmed_existing_payment_read_only(self):
        with open(self.db, 'rb') as f:
            before = f.read()
        with patch.object(e2e, 'rpc', side_effect=rpc_fixture) as called:
            out = e2e.run(self.opts)
            self.assertEqual(out['status'], 'PASS')
            self.assertEqual(called.call_count, 6)
            self.assertTrue(all(c.args[1] in ('eth_chainId', 'eth_getTransactionByHash',
                    'eth_getTransactionReceipt', 'eth_getBlockByNumber', 'eth_blockNumber')
                    for c in called.call_args_list))
        with open(self.db, 'rb') as f:
            self.assertEqual(before, f.read())

    def test_unconfirmed_sqlite_fails_before_network(self):
        self.mutate('UPDATE requests SET status="sent" WHERE id=?', (CLAIM,))
        with patch.object(e2e, 'rpc', side_effect=AssertionError('unexpected network call')):
            with self.assertRaisesRegex(e2e.AcceptanceError, 'not confirmed'):
                e2e.run(self.opts)

    def test_duplicate_sqlite_tx_fails(self):
        self.mutate('INSERT INTO transactions VALUES(?,?,?,?,?,?,?)',
                    (CLAIM, '0x' + '1'*64, SENDER, RECIPIENT, str(AMOUNT), 'sent', 0))
        with self.assertRaisesRegex(e2e.AcceptanceError, 'exactly one transaction'):
            e2e.sqlite_checks(self.opts)

    def test_modified_sqlite_hash_fails(self):
        self.mutate('UPDATE transactions SET tx_hash=?', ('0x' + '2'*64,))
        with self.assertRaisesRegex(e2e.AcceptanceError, 'hash mismatch'):
            e2e.sqlite_checks(self.opts)

    def test_exact_operator_quarantines_persisted(self):
        expected = [f'{qid}:0x{i+1:040x}' for i, qid in enumerate(QUARANTINE_IDS)]
        opts = e2e.parse_args(["--database", self.db, '--claim-id', CLAIM, '--expected-tx-hash', HASH,
                '--expected-recipient', RECIPIENT, '--expected-sender', SENDER,
                '--expected-block', str(BLOCK), '--expected-chain-id', str(CHAIN),
                '--expected-amount-wei', str(AMOUNT), '--expect-quarantines', '2',
                '--rpc-url', 'https://test.invalid/rpc',
                *sum((['--expected-quarantine', item] for item in expected), [])])
        self.assertEqual(e2e.sqlite_checks(opts)['quarantines'], 2)
        self.mutate('UPDATE operator_sending_quarantine_6488_16 SET recipient=? WHERE claim_id=?',
                    ('0x' + '3'*40, QUARANTINE_IDS[0]))
        with self.assertRaisesRegex(e2e.AcceptanceError, 'recipient mismatch'):
            e2e.sqlite_checks(opts)

    def test_replaced_quarantine_claim_rejected_even_when_count_two(self):
        expected = [f'{qid}:0x{i+1:040x}' for i, qid in enumerate(QUARANTINE_IDS)]
        self.opts.expected_quarantine = {x.split(':')[0]:x.split(':')[1] for x in expected}
        self.mutate('UPDATE requests SET id=? WHERE id=?', ('claim_replacement', QUARANTINE_IDS[0]))
        self.mutate('UPDATE operator_sending_quarantine_6488_16 SET claim_id=? WHERE claim_id=?',
                    ('claim_replacement', QUARANTINE_IDS[0]))
        with self.assertRaisesRegex(e2e.AcceptanceError, 'original operator quarantines changed'):
            e2e.sqlite_checks(self.opts)

    def test_quarantine_wrong_decision_or_digest_fail(self):
        self.mutate('UPDATE operator_sending_quarantine_6488_16 SET decision=? WHERE claim_id=?',
                    ('release_and_resend', QUARANTINE_IDS[0]))
        with self.assertRaisesRegex(e2e.AcceptanceError, 'decision mismatch'):
            e2e.sqlite_checks(self.opts)
        self.mutate('UPDATE operator_sending_quarantine_6488_16 SET decision=?,evidence_sha256=? WHERE claim_id=?',
                    ('quarantine_unknown_broadcast_no_journal', 'invalid', QUARANTINE_IDS[0]))
        with self.assertRaisesRegex(e2e.AcceptanceError, 'evidence digest'):
            e2e.sqlite_checks(self.opts)

    def test_quarantine_reactivated_fails(self):
        self.mutate('UPDATE requests SET status="queued" WHERE id="claim_quarantine_0"')
        with self.assertRaisesRegex(e2e.AcceptanceError, 'quarantine status'):
            e2e.sqlite_checks(self.opts)

    def test_unresolved_signed_journal_fails(self):
        self.mutate('INSERT INTO signed_transaction_attempts VALUES(?,NULL)', (CLAIM,))
        with self.assertRaisesRegex(e2e.AcceptanceError, 'unresolved signed attempt'):
            e2e.sqlite_checks(self.opts)

    def test_public_api_claim_confirmed_checked(self):
        self.opts.base_url = 'https://test.invalid'
        def fake_json(url, payload=None):
            if url.endswith('/api/v1/config'):
                return {'chain_id': CHAIN}
            return {'id': CLAIM, 'status': 'confirmed', 'address': RECIPIENT,
                    'tx_hash': HASH, 'amount_wei': str(AMOUNT)}
        with patch.object(e2e, 'get_json', side_effect=fake_json):
            self.assertEqual(e2e.public_checks(self.opts)['public_api'], 'confirmed')
            def wrong_status(url, payload=None):
                response = fake_json(url, payload)
                if 'claim/' in url:
                    response['status'] = 'sent'
                return response
            with patch.object(e2e, 'get_json', side_effect=wrong_status):
                with self.assertRaisesRegex(e2e.AcceptanceError, 'not confirmed'):
                    e2e.public_checks(self.opts)

    def test_rpc_reorg_and_revert_fail(self):
        cases = [
            ('receipt reversed', 'eth_getTransactionReceipt', {'status': '0x0'}, 'not successful'),
            ('different block hash', 'eth_getBlockByNumber', {'hash': '0x' + '2'*64}, 'hash differs'),
            ('tx missing in block', 'eth_getBlockByNumber', {'transactions': []}, 'absent'),
            ('insufficient depth', 'eth_blockNumber', {}, 'insufficient confirmations'),
            ('wrong amount', 'eth_getTransactionByHash', {'value': '0x1'}, 'amount mismatch'),
            ('wrong chain', 'eth_chainId', {}, 'chain ID mismatch'),
        ]
        for title, method, update, message in cases:
            with self.subTest(title=title):
                def fake(url, m, p):
                    data = rpc_fixture(url, m, p)
                    if m == method:
                        if m == 'eth_chainId':
                            return hex(CHAIN + 1)
                        if m == 'eth_blockNumber':
                            return hex(BLOCK)
                        return dict(data, **update)
                    return data
                with patch.object(e2e, 'rpc', side_effect=fake):
                    with self.assertRaisesRegex(e2e.AcceptanceError, message):
                        e2e.run(self.opts)

    def test_secondary_rpc_full_canonical_agreement_read_only(self):
        self.opts.secondary_rpc_url = 'https://backup-rpc.invalid'
        with patch.object(e2e, 'rpc', side_effect=rpc_fixture) as called:
            out = e2e.run(self.opts)
        self.assertEqual(out['status'], 'PASS')
        self.assertNotEqual(out['secondary_rpc'], 'not_configured')
        self.assertEqual(called.call_count, 12)
        self.assertEqual([c.args[0] for c in called.call_args_list[:6]],
                         [self.opts.rpc_url] * 6)
        self.assertEqual([c.args[0] for c in called.call_args_list[6:]],
                         [self.opts.secondary_rpc_url] * 6)

    def test_secondary_rpc_mismatched_canonicality_fails_closed(self):
        self.opts.secondary_rpc_url = 'https://backup-rpc.invalid'
        for method, mismatch, pattern in (
                ('eth_chainId', hex(CHAIN + 1), 'chain ID mismatch'),
                ('eth_getBlockByNumber', {'hash': '0x'+'b'*64}, 'hash differs'),
                ('eth_blockNumber', hex(BLOCK), 'insufficient confirmations')):
            with self.subTest(method=method):
                def simulate(url, m, params):
                    value = rpc_fixture(url, m, params)
                    if url == self.opts.secondary_rpc_url and m == method:
                        if isinstance(mismatch, dict):
                            return dict(value, **mismatch)
                        return mismatch
                    return value
                with patch.object(e2e, 'rpc', side_effect=simulate):
                    with self.assertRaisesRegex(e2e.AcceptanceError, pattern):
                        e2e.run(self.opts)

    def test_secondary_rpc_duplicate_endpoint_is_refused(self):
        argv = ['--database', self.db, '--claim-id', CLAIM, '--expected-tx-hash', HASH,
                '--expected-recipient', RECIPIENT, '--expected-sender', SENDER,
                '--expected-block', str(BLOCK), '--expected-chain-id', str(CHAIN),
                '--expected-amount-wei', str(AMOUNT), '--expect-quarantines', '2',
                '--rpc-url', 'https://rpc.invalid/rpc']
        with self.assertRaisesRegex(e2e.AcceptanceError, 'identical'):
            e2e.parse_args(argv + ['--secondary-rpc-url', 'https://rpc.invalid/rpc'])
        with self.assertRaisesRegex(e2e.AcceptanceError, 'HTTPS required'):
            e2e.parse_args(argv + ['--secondary-rpc-url', 'http://other.invalid'])
        o = e2e.parse_args(argv + ['--secondary-rpc-url', 'https://other.invalid'])
        self.assertEqual(o.secondary_rpc_url, 'https://other.invalid')

    def test_parse_rejects_non_https_and_wrong_claim(self):
        self.opts.rpc_url = 'http://remote.invalid'
        with self.assertRaisesRegex(e2e.AcceptanceError, 'HTTPS required'):
            e2e.parse_args(['--database', self.db, '--claim-id', CLAIM,
               '--expected-tx-hash', HASH, '--expected-recipient', RECIPIENT,
               '--expected-sender', SENDER, '--expected-block', str(BLOCK),
               '--expected-chain-id', str(CHAIN), '--expected-amount-wei', str(AMOUNT),
               '--expect-quarantines', '2', '--rpc-url', 'http://remote.invalid'])


if __name__ == '__main__':
    unittest.main()
