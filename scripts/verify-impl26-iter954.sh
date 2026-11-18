#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Iter953-954 targeted boundary and finality regressions ==='
go test -count=10 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender(953ReadOnlyInspectionRejectsInvalidBoundaries|954SuccessiveFinalityReorgAndCanonicalRecovery)$'
printf '%s\n' '=== Iter953-954 race ==='
go test -race -count=1 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender(953ReadOnlyInspectionRejectsInvalidBoundaries|954SuccessiveFinalityReorgAndCanonicalRecovery)$'
printf '%s\n' '=== Vet ==='
go vet ./cmd/scavium-faucet/internal/store/sqlite
