#!/usr/bin/env bash
# Read-only acceptance of the previously confirmed 1 SCAV payment (6488.25).
# Does not change the service, database, nonce, RPC configuration or payouts.
set -euo pipefail
umask 077
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VERIFIER="${FAUCET_ACCEPTANCE_VERIFIER:-${ROOT}/verify-scavium-faucet-confirmed-e2e.py}"
DATABASE="${FAUCET_ACCEPTANCE_DATABASE:-/var/lib/scavium-faucet/scavium-faucet.db}"
if [[ -z "${FAUCET_ACCEPTANCE_RPC_URL:-}" ]]; then
  echo 'FAIL: set FAUCET_ACCEPTANCE_RPC_URL to the trusted primary RPC' >&2
  exit 2
fi
if [[ -z "${FAUCET_ACCEPTANCE_SECONDARY_RPC_URL:-}" ]]; then
  echo 'FAIL: set FAUCET_ACCEPTANCE_SECONDARY_RPC_URL to a separately operated, independently verified RPC' >&2
  exit 2
fi
if [[ ! -f "$VERIFIER" ]]; then
  echo 'FAIL: verifier script missing; copy both 6488.25 scripts together' >&2
  exit 2
fi
# Plain HTTP is opt-in ONLY when both RPC paths are on trusted private networks.
args=()
if [[ "${FAUCET_ACCEPTANCE_TRUSTED_HTTP_RPC:-}" == 'yes' ]]; then
  args+=(--allow-http-rpc)
fi
exec python3 "$VERIFIER" \
  --database "$DATABASE" \
  --claim-id claim_e982cdf56e6c1377e70b66174e33d115 \
  --expected-tx-hash 0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497 \
  --expected-recipient 0xC59cb44013B6671fe4d11A4257053d944Caa5aBB \
  --expected-sender 0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4 \
  --expected-block 8980223 \
  --expected-chain-id 1987374788 \
  --expected-amount-wei 1000000000000000000 \
  --expect-quarantines 2 \
  --expected-quarantine claim_2d8e9d6bf2ab8e82844cd85625349dff:0xDd8889b868eDb8f11559f408AeCF923fbf78429A \
  --expected-quarantine claim_69294b98a7c5be57ddd06eae23e2011f:0x17B7f716Ad269fA2aeCBBe0ED3fB858f892A0639 \
  --min-confirmations 12 \
  --base-url https://faucet.testnet.scavium.network \
  --require-public-api \
  --require-secondary-rpc \
  "${args[@]}"
