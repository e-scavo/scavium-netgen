"""Focal contract tests, without modifying installed nginx/systemd/firewall."""
import importlib.util
from pathlib import Path
import tempfile
import unittest

MODULE_PATH = Path(__file__).with_name("scavium-faucet-deployment-preflight.py")
spec = importlib.util.spec_from_file_location("faucet_deployment_preflight", MODULE_PATH)
preflight = importlib.util.module_from_spec(spec)
spec.loader.exec_module(preflight)
ROOT = Path(__file__).resolve().parents[1]
DEPLOY = ROOT / "docs/scavium-faucet/deployment"


class PreflightContractTests(unittest.TestCase):
    def setUp(self):
        self.nginx = (DEPLOY / "scavium-faucet.nginx.conf.template").read_text()
        self.service = (DEPLOY / "scavium-faucet.service.template").read_text()
        self.env = preflight.env_file(DEPLOY / "scavium-faucet.env.example")
        self.env.update({
            "SCAVIUM_FAUCET_CHAIN_ID": "31337",
            "SCAVIUM_FAUCET_ADMIN_TOKEN": "admin-secret-6342-example",
            "SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN": "operator-secret-6342-example",
            "SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN": "viewer-secret-6342-example",
            "SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY": "a" * 64,
            "SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY": "b" * 64,
        })

    def test_valid_deployable_contract(self):
        result = preflight.validate(self.env, self.nginx, self.service, require_rollover=True)
        self.assertEqual(result["status"], "PASS", result)

    def test_rejects_spoofable_xff_and_broad_trusted_network(self):
        for nginx in [self.nginx.replace("$proxy_add_x_forwarded_for", "$http_x_forwarded_for"),
                      self.nginx.replace("set_real_ip_from 127.0.0.1", "set_real_ip_from 0.0.0.0/0")]:
            with self.subTest(nginx=nginx[:60]):
                self.assertEqual(preflight.validate(self.env, nginx, self.service)["status"], "FAIL")

    def test_rejects_exposed_backend_and_duplicated_roles(self):
        env = dict(self.env)
        env["SCAVIUM_FAUCET_BIND_ADDR"] = "0.0.0.0:18080"
        self.assertEqual(preflight.validate(env, self.nginx, self.service)["status"], "FAIL")
        env = dict(self.env)
        env["SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN"] = env["SCAVIUM_FAUCET_ADMIN_TOKEN"]
        self.assertEqual(preflight.validate(env, self.nginx, self.service)["status"], "FAIL")

    def test_rejects_unsafe_rollover_configuration(self):
        env = dict(self.env)
        env["SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY"] = env["SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY"]
        self.assertEqual(preflight.validate(env, self.nginx, self.service, require_rollover=True)["status"], "FAIL")

    def test_commented_hardening_and_wide_chain_id_are_not_accepted(self):
        service = self.service.replace("NoNewPrivileges=true", "# NoNewPrivileges=true")
        self.assertEqual(preflight.validate(self.env, self.nginx, service)["status"], "FAIL")
        env = dict(self.env)
        env["SCAVIUM_FAUCET_CHAIN_ID"] = "18446744073709551616"
        self.assertEqual(preflight.validate(env, self.nginx, self.service)["status"], "FAIL")

    def test_live_probe_is_explicit_and_never_uses_credentials(self):
        class Response:
            def __enter__(self):
                return self
            def __exit__(self, *args):
                return False
            def getcode(self):
                return 200
        seen = []
        def opener(request, timeout):
            seen.append((request.full_url, request.get_header("Authorization")))
            return Response()
        report = preflight.probe_live("https://faucet.testnet.scavium.network", opener)
        self.assertEqual(len(report), 2)
        self.assertTrue(all(x["ok"] for x in report))
        self.assertEqual(seen, [
            ("https://faucet.testnet.scavium.network/health", None),
            ("https://faucet.testnet.scavium.network/ready", None),
        ])

    def test_public_url_cannot_retarget_probe(self):
        env = dict(self.env)
        env["SCAVIUM_FAUCET_PUBLIC_BASE_URL"] = "https://faucet.testnet.scavium.network/alternate"
        self.assertEqual(preflight.validate(env, self.nginx, self.service)["status"], "FAIL")

    def test_duplicates_fail_without_secret_leak(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / "env"
            path.write_text("SCAVIUM_FAUCET_ADMIN_TOKEN=super-secret-XYZ\nSCAVIUM_FAUCET_ADMIN_TOKEN=super-secret-2\n")
            with self.assertRaises(ValueError) as e:
                preflight.env_file(path)
            self.assertNotIn("super-secret", str(e.exception))


if __name__ == "__main__":
    unittest.main()
