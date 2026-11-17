#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter919 review identity corruption and supersession ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestReview919' -timeout 900s
echo '=== Iter919 review identity race and historical regressions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestReview919|TestManualReviewRecordsUncertainObservationWithoutPayoutMutation272|TestManualReviewInventoryPaginationAndNoMutation280)' -timeout 900s
echo '=== Iter919 inherited verification ==='
bash scripts/verify-impl26-iter918.sh
