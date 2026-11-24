# SCAVIUM Faucet — Impl26 handoff iter2311

Applied base: **2242**. Accumulated differential: **2243–2311**. **NO APLICAR TODAVÍA**.

## Completed in 2309–2311
- 2309: production Ack held precommit; independent reader sees only committed sending state and unresolved signed journal.
- 2310: independent competing Ack cancelled by context timeout; no partial writes or unauthorized commit.
- 2311: real SIGKILL and new SQLite connection; exactly one successful recovery Ack and duplicate rejection.
- Selected normal and race tests PASS; no new production changes.

## Next (2312+)
Prioritize integrated journal preparation -> broadcast -> Ack process recovery, full acceptance X.1–X.7, finality/reorg, SQLite/in-memory parity and snapshot performance. Avoid repeating nearly equivalent tests unless they expose a new invariant or production defect. Full suite and real blockchain/Wallet E2E NOT run.

## Offline Go
Use Go >=1.23.2 with GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off and GOMODCACHE restored from scavium-go123-dependencies-impl26-v2.zip (166 modules). Never downgrade go.mod to match an older Go binary.
