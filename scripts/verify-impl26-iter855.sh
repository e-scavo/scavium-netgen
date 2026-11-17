#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAdminQueue855|TestAdminBlocklist854|TestAppendAdminAudit853|TestAdmin(Cancel852|DirectClaimWrites852|SignedHistory851|Retry850|Cancellation849)'
go vet ./...
go test -count=1 ./... -timeout 300s
go test -race -count=1 ./... -timeout 300s
