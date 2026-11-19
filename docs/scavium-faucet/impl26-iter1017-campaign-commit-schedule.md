# Implementation 26 — Iteration 1017: campaign schedule at commit boundary

## Productive change

`RevalidateAndEnableCampaign` now rechecks the campaign start/end ordering and expiration immediately before committing its SQLite transaction. Previously, the schedule was checked before RPC and in the SQL UPDATE, but the audit insert and related SQLite contention could consume the remaining campaign lifetime. An expired campaign could then be committed as enabled. The new guard returns an error and rolls back the state change and audit.

## Tests executed locally

- Three repetitions: `TestCampaignCommitSchedule1017|TestOwnerCampaign985` — PASS.
- Two repetitions across SQLite, chain and httpapi for activation/campaign/authority/registration — PASS.
- Race detector for the two focused tests — PASS.
- Faucet build — PASS.

## Limitations

- Boundary tests use deterministic timestamps; no real SQLite audit-trigger delay was simulated in this iteration.
- Full repository suite was not run; EVM network tests remain deferred.
- This incremental is cumulative against full baseline iteration 1004; do not deploy on the strength of focused tests alone.
