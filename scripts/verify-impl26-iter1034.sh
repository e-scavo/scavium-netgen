#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 180s -run 'TestCampaignScheduleWrites1034|TestSetCampaignEnabledReferencesCampaignToken|TestAutoApprovedTokenCampaignCannotBeEnabledByCreateOrUpdate|TestClaimUsesCurrentCampaignBudgetNotStalePreflight' ./cmd/scavium-faucet/internal/store/sqlite
