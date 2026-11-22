# SCAVIUM Faucet impl26 — iter1650–1652 (unapplied)

Base: complete iter1619 plus cumulative differential iter1620–1649. This patch is cumulative through iter1652.

## 1650 — SQLite idempotency zero normalization

Reproduced an actual regression: a persisted zero-amount claim could not be idempotently replayed when the caller omitted AmountWei (nil), despite insert normalizing nil to zero. Changed `sameIdempotentClaimIdentity` in `internal/store/sqlite/store.go` to treat nil and zero as the same amount, preserving strict comparisons for nonzero amounts. Added `TestIter1650NilAmountIdempotentReplay` covering both directions. Reproduced failing test before production fix; test PASS after fix.

## 1651 — Distinct payouts remain rejected

Added `TestIter1651NilAmountDoesNotMatchNonzeroReplay`: a nonzero replay using a previously zero-valued idempotency key is rejected and does not persist. Regression set including iter1647/1648/1650/1651 PASS with `-race`.

## 1652 — Packaging and verification

Generated cumulative differential ZIP from iter1620–1649, adding changed production file, new tests and this handoff. The package is intended to overlay the complete iter1619 tree, not a partial previous incremental. ZIP CRC and inventory checked.

A combined full normal run of SQLite and faucet exceeded the command timeout, so no global PASS is claimed. Global race, acceptance 1576, real EVM and browser checks remain pending. Contract witnesses remain at last verified 42/46; no documentary witness has been newly certified. Functional percentage remains historical 82%/18%, unverified as an objective completion metric. Do NOT apply yet.
