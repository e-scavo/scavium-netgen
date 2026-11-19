#!/usr/bin/env bash
set -euo pipefail
go test -count=5 -timeout 180s -run 'TestCampaign1038|TestCampaignUpdatePersistence|TestReviewRegistration1036|TestRegistration1037|TestCampaignScheduleWrites1034' ./cmd/scavium-faucet/internal/store/sqlite
