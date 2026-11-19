#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 120s -run 'TestCampaignAuditIntegrity1039|TestCampaign1038DirectUpdateCannotRewriteCreationHistory|TestCampaignScheduleWrites1034' ./cmd/scavium-faucet/internal/store/sqlite
