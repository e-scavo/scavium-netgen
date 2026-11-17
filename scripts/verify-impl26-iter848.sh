#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
command -v go
go version
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAuthorityAudit(843|844|845|846|847|848)|TestFencedRecovery(828|829|830|831|832|838|839|840|841)' -timeout 900s
go vet ./...
go test -count=1 ./... -timeout 900s
go test -race -count=1 ./... -timeout 900s
