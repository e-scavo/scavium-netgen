#!/bin/sh
set -eu
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter1085-1086 SIGKILL recovery and successor election ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence108[56]'
go test -race -count=1 -timeout=240s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence108[56]'
