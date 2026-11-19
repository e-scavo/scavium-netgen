#!/usr/bin/env bash
set -euo pipefail
go test -count=3 -timeout 180s -run 'TestVerifiedRegistration1016|TestVerifiedTokenRegistrationAtomicAndDisabled|TestVerifiedRegistrationChallengeRollbackAndReplayIter47|TestVerifiedActivation' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
