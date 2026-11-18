#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=10 -timeout 120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAuthority984'
go test -count=1 -timeout 150s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAuthorityActivation|TestAuthority984|TestActivationEvidence983'
go test -race -count=2 -timeout 150s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAuthority984|TestAuthorityActivation843'
go vet ./cmd/scavium-faucet/internal/store/sqlite
