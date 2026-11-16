# Implementation 26 — iterations 697–699: signed recovery canonical recheck

## Scope

The read-only `InspectSignedAttempt` path now re-reads the receipt and canonical header when the chain client supports canonical headers, then rechecks the chain height before returning evidence that can authorize a durable reconciliation. A first receipt is deep-snapshotted before further RPC reads to defend against mutable aliasing. Changes in receipt identity, status, gas, metadata, logs, canonical header or confirmation depth fail closed. A second `NotFound` is ambiguous and does not certify the transaction as absent or authorize rebroadcast.

- 697: snapshot and independent second receipt/header observations for signed recovery.
- 698: second height check and cancellation/error propagation, no terminal mutation or retry.
- 699: regression tests for stable and changed observations; cumulative packaging and audit.

## Limitations

This improves read-only evidence for clients supporting `CanonicalHeaderClient`. Legacy clients without canonical headers retain their earlier inspection behavior; they must not be used as authoritative production reconciliation sources. Cross-host signer exclusivity, full crash/restart E2E, chain reorg integration, Go >=1.24 build/race/tests and operational acceptance remain outstanding. No production deployment recommendation.
