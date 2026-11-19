# Implementation 26 — Iteration 1046: inventory reader preflight and campaign update snapshot

## Changes
- `ListPendingTransactions`, `GetRuntimePolicy`, `GetCampaign`, `ListCampaigns`, `ListCampaignsByOwner`, `CreateCampaign`, and `UpdateCampaign` reject nil stores, nil contexts, and cancelled contexts before accessing SQLite.
- Direct `UpdateCampaign` now uses a transaction and reads the persisted campaign snapshot before commit. Its zero-row authority query is performed using the same transaction, avoiding a second database connection while the transaction is open.
- New tests cover nil and cancelled callers, immutable creation metadata, and the returned campaign snapshot.

## Scope and caveats
- This is not a certification of multi-process recovery, journal replay, reorg handling, or EVM finality.
- Focused SQLite tests and chain/admin/httpapi/faucet packages passed; full SQLite and global race suites have not been certified.
- Percentages remain historical estimates: persistence 97%, recovery 96%, reorg/finality 95%, PhaseX.5 97%, overall PhaseX 82%.
- Recommendation: do not apply yet; continue with a broader recovery/finality functional closure.
