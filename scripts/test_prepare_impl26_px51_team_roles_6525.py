"""Offline PX5.1 provisioning/rollback tests. Never contacts systemd or TESTNET."""
import importlib.util
import os
import json
from pathlib import Path
import tempfile
import unittest
from unittest import mock

SPEC = importlib.util.spec_from_file_location('prepare_roles_6525', Path(__file__).with_name('prepare-impl26-px51-team-roles-6525.py'))
roles = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(roles)


class TeamRoles6525(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        folder = Path(self.temp.name)
        self.env = folder / 'scavium-faucet.env'
        self.candidate = folder / 'scavium-faucet.env.px51-roles-6525.candidate'
        self.metadata = folder / 'scavium-faucet.env.px51-roles-6525.metadata'
        self.original = b'# unchanged important\nSCAVIUM_FAUCET_ADMIN_TOKEN=admin-random-6525\nSCAVIUM_FAUCET_RPC_URL=http://127.0.0.1:18545\n'
        self.env.write_bytes(self.original)
        self.env.chmod(0o600)
        # DEV tests run without sudo. Only substitute the owner predicate for
        # this unittest fixture; the production root-only check stays intact.
        owner = mock.patch.object(roles, 'is_root_owned',
                                  side_effect=lambda st: st.st_uid == os.geteuid())
        owner.start()
        self.addCleanup(owner.stop)

    def prepare(self):
        return roles.prepare(self.env, self.candidate, self.metadata)

    def test_plan_and_prepare_never_print_credentials_or_activate(self):
        self.assertEqual(roles.plan(self.env)['roles']['operator'], 'NOT_CONFIGURED')
        result = self.prepare()
        self.assertEqual(result['mode'], 'PREPARED_NOT_ACTIVE')
        self.assertEqual(self.env.read_bytes(), self.original)
        self.assertNotIn('admin-random', json.dumps(result))
        for path in (self.candidate, self.metadata):
            self.assertEqual(path.stat().st_mode & 0o777, 0o600)
        values = roles.credentials(self.candidate.read_bytes())
        roles.ensure_distinct(values)
        self.assertEqual(len(values), 3)
        self.assertEqual(values[roles.ROLE_KEYS['admin']], 'admin-random-6525')
        for name in ('operator', 'viewer'):
            self.assertGreaterEqual(len(values[roles.ROLE_KEYS[name]]), 64)
            self.assertNotIn(values[roles.ROLE_KEYS[name]], json.dumps(result))
        with self.assertRaises(roles.Refuse):
            self.prepare()

    def test_activate_with_live_readonly_identity_probe_and_preserve_backup(self):
        self.prepare()
        def running():
            return roles.credentials(self.env.read_bytes())
        def probe(token):
            current = running()
            return next((role for role, key in roles.ROLE_KEYS.items() if token == current.get(key)), 'unknown')
        with mock.patch.object(roles, 'run_service', return_value=True) as service, \
             mock.patch.object(roles, 'running_role_env', side_effect=running), \
             mock.patch.object(roles, 'role_probe', side_effect=probe):
            report = roles.activate(self.env, self.candidate, self.metadata, readiness_seconds=0)
        self.assertEqual(report['status'], 'PASS')
        self.assertEqual(report['mode'], 'ACTIVE_VERIFIED')
        self.assertEqual(roles.plan(self.env)['roles']['viewer'], 'CONFIGURED')
        self.assertEqual(Path(report['backup']).read_bytes(), self.original)
        self.assertFalse(self.candidate.exists())
        self.assertFalse(self.metadata.exists())
        self.assertTrue(any(call.args[0] == 'restart' for call in service.call_args_list))

    def test_failed_identity_verification_restores_original_env_and_restarts(self):
        self.prepare()
        with mock.patch.object(roles, 'run_service', return_value=True) as service, \
             mock.patch.object(roles, 'running_role_env', side_effect=lambda: roles.credentials(self.env.read_bytes())), \
             mock.patch.object(roles, 'role_probe', return_value='viewer'):
            with self.assertRaisesRegex(roles.Refuse, 'restored'):
                roles.activate(self.env, self.candidate, self.metadata, readiness_seconds=0)
        self.assertEqual(self.env.read_bytes(), self.original)
        self.assertEqual(len([c for c in service.call_args_list if c.args[0] == 'restart']), 2)

    def test_tampering_source_candidate_or_manifest_is_rejected(self):
        self.prepare()
        self.env.write_bytes(self.original + b'# accidental change\n')
        with mock.patch.object(roles, 'run_service', return_value=True):
            with self.assertRaisesRegex(roles.Refuse, 'drift'):
                roles.activate(self.env, self.candidate, self.metadata, readiness_seconds=0)
        self.assertEqual(self.env.read_bytes(), self.original + b'# accidental change\n')

    def test_duplicate_tokens_and_symlink_are_rejected(self):
        bad = self.original + b'SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN=admin-random-6525\n'
        self.env.write_bytes(bad)
        with self.assertRaisesRegex(roles.Refuse, 'distinct'):
            self.prepare()
        self.env.write_bytes(self.original)
        symlink = self.env.with_name('linked.env')
        symlink.symlink_to(self.env)
        with self.assertRaisesRegex(roles.Refuse, 'symlink'):
            roles.plan(symlink)

    def test_empty_optional_declarations_replaced_without_duplicates(self):
        self.env.write_bytes(self.original + b'SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN=\nSCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN=\n')
        self.prepare()
        self.assertEqual(len([ln for ln in self.candidate.read_text().splitlines() if ln.startswith('SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN=')]), 1)
        self.assertEqual(len([ln for ln in self.candidate.read_text().splitlines() if ln.startswith('SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN=')]), 1)


class RootOwnerPolicy6528Corrective(unittest.TestCase):
    """Check production policy without relying on the machine running tests."""

    def test_owner_policy_is_always_root_and_has_no_runtime_toggle(self):
        class Owner:
            def __init__(self, uid):
                self.st_uid = uid
        self.assertTrue(roles.is_root_owned(Owner(0)))
        self.assertFalse(roles.is_root_owned(Owner(1000)))
        self.assertFalse(roles.is_root_owned(Owner(65534)))

    def test_read_secure_refuses_non_root_file_without_fixture_override(self):
        # Force non-root owner metadata even when CI itself runs as root.
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / 'env'
            content = b'SCAVIUM_FAUCET_ADMIN_TOKEN=test\n'
            path.write_bytes(content)
            path.chmod(0o600)
            real_stat = path.stat()
            fake_path = mock.Mock()
            fake_path.is_absolute.return_value = True
            fake_path.parent = path.parent
            fake_path.is_symlink.return_value = False
            fake_path.lstat.return_value = mock.Mock(
                st_uid=65534, st_mode=real_stat.st_mode, st_size=len(content))
            fake_path.read_bytes.return_value = content
            with self.assertRaisesRegex(roles.Refuse, 'root-owned'):
                roles.read_secure(fake_path)
            fake_path.read_bytes.assert_not_called()

    def test_read_secure_refuses_exposed_mode_and_symlinks_as_fixture_user(self):
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / 'env'
            path.write_bytes(b'SCAVIUM_FAUCET_ADMIN_TOKEN=test\n')
            path.chmod(0o644)
            with mock.patch.object(roles, 'is_root_owned', return_value=True):
                with self.assertRaisesRegex(roles.Refuse, 'mode 0600'):
                    roles.read_secure(path)
            path.chmod(0o600)
            link = Path(temp) / 'link'
            link.symlink_to(path)
            with mock.patch.object(roles, 'is_root_owned', return_value=True):
                with self.assertRaisesRegex(roles.Refuse, 'symlink'):
                    roles.read_secure(link)


if __name__ == '__main__':
    unittest.main()
