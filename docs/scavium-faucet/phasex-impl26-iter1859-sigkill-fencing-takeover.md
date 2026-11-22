# Iter1859 — SIGKILL fencing takeover


## Iter1859 — Actual SIGKILL, durable fencing takeover and stale-token rejection

- New subprocess regression: child acquires a 900ms durable lease, serializes its token, and is killed by OS SIGKILL. Independent SQLite connection cannot acquire before expiry, then acquires generation+1; stale token cannot renew, release, or validate successor; successor remains valid and releases normally.
- Initial test incorrectly assumed SIGKILL invalidates a still-live bearer token. Corrected test to enforce actual contract: process death does not auto-release lease; generation changes on takeover. This distinction is documented to prevent false security claims.
- New SIGKILL regression and existing campaign 1193/1194 process journal tests PASS. Focused -race including 1859, 1193, 1194 and 255 PASS (9.928s). Additional 1202/1203 and 1662/1663 SIGKILL tests PASS (3.116s). No production code change in this iteration; multiprocess acceptance and double-payout E2E remain OPEN. Historical 82%/18%, NO APLICAR.
