#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter903 non-text signed identity startup regression ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSendingRecoveryInspectorRejectsNonTextSignedIdentity209$' -timeout 900s
# echo '=== Iter903 full project suite ==='
# go test -count=1 ./... -timeout 900s
echo '=== Iter902 and earlier chained verification ==='
bash scripts/verify-impl26-iter902.sh
