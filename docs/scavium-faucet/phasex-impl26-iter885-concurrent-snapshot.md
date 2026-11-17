# Implementation 26 — incremental 885: concurrent SQLite recovery snapshots

Base: full incremental 864 plus cumulative 865–884. The implementation number remains 26.

## Scope

Adds two concurrency regressions: a WAL reader holds a snapshot while a second connection commits resolution of a signed attempt; the original snapshot must remain stable, and a fresh recovery count must observe the committed resolution. A second regression runs parallel recovery readers. These tests exercise the transactional snapshot implementation introduced in 882.

## Limits

The test is not a simulated RPC crash/restart or blockchain E2E. It does not establish atomicity across independent API calls or across RPC and SQLite. Tests require Go 1.24+ and must be executed on the user's host. Do not apply until the cumulative P0 block is reviewed.
