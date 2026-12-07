#!/usr/bin/env python3
"""PX6.1: safely classify DNS for configured HTTP primary; no RPC calls.

Does not print URLs, hosts, addresses, ports, credentials or other env values.
DNS answers are momentary; private-only answers do NOT pin a destination.
"""
import importlib.util
import ipaddress
import json
from pathlib import Path
import socket
import sys
from urllib.parse import urlsplit

BRIDGE = Path('/root/scavium-px61-tools/accept_px61_configured_rpc_6542.py')


def inspect(bridge, lookup=socket.getaddrinfo):
    primary, secondaries = bridge.read_protected_config(bridge.DEFAULT_ENV)
    split = urlsplit(primary)
    if split.scheme != 'http' or not split.hostname:
        return {'status': 'NOT_APPLICABLE', 'reason': 'primary is not HTTP with a hostname',
                'network_access': 'DNS_ONLY_NO_RPC', 'secrets_exposed': False}
    try:
        ipaddress.ip_address(split.hostname)
        return {'status': 'NOT_APPLICABLE', 'reason': 'primary already uses a literal address',
                'network_access': 'DNS_ONLY_NO_RPC', 'secrets_exposed': False}
    except ValueError:
        pass
    try:
        port = split.port or 80
        records = lookup(split.hostname, port, type=socket.SOCK_STREAM)
        ips = {ipaddress.ip_address(record[4][0]) for record in records}
    except (OSError, ValueError, IndexError, TypeError):
        return {'status': 'DNS_LOOKUP_FAILED', 'network_access': 'DNS_ONLY_NO_RPC',
                'secrets_exposed': False}
    if not ips or len(ips) > 32:
        return {'status': 'DNS_INDETERMINATE', 'network_access': 'DNS_ONLY_NO_RPC',
                'secrets_exposed': False}
    private_only = all(bridge.private_http_host(str(ip)) for ip in ips)
    return {'status': 'PRIVATE_ONLY_AT_DNS_LOOKUP' if private_only else 'NONPRIVATE_OR_MIXED_DNS',
            'number_of_unique_addresses': len(ips),
            'all_addresses_private_policy': private_only,
            'network_access': 'DNS_ONLY_NO_RPC',
            'connection_pinned': False,
            'security_note': 'DNS result alone does not approve HTTP access or prevent DNS rebinding',
            'secrets_exposed': False}


def main():
    try:
        if not BRIDGE.is_file():
            raise RuntimeError('bridge not installed')
        spec = importlib.util.spec_from_file_location('px61bridge6542', BRIDGE)
        bridge = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(bridge)
        result = inspect(bridge)
    except Exception:
        result = {'status': 'FAIL', 'reason': 'protected configuration unavailable',
                  'network_access': 'DNS_ONLY_NO_RPC', 'secrets_exposed': False}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] in {'PRIVATE_ONLY_AT_DNS_LOOKUP', 'NONPRIVATE_OR_MIXED_DNS',
                                     'NOT_APPLICABLE'} else 1


if __name__ == '__main__':
    sys.exit(main())
