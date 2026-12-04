#!/usr/bin/env python3
"""Read-only PX5.1 preflight for an installed faucet env/nginx/systemd set.

Does not parse shell expressions, run a service, contact the network, print
credentials, write files or modify firewall rules. A PASS is not a live deploy.
"""
import argparse
import ipaddress
import json
from pathlib import Path
import re
import sys
from urllib.parse import urlparse
from urllib.request import Request, build_opener, HTTPRedirectHandler
from urllib.error import HTTPError, URLError

KEY_RE = re.compile(r"^([A-Z][A-Z0-9_]*)=(.*)$")
DIRECTIVE = lambda name: re.compile(r"^\s*" + re.escape(name) + r"\s+([^;#]+);\s*(?:#.*)?$", re.M)


def env_file(path):
    variables = {}
    for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
        stripped = line.strip()
        if not stripped or stripped.startswith("#"):
            continue
        match = KEY_RE.fullmatch(stripped)
        if not match:
            raise ValueError(f"unsupported EnvironmentFile syntax at line {number}")
        key, value = match.groups()
        if key in variables:
            raise ValueError(f"duplicate environment variable at line {number}")
        # EnvironmentFile allows quoted values; no shell expansion is executed.
        if value.startswith(('"', "'")) and value.endswith(value[0]):
            value = value[1:-1]
        if "\x00" in value or "\n" in value:
            raise ValueError(f"invalid environment value at line {number}")
        variables[key] = value
    return variables


def service_assignments(raw, key):
    # Only active, exact systemd assignments count; comments cannot satisfy a preflight.
    pattern = re.compile(r"^\s*" + re.escape(key) + r"\s*=\s*(.*?)\s*$", re.M)
    return [match.group(1) for match in pattern.finditer(raw)]


def config_directives(raw, name):
    return [m.group(1).strip() for m in DIRECTIVE(name).finditer(raw)]


def validate(env, nginx, service, *, require_rollover=False):
    errors = []
    warnings = []

    def check(ok, message):
        if not ok:
            errors.append(message)

    addr = env.get("SCAVIUM_FAUCET_BIND_ADDR", "")
    try:
        host, port = addr.rsplit(":", 1)
        host = host.strip("[]")
        ip = ipaddress.ip_address(host)
        check(ip.is_loopback and 0 < int(port) < 65536, "backend must bind to a numeric loopback address and valid port")
    except (ValueError, TypeError):
        check(False, "backend bind address is not a numeric loopback IP:port")
    check(env.get("SCAVIUM_FAUCET_TRUSTED_PROXY") == "127.0.0.1", "trusted proxy must match localhost nginx peer (127.0.0.1)")
    url = urlparse(env.get("SCAVIUM_FAUCET_PUBLIC_BASE_URL", ""))
    check(url.scheme == "https" and bool(url.hostname) and not url.username and not url.password and url.path in ("", "/") and not url.query and not url.fragment and (url.port is None or url.port == 443), "public URL must be HTTPS root on standard port without userinfo or query")
    chain = env.get("SCAVIUM_FAUCET_CHAIN_ID", "")
    check(bool(re.fullmatch(r"[1-9][0-9]{0,19}", chain)) and int(chain) <= 18446744073709551615 if re.fullmatch(r"[1-9][0-9]{0,19}", chain) else False, "chain ID must be canonical positive uint64 decimal")
    check(bool(env.get("SCAVIUM_FAUCET_DATABASE_PATH", "").startswith("/var/lib/scavium-faucet/")), "SQLite must reside in the systemd writable state directory")
    check(env.get("SCAVIUM_FAUCET_CAPTCHA_PROVIDER", "").lower() not in ("", "disabled", "dev"), "public deployment must enable a production captcha provider")

    roles = ["SCAVIUM_FAUCET_ADMIN_TOKEN", "SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN", "SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN"]
    tokens = [env.get(k, "") for k in roles]
    check(all(t and len(t) >= 16 and "REPLACE" not in t.upper() for t in tokens), "admin, operator and viewer role credentials must be configured (non-placeholder)")
    check(len(set(tokens)) == len(tokens), "admin role credentials must be pairwise distinct")

    primary = env.get("SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY", "")
    next_key = env.get("SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY", "")
    for key in (primary, next_key):
        if key:
            check(bool(re.fullmatch(r"[0-9a-f]{64}", key)), "approver key must be canonical lowercase Ed25519 public key")
    check(not next_key or bool(primary and primary != next_key), "standby approver key requires a distinct active primary")
    if require_rollover:
        check(bool(primary and next_key), "rollover readiness requires active and standby public keys")
    elif not primary or not next_key:
        warnings.append("extraordinary revocation rotation is not staged with two public keys")

    upstream = config_directives(nginx, "server")
    check(addr in upstream, "nginx upstream must match backend loopback bind exactly")
    check(url.hostname in config_directives(nginx, "server_name") if url.hostname else False, "nginx server_name must match public URL hostname")
    proxy_headers = config_directives(nginx, "proxy_set_header")
    check("X-Forwarded-For $proxy_add_x_forwarded_for" in proxy_headers, "nginx must append observed peer to X-Forwarded-For")
    check("X-Real-IP $remote_addr" in proxy_headers, "nginx must pass its observed client IP")
    check("Host $host" in proxy_headers, "nginx must set Host from its canonical server hostname")
    check(bool(config_directives(nginx, "ssl_certificate")) and bool(config_directives(nginx, "ssl_certificate_key")), "nginx HTTPS certificate directives missing")
    for trusted in config_directives(nginx, "set_real_ip_from"):
        check(trusted in ("127.0.0.1", "::1"), "nginx must not trust public or broad forwarded-IP sources")
    check("http://scavium_faucet_backend" in config_directives(nginx, "proxy_pass"), "nginx must forward to the defined backend upstream")

    check(service_assignments(service, "User") == ["scavium-faucet"], "systemd must use dedicated non-root service user")
    check(service_assignments(service, "EnvironmentFile") == ["/etc/scavium-faucet/scavium-faucet.env"], "systemd environment path differs from deployment contract")
    check(service_assignments(service, "ProtectSystem") == ["strict"] and service_assignments(service, "NoNewPrivileges") == ["true"], "systemd service hardening is incomplete")
    check(service_assignments(service, "ReadWritePaths") == ["/var/lib/scavium-faucet"], "systemd does not grant expected SQLite state write path")
    return {"status": "PASS" if not errors else "FAIL", "errors": errors, "warnings": warnings, "checks_scope": "static preflight; does not certify external firewall, running services, TLS or RPC"}



