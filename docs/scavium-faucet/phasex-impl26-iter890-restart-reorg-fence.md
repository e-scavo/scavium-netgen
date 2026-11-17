# PhaseX implementation 26 — iteration 890: restart/reorg/fence boundaries

Base: full implementation 26 iteration 864, cumulative patch 865–890.

## Regression coverage added

- `TestRecovery890ReorgBetweenDurableObservationAndPhysicalRestart`: persists a successful canonical observation, closes the physical SQLite handle, expires the old lease, reopens under a fresh owner, changes the canonical block at the same height, rejects both reuse of the old observation and a newly observed orphan receipt, then accepts a fresh canonical receipt for the *original signed hash*. Verifies exactly one confirmation and zero broadcasts.
- `TestRecovery890PreCrashObservationCannotCrossFenceGeneration`: after a physical restart and fence generation transfer, a durable observation belonging to the old owner cannot be consumed under the new owner even when the remote receipt remains canonical.

These tests deliberately exercise existing production recovery paths and do not modify RPC broadcasting or payout authorization. They supplement (not replace) 888/889 restart and blocked-RPC regressions.

## Acceptance and limitations

- `gofmt` and Bash syntax are statically verified; ZIP CRC is checked.
- The current build environment provides Go 1.23.2, while the module requires Go 1.24+. These tests have **not** run; no Go/race PASS is claimed.
- A SQLite process restart does not simulate arbitrary power-loss filesystem durability; a real EVM node, reorg simulator, multi-process kill/restart and Go race suite remain necessary.
- Historical estimates remain X.5 97% and PhaseX 82%, **not certified**.
- Do not apply this cumulative patch until the integration acceptance gate passes and a larger P0 block is closed.
