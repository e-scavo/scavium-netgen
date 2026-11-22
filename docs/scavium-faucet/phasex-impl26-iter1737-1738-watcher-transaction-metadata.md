# PhaseX Impl26 — iterations 1737–1738

## Production correction (1737)

`ListPendingTransactions` now inspects the `value_wei` and `token_decimals` columns for every `sent` transaction in the same SQLite read snapshot used to select the watcher page. The inspection runs before the RPC-facing result is returned, including evidence beyond `LIMIT`. Amounts must be canonical base-10 integers, nonnegative and within the EVM uint256 bound; decimals must fit uint8. A corrupt row fails the entire inventory rather than returning a partial page.

## Regression and validation (1738)

`TestWatcher1737RejectsGlobalCorruptTransactionMetadata` covers negative, noncanonical, nonnumeric and oversized amounts, plus negative and oversized decimals, always placing the corrupt record outside a `LIMIT 1` page.

- Targeted watcher regressions: PASS.
- Targeted watcher and Ack regressions with `-race -count=2`: PASS.
- Config, chain and frontend tests: PASS.
- Complete SQLite package was attempted but exceeded the execution time available; **not certified** on this accumulation.
- Global normal/race and offline 1576 acceptance: not certified.

## Deployment

This file belongs to the cumulative differential overlay on the full installed 1619 baseline. Do not apply until the user requests the consolidated application.
