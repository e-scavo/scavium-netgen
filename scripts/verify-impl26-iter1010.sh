#!/usr/bin/env bash
set -euo pipefail
go test -count=3 -timeout 180s -run 'TestRenewingBatch1010|TestRenewingBatch1009|TestRenewingBatch1008|TestFence1007|TestRetryBusyFenceRenewal790' ./cmd/scavium-faucet/internal/store/sqlite
