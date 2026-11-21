#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
: "${SCAVIUM_SQLITE_LOGDIR:=/mnt/data/scavium-sqlite-1241}"
printf '%s\n' '=== SQLite 16-shard exact JSON attestation ==='
bash scripts/verify-impl26-iter1160-json-attestation.sh
printf '%s\n' '=== Functional 569-test exact manifest and 28/46 evidence ==='
logdir="${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-acceptance-1243}"
mkdir -p "$logdir"
go test -json -count=1 -timeout=240s ./cmd/scavium-faucet/internal/{admin,chain,faucet,httpapi} > "$logdir/requirements.jsonl"
python3 scripts/attest-impl26-iter1231.py "$logdir/requirements.jsonl" "$logdir/requirements.md"
python3 scripts/test-attest-impl26-iter1234.py "$logdir/requirements.jsonl" "$logdir"
printf '%s\n' '=== Focused race: canonical proof and new X.7 evidence ==='
go test -race -count=1 -timeout=240s ./cmd/scavium-faucet/internal/chain -run '^(TestVerifyERC20Owner|TestAuthority1032MetadataRecheckedBeforeEvidence|TestAuthority1109DoesNotFallbackAfterOwnerRPCFailure|TestAuthority972CancelAtLastMetadataRPCFailsClosed)$'
go test -race -count=1 -timeout=240s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery122[045]'
go test -run '^$' ./...
printf '%s\n' '=== PASS iter1243 ==='
