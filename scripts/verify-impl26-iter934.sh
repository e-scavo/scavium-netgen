#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter934 module verification ==='
go mod verify
printf '%s\n' '=== Iter934 semantic journal chronology regression (10 repetitions) ==='
go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview934|TestReview931|TestReview925' -count=10 -timeout 300s
printf '%s\n' '=== Iter934 focused race regression ==='
go test -race ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview934|TestReview931' -count=2 -timeout 300s
printf '%s\n' '=== Iter934 vet ==='
go vet ./...
printf '%s\n' '=== Iter934 full suite ==='
go test -count=1 ./... -timeout 900s
