#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
logdir="${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-acceptance-1232}"
mkdir -p "$logdir"
log="$logdir/requirements.jsonl"
report="$logdir/requirements.md"
go test -json -count=1 -timeout=180s ./cmd/scavium-faucet/internal/{admin,chain,faucet,httpapi} > "$log"
python3 scripts/attest-impl26-iter1231.py "$log" "$report"
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/{admin,chain,faucet,httpapi} -run '^(TestAdminRequiresToken|TestWalletChallengeEndpoint|TestAuthority1027RejectsDelegatedAndPush0ProxyBytecode|TestSQLiteReadAdminServiceRollsBackCampaignCreateWhenAuditFails)$'
go test -run '^$' ./...
printf '%s\n' '=== PASS iter1232 ==='
