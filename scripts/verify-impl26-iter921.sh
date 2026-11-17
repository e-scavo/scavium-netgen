#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter921 physical audit identity and parent chronology ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestReview921' -timeout 900s
echo '=== Iter921 race and inherited review regressions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestReview921|TestReview920|TestReview919)' -timeout 900s
echo '=== Iter921 inherited verification ==='
bash scripts/verify-impl26-iter920.sh
