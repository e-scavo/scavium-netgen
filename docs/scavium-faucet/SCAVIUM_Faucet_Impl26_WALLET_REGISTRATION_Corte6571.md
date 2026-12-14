# SCAVIUM Faucet — Implementation 26, cut 6571
## Recover the existing pending Wallet registration, not a second registration

Base: operator's complete implemented 6570.1 archive (SHA256 `7ef2905efad9ff43710b1f19c55df979a9ed46d9b5bf631c686f1d57c1eaaf72`). No remote actions, database edits, contract deployment, payouts or transfers were executed during development. The operator's live evidence on 2026-12-14 records HTTP 202 `pending` with `authority=verification_timeout`, `writer_returned_success=true` (request `69e61441e61fcb8cc6a959fe3b0ddbd7`, 11675ms), and a separate challenge 503 SQLite code 5 (request `4b8006d8a8d86074053ba8684dc5a3d8`, 5468ms). Wallet's later authenticated read recovered the pending row. Do not retry the original registration POST.

## Proven backend defects and limits

- The original aggregate registration authority budget was 5s. It includes serial chain ID, confirmation depth, published header identity, proxy inspection, ERC20 metadata and interface, owner/role and repeat checks. A local fixture exercising the unchanged full verifier makes 36 logical reader calls on the owner path. At 320ms per call, verification needs about 11.6s. A 5s deadline is exhausted without authority; this is a controlled reproduction, not a measurement of live RPC latency. The configured production reader's exact slow method is not yet known. Timings now expose fixed method classes, aggregate duration, count and last method, not URLs or raw errors.
- `cmd/scavium-faucet/main.go` had a 10s server write deadline. A real HTTP server with this deadline, slow authority and durable SQLite commit reproduces EOF at the client even though the operation committed. Applying the new route deadline delivers HTTP 202 under the same conditions. This is a demonstrated backend transport defect consistent with the incident, not proof that Wallet had no independent client timeout or parsing issue. The exact Dart impl24.1.1 source/timeout was not available in the Faucet base.
- SQLite code 5 and 5468ms are consistent with the existing 5000ms busy timeout expiring while another writer held the database. The live lock holder is not established by this diagnostic. Only a failed connection acquisition or `BEGIN IMMEDIATE` with exact code 5 is retried once, after 50ms. No write or COMMIT is ever retried. The same challenge ID is used; expiration, constraints, production WAL and busy timeout remain unchanged. After the second busy, fail safely. A held writer >5s is reproduced with independent real SQLite handles; release at 5.5s, one successful issuance with `attempts=2,prewrite_busy=1`.

## Bounded request budgets (seconds)

| Operation | Authority RPC total | HTTP operation context | Go socket write deadline | Recommended Wallet HTTP request timeout |
|---|---:|---:|---:|---:|
| POST /wallet/tokens/register | 18 | 25 | 28 | 40 |
| POST /wallet/token-registrations/{id}/reverify | 18 plus final canonical fence <=3 within parent budget | 25 | 28 | 40 |
| POST /wallet/challenge | N/A | 12 | 15 | 20 |

Only these exact POST paths and their `/api/v1/faucet/` aliases receive the route-specific deadline in the actual Go server. All other routes retain the 10s server write timeout. The Nginx template already has `proxy_read_timeout 30s`; verify the effective production location is at least 30s and there are no shorter intermediary deadlines. Do not change Nginx or Wallet-wide timeouts blindly. No global SQLite, RPC, canonicality, confirmation-depth or shutdown policy change. If a process stops during a mutation, recover durable state rather than repeating it.

Initial registration POST remains compatible, returning HTTP 202 and its existing `FaucetTokenRegistration` JSON (Go exported field names such as `ID`, `Status`, `Reason`). A valid 202 with `pending` is not a failed registration. Owner listing uses the existing lower-case `OwnerRegistration6569` DTO. Audit Wallet's precise request timeout, JSON parsing and result mapping in its own current source. A transport failure, timeout, invalid/missing body or HTTP 503 still means outcome unknown until authenticated reconciliation. Explicit socket flush improves the diagnosis; even a successful flush is not proof the client consumed the response.

