#!/usr/bin/env python3
"""PX5.1/5.2 LOCAL nginx TLS fixture, explicitly NOT a production E2E.

Uses the repo's real nginx template (substituting only addresses/cert paths)
with a fake HTTP upstream. No privileged ports, firewall changes, systemd or
external network. Requires nginx and openssl; exits SKIP if unavailable.
"""
import http.server
import json
from pathlib import Path
import shutil
import socket
import ssl
import subprocess
import tempfile
import threading
import time
import urllib.request

ROOT = Path(__file__).resolve().parents[2]
TEMPLATE = ROOT / "docs/scavium-faucet/deployment/scavium-faucet.nginx.conf.template"


def unused_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def main():
    if not shutil.which("nginx") or not shutil.which("openssl"):
        print("SKIP: nginx and openssl required for local real-proxy rehearsal")
        return 0
    observed = []

    class Backend(http.server.BaseHTTPRequestHandler):
        def log_message(self, *_):
            pass

        def do_GET(self):
            observed.append((self.path, dict(self.headers)))
            body = json.dumps({"path": self.path, "captcha_provider": "hcaptcha"}).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            # This must be removed by the public nginx replacement.
            self.send_header("Content-Security-Policy", "default-src 'none'")
            self.end_headers()
            self.wfile.write(body)

    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Backend)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        with tempfile.TemporaryDirectory(prefix="scavium-nginx-6447-") as temp:
            work = Path(temp)
            ssl_port = unused_port()
            http_port = unused_port()
            cert = work / "local.pem"
            key = work / "local.key"
            subprocess.run([
                "openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes",
                "-keyout", str(key), "-out", str(cert), "-days", "1",
                "-subj", "/CN=localhost"
            ], check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=15)
            # Only replace environment-specific values; retain production
            # proxy_set_header/CSP/limit and HTTP routing directives verbatim.
            config = TEMPLATE.read_text()
            pairs = [
                ("server 127.0.0.1:18080;", f"server 127.0.0.1:{server.server_port};"),
                ("listen 80;", f"listen 127.0.0.1:{http_port};"),
                ("listen [::]:80;", ""),
                ("listen 443 ssl;", f"listen 127.0.0.1:{ssl_port} ssl;"),
                ("listen [::]:443 ssl;", ""),
                ("server_name faucet.testnet.scavium.network;", "server_name localhost;"),
                ("ssl_certificate /etc/letsencrypt/live/faucet.testnet.scavium.network/fullchain.pem;", f"ssl_certificate {cert};"),
                ("ssl_certificate_key /etc/letsencrypt/live/faucet.testnet.scavium.network/privkey.pem;", f"ssl_certificate_key {key};"),
                ("include /etc/letsencrypt/options-ssl-nginx.conf;", ""),
                ("ssl_dhparam /etc/letsencrypt/ssl-dhparams.pem;", ""),
            ]
            for original, replacement in pairs:
                if original not in config:
                    raise AssertionError(f"template contract changed: {original}")
                config = config.replace(original, replacement)
            nginx_conf = work / "nginx.conf"
            nginx_conf.write_text("\n".join([
                f"pid {work}/nginx.pid;",
                f"error_log {work}/nginx-error.log warn;",
                "events { worker_connections 128; }",
                "http {", f"access_log {work}/access.log;", config, "}"
            ]))
            command = ["nginx", "-p", str(work) + "/", "-c", str(nginx_conf)]
            check = subprocess.run(command + ["-t"], capture_output=True, text=True, timeout=10)
            if check.returncode:
                raise AssertionError("local nginx -t failed: " + check.stderr)
            process = subprocess.Popen(command + ["-g", "daemon off;"], stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
            try:
                context = ssl.create_default_context(cafile=str(cert))
                url = f"https://localhost:{ssl_port}/api/v1/config"
                # Process startup is fast, but wait for loopback socket readiness.
                for attempt in range(30):
                    if process.poll() is not None:
                        raise AssertionError(f"nginx exited early: {process.returncode}")
                    try:
                        with urllib.request.urlopen(url, context=context, timeout=1) as response:
                            body = json.load(response)
                            public_csp = response.headers.get_all("Content-Security-Policy")
                            assert response.status == 200 and body["path"] == "/api/v1/config"
                            assert public_csp is not None and len(public_csp) == 1
                            assert "https://js.hcaptcha.com" in public_csp[0]
                            assert "https://challenges.cloudflare.com" in public_csp[0]
                            assert "https://www.google.com" in public_csp[0]
                            assert "default-src 'none'" not in public_csp[0]
                        break
                    except (OSError, TimeoutError):
                        time.sleep(.1)
                else:
                    raise AssertionError("nginx never served HTTPS on local loopback")
                assert observed, "backend never received request"
                path, headers = observed[-1]
                assert path == "/api/v1/config", observed
                assert headers.get("X-Forwarded-Proto") == "https", headers
                assert headers.get("X-Real-IP") == "127.0.0.1", headers
                assert headers.get("X-Forwarded-For") == "127.0.0.1", headers
                assert headers.get("Host") == "localhost", headers
                print("PASS: real nginx -t, local TLS proxy, upstream headers, public CAPTCHA CSP replacement")
            finally:
                process.terminate()
                try:
                    process.communicate(timeout=5)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.communicate(timeout=5)
    finally:
        server.shutdown()
        server.server_close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
