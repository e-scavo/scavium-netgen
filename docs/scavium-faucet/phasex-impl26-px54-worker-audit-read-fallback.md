# PX5.4 - Worker canonical audit standby reads - Corte6406

The new `SCAVIUM_FAUCET_WORKER_AUDIT_READ_FAILOVER_ENABLED=true` is **opt-in** (default `false`) and only applies to the canonical audit callback when `SCAVIUM_FAUCET_CANONICAL_AUDIT_ENABLED=true` and a live worker and at least one secondary RPC URL are configured. The selected RPC stays bound to the sender, nonce management, worker recovery preflight and all transaction broadcasts. There is **no** automatic rebroadcast and no change of the active sender endpoint.

At startup the read adapter anchors the selected network's chain ID, genesis and historical header (`max(0, head-12)`). When a receipt or header audit read fails with a **transport** error (not `NotFound` or a semantic contradiction), it opens a candidate secondary and revalidates the anchor before reading. Network identity errors and forks fail closed. Read adapters never send transactions. Worker preflight still requires the selected primary to be healthy before new reservations, so this is not full worker failover.

## Controlled validation, later

1. Back up SQLite and independently compare primary and secondary chain identity/genesis/history. Keep the primary sender fixed.
2. In a nonproductive environment enable canonical audit, configured secondary URLs and this flag. Observe the canonical audit health and cursor on a confirmed claim.
3. Interrupt only receipt/header reads on the selected primary, ensure the observer retrieves from an anchored secondary, and verify **no change to sender/nonce**.
4. Cause the secondary to report a divergent anchor: canonical audit must fail and retain the cursor. A failed worker preflight must still block new payouts.
5. Roll back by disabling only the opt-in flag and restarting. Real EVM, finality/reorg and load validation remain pending.

Synthetic HTTP (503/anchored-secondary/fork), config and worker tests pass; this does not certify failover of live transactions or production finality.
