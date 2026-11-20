#!/bin/sh
set -eu
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter1087-1088 SIGKILL reorg and successor fencing ==='
go test -count=3 -timeout=240s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence108[5-8]'
go test -race -count=1 -timeout=240s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence108[5-8]'
