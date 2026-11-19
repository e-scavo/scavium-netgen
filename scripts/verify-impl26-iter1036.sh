#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout 180s -run 'TestReviewRegistration1036|TestIter1033RegistrationReview|TestRegistrationReviewRequiresActorAndTimestamp1035|TestReviewTokenRegistrationAtomic' ./cmd/scavium-faucet/internal/store/sqlite
