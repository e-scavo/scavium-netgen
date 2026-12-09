# SCAVIUM Faucet Impl26 — Owner campaign funding contract 6562

**Version:** PhaseX / 6562; independent SCAVIUM Wallet Phase 10 integration spec. **No production/testnet actions performed by this cut.**

## Identity and scope

- TESTNET chain ID: `1987374788` (`0x7674eec4`). The distributor is the server signer; at 2026-12-09 inspection its public address was `0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4`. Never hardcode this in Wallet: obtain and verify from the signed server funding policy/operator for the actual deployment.
- Existing approved token `sctest1`, contract `0xE8169c2f1285302629a0a99cB852a9f9829047E9`, owner `0x22d35d752a4204cc58e3fa93e944a8cced35c310`. Existing campaign **`sctest1-pilot-1`** (not `-01`), public, initially disabled, budget `2000000000000000000` base units.
- For this pilot, only **direct transactions from the registered campaign owner** can be credited. Funds from sponsors or aggregators need a separate explicit authorization design and are not accepted as owner credit.
- `GET /api/v1/admin/wallet` remains global-admin only. Owner funding endpoints neither require nor expose the global admin bearer token.

## New HTTP API — signed owner

Existing standard wallet flow: request `POST /api/v1/wallet/challenge` with owner address, then sign the exact challenge message with the owner's Wallet, using the existing request proof rules. Every GET/POST uses its own fresh challenge; never replay.

### GET `/api/v1/wallet/campaigns/{campaign_id}/funding`

Query: `owner_address`, `wallet_challenge_id`, `wallet_signature`. HTTP 200 returns JSON snapshot. Alias: `/api/v1/faucet/wallet/campaigns/{campaign_id}/funding`.

| JSON field | Type | Meaning |
|---|---|---|
| `campaign_id`, `token_id` | string | Owner resource; server verifies authorization. |
| `enabled` | boolean | Campaign administrative status; **not** an assurance of adequate funds. |
| `budget_wei`, `per_claim_wei` | decimal string | Logical budget and token units per claim. |
| `token_credited_wei` | decimal string | Verified ERC20 owner transfer credits dedicated to this campaign. |
| `token_spent_wei`, `token_pending_wei`, `token_available_wei` | decimal strings | Confirmed payout, admitted-but-unconfirmed reservation and remaining token credit. |
| `gas_credited_wei`, `gas_spent_wei`, `gas_pending_wei`, `gas_available_wei` | decimal strings | Confirmed SCV deposits, actual receipt gas, outstanding reservations and remaining SCV gas credit. |
| `next_claim_gas_ceiling_wei`, `current_gas_price_wei` | decimal strings | Current server-side gas quote: 3 × 100000 gas × suggested price. **Not a guaranteed future fee.** |
| `affordable_claims` | decimal string | Min(available token units, available gas budget, logical campaign remainder), adjusted for shared-account solvency. |
| `distributor_token_balance_wei`, `distributor_native_balance_wei` | decimal strings | **Global/shared account balances, not campaign credit.** Never label or add these as owner funds. |
| `solvent`, `status`, `claims_confirmed`, `claims_pending`, `latest_deposit_at` | flags/counters | Live financial state; `status` may indicate `unfunded`, `credited_unverified_balance`, `insufficient_for_next_claim`, `shared_balance_insolvent`, `funded`, or `credited_chain_snapshot_pending`. |

Use integer-string decimal handling (Dart `BigInt`), not `double`, throughout. Render SCTEST1 with 18 decimals and SCV with network-native precision. Show a clear distinct label for **funded**, **pending**, **spent**, **available**, and **logical budget**. Refresh by user action, after a confirmed claim/deposit, and periodically if desired; each refresh uses a fresh signed challenge and respects Wallet PIN UX.

### POST `/api/v1/wallet/campaigns/{campaign_id}/funding/deposits`

JSON:

