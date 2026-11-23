#!/usr/bin/env bash
set -euo pipefail
# Iter2107: cross-handle Ack/reconciliation ownership and successor fencing.
# Offline dependency settings may be supplied by the caller.
go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck210[67]'
go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck210[67]'
