#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Iter943 production sender subprocess crash boundary ==='
go test -count=30 ./cmd/scavium-faucet/internal/chain -run 'TestSender943|TestSender940' -timeout 180s
printf '%s\n' '=== Module integrity and static analysis ==='
go mod verify
go vet ./cmd/scavium-faucet/internal/chain
printf '%s\n' '=== Race regression ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/chain -run 'TestSender943|TestSender940' -timeout 300s
printf '%s\n' '=== Full suite ==='
go test -count=1 ./... -timeout 300s
