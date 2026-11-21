#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
: "${SCAVIUM_SQLITE_LOGDIR:=/tmp/scavium-impl26-sqlite-1159}"
export SCAVIUM_SQLITE_LOGDIR
printf '%s\n' '=== Attest executed SQLite JSON inventory (requires all 16 completed shards) ==='
bash scripts/verify-impl26-iter1160-json-attestation.sh
printf '%s\n' '=== Test every other Go package ==='
mapfile -t packages < <(go list ./... | grep -v '/internal/store/sqlite$')
if (( ${#packages[@]} == 0 )); then echo 'no Go packages' >&2; exit 1; fi
go test -count=1 -timeout=180s "${packages[@]}"
printf '%s\n' '=== SQLite NULL-status fail-closed regressions with race detection ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestWatcher660RejectsNullStatusOrphanAcrossRestart|TestSendingRecoveryEvidenceNullStatusDetached120)$'
printf '%s\n' '=== PASS iter1162 ==='
