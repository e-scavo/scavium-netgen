#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 180s -run 'TestActivation1015|TestRevalidateAndEnable|TestActivationEvidenceRecheckedBeforeCommit' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
go test -race -count=1 -timeout 180s -run 'TestActivation1015|TestRevalidateAndEnableTokenSuccessAndFailure|TestRevalidateAndEnableCampaignRequiresEnabledToken' ./cmd/scavium-faucet/internal/store/sqlite
