"""PX5.1 opt-in live boundary verifier: offline, strictly no credentials or writes."""
import importlib.util
import io
from email.message import Message
from pathlib import Path
import unittest
from urllib.error import HTTPError, URLError

modpath = Path(__file__).with_name('scavium-faucet-deployment-preflight.py')
spec = importlib.util.spec_from_file_location('preflight6489', modpath)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class Response:
    def __init__(self, path, status=200, headers=None, body=b''):
        self.path, self.status, self.headers, self.body = path, status, headers or Message(), body
    def getcode(self):
        return self.status
    def read(self, length):
        return self.body[:length]
    def __enter__(self):
        return self
    def __exit__(self, *exc):
        pass


def headers():
    h = Message()
    for key, value in {
        'Content-Security-Policy': "default-src 'self'; frame-ancestors 'none'; object-src 'none'",
        'X-Content-Type-Options': 'nosniff', 'X-Frame-Options': 'DENY',
        'Referrer-Policy': 'no-referrer', 'Cross-Origin-Resource-Policy': 'same-origin'
    }.items():
        h.add_header(key, value)
    return h


class PX51Boundary(unittest.TestCase):
    def check(self, mutate=None):
        seen = []
        def opener(request, timeout):
            seen.append((request.get_method(), request.full_url, request.get_header('Authorization'), request.data))
            path = '/' + request.full_url.split('/', 3)[-1] if request.full_url.count('/') >= 3 else '/'
            if path == '/':
                res = Response(path, headers=headers())
            elif path == '/api/v1/config':
                res = Response(path, body=b'{"chain_id":1987374788}')
            elif path.startswith('/api/v1/admin/'):
                res = HTTPError(request.full_url, 401, 'unauthorized', Message(), io.BytesIO(b'sensitive backend error'))
            else:
                raise AssertionError(path)
            if mutate:
                res = mutate(path, res)
            if isinstance(res, HTTPError):
                raise res
            return res
        report = module.probe_public_boundary_6489('https://faucet.testnet.scavium.network', 1987374788, opener)
        self.assertEqual(len(seen), 4)
        self.assertTrue(all(method == 'GET' and token is None and data is None for method, _, token, data in seen))
        return report

    def test_pass_and_hsts_is_optional(self):
        self.assertEqual(self.check()['status'], 'PASS')

    def test_chain_mismatch_and_boolean_are_rejected(self):
        for body in (b'{"chain_id":31337}', b'{"chain_id":true}', b'{"chain_id":"1987374788"}'):
            with self.subTest(body=body):
                result = self.check(lambda path, res: Response(path, body=body) if path == '/api/v1/config' else res)
                self.assertEqual(result['status'], 'FAIL')

    def test_anonymous_200_or_redirect_is_rejected(self):
        for status in (200, 302, 403, 404):
            with self.subTest(status=status):
                result = self.check(lambda path, res: Response(path, status=status) if path == '/api/v1/admin/wallet' else res)
                self.assertEqual(result['status'], 'FAIL')

    def test_missing_csp_and_headers_rejected(self):
        for key in ('Content-Security-Policy', 'X-Frame-Options', 'Cross-Origin-Resource-Policy'):
            with self.subTest(key=key):
                def missing(path, res):
                    if path == '/':
                        hdr = headers()
                        del hdr[key]
                        return Response(path, headers=hdr)
                    return res
                self.assertEqual(self.check(missing)['status'], 'FAIL')

    def test_transport_failure_and_oversize_config_rejected(self):
        self.assertEqual(self.check(lambda path,res: Response(path, body=b'a'*65537) if path == '/api/v1/config' else res)['status'], 'FAIL')
        def unavailable(path, res):
            if path == '/api/v1/admin/runtime':
                raise URLError('secret/private/path')
            return res
        self.assertEqual(self.check(unavailable)['status'], 'FAIL')

    def test_rejects_http_credentials_and_path_before_request(self):
        for url in ('http://faucet.testnet.scavium.network', 'https://user:secret@faucet.testnet.scavium.network',
                    'https://faucet.testnet.scavium.network/admin', 'https://faucet.testnet.scavium.network?token=X', 'https://faucet.testnet.scavium.network:bad'):
            with self.subTest(url=url):
                def no_call(*args, **kwargs):
                    self.fail('network must not be used for unsafe base URL')
                self.assertEqual(module.probe_public_boundary_6489(url, 1987374788, no_call)['status'], 'FAIL')


if __name__ == '__main__':
    unittest.main()
