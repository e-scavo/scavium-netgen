# Iter1846 — Direct signed validator


## Iter1846 — Direct signed attempt validator chronology

- `validateStoredSignedAttempt` now rejects zero/pre-2000 `PreparedAt` even when called outside the full-journal preflight. This is defense-in-depth for direct signed-attempt consumers, not a new recovery protocol.
- Adversarial `TestSignedAttempt1846DirectValidatorRejectsPreEVM` covers year zero and 1999; selected journal, fencing and chronology regressions PASS; focused `-race` PASS.
- A proposed change to enforce expiry-bearing tokens on renewal/release/validation was REVERTED after two legacy fencing regressions failed: existing lease semantics intentionally retain generation/owner across renewal and require a broader contract change. No untested fencing change included.
- Historical completion 82%/18%; multiprocess recovery, X.7, finality/reorg, full suite and X.1-X.7 acceptance still open. NO APLICAR.
