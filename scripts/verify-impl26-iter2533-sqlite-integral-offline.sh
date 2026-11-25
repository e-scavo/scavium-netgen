#!/usr/bin/env bash
# Offline full SQLite package validation. Does not access RPC, blockchain or wallet.
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="${IMPL26_SQLITE_LOG_DIR:-$ROOT/.impl26-sqlite-integral}"
TIMEOUT="${IMPL26_SQLITE_TIMEOUT:-1800s}"
mkdir -p "$OUT"
cd "$ROOT" || exit 1
printf 'go version: '; go version
printf 'timeout: %s\n' "$TIMEOUT"
printf 'log: %s\n' "$OUT/go-test.log"
set +e
go test -count=1 -timeout "$TIMEOUT" ./cmd/scavium-faucet/internal/store/sqlite > "$OUT/go-test.log" 2>&1
status=$?
set -e
printf '%s\n' "$status" > "$OUT/exit-code.txt"
sha256sum "$OUT/go-test.log" > "$OUT/go-test.log.sha256"
cat "$OUT/go-test.log"
printf 'exit-code=%s\n' "$status"
exit "$status"
