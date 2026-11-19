#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 180s -run 'TestDirect.*1041|TestSetCampaignEnabledReferencesCampaignToken|TestAutoApprovedTokenCampaignCannotBeEnabledByCreateOrUpdate|TestRoleApprovedTokenCannotBeActivatedWithoutRevalidation|TestCampaignActivationSQLTimeGuard1035' ./cmd/scavium-faucet/internal/store/sqlite
