# PhaseX implementation 26 — cumulative internal iterations 730–732

## 730: cancellation after durable journal read

The precommit reinspection now checks the context immediately after SQLite returns and while constructing its frozen snapshot. A canceled inspection cannot proceed into RPC observation.

## 731: preserve frozen evidence through reinspection

The previous precommit code copied each journal's signed bytes into `identities` and validated that snapshot, but then selected the claim from the original `records` slice. That meant the bytes used for the subsequent RPC inspection could differ from the validated copy if the original source-owned buffer changed. Selection now occurs exclusively from the already validated frozen `identities` slice.

## 732: regression coverage and cumulative verification

Added tests for canceled and missing-attempt reinspection, and documented the frozen-evidence invariant. Earlier precommit tests for unrelated journal corruption remain in place. The entire Go test suite remains unexecuted in this environment because the available toolchain is Go 1.23.2 while `go.mod` requires Go 1.24.0. Structural validation and ZIP CRC do not replace executed tests.

## Remaining X.5 acceptance

Durable restart/recovery integration, ambiguous RPC reconciliation, distributed signer exclusivity, EVM reorganization E2E, and Go 1.24+ tests/build/race. No automatic rebroadcast, nonce reuse, or journal mutation is introduced.
