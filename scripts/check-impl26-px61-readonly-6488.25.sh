#!/usr/bin/env bash
# Offline focal regression only. Never contacts a real RPC or the VPS.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
echo '==> PX6.1 6488.25 Python acceptance gate (two passes)'
python3 -m py_compile scripts/verify-scavium-faucet-confirmed-e2e.py scripts/test-verify-scavium-faucet-confirmed-e2e.py
python3 scripts/test-verify-scavium-faucet-confirmed-e2e.py -q
python3 scripts/test-verify-scavium-faucet-confirmed-e2e.py -q
echo '==> PX6.1 6488.25 operator wrapper requires two RPC URLs'
set +e
output="$(env -u FAUCET_ACCEPTANCE_RPC_URL -u FAUCET_ACCEPTANCE_SECONDARY_RPC_URL \
  bash scripts/accept-impl26-px61-dual-rpc-6488.25.sh 2>&1)"
status=$?
set -e
if [[ "$status" != 2 || "$output" != *'set FAUCET_ACCEPTANCE_RPC_URL'* ]]; then
  echo 'FAIL: wrapper must reject missing primary RPC without touching SQLite' >&2
  exit 1
fi
set +e
output="$(env -u FAUCET_ACCEPTANCE_SECONDARY_RPC_URL FAUCET_ACCEPTANCE_RPC_URL=https://primary.invalid \
  bash scripts/accept-impl26-px61-dual-rpc-6488.25.sh 2>&1)"
status=$?
set -e
if [[ "$status" != 2 || "$output" != *'set FAUCET_ACCEPTANCE_SECONDARY_RPC_URL'* ]]; then
  echo 'FAIL: wrapper must reject missing secondary RPC without touching SQLite' >&2
  exit 1
fi
bash -n scripts/accept-impl26-px61-dual-rpc-6488.25.sh scripts/check-impl26-px61-readonly-6488.25.sh
echo 'PASS: offline read-only operator gate; production and VPS not touched'
