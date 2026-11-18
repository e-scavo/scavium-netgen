#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter932 module verification ==='
go mod verify
printf '%s\n' '=== Iter932 journal review integrity (10 repetitions) ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview(925|931)' -timeout 300s
printf '%s\n' '=== Iter932 journal review integrity race ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview(925|931)' -timeout 300s
printf '%s\n' '=== Iter932 vet ==='
go vet ./...
printf '%s\n' '=== Iter932 complete suite ==='
go test -count=1 ./... -timeout 900s
