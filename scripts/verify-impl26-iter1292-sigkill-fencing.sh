#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Keep module-cache selection portable. Caller may override GOMODCACHE.
export GOMODCACHE="${GOMODCACHE:-$(go env GOMODCACHE)}"
export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
go test -count=3 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign(1202AuthorizedClaimSIGKILLDuringSQLiteWriteThenRecover|1205StaleKilledWriterCannotResolveAuthorizedClaim|1207StaleKilledWriterCannotResolveAfterSuccessorRelease)$'
