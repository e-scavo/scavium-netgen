#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter924 manual-review and signed journal integrity ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestReview924' -timeout 900s
echo '=== Iter924 race and review regressions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestReview924|TestReview923|TestReview922|TestReview921|TestReview920|TestReview919|TestManualReviewAction)' -timeout 900s
echo '=== Iter924 inherited verification ==='
bash scripts/verify-impl26-iter923.sh
