#!/usr/bin/env bash
set -euo pipefail
GOMODCACHE="${GOMODCACHE:-$(go env GOMODCACHE)}" go test -count=5 -timeout 180s -run 'TestRegistrationReviewRequiresActorAndTimestamp1035|TestCampaignActivationSQLTimeGuard1035|TestCampaignScheduleWrites1034|TestReviewTokenRegistrationAtomicDuplicateRollsBack' ./cmd/scavium-faucet/internal/store/sqlite
