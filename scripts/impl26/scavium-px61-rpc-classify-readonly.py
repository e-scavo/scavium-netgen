#!/usr/bin/env python3
"""Read-only PX6.1 endpoint classification. Never prints URLs, hostnames or credentials.

Uses the existing audited 6542 bridge to read the protected service env file.
No DNS lookup, HTTP request, RPC call, configuration write, or service restart.
"""
import argparse
import importlib.util
import ipaddress
import json
from pathlib import Path
import sys
from urllib.parse import urlsplit

BRIDGE = Path('/root/scavium-px61-tools/accept_px61_configured_rpc_6542.py')


def classify(url, bridge):
    try:
        parsed = urlsplit(url)
        host = parsed.hostname
        if parsed.scheme not in ('http', 'https') or not host or parsed.username or parsed.password or parsed.fragment:
            return {'scheme': 'invalid', 'host_type': 'not_reported', '6542_policy': 'INVALID_URL'}
        if parsed.scheme == 'https':
            return {'scheme': 'https', 'host_type': 'not_reported', '6542_policy': 'ALLOWED_SCHEME'}
        try:
            ipaddress.ip_address(host)
        except ValueError:
            kind = 'DNS_HOSTNAME'
            policy = 'BLOCKED_HTTP_HOSTNAME'
        else:
            kind = 'IP_LITERAL'
            policy = 'ALLOWED_PRIVATE_HTTP' if bridge.private_http_host(host) else 'BLOCKED_HTTP_NONPRIVATE_IP'
        return {'scheme': 'http', 'host_type': kind, '6542_policy': policy}
    except (ValueError, TypeError):
        return {'scheme': 'invalid', 'host_type': 'not_reported', '6542_policy': 'INVALID_URL'}


def run(index):
    try:
        spec = importlib.util.spec_from_file_location('bridge_px61', BRIDGE)
        if spec is None or spec.loader is None:
            raise RuntimeError('missing installed bridge')
        bridge = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(bridge)
        primary, secondaries = bridge.read_protected_config(bridge.DEFAULT_ENV)
        if index < 0 or index >= len(secondaries):
            raise RuntimeError('secondary index is outside configured list')
        report = {
            'mode': 'READ_ONLY_OFFLINE_CLASSIFICATION',
            'network_access': False,
            'rpc_count_secondary': len(secondaries),
            'selected_secondary_index': index,
            'primary': classify(primary, bridge),
            'secondary': classify(secondaries[index], bridge),
            'urls_and_secrets_exposed': False,
        }
        report['status'] = 'POLICY_OK' if all(
            row['6542_policy'].startswith('ALLOWED') for row in (report['primary'], report['secondary'])
        ) else 'REVIEW_REQUIRED'
        return report
    except Exception:
        # Fail closed without rendering protected path, URL, env value or traceback.
        return {'status': 'FAIL', 'reason': 'cannot safely inspect protected RPC configuration'}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--secondary-index', type=int, default=0)
    args = parser.parse_args(argv)
    result = run(args.secondary_index)
    print(json.dumps(result, indent=2, sort_keys=True))
    return 1 if result['status'] == 'FAIL' else 0


if __name__ == '__main__':
    sys.exit(main())
