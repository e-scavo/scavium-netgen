#!/usr/bin/env python3
"""Read-only PX5.1 preflight for an installed faucet env/nginx/systemd set.

Does not parse shell expressions, run a service, contact the network, print
credentials, write files or modify firewall rules. A PASS is not a live deploy.
"""
import argparse
import hashlib
import ipaddress
import json
from pathlib import Path
import re
import sys
import subprocess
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


def validate(env, nginx, service, *, require_rollover=False, rollover_phase=None, expected_active_sha256="", retired_sha256=""):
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

    # Iter6467: wallet_addEthereumChain needs a publicly reachable endpoint.
    # Never substitute the sender RPC, which may contain private credentials.
    public_wallet_rpc = env.get("SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL", "")
    if public_wallet_rpc:
        parsed = urlparse(public_wallet_rpc)
        public_host = parsed.hostname or ""
        allowed_host = bool(public_host) and public_host.lower() != "localhost" and not public_host.lower().endswith((".localhost", ".local"))
        try:
            public_ip = ipaddress.ip_address(public_host)
            if not public_ip.is_global:
                allowed_host = False
        except ValueError:
            pass
        try:
            valid_port = parsed.port is None or 0 < parsed.port <= 65535
        except ValueError:
            valid_port = False
        check(public_wallet_rpc == public_wallet_rpc.strip() and len(public_wallet_rpc) <= 1024 and
              parsed.scheme == "https" and bool(parsed.netloc) and allowed_host and valid_port and
              not parsed.username and not parsed.password and not parsed.query and not parsed.fragment and
              not parsed.path.startswith("//"),
              "public wallet RPC must be explicit, HTTPS, credential-free and not local/private")
    else:
        warnings.append("wallet chain registration needs SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL; manual wallet network configuration remains available")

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
    # Iter6473: a deployment phase is an operator assertion about the exact
    # PUBLIC keys installed on this host. The private custodians never enter
    # this script. An explicit fingerprint can pin promotion to the intended
    # new key instead of merely checking that a public key exists.
    if rollover_phase:
        check(rollover_phase in ("current", "overlap", "promoted"), "unknown extraordinary approver deployment phase")
        if rollover_phase == "overlap":
            check(bool(primary and next_key and primary != next_key), "overlap requires two distinct configured approver keys")
        elif rollover_phase in ("current", "promoted"):
            check(bool(primary and not next_key), "single-key deployment phase requires primary and no standby")
    def fingerprint(value):
        return hashlib.sha256(bytes.fromhex(value)).hexdigest() if re.fullmatch(r"[0-9a-f]{64}", value or "") else ""
    if expected_active_sha256:
        check(bool(re.fullmatch(r"[0-9a-f]{64}", expected_active_sha256)) and
              fingerprint(primary) == expected_active_sha256, "active approver fingerprint does not match operator expectation")
    if retired_sha256:
        check(bool(re.fullmatch(r"[0-9a-f]{64}", retired_sha256)) and
              fingerprint(primary) != retired_sha256 and fingerprint(next_key) != retired_sha256 and
              bool(primary), "retired approver fingerprint is still configured")
    if rollover_phase == "promoted":
        check(bool(expected_active_sha256 and retired_sha256 and expected_active_sha256 != retired_sha256),
              "promotion acceptance requires expected new and retired public-key SHA256 pins")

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
    # nginx intentionally hides the upstream CSP, so its replacement MUST allow
    # the selected public CAPTCHA widget. Otherwise Go and browser-side tests
    # pass while the actual HTTPS deployment cannot submit challenges.
    csp_headers = [m.group(1) for m in re.finditer(r'^\s*add_header\s+Content-Security-Policy\s+"([^"\r\n]*)"\s+always\s*;\s*(?:#.*)?$', nginx, re.M)]
    check(len(csp_headers) == 1, "nginx must supply one canonical Content-Security-Policy header")
    if len(csp_headers) == 1:
        csp = csp_headers[0]
        provider = env.get("SCAVIUM_FAUCET_CAPTCHA_PROVIDER", "").lower()
        allowed_sources = {
            "hcaptcha": ("https://hcaptcha.com", "https://js.hcaptcha.com"),
            "turnstile": ("https://challenges.cloudflare.com",),
            "recaptcha": ("https://www.google.com", "https://www.gstatic.com"),
        }
        check(provider in allowed_sources, "public CAPTCHA provider must be hcaptcha, turnstile or recaptcha")
        if provider in allowed_sources:
            # Select by directive (not substring in another directive).
            directives = {}
            for section in csp.split(";"):
                words = section.strip().split()
                if words:
                    directives[words[0]] = words[1:]
            for directive in ("script-src", "connect-src"):
                check(all(source in directives.get(directive, ()) for source in allowed_sources[provider]),
                      "nginx CSP " + directive + " blocks the selected CAPTCHA provider")
            check(all(source in directives.get("frame-src", ()) for source in allowed_sources[provider][:1]),
                  "nginx CSP frame-src blocks the selected CAPTCHA provider")


    check(service_assignments(service, "User") == ["scavium-faucet"], "systemd must use dedicated non-root service user")
    check(service_assignments(service, "EnvironmentFile") == ["/etc/scavium-faucet/scavium-faucet.env"], "systemd environment path differs from deployment contract")
    check(service_assignments(service, "ProtectSystem") == ["strict"] and service_assignments(service, "NoNewPrivileges") == ["true"], "systemd service hardening is incomplete")
    check(service_assignments(service, "ReadWritePaths") == ["/var/lib/scavium-faucet"], "systemd does not grant expected SQLite state write path")
    check(service_assignments(service, "StateDirectory") == ["scavium-faucet"], "systemd must create the private faucet state directory")
    check(service_assignments(service, "Environment") == ["HOME=/var/lib/scavium-faucet"], "live signer identity lock needs HOME=/var/lib/scavium-faucet (passwd home is /nonexistent)")
    return {"status": "PASS" if not errors else "FAIL", "errors": errors, "warnings": warnings, "checks_scope": "static preflight; does not certify external firewall, running services, TLS or RPC"}




