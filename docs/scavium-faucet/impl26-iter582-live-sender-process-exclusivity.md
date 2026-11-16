# PhaseX implementation 26 — iterations 580–582: exclusive live sender

## Scope
- 580: acquire Linux kernel `flock(LOCK_EX|LOCK_NB)` for `<absolute DB path>.sender.lock` before opening the SQLite store or performing live startup recovery. A second process targeting the same database path fails closed at startup. Dry-run is unaffected. Non-Linux live startup is deliberately refused until a corresponding safe implementation is provided.
- 581: retain the lock for the whole app lifetime, release only after worker/watcher goroutines stop and their client/store closers finish. A shutdown context deadline prevents release while a worker may still be inside broadcast RPC.
- 582: same-process contention, separate-process contention/release, and timed-out shutdown regression tests.

## Operator constraints
- **Never remove, rotate, replace, or unlink `.sender.lock` while any live faucet process may exist.** The inode is the lock identity; deleting the file permits two independent lock holders.
- Use the **same canonical local database path** for all live instances. A network filesystem with unreliable `flock` semantics is unsupported. All live sender processes must use this locking implementation; an older binary does not participate.
- The lock is not a distributed consensus mechanism, does not protect multiple separate databases sharing one signing key, and does not authorize resending ambiguous transactions.
- A shutdown deadline intentionally leaves the file descriptor locked until process exit. Restart only after the previous process has exited; do not remove the lock file.
- Additional sender-level fencing or a signer-scoped distributed lock is still required for multiple hosts/databases and for a complete production claim.

## Validation status
- Go formatting completed. Cross-process and timeout tests added but cannot be executed here: installed Go 1.23.2, go.mod requires >=1.24.
- Structural ZIP comparison and CRC are performed separately when packaging.
