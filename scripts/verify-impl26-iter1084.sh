#!/usr/bin/env bash
set -euo pipefail
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence108(0|1|2|3|4)'
