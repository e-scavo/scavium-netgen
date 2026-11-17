#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter922 complete manual-review action timeline and pagination ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestReview922' -timeout 900s
echo '=== Iter922 race and inherited review regressions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestReview922|TestReview921|TestReview920|TestReview919|TestManualReviewAction)' -timeout 900s
echo '=== Iter922 inherited verification ==='
bash scripts/verify-impl26-iter921.sh
