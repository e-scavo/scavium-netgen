# Iter1942–1946 — Multiprocess recovery acceptance


## Iter1942–1946 — Offline multiprocess SQLite recovery acceptance harness

- 1942: real child-process stale-owner fencing and restart (iter812).
- 1943: simultaneous child-process signed reconciliation and exactly-once durable confirmation (iter813).
- 1944: SIGKILL before uncommitted SQLite transaction and after committed budget (iter1662/1663).
- 1945: commit acknowledgment loss and crash lease takeover with exactly-once recovery (iter815/939).
- 1946: production resolution failure injection and safe restart (iter1080).
- Added scripts/verify-impl26-iter1942-1946-multiprocess.sh to run seven real OS subprocess regression tests as a single offline gate; no changes to production Go code in this block.
- Verification: seven tests PASS; the same seven tests PASS with -race. No claim of full repo pass, live blockchain, or all 46 formal contractual witnesses.
- Historical estimate 82% / 18% pending; NO APLICAR.

Run from repository root: `bash scripts/verify-impl26-iter1942-1946-multiprocess.sh`. Tests use child processes of the Go test executable; `go test -race` of the same selected regex was also run.
