# PhaseX Impl26 — iterations 1674–1676

Base: complete 1619 plus cumulative differential 1620–1673. Do not apply yet.

## 1674 — Stable dequeue reservation clock

`DequeueBatch` previously used a fixed `now` for scheduling but called `time.Now()` for each queued row's lifecycle chronology. Under a slow inventory scan, a timestamp later than the reservation instant could become accepted. `validateLegacyQueuedClaim869` now receives the exact reservation instant and uses it for both checks. `TestDequeue1674FixedReservationClock` checks nanosecond boundaries. Production change: `internal/store/sqlite/store.go`.

## 1675 — Invalid received identity (reproduced before fix)

`RecoverReceivedClaims` validated timestamps but did not reject noncanonical IDs before promoting received claims. `TestRecovery1675RejectsNoncanonicalReceivedIdentityAtomically` initially FAILED: the operation returned one promoted claim. Added full-inventory identity validation before mutations. After fix: PASS.

## 1676 — Blank identity and race

`TestRecovery1676RejectsBlankReceivedIdentity` confirms blank durable IDs fail closed without status mutation. Focused recovery/dequeue tests ran twice with `-race` and passed. `config`, `chain`, `frontend` normal package tests passed.

## Verification and limitations

Command (offline):

`GOMODCACHE=/mnt/data/gooffline/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery167[56]|TestRecoverReceived|TestReceivedRecovery|TestDequeue167[124]|TestLegacyDequeue869'`

PASS. No full SQLite/global suite, 1576 acceptance, or real EVM test performed in this batch. Contract witness count remains last confirmed 42/46; 0 certified. Functional progress remains historical estimate 82%, 18% pending. Next priorities: full-suite diagnosis, recovery/fencing multiprocess, finality/reorg, parity, four missing individual contract witnesses.