def check_listening_ports(snapshot, env):
    """Check actual Linux ss -H -ltn state (or a captured snapshot).

    This is host-local evidence, not proof of Internet reachability/firewall
    routing. Reject opaque/ambiguous listening addresses rather than declare
    an exposed faucet safe.
    """
    errors = []
    sockets = []
    for line in snapshot.splitlines():
        parts = line.split()
        if not parts or parts[0] != "LISTEN":
            continue
        if len(parts) < 5:
            errors.append("unparseable TCP listener record")
            continue
        address = parts[3]
        if address.startswith("["):
            closing = address.find("]")
            if closing < 0 or not address[closing + 1:].startswith(":"):
                errors.append("unparseable TCP listener address")
                continue
            host = address[1:closing]
            portstr = address[closing + 2:]
        elif ":" in address:
            host, portstr = address.rsplit(":", 1)
        else:
            errors.append("unparseable TCP listener address")
            continue
        if not portstr.isdecimal():
            errors.append("unparseable TCP listening port")
            continue
        port = int(portstr)
        if not 0 < port <= 65535:
            errors.append("invalid TCP listening port")
            continue
        if host in ("*", "0.0.0.0", "::"):
            is_loopback = False
        else:
            try:
                is_loopback = ipaddress.ip_address(host).is_loopback
            except ValueError:
                errors.append("unparseable TCP listening interface")
                continue
        sockets.append((port, is_loopback))
    if not sockets:
        errors.append("no listening TCP sockets in snapshot")

    bind = env["SCAVIUM_FAUCET_BIND_ADDR"]
    backend_port = int(bind.rsplit(":", 1)[1])
    if not any(port == backend_port for port, _ in sockets):
        errors.append("configured faucet backend is not listening")
    if any(port == backend_port and not loopback for port, loopback in sockets):
        errors.append("faucet backend has a non-loopback listener")
    if not any(port == 443 and not loopback for port, loopback in sockets):
        errors.append("public TLS 443 listener is absent")
    # The canonical deployment does not expose RPC/WS/metrics. If configured
    # with a loopback RPC target it must be reachable on the same host.
    rpc = urlparse(env.get("SCAVIUM_FAUCET_RPC_URL", ""))
    if rpc.hostname in ("127.0.0.1", "::1", "localhost") and rpc.port:
        if not any(port == rpc.port and loopback for port, loopback in sockets):
            errors.append("configured loopback RPC listener is absent")
    for protected in {18545, 18546, 19545}:
        if any(port == protected and not loopback for port, loopback in sockets):
            errors.append("protected RPC/metrics port has a non-loopback listener")
    return {"status": "FAIL" if errors else "PASS", "errors": errors,
            "scope": "local TCP listeners only; no external firewall/TLS reachability proof"}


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



