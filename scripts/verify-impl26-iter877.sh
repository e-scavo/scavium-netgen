#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Signed journal read/write identity and historical regressions ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(SignedRead877|PrepareSigned(870|871|872|873|875))' -timeout 900s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 900s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 900s
