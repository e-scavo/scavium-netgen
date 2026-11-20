#!/bin/sh
set -eu
go test -count=3 -timeout=240s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution1089|TestResolution1090|TestResolveConfirmedSignedAttemptAtomicAndFailClosed'