## New explicit owner operation

`POST /api/v1/wallet/token-registrations/{registration_id}/reverify`

Alias: `POST /api/v1/faucet/wallet/token-registrations/{registration_id}/reverify`.

Use the **internal existing registration ID** from `GET /api/v1/wallet/token-registrations`, not the logical token ID. Same exact owner account and chain. Do not send a new registration, deploy a contract or alter monetary values. Obtain a fresh challenge through the existing wallet challenge API and sign the exact message. Each owner read and mutation uses a different fresh challenge. No query string. Content-Type application/json, existing Wallet origin policy. Strict body (unknown fields rejected):

```json
{"owner_address":"0xOWNER","wallet_challenge_id":"wch_FRESH","wallet_signature":"0xFRESH_SIGNATURE"}
```

The mutation is explicitly authorized by the owner; do not make it an automatic retry or start it upon viewing the pending row. No secret/key is needed on the server or in operator logs. Do not log signature, challenge message, signed query string or full response containing proof metadata.

Service preconditions: autoapprove true; persisted wallet-authenticated pending ERC20 with exact owner, original consumed challenge and exactly one original submission audit; no configured identity conflicts; original ID/address/economics/metadata unchanged; fresh proof valid; full verification against the operator's trusted RPC with chain ID, confirmation depth and configured authority role. No client-supplied evidence. The SQLite transaction consumes the fresh proof as its first writer reservation, checks exact proof snapshot and original row, rejects any other registration/token/publication sharing ID or address (including historical conflicting rows), transitions only the same pending row, creates a disabled token and provisional listing, appends the distinct evidence audit `token_registration_auto_reverified_6571`, then rechecks canonical identity/depth within a <=3s fence bounded by the parent context. Failure rolls back all writes including fresh proof. No registration row is inserted, original ID, `created_at`, original `wallet_challenge_id`, owner, amount, budget, identity and original submission audit are preserved. No administrative manual approval, distribution activation, campaign or financial mutation is part of this path.

HTTP 200 returns the lower-case owner registration DTO directly, e.g. (ID and amounts are placeholders, not actual SCPROV1 values):

```json
{"id":"tokreg_EXISTING","token_id":"sctest-provisional-1","symbol":"SCPROV1","name":"SCAVIUM Provisional Test 1","address":"0x5bD9C106c62c47c19B61613E03E38AB952ef765e","token_type":"erc20","decimals":18,"amount_wei":"ORIGINAL_DECIMAL_STRING","daily_budget_wei":"ORIGINAL_DECIMAL_STRING","status":"approved","reason":"verified_owner_onchain","created_at":"ORIGINAL_TIMESTAMP","updated_at":"APPROVAL_TIMESTAMP"}
```

With explicitly configured role policy, reason can instead be `verified_role_onchain`. Neither reason authorizes payouts. Verify catalog and owner list separately. HTTP 400 invalid request, 401 proof invalid, 404 unknown/not owned, 405 other verbs, 409 not pending/policy/identity/metadata conflict, 503 unavailable or uncertain persistence/verification. Never resubmit automatically. If already approved, a fresh reverify attempt returns conflict without burning the proof; a reused consumed proof is invalid. If the reply was lost, authenticated owner listing recovers the same ID. An actual pending row after a failed reverify remains pending; stop and inspect logs before another explicit authorization. Do not use manual admin approval as a shortcut: the historical manual review code has a different policy and may create an enabled token.

## Operational gate for the existing SCPROV1

Do not execute mutation until DEV and TESTNET 6571 are accepted and the operator explicitly authorizes this exact existing-registration reverify. No second registration POST. SCPROV1 identity:
- chain 1987374788; token ID `sctest-provisional-1`; contract `0x5bD9C106c62c47c19B61613E03E38AB952ef765e`; owner `0x22D35D752A4204CC58E3FA93E944A8cceD35c310`; symbol SCPROV1; name SCAVIUM Provisional Test 1; decimals 18; deployment tx `0xa4f65dd3420bd1be79357f7582bcd9b9c5a226acc505056dcaf785be9495381d`. Values for amount/budget come from original journal, not examples.

