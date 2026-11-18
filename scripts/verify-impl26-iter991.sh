#!/usr/bin/env bash
set -euo pipefail
go test -count=10 -timeout 120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestOwnerCampaign(985|986|988|989|990|991)'
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/chain
