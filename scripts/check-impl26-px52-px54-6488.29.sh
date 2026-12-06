#!/usr/bin/env bash
# Offline focal PX5.2 public claim + history and PX5.4 read failover; no VPS or payout.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
echo '==> 6488.26 browser polling and historical wallet/resume regression'
node --check cmd/scavium-faucet/internal/frontend/web/static/faucet.js
for test in \
  scripts/impl26/test-public-claim-polling-6488.26.cjs \
  scripts/impl26/test-public-claim-resume-6407.cjs \
  scripts/impl26/test-public-claim-retry-6393.cjs \
  scripts/impl26/test-public-claim-session-6403.cjs \
  scripts/impl26/test-public-wallet-flow-6356.cjs \
  scripts/impl26/test-public-wallet-6963-6368.cjs; do
  node "$test"
done
echo '==> 6488.28 read-only SQLite/RPC/API/history verifier (2 passes)'
python3 -m py_compile scripts/verify-scavium-faucet-confirmed-e2e.py scripts/test-verify-scavium-faucet-confirmed-e2e.py
python3 scripts/test-verify-scavium-faucet-confirmed-e2e.py -q
python3 scripts/test-verify-scavium-faucet-confirmed-e2e.py -q
echo '==> 6488.28 public-history operator wrapper gate'
set +e
output="$(env -u FAUCET_ACCEPTANCE_RPC_URL bash scripts/accept-impl26-px52-public-history-6488.28.sh 2>&1)"
code=$?
set -e
if [[ "$code" != 2 || "$output" != *'set FAUCET_ACCEPTANCE_RPC_URL'* ]]; then
  echo 'FAIL: wrapper must reject missing RPC before any network access' >&2
  exit 1
fi
echo '==> 6488.27 SQLite / API and 6488.29 watcher failover focal Go (2 passes)'
go test -count=2 -timeout=180s \
  -run 'TestPublicHistory6488_27|TestPublicPayment6488_24' \
  ./cmd/scavium-faucet/internal/store/sqlite
go test -count=2 -timeout=180s \
  -run 'TestPublicHistoryHTTP6488_27|TestHTTPPublicConfirmedPayment6488_24' \
  ./cmd/scavium-faucet/internal/httpapi
go test -count=2 -timeout=180s \
  -run 'TestWatcherReadCycle6488_29|TestWatcherReadCycle6396|TestWatcherReadHTTP6392|TestReadFallback6388|TestReadFallback6389|TestReadFallback6390' \
  ./cmd/scavium-faucet/internal/chain
echo 'PASS: offline focal PX5.2 / PX5.4; no real claims or VPS changes'
