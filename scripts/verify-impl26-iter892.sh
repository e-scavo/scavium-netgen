#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter892 signed-journal / RPC boundary regressions ==='
go test -count=20 ./cmd/scavium-faucet/internal/chain -run '^TestSender892' -timeout 900s
echo '=== Iter891 cumulative verification ==='
bash scripts/verify-impl26-iter891.sh
