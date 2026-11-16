# Implementation 26, iterations 583-585: live sender lock alias hardening

## 583: Canonical database path

Resolve directory symlinks before constructing the non-expiring Linux sender lock filename. This prevents two processes from bypassing exclusivity by using distinct symlinked directory names for the same SQLite database. SQLite `file:` URI and memory DSNs are rejected in live mode, rather than assuming URI semantics match ordinary filesystem paths.

## 584: Existing database symlinks

Resolve existing database file symlinks to the target path before deriving `.sender.lock`. This closes the analogous bypass through a symlinked database filename.

## 585: Lock pathname integrity

Open the lock file with `O_NOFOLLOW` to reject a symlinked lock. Once `flock` is acquired, compare the opened file inode against the current lock pathname to detect a concurrent pathname replacement during acquisition. Add Linux regressions for directory aliases, database aliases, SQLite URI inputs, and symlinked lock files.

## Limitations / acceptance

These controls protect cooperating Linux processes using the same canonical SQLite filesystem database. Hardlinks to the database, multiple independent databases using one signer, network filesystems with nonstandard `flock` semantics, and deliberately uncooperative processes remain outside this lock's guarantee. Lock-file deletion/replacement after successful acquisition is not prevented by `flock`; operators must never unlink lock files while a process may be active. Integration testing with Go 1.24+, multi-process restart/failure injection, and real EVM RPC acceptance are required before operational rollout. No automatic rebroadcast or nonce reuse is introduced.
