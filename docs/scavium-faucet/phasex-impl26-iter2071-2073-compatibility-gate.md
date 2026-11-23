# Impl26 iterations 2071-2073 — receipt compatibility and offline verification

## 2071 — Candidate rejected after full-suite regression

A candidate strict 32-byte `Receipt.PostState` length check passed its isolated tests but broke historical signed recovery and aliased-receipt tests (`TestRecovery702PostStateMutation`, `TestWatcher690AliasedPostStateMutationRemainsPending`, `TestWatcher690StableAliasedPostStateCanConfirm`). It was **fully reverted before packaging**. No production change is shipped from this candidate.

## 2072 — Restore compatibility and verify

The original receipt validation remains unchanged. Full `internal/chain` and `internal/faucet` suites passed after rollback. Their complete race suites also passed.

## 2073 — Durable compatibility regression and repeatable gate

Added `watcher_receipt_legacy_poststate_iter2073_test.go` to preserve the established opaque `PostState` fixture contract for both successful and reverted receipts. Added `scripts/verify-impl26-iter2073-chain-faucet.sh`, which fails closed, requires the offline Go module cache and executes normal and race suites for both packages. The script passed all four runs.

This block does not certify real-chain receipt serialization, X.7 authority, finality/reorg, SQLite E2E or the full repository race suite. Before introducing a strict root-length rule, migrate the legacy adapters and validate the resulting semantics against real RPC receipts.

**Apply decision: NO APLICAR** pending broader acceptance and remaining subsystem closures.
