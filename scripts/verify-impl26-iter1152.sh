#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
printf '%s\n' '=== Multi-process singleton and historical recovery regressions ==='
go test -count=3 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestFence1149|TestQueueChronology859StuckSendingAndBoundaries|TestStuckSendingExcludesResolvedSignedHistoryIter104)$'
printf '%s\n' '=== Independent-process regression and race ==='
go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence(1149|1144|1145|1146|1147)'
printf '%s\n' '=== Core packages ==='
go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/abuse ./cmd/scavium-faucet/internal/captcha
printf '%s\n' '=== Cross-package compile ==='
go test -run '^$' -timeout=120s ./...
