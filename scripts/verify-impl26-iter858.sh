#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go version
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAdminChronology858|TestAdminAudit857|TestAdminQueue(855|856)' -timeout 300s
go vet ./...
go test -count=1 ./... -timeout 300s
go test -race -count=1 ./... -timeout 300s
