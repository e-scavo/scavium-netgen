#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
printf '%s\n' '=== SQLite full inventory with exact-once coverage attestation ==='
bash scripts/verify-impl26-iter1157-shard-integrity.sh
printf '%s\n' '=== Multiprocess and activation race regressions ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^Test(Fence1153|Fence1149|RevalidateAndEnableCampaignRequiresEnabledToken)$'
printf '%s\n' '=== Cross-package compilation ==='
go test -run '^$' -timeout=180s ./...
printf '%s\n' '=== PASS iter1158 ==='
