#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter931 signed journal integrity regressions (10 repetitions) ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview(925|931)' -timeout 300s
printf '%s\n' '=== Iter931 signed journal integrity race ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview(925|931)' -timeout 300s
printf '%s\n' '=== Iter931 module verification and vet ==='
go mod verify
go vet ./...
printf '%s\n' '=== Iter931 full suite ==='
go test -count=1 ./... -timeout 900s
