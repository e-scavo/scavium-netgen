#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter925 signed journal identity integrity ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestReview925' -timeout 900s
echo '=== Iter925 race and review regressions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestReview925|TestReview924|TestReview923|TestReview922|TestReview921|TestReview920|TestReview919)' -timeout 900s
echo '=== Iter925 inherited verification ==='
bash scripts/verify-impl26-iter924.sh
