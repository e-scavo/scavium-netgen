#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go version
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAuthorityAudit844|TestAuthorityAudit845|TestAuthorityActivation843|TestVerifiedActivation|TestRevalidateAndEnable|TestFencedRecovery' -timeout 900s
go vet ./...
go test -count=1 ./... -timeout 900s
go test -race -count=1 ./... -timeout 900s
