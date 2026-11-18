#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter935 module verification ==='
go mod verify
printf '%s\n' '=== Iter935 journal chronology and review regression ==='
go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview935|TestReview934|TestReview931|TestReview925|TestReview924|TestReview923' -count=10 -timeout 300s
printf '%s\n' '=== Iter935 race regression ==='
go test -race ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview935|TestReview934|TestReview931' -count=2 -timeout 300s
printf '%s\n' '=== Iter935 vet ==='
go vet ./...
printf '%s\n' '=== Iter935 full suite ==='
go test -count=1 ./... -timeout 900s
