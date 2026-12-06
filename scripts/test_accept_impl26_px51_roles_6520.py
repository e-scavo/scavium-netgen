"""Synthetic, fully offline probes; no deployed service or secrets involved."""
import contextlib
import importlib.util
import io
from pathlib import Path
import unittest
from unittest import mock

p = Path(__file__).with_name('accept-impl26-px51-roles-readonly-6520.py')
spec = importlib.util.spec_from_file_location('px51_roles6520', p)
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)


class RoleVerifier6520(unittest.TestCase):
    ENV = {key: 'internal-{}-secret-6520'.format(role) for key, role in mod.ENV_TO_ROLE}

    def get(self, token):
        if token is None or token not in self.ENV.values():
            return 401, None
        return 200, next(role for key, role in mod.ENV_TO_ROLE if self.ENV[key] == token)

    def test_all_three_authenticated(self):
        result = mod.verify(self.ENV, self.get)
        self.assertEqual(result['status'], 'PASS')
        self.assertEqual(result['separation_of_roles'], 'IDENTITY_VERIFIED_READ_ONLY')
        self.assertTrue(all(v == 'AUTHENTICATED' for v in result['roles'].values()))
        self.assertNotIn('secret', str(result))

    def test_optional_roles_missing_are_explicitly_partial(self):
        env = {mod.ENV_TO_ROLE[0][0]: self.ENV[mod.ENV_TO_ROLE[0][0]]}
        result = mod.verify(env, self.get)
        self.assertEqual(result['status'], 'PARTIAL')
        self.assertEqual(result['roles']['admin'], 'AUTHENTICATED')
        self.assertEqual(result['roles']['operator'], 'NOT_CONFIGURED')
        self.assertEqual(result['roles']['viewer'], 'NOT_CONFIGURED')

    def test_whitespace_normalized_like_go_config(self):
        import builtins
        with mock.patch.object(builtins, 'open', return_value=io.BytesIO(
            b'SCAVIUM_FAUCET_ADMIN_TOKEN=  admin-secret  \x00'
            b'SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN=\tviewer-secret  \x00')):
            env = mod.process_env(123)
        self.assertEqual(env[mod.ENV_TO_ROLE[0][0]], 'admin-secret')
        self.assertEqual(env[mod.ENV_TO_ROLE[2][0]], 'viewer-secret')

    def test_missing_admin_is_failure(self):
        self.assertEqual(mod.verify({}, self.get)['status'], 'FAIL')

    def test_role_swap_is_failure(self):
        env = dict(self.ENV)
        env[mod.ENV_TO_ROLE[1][0]], env[mod.ENV_TO_ROLE[2][0]] = env[mod.ENV_TO_ROLE[2][0]], env[mod.ENV_TO_ROLE[1][0]]
        self.assertEqual(mod.verify(env, self.get)['status'], 'FAIL')

    def test_anonymous_or_invalid_accepted_is_failure(self):
        for bad in (None, 'random'):
            def unsafe(token):
                return (200, 'admin') if (token is None if bad is None else token not in self.ENV.values()) else self.get(token)
            with self.subTest(which=bad):
                self.assertEqual(mod.verify(self.ENV, unsafe)['status'], 'FAIL')

    def test_endpoint_unavailable_is_failure(self):
        self.assertEqual(mod.verify(self.ENV, lambda token: (404, None))['status'], 'FAIL')

    def test_env_read_is_limited_and_reports_no_secrets(self):
        with mock.patch('builtins.open', side_effect=OSError('secret-6520')):
            with self.assertRaisesRegex(mod.ProbeFailure, 'cannot read') as err:
                mod.process_env(123)
        self.assertNotIn('secret-6520', str(err.exception))

    def test_main_prints_no_credentials_and_exit_code_partial(self):
        with mock.patch.object(mod, 'current_service_pid', return_value=123), \
             mock.patch.object(mod, 'process_env', return_value={mod.ENV_TO_ROLE[0][0]: self.ENV[mod.ENV_TO_ROLE[0][0]]}), \
             mock.patch.object(mod, 'loopback_get', side_effect=lambda port, token: self.get(token)):
            out = io.StringIO()
            with contextlib.redirect_stdout(out):
                code = mod.main([])
            self.assertEqual(code, 2)
            self.assertNotIn('secret', out.getvalue())
            self.assertIn('PARTIAL', out.getvalue())

    def test_no_remote_or_nonloopback_url(self):
        import urllib.request
        with mock.patch.object(mod.OPENER, 'open') as op:
            op.return_value.__enter__.return_value.status = 200
            op.return_value.__enter__.return_value.read.return_value = b'{"role":"viewer"}'
            self.assertEqual(mod.loopback_get(18080, 'fake')[1], 'viewer')
            req = op.call_args.args[0]
            self.assertEqual(req.full_url, 'http://127.0.0.1:18080/api/v1/admin/whoami')
            self.assertEqual(req.get_method(), 'GET')
            self.assertIsNone(req.data)


if __name__ == '__main__':
    unittest.main()
