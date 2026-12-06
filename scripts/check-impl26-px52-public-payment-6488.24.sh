#!/usr/bin/env bash
set -euo pipefail

# Focused read-only HTTP / SQLite regressions. No wallets, network broadcasts,
# RPC calls, production database writes, or general/race suite.

echo '==> PX5.2: public sent/confirmed tx hash, corruption and SQLite reopen (2 repeats)'
go test -count=2 -timeout=180s \
  -run 'TestPublicPayment6488_24|TestGetClaimNotFound' \
  ./cmd/scavium-faucet/internal/store/sqlite

echo '==> PX5.2: real HTTP handler + persisted read service (2 repeats)'
go test -count=2 -timeout=180s \
  -run 'TestHTTPPublicConfirmedPayment6488_24|TestGetClaim' \
  ./cmd/scavium-faucet/internal/httpapi

echo '==> PX5.2: existing in-memory and persisted claim API parity (2 repeats)'
go test -count=2 -timeout=180s \
  -run 'TestPersistentReadServiceGetClaim|TestInMemoryReadServiceCreateAndGetClaim|TestParity1905PersistentNilStoreGetClaim|TestParity1902PersistentGetClaimCanceled' \
  ./cmd/scavium-faucet/internal/faucet

echo 'PASS: public payment status API focal tests; no new claim, payment or VPS change'
