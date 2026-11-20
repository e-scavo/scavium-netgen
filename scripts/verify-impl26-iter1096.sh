#!/usr/bin/env bash
set -euo pipefail
# Iter1095-1096: impossible receipt gas cannot resolve a signed payout.
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution109(3|4|5|6)|TestResolveConfirmedSignedAttemptAtomicAndFailClosed'
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution109(5|6)'
