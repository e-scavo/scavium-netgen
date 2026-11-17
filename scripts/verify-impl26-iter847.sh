#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if ! go version | grep -Eq 'go1\.(2[4-9]|[3-9][0-9])\.'; then
  echo 'ERROR: Go >= 1.24 required' >&2
  exit 2
fi
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAuthorityAudit(843|844|845|846|847)' -timeout 900s
go vet ./...
go test -count=1 ./... -timeout 900s
go test -race -count=1 ./... -timeout 900s
