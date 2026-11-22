# Iter1837–1838: bounded SQLite listing precision


## Iter1837–1838 — Precision-safe bounded SQLite listings

- Iter1837: replaced eleven `CAST(... AS REAL)` fractional-second sorting expressions in `store.go` with nine-character zero-padded decimal fractions. The unixepoch whole-second normalization and original stable ID tie-breakers remain unchanged. This covers bounded claim, admin queue, blocklist, campaign, and other listings; only targeted claim and admin queue paths are tested here.
- Iter1837: adversarial claim pagination by address and administrator, with adjacent nanoseconds and timezone offsets, PASS.
- Iter1838: bounded admin queue LIMIT 1 adversarial timestamp tie-break PASS.
- Offline Go 1.23.2 selected tests Iter1835–1838 PASS normal and -race. No full package/integration certification; historical estimate 82% implemented, 18% pending. NO APLICAR.
