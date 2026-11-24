# SCAVIUM Faucet — Impl26 handoff iter2308

Applied base: 2242. Current accumulated differential: 2243–2308. **DO NOT APPLY YET**.

## Completed
- 2307: SIGKILL within real Ack after all postconditions and before commit; rollback and exactly-once recovery PASS.
- 2308: concurrent independent SQLite writer while real Ack paused precommit; rejection, crash rollback and legitimate single recovery PASS.
- Focused normal and race tests PASS. Full suite and live blockchain/Wallet E2E NOT run.

## Next task (2309+)
Continue crash-window and journal-preparation takeover tests, finality/reorg, SQLite/in-memory parity and performance of full-table evidence snapshots. Preserve fail-closed authority, append-only audit and immutable implementation 26. Never apply this cumulative ZIP until a broader functional closure is verified.

## Offline Go
Use Go >=1.23.2, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, and restored GOMODCACHE from scavium-go123-dependencies-impl26-v2.zip (166 modules). Do not change go.mod to work around an older toolchain.
