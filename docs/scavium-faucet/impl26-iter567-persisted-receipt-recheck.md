# PhaseX implementation 26 — iterations 565–567

- **565:** On persisted signed payout reconciliation with canonical header support, re-read the transaction receipt after the second canonical header check. Reject missing, RPC-failed, or inconsistent evidence; never requeue or rebroadcast.
- **566:** Preserve original receipt execution status in `SignedAttemptInspection.ReceiptStatus`, including insufficient-confirmation observations. Compare the second receipt's transaction hash, block hash, height, and execution status to the original observation. Regression tests exercise receipt replacement, disappearance, and RPC errors.
- **567:** Regression tests cover stable double-observation and cancellation during the second receipt read. A cancellation is a fail-closed result.

This narrows the window for inconsistent evidence; it does not make multiple RPC observations atomic, guarantee RPC honesty, or establish exclusive ownership of the payout sender. Live acceptance, restart tests, reorg tests, and single-writer fencing remain mandatory.

Go tests cannot be certified in the current build environment (Go 1.23.2; module requires Go 1.24+).
