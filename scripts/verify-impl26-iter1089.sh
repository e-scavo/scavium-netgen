#!/bin/sh
set -eu
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution1089|TestResolveConfirmedSignedAttemptAtomicAndFailClosed'
