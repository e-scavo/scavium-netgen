# Implementacion 26 / PhaseX / Corte 6561 - POST owner campaign 503

## Evidence and bounds of certainty

Observed TESTNET binary 6560: `2026-12-09T16:10:34.843420Z`, `POST /api/v1/wallet/campaigns`, HTTP 503 `owner_campaigns_unavailable`, request ID `b4ce7ae635e4d471aa86da6aa795f3b5`, duration about **3.72 ms**. Earlier POST challenge 201, later GET campaigns 200. Wallet displayed no campaigns. This alone **does not prove a transaction never committed**, nor identify the exact underlying SQL exception. Do not retry POST before inspecting the active SQLite DB and reconciling audit/receipt records.

## Code-level finding and correction

`Store.RunOwnerCampaignWalletMutation` (used by POST/PUT/disable on official SQLite adapters) previously performed `BEGIN`, then `SELECT wallet_challenges`, signature verification and `UPDATE consumed_at`. Unlike the 6559 GET proof path, this still allowed an optimistic read snapshot to be upgraded to a WAL writer; another SQLite writer committing between SELECT and UPDATE yields `SQLITE_BUSY_SNAPSHOT` (extended 517) **immediately**, not after busy_timeout 5000ms. A real SQLite two-handle test deterministically reproduced the old pattern. This is a confirmed concurrency defect in the 6560.2 source and matches the observed short latency, but the live event has not been proven to have code 517 (the 6560 binary did not log owner-campaign mutation exceptions).

6561 reserves the challenge first using `UPDATE ... WHERE consumed_at IS NULL ... RETURNING` inside the same campaign transaction, checks all original field types and temporal/signature invariants, and commits only after exactly one owner writer, audit and optional durable receipt succeed. Invalid signature, wrong owner, duplicate campaign, storage failure, cancellation or expiry roll back the tentative challenge reservation and all campaign writes. `errors.Is/As` are preserved by typed, strictly staged errors. It does **not** retry a signature, expand expiration, alter busy_timeout, change transfer policy or start a distribution.

The HTTP POST now logs only `owner campaign storage diagnostic 6561` with safe request_id, allowlisted stage (`store.compatibility`, `create.preflight`, `tx.begin`, `challenge.reserve`, `campaign.write`, `tx.commit`), classified failure (`sqlite_busy`, `sqlite_locked`, `sqlite_constraint`, `adapter_unavailable`, cancellation, other), SQLite numeric code, elapsed milliseconds. No SQL, raw error, owner, signature, challenge, URL or bearer token is logged; client remains opaque 503. Preflight and adapter compatibility are covered. GET proof instrumentation 6560 remains intact.

## Read-only TESTNET database inspection (required before any new POST)

Script `scripts/impl26/inspect_owner_campaign_6561_readonly.py` must be run **on the actual TESTNET Faucet VPS**. It checks `/proc/$PID/fd` for the live database path, opens `file:...?mode=ro` with `query_only=ON`, reads one WAL-aware consistent snapshot and counts campaign, audit, sealed campaign-result receipt and token state. It never writes to the database or prints private receipt bodies, challenges, signatures or addresses. It reports `INCONCLUSIVE` when the service database identity cannot be attested. Because this assistant has no access to the VPS filesystem, the actual existence of `sctest1-pilot-01` remains UNVERIFIED until the operator supplies the result.

Deploying 6561, if necessary, requires separate supervised plan/backup/rollback after DEV focal x2 and integrity PASS. TESTNET currently runs 6560 and should not receive any POST retry until inspection confirms absence. The eventual acceptance uses the same SCTEST1 owner, public scope, budget `2000000000000000000` wei, `enabled=false`; verify 201, owner GET/persistence, foreign-owner deny, and no funding/activation/distribution.

## Regression proof (offline)

Real SQLite: create exact disabled 2 SCTEST1, audit once, single-use challenge, no duplicate, bad signer rollback, busy writer classification/recovery, deterministic legacy 517 snapshot. HTTP: POST 201 with signed Wallet-shaped request followed by authenticated GET; diagnostic redaction/classification negative fixtures. Read-only inspector synthetic WAL test validates absent/present states and fails closed on non-live DB. Run two focal passes; no general suite/race required at this stage.

Historical completion 82% / pending 18%, weighted X.5 unchanged; no newly accepted live hito until campaign creation is observed in TESTNET.
