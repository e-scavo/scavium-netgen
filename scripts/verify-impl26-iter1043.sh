#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOMODCACHE:=/mnt/data/impl26-deps}"
export GOMODCACHE GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Impl26 iter1043 lifecycle rollback and audit boundaries ==='
go test -count=5 -timeout 120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestLifecycleRollback1043|TestCampaignAuditIntegrity1039|TestDirectCampaignActivation1041'
