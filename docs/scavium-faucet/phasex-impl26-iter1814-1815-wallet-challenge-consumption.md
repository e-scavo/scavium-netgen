# PhaseX impl26 — Iterations 1814–1815: wallet challenge consumption parity

## 1814 Registration challenge

The registration writer previously used SQLite `julianday()` to check challenge expiration. SQLite date arithmetic rounds fractional seconds and cannot enforce nanosecond boundaries. It now reads the persisted RFC3339 instants within the same transaction and validates both the caller verification time and actual server time. The conditional UPDATE retains single-use atomicity. The commit-time validation remains intact.

Witness: `TestRegistrationChallenge1814OffsetAndReplay`, focused PASS.

## 1815 Claim challenge

The claim writer had the same pre-consumption precision issue. It now validates the persisted timestamps under its pinned SQLite transaction before a conditional single-use UPDATE. Existing commit-time checks remain in place, and invalid challenges roll back budget and claim changes. Selected Wallet regressions PASS; dedicated end-to-end claim witness and full suite remain pending.

## Validation and scope

Focused `go test` on 1813, 1814 and 1020/1021/1025/1026 selectors PASS. A complete SQLite suite was attempted but timed out; do not claim full suite PASS. No real blockchain or wallet network calls were performed. No percentage increase is credited.
