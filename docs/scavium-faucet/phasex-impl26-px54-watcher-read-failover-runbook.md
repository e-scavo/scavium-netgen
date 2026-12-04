# SCAVIUM Faucet - PX5.4/PX6.1 - watcher read failover (6388-6398)

## What was implemented

`SCAVIUM_FAUCET_WATCHER_READ_FAILOVER_ENABLED=true` (default **false**) adds live fallback **only for watcher receipt, canonical header and height reads**, not broadcasts. It requires `SCAVIUM_FAUCET_WATCHER_ENABLED=true`, live mode and at least one `SCAVIUM_FAUCET_RPC_SECONDARY_URLS` entry. The existing startup selection remains unchanged, and the sender, nonce manager, worker canonical reconciliation, readiness and admin balances stay on the selected startup RPC.

At watcher startup, pin chain ID, genesis hash and a historical block hash at `max(0, head-12)`. After a **transport failure only** (connection interruption, 5xx/429), dial configured alternate URLs in order. **Before each fallback read**, verify its chain ID, genesis and pinned historical block. Close the temporary alternate connection when done. A conflicting identity, missing anchor, semantic `NotFound` or cancelled context fails closed. No signed transaction can be submitted through this adapter. A recovered primary is used on the next successful read.

This mechanism is NOT finality proof, not a fully independent consensus validator, and not an active sender RPC switch. Above the pinned height, a sufficiently advanced fork cannot be excluded without trusted network-level finality. The watcher still performs its existing receipt/canonical checks; infrastructure-level corroboration and production EVM tests remain pending.

## Operator steps (later validation, not required for this cut)

1. Test independently that each standby has the correct chain ID/genesis and canonical history. Keep a backup of SQLite before changing any live settings.
2. Add the secondary RPC URL(s), then set `SCAVIUM_FAUCET_WATCHER_READ_FAILOVER_ENABLED=true` and restart in a controlled maintenance window.
3. Simulate a transient primary HTTP 503 during watcher polling; observe that receipts/headers can be read from a verified standby. Verify that pending receipt `NotFound` is not retried as a transport failure.
4. Confirm no sender broadcast or nonce retry occurred, and check watcher/worker health separately. If the primary remains down the worker will still fail stop, intentionally.
5. For a genesis/anchor divergence, investigate the chain and restart with a trusted RPC; do not lower confirmations or bypass receipt fences.

## Web retry (PX5.2)

The embedded Web UI now retains the same `Idempotency-Key` **in browser memory** if the `/api/v1/claim` POST starts but its response is unavailable or is HTTP 5xx. User-triggered retry with identical address, token and proof-mode reuses that key. A definite 2xx/4xx response clears it; changing identity generates a fresh key. This does not auto-resubmit claims, store wallet secrets, persist keys across page reloads, or replace a real browser/EVM test. Backend idempotency resolves prior committed claims before one-time wallet proof is consumed; HTTP/SQLite and JavaScript tests cover this.
