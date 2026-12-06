#!/usr/bin/env bash
# Read-only acceptance for the EXISTING paid claim, split by vantage point.
# --external: run outside VPS/trusted admin networks (public HTTPS boundary).
# --vps: run on Faucet VPS with SQLite + trusted private RPC (paid claim).
# No deploy, admin credentials, new claim, wallet signature or SQLite writes.
set -euo pipefail
umask 077
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BASE_URL="${FAUCET_ACCEPTANCE_BASE_URL:-https://faucet.testnet.scavium.network}"
if [[ "$BASE_URL" != 'https://faucet.testnet.scavium.network' ]]; then
  echo 'FAIL: expected TESTNET HTTPS origin only; no redirects or arbitrary target' >&2
  exit 2
fi
if [[ "$#" -ne 1 ]]; then
  echo 'Usage: accept-impl26-px51-px52-live-6499.sh --external | --vps' >&2
  exit 2
fi
case "$1" in
  --external)
    if [[ ! -f "$ROOT/accept-impl26-px51-public-boundary-6489.py" ]]; then
      echo 'FAIL: PX5.1 public boundary verifier missing' >&2
      exit 2
    fi
    printf '%s\n' '==> PX5.1: PUBLIC EXTERNAL HTTPS, anonymous admin and chain ID'
    python3 "$ROOT/accept-impl26-px51-public-boundary-6489.py" \
      --base-url "$BASE_URL" --expected-chain-id 1987374788
    printf '%s\n' 'PASS: externally observed HTTPS public boundary (does not verify firewall/roles or payments)'
    ;;
  --vps)
    if [[ -z "${FAUCET_ACCEPTANCE_RPC_URL:-}" ]]; then
      echo 'FAIL: set FAUCET_ACCEPTANCE_RPC_URL privately on trusted VPS' >&2
      exit 2
    fi
    for f in accept-impl26-px52-public-history-6488.28.sh verify-scavium-faucet-confirmed-e2e.py; do
      if [[ ! -f "$ROOT/$f" ]]; then
        echo "FAIL: missing payment acceptance dependency: $f" >&2
        exit 2
      fi
    done
    printf '%s\n' '==> PX5.2: VPS existing claim SQLite/RPC/API/history and both wallet eligibility routes'
    FAUCET_ACCEPTANCE_REQUIRE_ELIGIBILITY=yes \
    FAUCET_ACCEPTANCE_VERIFIER="$ROOT/verify-scavium-faucet-confirmed-e2e.py" \
      bash "$ROOT/accept-impl26-px52-public-history-6488.28.sh"
    printf '%s\n' 'PASS: existing native payout and public history on VPS (read-only; no browser or new payout)'
    ;;
  *)
    echo 'Usage: accept-impl26-px51-px52-live-6499.sh --external | --vps' >&2
    exit 2
    ;;
esac
