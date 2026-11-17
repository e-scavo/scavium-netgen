#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Iter929 canonical recovery matrix (10 repetitions) ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery914FailClosedEvidenceMatrixAcrossPhysicalReopen$' -timeout 900s
printf '%s\n' '=== Iter929 canonical recovery matrix race (3 repetitions) ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery914FailClosedEvidenceMatrixAcrossPhysicalReopen$' -timeout 900s
printf '%s\n' '=== Iter929 full suite ==='
go test -count=1 ./... -timeout 900s
