# PhaseX implementation 26 - Iter888: restart / RPC / fence integration

Base: full iter864 + cumulative iter865-888. Implementation remains 26.

## Added integration scenarios

- `TestRecovery888AmbiguousRPCAcrossTwoPhysicalRestarts`: reopen the physical SQLite database after an `ethereum.NotFound` receipt, reopen again after a provider outage, then accept only the canonical receipt matching the durable signed hash. Verify the unresolved journal survives uncertainty, no RPC sends occur, confirmation proof is unique, and subsequent preflight is idempotent.
- `TestRecovery888IndependentHandleCannotStealLiveFence`: a second SQLite connection cannot acquire a worker recovery fence held by the first, and an uncertain receipt remains unresolved even after the fence is released.

These tests cover existing production paths; this iteration does not change RPC emission or payment state machine behavior. No claim of successful Go test execution is made until run with the repository's required Go toolchain. The test scripts remain cumulative.

## Open P0 items

1. Run `bash scripts/verify-impl26-iter888.sh` with Go 1.24+ and investigate failures before applying.
2. Extend fault-injection at crash boundaries between durable signing, RPC submission and final receipt recording.
3. Validate cross-process lease expiration and renewal during blocked canonical RPC.
4. Verify reorg/finality authority and no-double-payout across full worker lifecycle.
5. Run race suite and chain E2E tests.

Application recommendation: defer until an accepted functional block is available.
