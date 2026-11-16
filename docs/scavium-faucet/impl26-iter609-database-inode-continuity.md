# Implementation 26 — Iterations 607–609: SQLite inode continuity

## 607 — Bind after SQLite open

The live startup binds the canonical SQLite database inode after opening the store. The check refuses nonregular files and multiple hardlinks, including aliases created after the original pre-lock check. It does not change dry-run behavior.

## 608 — Verify across startup and worker preflight

The live startup checks the bound database inode before and after recovery. Each worker preflight checks it before and after canonical reconciliation. Path replacement, unlinking and hardlink creation fail closed rather than allowing another reservation. No automatic replay or nonce reuse is introduced.

## 609 — Regression coverage

Tests exercise normal binding, a database created after lock acquisition, replacement, unlinking, hardlink addition, and missing binding. The non-Linux implementation fails conservatively.

## Limits and acceptance

These are point-in-time checks, not an atomic lock against filesystem mutation. They do not guarantee that the open SQLite connection points to the pathname when an attacker races between `openStore` and binding, nor do they solve distributed signer fencing. Operational rollout requires Go >=1.24 tests, race/build, and real EVM restart/crash/ambiguous-RPC acceptance. Never unlink an active lock file.
