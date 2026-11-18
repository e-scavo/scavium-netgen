#!/usr/bin/env bash
set -euo pipefail
go test -count=3 -timeout 90s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestExclusiveReservation(996|997)|TestExclusivePayoutReservationBlocksOtherSendingIter95|TestExclusivePayoutReservationBlocksAfterRestartIter95'
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/chain
