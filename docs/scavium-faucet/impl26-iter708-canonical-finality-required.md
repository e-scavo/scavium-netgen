# Implementation 26 — internal iterations 706–708

## 706: Finality must have canonical proof

`InspectSignedAttempt` previously treated a successful/failed receipt as terminal after the required confirmation count even when the RPC client did not implement `CanonicalHeaderClient`. This could certify orphaned-chain evidence. A client lacking canonical-header capability may still report an unmined or not-yet-final receipt, but cannot return `Confirmed` or `Reverted`.

## 707: Compatibility review

The pre-existing confirmation-depth positive test is updated to use a canonical-header test client. Its noncanonical path now explicitly expects a fail-closed error. Existing canonical recheck, receipt consistency and overflow checks remain in place.

## 708: Adversarial regression

New regression tests cover both successful and reverted receipts with enough confirmations but no canonical header interface, and the valid pending-depth case. No automatic rebroadcast, nonce reuse or journal mutation was introduced.

## Validation and remaining blockers

`gofmt` and ZIP CRC/diff checks are available. Go unit/race/build tests are **not executed**: available Go 1.23.2 is below the repository's Go 1.24 requirement. This is not a production-acceptance signoff. P0: durable crash/RPC ambiguity reconciliation, cross-host signer exclusivity, EVM reorg end-to-end tests and Go 1.24+ validation.
