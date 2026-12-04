# PX5.4 - Offline operator read-only signed recovery inventory (Corte6416)

`go run ./cmd/scavium-faucet/maintenance/recovery-inspect --database /path/to/copy.db --chain-id 31337`

This standalone tool opens an **existing** SQLite file with `mode=ro` and
`query_only`, without running migrations or changing journal mode. It calls
existing strict durable marker and signed-journal inspectors and returns a
JSON report containing status, marker presence, unresolved signed count,
verified journal chain ID and persisted claim/hash if an RPC barrier exists.
SQLite may use normal WAL sidecars for a pre-existing WAL database; use a
consistent offline snapshot. Never run this against a live database without
understanding snapshot and filesystem behavior.

Report cases:
- `no_broadcast_marker`: no durable broadcast marker and no unresolved
  signed attempts at the time of this read (NOT permission to send).
- `unresolved_signed`: no marker but unresolved signed attempts; nonzero exit,
  manual review required.
- `verified_pending_barrier`: cryptographic journal verified and chain matches,
  but uncertain RPC result, nonzero exit; manual review required.
- `contradictory_pending_barrier`: journal/status/chain contradiction; nonzero
  exit and manual review.
- `unverified`: invalid input, schema error, cancel or other read error;
  nonzero exit; do not treat as clean.

The CLI does **not** make RPC calls, prove on-chain confirmation/finality,
resolve fences, unlock a worker, change sender endpoints or rebroadcast.
For chain-side evidence, use the existing independent RPC rehearsal utilities
and preserve canonical receipt/confirmations plus a consistent SQLite copy.
Do not delete markers to force a healthy report.

Tests: empty/missing SQLite, ordinary inventory, file with literal `?` and `#`,
malformed pending marker, real valid signed journal (ECDSA fixture), mismatched
configured chain, context cancellation, read-only unchanged database, all PASS
`-count=2`. A test fixture initially mishandled URI query characters and was
corrected; this was NOT a product RED.
