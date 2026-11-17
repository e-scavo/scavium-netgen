#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter893 concurrent sender fail-stop regressions ==='
go test -count=20 -race ./cmd/scavium-faucet/internal/chain -run '^TestSender893' -timeout 900s
echo '=== Iter892 cumulative verification ==='
bash scripts/verify-impl26-iter892.sh
