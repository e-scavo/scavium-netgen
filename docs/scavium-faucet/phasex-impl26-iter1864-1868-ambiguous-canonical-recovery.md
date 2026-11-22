# Iter1864–1868 — Ambiguous to canonical recovery


## Iter1864–1868 — Ambiguous signed payout through canonical recovery

- 1864–1866: new integration regression tests two successive missing receipts against the same unresolved signed attempt, then canonical resolution, then idempotent empty replay. The journal stays unresolved and the request stays sending while receipt is absent; no broadcast occurs; a single confirmation is durable after canonical recovery.
- 1867–1868: new public one-shot operator regression confirms lease cleanup after ambiguous pass, successor lease acquisition, recovery of original signed transaction, and empty replay. No broadcast or duplicate confirmation.
- Both focused tests PASS. Focused -race for 1860, 1862, 1863, 1864 and 1867 PASS (4.562s). No production changes in this pass; full acceptance and live-chain verification remain open. Historical progress remains 82%/18%; NO APLICAR.
