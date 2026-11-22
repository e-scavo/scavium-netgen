# Iter1909–1911 — Token and budget cancellation


## Iter1909–1911 — Token status and budget cancellation

- Iter1909: PersistentReadService.tokenStatuses checks cancellation during each token materialization and before returning a successful result.
- Iter1910: dailyBudgetStatus honors cancellation on the nil-store fast path.
- Iter1911: dailyBudgetStatus checks cancellation after the storage adapter returns a daily usage amount, before producing budget results.
- New tests: parity_budget_iter1909_1911_test.go validates canceled token status and nil-store budget.
- Verified: internal/faucet, internal/chain and internal/admin PASS with -race. A full go test ./... run was attempted but timed out and is NOT certified. No acceptance witnesses certified. Historical estimate 82%; NO APLICAR.