def probe_public_boundary_6489(base_url, expected_chain_id, opener=None):
    """Credential-free PX5.1 HTTPS acceptance of public/admin GET boundaries.

    This must not send a bearer token, submit a claim, follow redirects or
    expose arbitrary response text. An anonymous 401 is success, never an
    authorization test for a real custodian role.
    """
    report = {"status": "FAIL", "config_chain_match": False,
              "public_security_headers": False, "admin_anonymous_denied": False,
              "hsts_observed": False,
              "scope": "external HTTPS GET-only boundary; no firewall, roles or browser certificate pin proof"}
    try:
        parsed = urlparse(base_url)
        valid = (parsed.scheme == "https" and bool(parsed.hostname) and
                 not parsed.username and not parsed.password and
                 parsed.path in ("", "/") and not parsed.query and not parsed.fragment and
                 (parsed.port is None or parsed.port == 443))
    except ValueError:
        valid = False
    if not valid:
        return report
    if opener is None:
        opener = build_opener(_NoRedirect()).open

    def get(path):
        request = Request(base_url.rstrip("/") + path,
                          headers={"Accept": "application/json"}, method="GET")
        try:
            with opener(request, timeout=5) as response:
                code = response.getcode()
                headers = response.headers
                body = response.read(65537) if path == "/api/v1/config" else b""
                if len(body) > 65536:
                    return None
                return code, headers, body
        except HTTPError as err:
            # Authentication denials are HTTPError responses from urllib.
            # Do not read the error body; it may include diagnostics.
            return err.code, err.headers, b""
        except (URLError, TimeoutError, OSError, ValueError):
            return None

    try:
        cfg = get("/api/v1/config")
        if cfg and cfg[0] == 200:
            data = json.loads(cfg[2])
            report["config_chain_match"] = (isinstance(data, dict) and
                                            type(data.get("chain_id")) is int and
                                            data["chain_id"] == int(expected_chain_id))
        home = get("/")
        if home and home[0] == 200:
            hdr = home[1]
            csp = hdr.get("Content-Security-Policy", "")
            report["public_security_headers"] = (
                hdr.get("X-Content-Type-Options", "").lower() == "nosniff" and
                hdr.get("X-Frame-Options", "").upper() == "DENY" and
                hdr.get("Referrer-Policy", "").lower() == "no-referrer" and
                "frame-ancestors 'none'" in csp and "object-src 'none'" in csp and
                hdr.get("Cross-Origin-Resource-Policy", "").lower() == "same-origin")
            report["hsts_observed"] = bool(hdr.get("Strict-Transport-Security"))
        denies = [get("/api/v1/admin/runtime"), get("/api/v1/admin/wallet")]
        report["admin_anonymous_denied"] = all(
            result is not None and result[0] == 401 for result in denies)
    except (ValueError, TypeError, UnicodeError, json.JSONDecodeError):
        # Fail closed, without echoing URL / public body.
        pass
    if (report["config_chain_match"] and report["public_security_headers"] and
            report["admin_anonymous_denied"]):
        report["status"] = "PASS"
    return report


