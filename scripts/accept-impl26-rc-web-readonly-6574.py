#!/usr/bin/env python3
"""RC3 Web public-edge transport check. OPTIONS/GET only, no credentials.

Use the actual reviewed HTTPS Wallet origin from the browser address bar.
No redirects, proxy environment, authentication, writes, or challenge issuance.
A PASS covers transport only, not a Flutter device/browser workflow.
"""
import argparse
import http.client
import json
import re
import ssl
import sys
import time
from urllib.parse import urlsplit

HOST = "faucet.testnet.scavium.network"
DENIED = "https://rc-denied-origin.invalid"


def exact_origin(value):
    p = urlsplit(value)
    if (p.scheme != "https" or not p.hostname or p.username or p.password
            or p.path or p.query or p.fragment or p.netloc != value[8:]
            or not re.fullmatch(r"[A-Za-z0-9.-]+(?::[0-9]+)?", p.netloc)
            or p.hostname.endswith(".") or value == DENIED):
        raise ValueError("use a reviewed exact HTTPS origin without a trailing slash")
    return value


def tokens(headers, name):
    return {v.strip().lower() for raw in headers.get(name, [])
            for v in raw.split(",") if v.strip()}


def request(method, path, origin=None):
    if method not in ("OPTIONS", "GET") or not path.startswith("/"):
        raise ValueError("read-only methods and absolute path required")
    headers = {"Accept": "application/json"}
    if origin is not None:
        headers["Origin"] = origin
    if method == "OPTIONS":
        headers.update({"Access-Control-Request-Method": "PUT",
                        "Access-Control-Request-Headers": "content-type"})
    # HTTPSConnection uses direct HTTPS with certificate/hostname verification.
    # It does not read proxy variables, follow redirects, or send cookies.
    conn = http.client.HTTPSConnection(HOST, timeout=15, context=ssl.create_default_context())
    try:
        conn.request(method, path, headers=headers)
        response = conn.getresponse()
        out = {}
        for k, v in response.getheaders():
            out.setdefault(k.lower(), []).append(v)
        body = response.read(65537)
        if len(body) > 65536:
            raise ValueError("unexpected oversized response")
        return response.status, out, body
    finally:
        conn.close()
        time.sleep(0.15)


def checks(origin, send=request):
    results = []
    def check(label, condition):
        results.append({"name": label, "status": "PASS" if condition else "FAIL"})
    for prefix in ("/api/v1/", "/api/v1/faucet/"):
        for suffix, put in (("wallet/campaigns/rc-browser-check-6574", True),
                            ("wallet/tokens/rc-browser-check-6574", True),
                            ("wallet/tokens/register", False),
                            ("claim", False)):
            path = prefix + suffix
            for source in (origin, DENIED):
                status, headers, body = send("OPTIONS", path, source)
                allowed = source == origin
                expected_origin = [origin] if allowed else []
                check(f"OPTIONS {path} {'allowed' if allowed else 'denied'}",
                      status == 204 and not body
                      and headers.get("access-control-allow-origin", []) == expected_origin
                      and not headers.get("access-control-allow-credentials")
                      and ("put" in tokens(headers, "access-control-allow-methods")) == (allowed and put)
                      and (not allowed or (
                          "content-type" in tokens(headers, "access-control-allow-headers")
                          and "origin" in tokens(headers, "vary"))))
    for path in ("/api/v1/admin/owner-lifecycle/token/rc-browser-check-6574",
                 "/api/v1/admin/owner-lifecycle/campaign/rc-browser-check-6574",
                 "/api/v1/admin/publication"):
        status, headers, _ = send("OPTIONS", path, origin)
        # Some edge deployments deny unauthenticated admin at the proxy (403).
        check(f"admin excluded {path}", status in (401, 403)
              and not headers.get("access-control-allow-origin")
              and not headers.get("access-control-allow-methods"))
    for path in ("/health", "/ready", "/api/v1/version"):
        status, _, _ = send("GET", path)
        check(f"GET {path}", status == 200)
    return results


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--origin", required=True, help="exact configured HTTPS Wallet origin")
    args = parser.parse_args()
    try:
        results = checks(exact_origin(args.origin))
        success = all(row["status"] == "PASS" for row in results)
        report = {"scope": "TESTNET edge read-only CORS, availability; no device acceptance",
                  "status": "PASS" if success else "FAIL", "checks": results}
        print(json.dumps(report, indent=2))
        return 0 if success else 1
    except Exception as exc:
        # Never dump raw HTTP bodies, headers, secrets, or exception URLs.
        print(json.dumps({"status": "FAIL", "error_type": type(exc).__name__}))
        return 1


if __name__ == "__main__":
    sys.exit(main())
