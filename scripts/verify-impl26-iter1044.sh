#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
go test -count=5 -timeout 180s -run 'TestActivationIdentity1044|TestRevalidateAndEnableTokenSuccessAndFailure|TestRevalidateAndEnableCampaignRequiresEnabledToken|TestOwnerCampaign|TestCreateOwnerCampaign|TestUpdateOwnerCampaign' ./cmd/scavium-faucet/internal/store/sqlite
