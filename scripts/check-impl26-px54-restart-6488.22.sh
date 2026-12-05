#!/usr/bin/env bash
# Offline, targeted PX5.4 restart/quarantine and PX6.1 canonical regression.
# Tests use temporary SQLite fixtures and mocked RPC; NEVER send funds.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export GOPROXY="${GOPROXY:-off}"

printf '==> PX5.4: confirmed payout + two quarantines across restarts\n'
go test -count=2 -timeout=90s \
  -run '^(TestLiveRestart6488_22ConfirmedPayoutWithTwoQuarantines|TestLiveRecovery6454StrandedSendingCannotStartOrPoll|TestLiveRecoveryBindingEmptyJournalAndRepeatedPoll474|TestLiveStartupRecovery477EnabledAndDisabled)$' \
  ./cmd/scavium-faucet/internal/app

printf '==> PX5.4: post-reservation worker guard\n'
go test -count=2 -timeout=90s \
  -run '^TestWorker6488_17' ./cmd/scavium-faucet/internal/worker

printf '==> PX5.4: operator quarantine persistence and SQL barriers\n'
go test -count=2 -timeout=90s \
  -run '^TestOperatorQuarantine6488_16(PermanentRecipientContainment|GuardDriftStopsOpen|LiveFenceCannotBeBypassed)$' \
  ./cmd/scavium-faucet/maintenance/sending-quarantine

printf '==> PX6.1: Besu canonicality, reorg and watcher busy handling\n'
go test -count=2 -timeout=90s \
  -run '^(TestWatcher6488_19.*|Test648818WatcherAcceptsPublishedBesuHashNotGenericHeaderHash|TestWatcherRechecksReceiptBeforeTerminalTransitionIter110|TestWatcherRevertedReceiptRequiresConfirmationsIter105)$' \
  ./cmd/scavium-faucet/internal/chain

go test -count=2 -timeout=90s \
  -run '^(TestTerminal6488_20.*|TestFencedRecovery816ReorgAfterObservationThenRecover)$' \
  ./cmd/scavium-faucet/internal/store/sqlite

printf '==> PX5.2/PX5.4: read-only payment evidence, exact quarantines\n'
python3 -m unittest -q scripts/test-verify-scavium-faucet-confirmed-e2e.py
printf 'PASS: offline focal regression matrix; no wallet, RPC broadcast, or VPS changes\n'
