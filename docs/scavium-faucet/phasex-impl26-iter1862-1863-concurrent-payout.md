# Iter1862-1863 — Concurrent signed payout recovery


## Iter1862-1863 — Concurrent successor commit and absent receipt durability

- Iter1862: two independent SQLite connections race to confirm one signed payout using the same valid fencing generation; exactly one commits, one confirmation proof and one signed journal row remain. Focused test PASS.
- Iter1863: missing canonical transaction receipt leaves claim `sending`, journal unresolved, zero confirmation proofs and zero broadcasts. The initial test had an incorrect table name; corrected before verification. Focused test PASS.
- Focused -race on 1860, 1862 and 1863 PASS (3.186s). No production changes; additional crash windows and end-to-end acceptance remain open. Historical 82%/18%; NO APLICAR.
