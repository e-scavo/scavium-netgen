#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== 1180-1181 independent connection signed journal recovery ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestJournal118(0|1)'
printf '%s\n' '=== 1178 campaign reservation and historical journal reconciliation ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestCampaign1178|TestReconcileDurableJournalRecovery86|TestSignedAttemptDurableFailClosedAndAck)'
printf '%s\n' '=== all packages compilation ==='
go test -run '^$' -timeout=180s ./...
