#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
command -v go
go version
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAdminSignedHistory851|TestAdminRetry850|TestAdminCancellation849|TestAuthorityAudit' -timeout 900s
go vet ./...
go test -count=1 ./... -timeout 900s
go test -race -count=1 ./... -timeout 900s
