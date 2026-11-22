# Impl26 1671-1673: queued reservation chronology

- 1671: Reproduced an invalid queued claim with future `created_at` and `updated_at` being ignored while another claim was reserved. Corrected `validateLegacyQueuedClaim869` to fail closed on future lifecycle timestamps, validating every queued row before reservation.
- 1672: Added future `updated_at` with valid past creation regression. The rejection is atomic. The future `next_attempt_at` retry schedule remains a distinct, permitted field.
- 1673: Focused `Dequeue` regressions PASS under normal and race Go 1.23.2 offline testing. Full SQLite suite attempted but did not finish within the available execution time; it is NOT marked PASS. No on-chain tests run.

The new check uses the process wall clock; it does not establish trusted time synchronization across hosts. No changes to Go version or dependencies.
