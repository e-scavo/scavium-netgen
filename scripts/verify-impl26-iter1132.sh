#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence113[01]|TestFence108[5678]|TestAuthority112[0-9]|TestRevalidateAndEnableCampaignRequiresEnabledToken'
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence113[01]|TestFence108[5678]'
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/abuse ./cmd/scavium-faucet/internal/captcha
