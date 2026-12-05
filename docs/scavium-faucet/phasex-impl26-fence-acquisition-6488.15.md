# SCAVIUM Faucet - PX5.4 / transversal: acquisition budget (6488.15)

## Real testing evidence (2026-12-05 UTC)

- 6488.14 deployed at 01:22 UTC: public/admin smoke PASS, service started.
- 01:24:48 UTC: worker stopped with `acquire reconciliation fence: database is locked (5) (SQLITE_BUSY)` while a browser claim was being accepted.
- 01:24:49 UTC: claim `claim_2d8e9d6bf2ab8e82844cd85625349dff` accepted (HTTP 202, CAPTCHA PASS, about 5.3s); no duplicate browser submission.
- 01:25:09 UTC: claim in `sending` with no signed_transaction_attempts and no transactions rows.
- Subsequent `unknown_broadcast_no_journal` recovery gate and service restart loop; operator stopped service.
- `recovery-inspect` reported `stranded_sending_without_journal`, marker_present=false, unresolved_signed=0, sending_reservations=1; payout_authorized=false, fence_release_authorized=false.
- Operator backed up SQLite and journal under `/root/faucet-incidente-6488.14.*` (private 0600). Historical nonce journal query returned no rows. Explorer/on-chain confirmation PENDING. No evidence authorizes requeue/rebroadcast/release.

## Scope of the code correction

- Renewing SQLite reconciliation preflight now uses `acquireReconciliationFenceBounded6488_15` instead of the generic 25-attempt acquisition.
- A dedicated, maximum 15-second attempt window (or earlier caller deadline) and up to 250 attempts with 60ms BUSY-only backoff accommodate transient SQLite writes beyond the busy_timeout(5000).
- Each attempt invokes `acquireReconciliationFenceOnce1851` in a fresh transaction. It rechecks persisted owner, generation, timestamp, canonical fence shape, RPC barrier and pre-commit expiry before returning a newly acquired token.
- Held leases, invalid input, corruption, non-BUSY errors, cancellation and RPC barriers remain terminal; expired leases do not authorize a completed preflight. The generic fence retry policy, lease heartbeat, cleanup, signed journal, sender/worker payout and SQL migrations are unchanged.
- A cancellation immediately after successful DB commit is not acknowledged as a successful preflight; cleanup uses only that committed exact token, with its existing expiry and ownership checks.
- No automatic recovery or transition is added for a missing signed journal. Startup and worker must continue failing closed on the live incident.

## Focal evidence

1. Initial offline test attempt: could not compile because module cache not loaded; NOT counted as PASS.
2. Offline module cache loaded from supplied `scavium-go123-dependencies-impl26-v2.zip`; focused acquisition tests: PASS.
3. Two runs of targeted lease/acquisition/cleanup/renewal regressions: PASS.
4. Integrated renewing preflight under a real SQLite BEGIN IMMEDIATE writer for 5.4s: PASS; no RPC send; lease released.
5. Simulated stranded `sending` with no journal: preflight returns `unknown_broadcast_no_journal`, leaves sending intact and no broadcast: PASS.
6. Targeted `go vet` and builds for Faucet/recovery-inspect: PASS.

Not run: comprehensive SQLite, `go test ./...`, general race, prolonged E2E, live chain or testing VPS validations. Runtime success on VPS is not established.

## Safe continuation

1. Apply only to the 6488.14 DEVELOPMENT repository and compile. Do NOT activate the testing service while `sending` remains unresolved; migrator would restart the service into its manual-review gate.
2. Keep the incident SQLite/journal immutable; do not clear, requeue, fail or broadcast the claim.
3. Inspect the chain using trustworthy read-only RPC/explorer with sender identity, pending/latest nonce and complete transaction/receipt history; corroborate with independent node where possible. Absence of a transaction in one explorer is insufficient authorization to resend.
4. After an explicit, evidence-backed operator recovery decision, separately authorize any manual changes. Re-test 6488.15 under real contention and worker/canonical finality before claiming PX5.4 closed.

Status: PX5.4 and transversal code mitigation locally tested, manual incident unresolved, VPS acceptance pending; PX5.2 accepted HTTP 202 but payout unconfirmed. Historic global estimate 82% / 18% (unchanged); no overarching milestone 100% closed.

Validation limitation: a further broad regression repetition exceeded its execution limit without a completed result; it is not counted as a pass. Earlier PASS results above remain the evidence for this delivery.
