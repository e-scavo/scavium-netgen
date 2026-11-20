#!/usr/bin/env bash
set -euo pipefail
go test -count=3 -timeout=300s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution109(0|1|2)|TestFencedConfirmationRejectsOverflow313|TestResolveConfirmedSignedAttemptAtomicAndFailClosed'
