#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter1048 admin transitions and recovery fence (5 repetitions) ==='
go test -count=5 -timeout 120s -run 'TestAdminClaimFence1048|TestAdminCancel852|TestRecoverReceivedFence377|TestRecoverReceivedFence378|TestEnqueueFence' ./cmd/scavium-faucet/internal/store/sqlite
