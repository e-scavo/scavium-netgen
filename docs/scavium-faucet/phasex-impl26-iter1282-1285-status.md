# PhaseX implementation 26 — iterations 1282–1285

## Productive change (1282)

The administrative token create/update UI now validates decimal input before serializing the privileged request. Previously `Number('abc')`, `Number('Infinity')` or other non-finite inputs could become JSON `null`, and fractional / out-of-range ERC-20 decimals were forwarded. The UI now accepts only nonnegative safe integers, and ERC-20 requires 0..255. Explicit zero remains valid; blank input retains legacy 18. Invalid input displays an error and does not call fetch.

## Regression and compatibility (1283)

`scripts/test-impl26-iter1282-admin-invalid-decimals.js` executes the actual JS in a Node VM and tests invalid create and update calls, zero requests, and valid boundaries. Historical `scripts/test-impl26-iter1277-admin-decimals.js` remains passing. `internal/frontend/admin_decimals_iter1274_test.go` was updated to inspect the refactored expression, with actual behavior verified by the Node scripts.

## Verification (1284)

`scripts/verify-impl26-iter1284.sh` PASS: Node scripts, config/frontend Go tests, config/frontend/faucet/httpapi Go race tests, all-package compilation. No complete 893-test SQLite race re-run in this block.

## Packaging (1285)

Cumulative incremental relative to baseline 1050, built upon incremental 1281. This does not certify the 46 PhaseX acceptance requirements end-to-end. Focused evidence remains 34/46, 12 unmapped; overall historical implementation estimate remains 82%, 18% outstanding. Remaining: functional X.1–X.7 acceptance, deeper authority and campaign audit, interruption within production COMMIT, external browser/Wallet/EVM tests, and full SQLite race rerun on consolidated source. Recommendation: retain cumulative ZIP; do not apply yet.
