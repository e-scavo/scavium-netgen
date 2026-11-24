# SCAVIUM Faucet — Impl26 cumulative WIP 2137–2159

## Base and application decision

Full repository baseline: iteration 2136. This archive is a cumulative differential containing 2137–2159, including the 2137–2157 WIP. **DO NOT APPLY YET**; integration remains open. Do not overlay on another overlapping 2137+ differential. Go 1.23.2, offline dependency archive `scavium-go123-dependencies-impl26-v2.zip` (not embedded).

## New work 2158–2159

- `Store.Ack` refuses cross-claim signed journal hash ownership even when no transaction row exists, for resolved and unresolved journal rows, case-insensitively.
- Legacy BLOB hash spelling also covered. All checks happen within the same SQLite write transaction; rejected Ack must roll back the `sending` to `sent` mutation.
- Directed SQLite tests PASS; `go vet` SQLite PASS. No global suite or race suite claimed, and no real blockchain or Wallet tests run.

## Remaining priorities

X.7 durable authority/fencing and handoff; crash recovery and uncertain broadcast; signed journal resolution and idempotence; SQLite concurrency/rollback; memory parity; formal PhaseX X.1–X.7 E2E certification (0/46); API/OpenAPI/frontend; traceability and final evidence. Historical functional estimate 82% complete / 18% remaining, not a measured increase. Next iteration 2160.

## Audit

`docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` must remain cumulative and never be truncated. Original master prompt and 2136 handoff remain authoritative for the full context.
