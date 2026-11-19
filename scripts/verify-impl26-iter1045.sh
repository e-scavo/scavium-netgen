#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 120s -run 'TestInvitationLifecycle1045|TestCampaignAuditIntegrity1039|Test.*Invitation|Test.*Allowlist' ./cmd/scavium-faucet/internal/store/sqlite
