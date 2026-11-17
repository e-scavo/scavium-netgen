#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter920 manual review action authority and physical storage integrity ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestReview920' -timeout 900s
echo '=== Iter920 race and inherited review-action regression ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestReview920|TestManualReviewActionLifecycle291|TestManualReviewActionHistoryRejectsMismatchedObservation295|TestReview919)' -timeout 900s
echo '=== Iter920 inherited verification ==='
bash scripts/verify-impl26-iter919.sh
