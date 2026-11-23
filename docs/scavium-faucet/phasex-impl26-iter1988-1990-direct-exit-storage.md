# PhaseX Impl26 — Iter1988–1990 direct unsigned exit storage classes

This cumulative internal block adds strict storage-class validation for persisted `id`, `reason`, `token_id`, `token_symbol`, `campaign_id`, and `invitation_code` to the `validateSendingEvidence1685` boundary shared by `ReleaseUnsentClaim` and `Fail`. The intended security property is fail-closed rejection of BLOB-to-TEXT coercion before an unsigned `sending` reservation is released or retried. Regression coverage includes both transitions, unchanged state, repair and a committed cross-connection mutation.

Validation: Go 1.23.2, offline cache, focused tests PASS. General Go, race, full SQLite and integrated E2E not certified. Do not apply the cumulative WIP ZIP yet.
