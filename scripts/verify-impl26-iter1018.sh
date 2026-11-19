#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Impl26 iter1018 verified registration fail-closed preflight ==='
go test -count=5 -timeout 180s -run 'TestVerifiedRegistration1018' ./cmd/scavium-faucet/internal/store/sqlite
echo '=== Related activation and registration regression ==='
go test -count=2 -timeout 240s -run 'TestVerifiedRegistration1018|TestActivation1015|TestCampaignActivation1017|TestCreateVerifiedTokenRegistration' ./cmd/scavium-faucet/internal/store/sqlite
echo '=== Race preflight ==='
go test -race -count=1 -timeout 240s -run 'TestVerifiedRegistration1018' ./cmd/scavium-faucet/internal/store/sqlite
