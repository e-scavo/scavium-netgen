# SCAVIUM Faucet Impl26 — 6488.16 / PX5.4 — Offline operator quarantine for unknown broadcast

## Evidence and risk boundary (2026-12-05)

- Claim `claim_2d8e9d6bf2ab8e82844cd85625349dff` accepted (HTTP 202, Turnstile successful) then persisted `sending` without signed journal/transaction or broadcast marker. `recovery-inspect` classified `unknown_broadcast_no_journal`.
- Operator stopped `scavium-faucet.service`, preserved private 0600 SQLite/journal copies, and did not resend. Explorer shows **zero** receiver balance/transactions; read-only RPC for SCAVIUM Chain ID `1987374788` showed receiver latest/pending `0x0`; signer `0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4` latest/pending nonce `0x904` (2308). Some sender transactions in Explorer are unrelated. None of these *negative observations* prove that no transaction was ever broadcast, that the network is final, or that a replacement is safe.
- **No request to requeue, resend, mark paid/failed or clear any reconciliation/broadcast fence is authorized.** Operator quarantine records the unknown result without asserting absence of payout.

## Implementation (code, not applied to the live VPS)

1. New `maintenance/sending-quarantine` (Linux only): default read-only inspection (no migrations); `--apply` requires exact claim, chain, recipient, signer, original request timestamp, an existing matching consistent SQLite backup, an operator-specific evidence file containing `network_outcome_unknown`, explicit `QUARANTINE:<claim>` authorization, and three independent safety acknowledgements. Applies no transfer, no RPC calls and no signature operations. The tool acquires **both existing** Linux advisory locks (database sender lock and per-chain signer identity lock) without creating, deleting or replacing them; a running process prevents activation.
2. New SQLite transaction `QuarantineUnknownSending6488_16`: verifies a single `sending` without any signed history, no transactions, unresolved signed attempts, broadcast marker, active reconciliation fence, other claim competing for the recipient, and unchanged request version. Within one commit it changes the ambiguous request to **`paused`**, with `reason='operator quarantine: network outcome unknown (6488.16)'`, null retry deadline, and immutable incident/backup SHA256 pointers in `operator_sending_quarantine_6488_16`, plus admin audit. It does NOT label the request `failed`, `sent` or `confirmed`.
3. Schema migrations 102–111 **append** controls to the existing 001–101: immutable quarantine evidence; immutable quarantined request, including id/status; prevent new claims to the same recipient (all tokens, case-insensitive); prevent already-existing queued claims for that recipient from entering `sending`; prohibit new signed journal or transaction records for the quarantined claim; require the claim to be precisely paused with no journal to install a quarantine marker. Normal `Store.Open()` checks embedded DDL against installed table/triggers, failing closed on drift.
4. Public persistent eligibility checks the quarantine table before reporting claimability; when present it returns `blocked` (all tokens). This does **not** substitute for SQL-level enforcement. New recovery inspector disposition `operator_quarantine_active_no_repay` keeps manual-review status and denies payout/fence release even when there are no active `sending` rows.
5. No operator-unquarantine route exists. A later explicit, separately reviewed protocol would be necessary to revise a contained case. A delayed on-chain payment may still appear and must be investigated without triggering another payout. Other recipients may proceed only after an authorized operating decision and deployment of the updated binary.

## Operator protocol (NOT authorized automatically by generating this ZIP)

**Development only at this stage.** Apply 6488.16 on developer's verified 6488.15 repository; `make clean && make build` must now build 16 executables including `bin/sending-quarantine`.

Before any live application: confirm the VPS service remains stopped, verify the existing private DB/journal backups, consider independent on-chain observations, and obtain an explicit operator approval to quarantine (not to repay). The tool's *default* inspection is safe and read-only:

```
/tmp/sending-quarantine --database /var/lib/scavium-faucet/scavium-faucet.db \
  --claim-id claim_2d8e9d6bf2ab8e82844cd85625349dff \
  --chain-id 1987374788
```

The `--apply` operation is **separately gated** by a pre-existing, hash-verified independent SQLite snapshot and a reviewed, retained human evidence document, plus the identity/lock/acknowledgement parameters described by `--help` (flags are visible via source or `--help`); no action is approved merely by a screenshot, missing receipt, equal nonces or an empty journal. Preserve the signed attempt history, transaction history and all existing backup files. Verify any resulting quarantine using the **new** `recovery-inspect` binary; expected classification is `operator_quarantine_active` and `payout_authorized=false`. Do not deploy/restart until after operator case review and approval. The Phase30 migrator starts the service during successful migration and must **not** be invoked while this incident is unresolved.

## Focused validation and limits

- Nine isolated CLI tests: dry-run immutable; permanent request/recipient/transaction/journal barriers; exact acknowledgements; signer-lock conflict; wrong backup; audit failure rollback; guard DDL drift; live reconciliation fence; signed-journal refusal. (Nine Go test functions cover multiple assertions.)
- Separate `recovery-inspect` regression verifies that a quarantine is never reported as a clean empty database; persistent eligibility regression verifies all token statuses `blocked`; existing recovery-inspect and persistent eligibility regressions PASS.
- `go vet` on touched operational packages and SQLite/faucet; `make build` builds 16 binaries with provided offline Go 1.23.2 dependency cache. Full SQLite integral, general race, `go test ./...`, production/testnet E2E, actual operator quarantine and canonical payout are **NOT RUN** under the agreed operator policy.
- This patch **does not resolve the network outcome** or close PX5.4. It implements a **conservative containment pathway** enabling a later safe service recovery decision without retrying the ambiguous claim, subject to explicit approval and VPS validation.

**Historical global:** 82% estimated / 18% pending (no recalculation). PX5.4, PX5.2, PX1, PX5.1, PX5.3, PX5.5, PX6.1 and transversal remain open; do not invent an X.5 weighted percentage.
