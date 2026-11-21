#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
export GOMODCACHE="${GOMODCACHE:-${HOME}/.cache/scavium-go-mod}"
: "${SCAVIUM_SQLITE_LOGDIR:=/mnt/data/scavium-sqlite-1241}"
python3 scripts/attest-impl26-iter1244-sqlite-contracts.py "$SCAVIUM_SQLITE_LOGDIR" docs/scavium-faucet/phasex-impl26-iter1244-sqlite-contracts.md
python3 scripts/test-attest-impl26-iter1245.py "$SCAVIUM_SQLITE_LOGDIR"
python3 scripts/attest-impl26-iter1231.py "${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-acceptance-1243}/requirements.jsonl" docs/scavium-faucet/phasex-impl26-iter1246-functional-evidence.md
go test -race -count=1 -timeout=240s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestVerifiedTokenRegistrationAtomicAndDisabled|TestDisableCampaignWithAuditAtomicRollback|TestFencedConfirmationProofRollback314)$'
go test -run '^$' ./...
echo 'PASS iter1246'
