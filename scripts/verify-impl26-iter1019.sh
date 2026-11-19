#!/usr/bin/env bash
set -euo pipefail
# Honors caller's offline Go environment when supplied.
go test -count=5 -timeout 120s -run 'TestVerifiedChallenge1019|TestVerifiedRegistrationChallengeRollbackAndReplayIter47|TestVerifiedRegistration1016|TestVerifiedRegistration1018' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=2 -timeout 120s -run 'Challenge|Registration' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout 120s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
