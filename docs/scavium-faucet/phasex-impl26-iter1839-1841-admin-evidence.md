# Iter1839–1841: admin evidence precision and integrity


## Iter1839–1841 — Admin audit and blocklist chronology plus selected audit evidence integrity

- Iter1839: adversarial bounded `ListAdminAudit` with adjacent nanoseconds, reversed ID ordering and timezone offsets. PASS.
- Iter1840: adversarial `ListAdminBlocklist` with adjacent nanoseconds and timezone offsets. PASS.
- Iter1841: `ListAdminAudit` rejects selected persisted audit rows whose timestamps are not valid nonzero RFC3339Nano instants, returning no partial list and preserving corrupt source evidence for inspection. Legacy valid offsets remain accepted. PASS. This check is limited to selected rows; it is not a whole-table audit.
- Go 1.23.2 offline selected normal tests PASS; selected `-race` tests PASS (1.877s). Full repository and contract X.1-X.7 remain unverified. Historical 82% implemented / 18% pending, no new contractual closure. NO APLICAR.
