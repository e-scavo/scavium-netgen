# Implementation 26 — Internal iterations 475–477

## 475 — Remove unfenced startup mutation

The live startup previously invoked `ReconcileConfirmedSignedTransactions` (without a renewable lease), then later ran the fenced worker preflight. This ordering allowed signed-journal mutation before the recovery fence. Replace it with a single startup recovery entrypoint that delegates to the fenced, renewable canonical receipt preflight whenever the live worker is enabled.

## 476 — Explicit worker-disabled policy

When the live worker is disabled, startup performs read-only SQLite inventory and unresolved journal checks; it does not perform chain RPC or mutate signed journal records. Unresolved evidence blocks startup and requires manual review. Live workers retain the fenced preflight both on startup and before each batch.

## 477 — Regression coverage and review

Added tests for enabled and disabled empty-journal startup, positive-confirmation configuration, nil and cancelled contexts. Removed the obsolete comment that production never enabled the callback.

## Validation limitation

`gofmt` and ZIP CRC can be checked here. Go tests cannot compile in this environment because installed Go is 1.23.2 and the module requires Go >=1.24.0. This change must be built and tested before applying to production.
