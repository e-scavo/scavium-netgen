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

    def test_captcha_provider_csp_integration_6435(self):
        for provider in ("hcaptcha", "turnstile", "recaptcha"):
            with self.subTest(provider=provider):
                env = dict(self.env)
                env["SCAVIUM_FAUCET_CAPTCHA_PROVIDER"] = provider
                self.assertEqual(preflight.validate(env, self.nginx, self.service)["status"], "PASS")
        env = dict(self.env)
        env["SCAVIUM_FAUCET_CAPTCHA_PROVIDER"] = "recaptcha"
        without_google = self.nginx.replace(" https://www.google.com https://www.gstatic.com https://www.recaptcha.net", "")
        self.assertEqual(preflight.validate(env, without_google, self.service)["status"], "FAIL")
        missing_frame = self.nginx.replace(" https://www.google.com https://recaptcha.google.com https://www.recaptcha.net", "")
        self.assertEqual(preflight.validate(env, missing_frame, self.service)["status"], "FAIL")
        without_header = self.nginx.replace("add_header Content-Security-Policy", "# add_header Content-Security-Policy")
        self.assertEqual(preflight.validate(env, without_header, self.service)["status"], "FAIL")
        missing_connect = self.nginx.replace("connect-src 'self' https://hcaptcha.com https://*.hcaptcha.com https://js.hcaptcha.com https://challenges.cloudflare.com https://www.google.com https://www.gstatic.com https://www.recaptcha.net", "connect-src 'self'")
        self.assertEqual(preflight.validate(env, missing_connect, self.service)["status"], "FAIL")
        # nginx hides Go's CSP, therefore public and loopback responses need
        # identical source directives to avoid deployment-only browser failures.
        import re
        backend = (ROOT / "cmd/scavium-faucet/internal/httpapi/security_headers.go").read_text()
        const = re.search(r'securityContentSecurityPolicy\s*=\s*"([^"\r\n]+)"', backend)
        public = re.search(r'add_header Content-Security-Policy "([^"\r\n]+)"', self.nginx)
        self.assertIsNotNone(const)
        self.assertIsNotNone(public)
        self.assertEqual(const.group(1), public.group(1))
        env["SCAVIUM_FAUCET_CAPTCHA_PROVIDER"] = "made-up-provider"
        self.assertEqual(preflight.validate(env, self.nginx, self.service)["status"], "FAIL")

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

    def test_live_signer_home_matches_writable_systemd_state_6488_6(self):
        self.assertEqual(preflight.validate(self.env, self.nginx, self.service)["status"], "PASS")
        missing_home = self.service.replace("Environment=HOME=/var/lib/scavium-faucet\n", "")
        self.assertEqual(preflight.validate(self.env, self.nginx, missing_home)["status"], "FAIL")
        nonexistent_home = self.service.replace("Environment=HOME=/var/lib/scavium-faucet", "Environment=HOME=/nonexistent")
        self.assertEqual(preflight.validate(self.env, self.nginx, nonexistent_home)["status"], "FAIL")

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

    def test_opt_in_listener_preflight_6438(self):
        good = """LISTEN 0 128 127.0.0.1:18080 0.0.0.0:*
LISTEN 0 128 127.0.0.1:18545 0.0.0.0:*
LISTEN 0 4096 0.0.0.0:443 0.0.0.0:*
LISTEN 0 4096 [::]:80 [::]:*
"""
        self.assertEqual(preflight.check_listening_ports(good, self.env)["status"], "PASS")
        cases = {
            "backend exposed": good.replace("127.0.0.1:18080", "0.0.0.0:18080"),
            "rpc exposed": good.replace("127.0.0.1:18545", "[::]:18545"),
            "backend down": good.replace("LISTEN 0 128 127.0.0.1:18080 0.0.0.0:*\n", ""),
            "tls missing": good.replace("LISTEN 0 4096 0.0.0.0:443 0.0.0.0:*\n", ""),
            "tls loopback": good.replace("0.0.0.0:443", "127.0.0.1:443"),
            "metrics exposed": good + "LISTEN 0 100 0.0.0.0:19545 0.0.0.0:*\n",
            "unparseable": good + "LISTEN 0 100 weird:unresolved 0.0.0.0:*\n",
        }
        for name, snapshot in cases.items():
            with self.subTest(name=name):
                self.assertEqual(preflight.check_listening_ports(snapshot, self.env)["status"], "FAIL")

    def test_duplicates_fail_without_secret_leak(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / "env"
            path.write_text("SCAVIUM_FAUCET_ADMIN_TOKEN=super-secret-XYZ\nSCAVIUM_FAUCET_ADMIN_TOKEN=super-secret-2\n")
            with self.assertRaises(ValueError) as e:
                preflight.env_file(path)
            self.assertNotIn("super-secret", str(e.exception))


    def test_opt_in_public_wallet_network_preflight_6467(self):
        raw = dict(self.env)
        status = preflight.validate(raw, self.nginx, self.service)
        self.assertEqual(status["status"], "PASS", status)
        self.assertTrue(any("wallet chain registration" in v for v in status["warnings"]))
        raw["SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL"] = "https://wallet-rpc.scavium.example/"
        status = preflight.validate(raw, self.nginx, self.service)
        self.assertEqual(status["status"], "PASS", status)
        self.assertFalse(any("wallet chain registration" in v for v in status["warnings"]))
        for bad in ("http://rpc.example.org", "https://user:secret@rpc.example.org", "https://127.0.0.1", "https://10.0.0.1", "https://localhost", "https://rpc.example.org?key=hidden", "https://rpc.example.org/#secret", "https://rpc.example.org:0"):
            with self.subTest(bad=bad):
                raw["SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL"] = bad
                status = preflight.validate(raw, self.nginx, self.service)
                self.assertEqual(status["status"], "FAIL", status)
                self.assertNotIn("secret", str(status), "preflight must not print credentials")


if __name__ == "__main__":
    unittest.main()
