#!/usr/bin/env bash
# Iter2103: offline integration acceptance probes. These are NOT E2E certification.
set -euo pipefail
export GOMODCACHE="${GOMODCACHE:-/mnt/data/scavium-work/gomod}"
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
sqlite='./cmd/scavium-faucet/internal/store/sqlite'
chain='./cmd/scavium-faucet/internal/chain'
go test -count=1 -timeout=180s "$sqlite" -run 'Test(Recovery913|Fence1153|Prepare1437Independent|Recovery1210|Recovery1211|Journal1180|Journal1181|ObservedTerminalCrossHandle)'
go test -count=1 -timeout=180s "$chain" -run 'TestAuthority(1103|1117|1030|1104|1114|1028)'