VPS read-only gate (do not run UPDATE/INSERT/DELETE in sqlite3; the transaction below is only a consistent read):

```bash
DB=/var/lib/scavium-faucet/scavium-faucet.db
sqlite3 -readonly -header -column "$DB" <<'SQL'
BEGIN;
SELECT id,token_id,status,reason,owner_address,token_address,symbol,name,decimals,amount_wei,daily_budget_wei,created_at,updated_at
FROM token_registrations WHERE token_id='sctest-provisional-1' OR lower(token_address)=lower('0x5bD9C106c62c47c19B61613E03E38AB952ef765e');
SELECT COUNT(*) AS tokens FROM faucet_tokens WHERE id='sctest-provisional-1' OR lower(token_address)=lower('0x5bD9C106c62c47c19B61613E03E38AB952ef765e');
SELECT COUNT(*) AS publications FROM wallet_token_publication_6569 WHERE token_id='sctest-provisional-1' OR lower(token_address)=lower('0x5bD9C106c62c47c19B61613E03E38AB952ef765e');
SELECT r.id,CASE WHEN c.consumed_at IS NOT NULL THEN 'CONSUMED' ELSE 'NOT_CONSUMED' END AS original_proof,COUNT(a.id) AS original_submit_audits
FROM token_registrations r LEFT JOIN wallet_challenges c ON c.id=r.wallet_challenge_id LEFT JOIN admin_audit_logs a ON a.target=r.id AND a.action='token_registration_submit'
WHERE r.token_id='sctest-provisional-1' GROUP BY r.id,c.consumed_at;
SELECT status,COUNT(*) FROM requests GROUP BY status;
SELECT claim_id,tx_hash,plan_sha256,created_at FROM claim_accounting_audit_6568;
PRAGMA quick_check;
COMMIT;
SQL
```

Require one matching `pending` row, exact original owner and immutable values, zero token and publication rows, original proof consumed, one original submit audit. No alias registration, no other pending operations, original SCTEST1 evidence preserved. Compare authenticated Wallet listing and original journal (including amounts). If anything differs, stop. Do not alter the database manually. Confirm config autoapprove and three production binding flags still true. Record expected binary SHA, health/ready 4/4, migration script backup, and current request counts. If there is a relevant actual reverse-proxy timeout below 30s, resolve its configuration separately before authorizing a long Wallet request.

The owner may then perform exactly one **reverify** action from Wallet once supported/approved. Use fresh proof, new request ID, exact persisted registration ID. After success confirm same registration id and `approved`, `verified_owner_onchain`, one original submit audit and one `token_registration_auto_reverified_6571` evidence audit with canonical hash, `faucet_tokens.enabled=0`, `wallet_token_publication_6569.listed=1`/`provisional`, public catalog contains SCPROV1, old `/api/v1/tokens` excludes it. Check fresh proof consumed exactly once, owner listing and restart recovery, no changes to historical SCTEST1/claims. No campaigns, deposits, claims, distribution, new contracts or new registration. No manual admin approval as evidence of this policy.

Diagnostics after authorization (do not output request bodies/signatures): `journalctl -u scavium-faucet --since '<UTC start>' -o cat --no-pager | grep -F '<new Request ID>'`. `token registration diagnostic 6570` retains its name for compatibility and adds `authority_rpc_calls`, `authority_rpc_elapsed_ms`, `authority_rpc_ms_by_method`, `authority_rpc_last_method`, safe stages `service.reverify.*`/`sqlite.reverify.*`; `wallet challenge reservation timing 6571` reports `attempts`, `prewrite_busy`, `reservation_ms`, and writer return. Existing error class/code remain. Do not interpret `writer_returned_success=false` as proof of rollback when the commit/transport outcome is uncertain. `published` and `distribution_enabled` remain separate.
