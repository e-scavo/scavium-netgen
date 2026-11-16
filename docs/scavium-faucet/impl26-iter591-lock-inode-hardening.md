# Implementation 26 — iterations 589–591: lock inode hardening

- 589: shared Linux lock-inode validation rejects nonregular, non-0600, foreign-owned and multiply-linked lock files. This prevents unexpected hardlink aliases in the sender lock directory.
- 590: apply validation both before and after acquiring `flock` for the SQLite and signer identity locks; verify the SQLite lock pathname with `Lstat` rather than following a symlink.
- 591: add regression tests for mode and hardlink rejection in both lock paths.

This does **not** provide distributed exclusivity, and does not protect independent hosts or HOME directories. Lock files must never be unlinked while a live process may hold them. No automatic payout retry, nonce reuse or rebroadcast was added. Go test execution remains required with Go >= 1.24.
