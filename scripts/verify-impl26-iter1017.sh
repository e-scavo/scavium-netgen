#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Iter1017 campaign commit-boundary schedule ==='
go test -count=3 -timeout 180s -run 'TestCampaignCommitSchedule1017|TestOwnerCampaign985' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=2 -timeout 180s -run 'Test.*(Activation|Campaign|Authority|VerifiedToken|Registration)' ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/httpapi
