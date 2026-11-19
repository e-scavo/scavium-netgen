#!/usr/bin/env bash
set -euo pipefail
: "${GOMODCACHE:=/mnt/data/impl26-deps}"
export GOMODCACHE GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
go test -count=5 -timeout 180s -run 'TestActivationIdentity1044|TestRevalidateAndEnableTokenSuccessAndFailure|TestRevalidateAndEnableCampaignRequiresEnabledToken|TestOwnerCampaign|TestCreateOwnerCampaign|TestUpdateOwnerCampaign' ./cmd/scavium-faucet/internal/store/sqlite
