# PhaseX implementation 26 — incremental 763–765

## Scope

- 763: reject confirmed evidence with block number zero at the public resolution boundary.
- 764: compare receipt gas used with the gas limit cryptographically bound to the persisted signed transaction, before mutating any SQLite state.
- 765: exercise a real SQLite close/reopen, rejection of invalid receipt evidence, atomic positive resolution, second reopen, and idempotent duplicate rejection.

The positive restart test verifies that request status, resolved signed journal, and the single confirmed transaction survive reopening. No RPC calls, automatic retries, nonce recycling or rebroadcast are introduced.

## Verification status

Static formatting and cumulative archive integrity checked in the authoring environment. Go 1.24+ tests, race, and live EVM end-to-end are intentionally deferred to the agreed application checkpoint. This test is a SQLite persistence integration test, not a full RPC-based recovery E2E.

## Pending

RPC ambiguity/reorganizations, distributed signer exclusivity, complete production recovery E2E, Go/race acceptance and remaining PhaseX streams. Percentages remain PhaseX 82%, X.5 97% pending acceptance.
