#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
logdir="${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-acceptance-1235}"
mkdir -p "$logdir"
go test -json -count=1 -timeout=240s ./cmd/scavium-faucet/internal/{admin,chain,faucet,httpapi} > "$logdir/requirements.jsonl"
python3 scripts/attest-impl26-iter1231.py "$logdir/requirements.jsonl" "$logdir/requirements.md"
python3 scripts/test-attest-impl26-iter1234.py "$logdir/requirements.jsonl" "$logdir"
go test -race -count=1 -timeout=240s ./cmd/scavium-faucet/internal/{admin,chain,faucet,httpapi} -run '^(TestPhaseXInMemoryRegistrationSharedReviewAndDuplicate|TestInMemoryAdminServiceRegistrationApprovalRejectsDuplicateDynamicToken|TestInMemoryOwnerCampaignRequiresOwnedToken|TestSQLiteReadAdminServiceRollsBackCampaignDisableWhenAuditFails|TestValidateChainIDMatch|TestValidateChainIDMismatch|TestVerifyERC20Role)$'
go test -run '^$' ./...
printf '%s\n' '=== PASS iter1235 ==='