def probe_wallet_rpc(url, expected_chain_id, expected_genesis_hash="", opener=None):
    """Opt-in JSON-RPC identity proof for the public EIP-3085 wallet endpoint.

    This is two read-only RPC methods (over HTTPS POST). No signing, sending,
    private-key operations, redirect following, or TLS bypass. The report never
    prints the URL, RPC response body, headers, or possible path credentials.
    """
    if opener is None:
        opener = build_opener(_NoRedirect()).open
    def call(method, params):
        request = Request(url, data=json.dumps({"jsonrpc": "2.0", "id": 1,
            "method": method, "params": params}).encode("ascii"),
            headers={"Content-Type": "application/json", "Accept": "application/json"}, method="POST")
        with opener(request, timeout=5) as response:
            if response.getcode() != 200:
                raise ValueError("unexpected HTTP status")
            raw = response.read(65537)
        if len(raw) > 65536:
            raise ValueError("RPC response exceeds maximum size")
        parsed = json.loads(raw)
        if not isinstance(parsed, dict) or parsed.get("jsonrpc") != "2.0" or parsed.get("id") != 1 or "error" in parsed:
            raise ValueError("invalid RPC envelope")
        return parsed.get("result")
    report = {"status": "FAIL", "chain_match": False, "genesis_observed": False,
              "genesis_pin_match": False if expected_genesis_hash else None,
              "scope": "read-only public wallet RPC identity check; no browser, CORS or chain consensus certification"}
    try:
        chain = call("eth_chainId", [])
        if not isinstance(chain, str) or not re.fullmatch(r"0x[0-9a-fA-F]+", chain):
            raise ValueError("invalid chain result")
        report["chain_match"] = int(chain, 16) == int(expected_chain_id)
        if not report["chain_match"]:
            return report
        block = call("eth_getBlockByNumber", ["0x0", False])
        block_hash = block.get("hash") if isinstance(block, dict) else None
        if not isinstance(block_hash, str) or not re.fullmatch(r"0x[0-9a-fA-F]{64}", block_hash):
            raise ValueError("invalid genesis block hash")
        report["genesis_observed"] = True
        if expected_genesis_hash:
            report["genesis_pin_match"] = block_hash.lower() == expected_genesis_hash.lower()
        report["status"] = "PASS" if report["chain_match"] and (report["genesis_pin_match"] is not False) else "FAIL"
    except (HTTPError, URLError, TimeoutError, OSError, ValueError, TypeError, json.JSONDecodeError):
        # Never echo HTTP errors or provider response bodies; these may leak
        # operational URLs, tokens or upstream diagnostics.
        pass
    return report


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--env", type=Path, required=True)
    parser.add_argument("--nginx", type=Path, required=True)
    parser.add_argument("--service", type=Path, required=True)
    parser.add_argument("--require-rollover", action="store_true")
    parser.add_argument("--rollover-phase", choices=("current", "overlap", "promoted"),
                        help="assert configured public approver key topology for cutover")
    parser.add_argument("--expected-active-key-sha256", default="", help="pin expected active public Ed25519 key fingerprint")
    parser.add_argument("--retired-key-sha256", default="", help="ensure retired public key fingerprint is absent")
    parser.add_argument("--probe-wallet-rpc", action="store_true", help="opt-in read-only public wallet RPC chain/genesis identity probe")
    parser.add_argument("--expect-wallet-genesis", default="", help="optional expected 0x-prefixed 32-byte genesis block hash")
    parser.add_argument("--probe-live", action="store_true", help="opt-in HTTPS /health and /ready through deployed nginx")
    parser.add_argument("--probe-public-boundary", action="store_true",
                        help="opt-in credential-free HTTPS config/security headers/anonymous admin GET checks")
    parser.add_argument("--probe-listeners", action="store_true", help="opt-in local ss -H -ltn for backend/RPC/public TLS bindings")
    args = parser.parse_args(argv)
    try:
        variables = env_file(args.env)
        report = validate(variables, args.nginx.read_text(encoding="utf-8"), args.service.read_text(encoding="utf-8"),
                          require_rollover=args.require_rollover, rollover_phase=args.rollover_phase,
                          expected_active_sha256=args.expected_active_key_sha256,
                          retired_sha256=args.retired_key_sha256)
    except (OSError, UnicodeError, ValueError) as exc:
        # Do not echo file contents or variable values (they can hold secrets).
        report = {"status": "FAIL", "errors": ["unable to parse deployment inputs (check file availability and strict EnvironmentFile format)"], "warnings": []}
    if args.probe_wallet_rpc:
        valid_pin = not args.expect_wallet_genesis or bool(re.fullmatch(r"0x[0-9a-fA-F]{64}", args.expect_wallet_genesis))
        public_rpc = variables.get("SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL", "") if report["status"] == "PASS" else ""
        if public_rpc and valid_pin:
            report["wallet_rpc_probe"] = probe_wallet_rpc(public_rpc, variables["SCAVIUM_FAUCET_CHAIN_ID"], args.expect_wallet_genesis)
        else:
            report["wallet_rpc_probe"] = {"status": "FAIL", "scope": "wallet RPC not configured, invalid genesis pin or failed static preflight"}
        if report["wallet_rpc_probe"]["status"] != "PASS":
            report["status"] = "FAIL"
            report["errors"].append("public wallet RPC identity probe failed")
    elif args.expect_wallet_genesis:
        report["status"] = "FAIL"
        report["errors"].append("--expect-wallet-genesis requires --probe-wallet-rpc")
    if report["status"] == "PASS" and args.probe_listeners:
        try:
            proc = subprocess.run(["ss", "-H", "-ltn"], stdout=subprocess.PIPE,
                                  stderr=subprocess.DEVNULL, text=True, timeout=5, check=True)
            report["local_listener_probe"] = check_listening_ports(proc.stdout, variables)
        except (OSError, ValueError, subprocess.SubprocessError):
            report["local_listener_probe"] = {"status": "FAIL", "errors": ["unable to inspect local TCP listeners"],
                                                "scope": "read-only local ss check"}
        if report["local_listener_probe"]["status"] != "PASS":
            report["status"] = "FAIL"
            report["errors"].append("local TCP listener preflight failed")
    if report["status"] == "PASS" and args.probe_live:
        base_url = variables["SCAVIUM_FAUCET_PUBLIC_BASE_URL"]
        report["live_probes"] = probe_live(base_url)
        if not all(item["ok"] for item in report["live_probes"]):
            report["status"] = "FAIL"
            report["errors"].append("public HTTPS health/ready probe failed")
    if report["status"] == "PASS" and args.probe_public_boundary:
        report["public_boundary_probe"] = probe_public_boundary_6489(
            variables["SCAVIUM_FAUCET_PUBLIC_BASE_URL"], variables["SCAVIUM_FAUCET_CHAIN_ID"])
        if report["public_boundary_probe"]["status"] != "PASS":
            report["status"] = "FAIL"
            report["errors"].append("public HTTPS identity/security/anonymous admin boundary failed")
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report["status"] == "PASS" else 1


if __name__ == "__main__":
    sys.exit(main())
