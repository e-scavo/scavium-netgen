# SCAVIUM Faucet — Impl26 WIP handoff 2197

Applied full base: **2136**. Differential cumulative ZIP **2137–2197** supersedes all previous WIP ZIPs; do not layer them. **NO APLICAR** until integration closure.

## New iterations 2195–2197

- 2195: signed Ack committed and database reopened; replay rejected; exactly one durable transaction and one resolved journal row.
- 2196: injected transaction INSERT failure rolls back claim status and signed journal; retry after trigger removal succeeds.
- 2197: two separate SQLite Store handles race signed Ack; exactly one success and one durable transaction/resolution.
- All are adversarial tests, **no new production code changes**. Offline Go 1.23.2 targeted `TestAck219[0-7]` PASS and SQLite `go vet` PASS. Full `go test ./...` exceeded execution window; do not mark it PASS. Race suite not run. Real chain/Wallet tests deferred.

## Pending and next action

Prioritize substantial **production** closure: X.7 multiprocess fencing and authority handoff; crash/restart uncertain-payment recovery; signed journal durable resolution and idempotence; SQLite concurrency/atomicity; SQLite/in-memory parity; formal 46 E2E contracts (0 certified); API/config/frontend integration; full documentation. Historical rough estimate 82% implemented / 18% pending, not a formal certification.

Preserve the full `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`. Offline dependencies: `scavium-go123-dependencies-impl26-v2.zip`, 166 modules, Go 1.23.2, `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/mnt/data/scavium-modcache`.
