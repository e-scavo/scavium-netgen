# Implementation 26 / iteration 1041 — catalog activation guard

## Productive changes
- Direct `SetCampaignEnabled` refuses enabling a campaign when its token exists in the faucet catalog and is disabled. The condition is part of the SQLite `UPDATE`, avoiding a read/write race. Native campaigns without catalog entries retain their previous behavior.
- `SetCampaignEnabled` and `SetFaucetTokenEnabled` reject nil stores, nil/cancelled contexts, and blank IDs before attempting SQL writes.

## Verification
- New regression tests: disabled catalog token prevents campaign activation; re-enabling the catalog token restores the supported native path; nil/cancelled contexts fail closed.
- Focused regression group: three repetitions PASS.
- `internal/chain` and `internal/admin` package tests: PASS.
- Full SQLite suite: attempted, timed out in execution environment; **not certified**.
- No real EVM transactions performed.

## Remaining
- The direct creation and update routes and verified ERC20 activation require an integrated acceptance matrix. Global and race suites not certified in this iteration. Preserve implementation 26; do not apply this incremental as a completed PhaseX release.
