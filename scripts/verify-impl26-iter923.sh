#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter923 parent evidence validation for empty and paginated manual-review history ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestReview923' -timeout 900s
echo '=== Iter923 race and inherited review regressions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestReview923|TestReview922|TestReview921|TestReview920|TestReview919|TestManualReviewAction)' -timeout 900s
echo '=== Iter923 inherited verification ==='
bash scripts/verify-impl26-iter922.sh