class _NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def probe_live(base_url, opener=None):
    """Explicit, credential-free HTTPS GET of health/ready via the public proxy.

    Never disables TLS verification or follows a different origin by design:
    the caller must control the public HTTPS URL and observe its redirects.
    """
    if opener is None:
        opener = build_opener(_NoRedirect()).open
    result = []
    for path in ("/health", "/ready"):
        req = Request(base_url.rstrip("/") + path, headers={"Accept": "application/json"}, method="GET")
        try:
            with opener(req, timeout=5) as response:
                code = response.getcode()
                # Deliberately do not read/log response bodies: no deployment data
                # or credentials should enter the readiness report.
                result.append({"path": path, "ok": code == 200})
        except (HTTPError, URLError, TimeoutError, OSError):
            result.append({"path": path, "ok": False})
    return result


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--env", type=Path, required=True)
    parser.add_argument("--nginx", type=Path, required=True)
    parser.add_argument("--service", type=Path, required=True)
    parser.add_argument("--require-rollover", action="store_true")
    parser.add_argument("--probe-live", action="store_true", help="opt-in HTTPS /health and /ready through deployed nginx")
    args = parser.parse_args(argv)
    try:
        variables = env_file(args.env)
        report = validate(variables, args.nginx.read_text(encoding="utf-8"), args.service.read_text(encoding="utf-8"), require_rollover=args.require_rollover)
    except (OSError, UnicodeError, ValueError) as exc:
        # Do not echo file contents or variable values (they can hold secrets).
        report = {"status": "FAIL", "errors": ["unable to parse deployment inputs (check file availability and strict EnvironmentFile format)"], "warnings": []}
    if report["status"] == "PASS" and args.probe_live:
        base_url = variables["SCAVIUM_FAUCET_PUBLIC_BASE_URL"]
        report["live_probes"] = probe_live(base_url)
        if not all(item["ok"] for item in report["live_probes"]):
            report["status"] = "FAIL"
            report["errors"].append("public HTTPS health/ready probe failed")
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report["status"] == "PASS" else 1


if __name__ == "__main__":
    sys.exit(main())
