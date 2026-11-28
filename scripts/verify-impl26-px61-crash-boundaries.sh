#!/usr/bin/env bash
# Impl26: focused PX6.1 crash/commit acceptance. No full SQLite or race suite.
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ "$(go env GOOS)" != linux ]]; then
  echo 'SKIP: process-kill acceptance requires Linux' >&2
  exit 2
fi
printf '%s\n' 'PX6.1: process death at reconciliation commit boundaries, recovery and handoff'
go test ./cmd/scavium-faucet/internal/store/sqlite \
  -run '^TestBroadcast(2720SIGKILLBeforeAndAfterConfirmationCommit|3901KillAfterHandoffSuccessorReconciles|3898ConcurrentProcessesSingleReconciliation|3895|3896)' \
  -count="${PX61_COUNT:-2}" -timeout="${PX61_TIMEOUT:-180s}" -v
