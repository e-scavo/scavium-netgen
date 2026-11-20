#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAuthority112[0-7]|TestRevalidateAndEnableCampaignRequiresEnabledToken'
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAuthority112[0-7]|TestRevalidateAndEnableCampaignRequiresEnabledToken'
