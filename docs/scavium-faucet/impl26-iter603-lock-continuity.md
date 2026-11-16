# PhaseX implementation 26 — cumulative iterations 601–603

## Iteration 601: startup lock continuity

Both the canonical SQLite lock and local signer identity lock now retain their pathname and validate the currently held inode before opening the durable store. Validation requires pathname identity and private regular single-link ownership/mode.

## Iteration 602: per-batch continuity fence

The live worker's canonical recovery preflight is wrapped with lock continuity checks before and after recovery. If either pathname is unlinked/replaced or permissions drift, the worker fails closed rather than proceeding to a new reservation. This protects cooperating workers from accidental or malicious lock-path replacement detectable at the preflight boundaries; it does not close the race between a preflight and an eventual send, and is not a distributed lock.

## Iteration 603: regression scenarios

Linux tests cover exclusive acquisition, normal verification, lock pathname unlink/replacement, and permission drift. The tests have not been run: the available Go 1.23.2 toolchain cannot compile the Go 1.24+ module.

## Remaining P0

Cross-host fencing, crash-injection EVM integration, ambiguous RPC and reorg acceptance, Go 1.24+ test/race/build. Do not apply to live production until these pass. Do not unlink lock files while processes may hold them.
