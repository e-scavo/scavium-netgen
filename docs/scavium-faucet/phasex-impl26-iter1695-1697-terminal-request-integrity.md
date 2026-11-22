# Impl26 iterations 1695-1697: terminal request integrity

## Scope

The receipt/terminal transition now verifies persisted request identity, positive canonical decimal `amount_wei`, nonnegative retry count and valid nonfuture `created_at` inside the same SQL transaction that updates the request and transaction. A failed check rolls back both terminal writes.

The check intentionally uses the original `created_at` and immutable payout fields, not the `updated_at` that the terminal transition itself just rewrites. Additional prewrite chronology validation remains a separate potential hardening task.

## Regression evidence

- `TestTerminal1695RejectsCorruptSentClaim`: invalid amount, retries, creation time and ID.
- `TestTerminal1696AllRoutesRollbackOnCorruptAmount`: observed and compatibility confirm/fail paths.
- Focused terminal, observed, receipt and signed-journal tests PASS.
- Focused `-race -count=2` PASS.
- `config`, `chain`, `frontend` packages PASS.

## Remaining acceptance

Full SQLite, global `go test ./...`, global race and offline 1576 acceptance are not certified by these focused tests. The installed baseline remains iteration 1619; this ZIP is cumulative and not yet recommended for deployment.
