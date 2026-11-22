# Iter1875–1878 — Reverted receipts and operator takeover


## Iter1875–1878 — Reverted receipts and public operator successor isolation

- 1875: the one-shot public recovery operator must not confirm a canonical EVM receipt whose execution status is reverted; repeated inspection preserves signed journal and no-broadcast behavior.
- 1876: renewing operator must not confirm a deeply finalized reverted receipt; signed journal remains unresolved.
- 1877: public one-shot operator is rejected while a distinct owner holds an unexpired lease, with no payout confirmation or broadcast.
- 1878: after the owner explicitly releases its lease, a new public operator resolves the original signed attempt once; subsequent pass is idempotent and no broadcasts occur.
- New tests and selected 1869/1871/1873 regressions PASS; focused race PASS (2.296s). No production code changes; these are additional adversarial witnesses, not X.1-X.7 acceptance. Historical estimate remains 82%/18%. NO APLICAR.
