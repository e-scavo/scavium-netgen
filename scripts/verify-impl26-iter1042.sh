#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 120s -run 'TestCampaignWrites1042|TestCampaignCreation1042|TestDirectCampaignActivation1041' ./cmd/scavium-faucet/internal/store/sqlite
