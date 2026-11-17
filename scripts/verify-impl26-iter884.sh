#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Resolution evidence, signed journal and recovery regressions ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(SignedNonce884|SignedHistory883|SignedSnapshot882|SignedRecovery881|SignedUnresolved880|SignedResolution(878|879)|SignedRead877|PrepareSigned(870|871|872|873|875))' -timeout 900s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 900s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 900s
