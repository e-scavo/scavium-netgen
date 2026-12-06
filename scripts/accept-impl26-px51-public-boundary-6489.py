#!/usr/bin/env python3
"""Read-only PX5.1 HTTPS acceptance, even if static deployment review is pending.

This does not inspect secrets, submit claims, follow redirects, or bypass TLS.
An anonymous 401 for both admin endpoints is required.
"""
import argparse
import importlib.util
import json
from pathlib import Path
import sys

MODULE = Path(__file__).with_name('scavium-faucet-deployment-preflight.py')
spec = importlib.util.spec_from_file_location('scavium_faucet_preflight', MODULE)
preflight = importlib.util.module_from_spec(spec)
spec.loader.exec_module(preflight)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--base-url', required=True)
    parser.add_argument('--expected-chain-id', required=True, type=int)
    args = parser.parse_args(argv)
    try:
        result = preflight.probe_public_boundary_6489(args.base_url, args.expected_chain_id)
    except (ValueError, TypeError, OSError):
        result = {'status': 'FAIL', 'reason': 'invalid public boundary parameters or unavailable HTTPS endpoint'}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