```json
{
  "owner_address": "0x22d35d752a4204cc58e3fa93e944a8cced35c310",
  "wallet_challenge_id": "<fresh_challenge_id>",
  "wallet_signature": "<signature_for_exact_challenge_message>",
  "asset": "erc20",
  "tx_hash": "<canonical_0x_32_byte_transaction_hash>"
}
```

`asset` is exactly `erc20` (direct SCTEST1 `transfer` to distributor) or `scv` (direct native transfer to distributor). The backend verifies signed tx from **the current campaign owner**, chain ID, canonical receipt, confirmation depth, successful status, exact recipient and amount, ERC20 contract and exact Transfer event. No Wallet-supplied amount or balance is trusted. The transaction hash is globally unique: it cannot be credited twice or reallocated to a different campaign.

- HTTP **201**: credit committed; response is the updated funding snapshot. `status=credited_chain_snapshot_pending` means the SQLite credit is committed even if a subsequent live chain balance query could not complete; **do not resend the deposit**.
- HTTP **409**: transaction already credited or not yet sufficiently confirmed. Disambiguate with returned error code: `funding_deposit_already_credited` or `funding_deposit_unconfirmed`.
- HTTP **401**: invalid or replayed owner challenge/proof. No credit.
- HTTP **404**: campaign not found for owner; no cross-owner disclosure.
- HTTP **422**: invalid on-chain evidence, asset or transaction identity. No credit.
- HTTP **503**: back-end chain/storage error; never automatically resend a transfer; query signed GET and inspect tx state before attempting registration with a new proof.

## Fund then activate

1. Create no new token/campaign. Read signed GET snapshot and obtain the distributor and chain identity independently before any Wallet transfer.
2. With explicit operator authorization, Wallet owner sends **at most 2 SCTEST1**, in one direct ERC20 transfer to the Faucet distributor; wait confirmed depth, register tx hash (asset `erc20`) once; verify GET.
3. With separate explicit operator authorization, owner sends a **calculated SCV gas deposit** to the same distributor. Quote `next_claim_gas_ceiling_wei × 2` with capacity for two 1-SCTEST1 claims, with renewal policy for fluctuating prices; wait finality and register tx hash (`asset=scv`); verify GET.
4. Only when `solvent=true`, `affordable_claims>=2`, credited SCTEST1>=budget, credited SCV>=2×current next-claim gas ceiling, activate through existing signed PUT owner campaign (full existing request identity). Other admin activation paths may be subject to additional policy; live claim/sender still fail closed if funding is insufficient.
5. Issue a single `POST /api/v1/claim` with **explicit** `token_id=sctest1` and `campaign_id=sctest1-pilot-1`; inspect receipt and GET funding after confirmation. No unscoped claim for wallet-registered tokens. Repeat only with authorization and available credit.
6. No gas credits or ERC20 credits are transferred out automatically by this API: it records owner deposits already confirmed onchain. Funding is not a custodial refund or withdrawal API.

## Security boundaries and operational limits

- SQLite reservations and payout sender guard protect remaining SCV/contract ERC20 balances for every registered campaign; a native claim cannot reduce the shared SCV balance beneath outstanding owner gas reservations. Worker and watcher resolve actual receipt gas, and only a canonical funded ERC20 Transfer event counts as successful token payout.
- A campaign's token budget is a **logical quota**, not on-chain escrow. Attribution is offchain per campaign; all funds physically occupy the shared distributor. Exact gas prices change; an admitted claim can remain pending or blocked if the later sender price exceeds its reservation.
- There is **no automatic wallet push, gas top-up, sponsor-funding, withdrawal, escrow contract, or refund** implemented in 6562. A malicious/externally authorized third-party movement from the distributor outside Faucet's guarded sender cannot be prevented by an offchain ledger; the live solvency guard detects shortfall and fails closed.
- Reorganization after receipt confirmation depth, alternate ERC20 event semantics and owner transfers require explicit operational re-evaluation. The code only credits canonical direct owner transfers, and does not implement continuous reorg monitoring of old deposit receipts.
- TESTNET deployment and live acceptance are separate tasks, and no deposit/activation/reclaim should occur without explicit authorization.
