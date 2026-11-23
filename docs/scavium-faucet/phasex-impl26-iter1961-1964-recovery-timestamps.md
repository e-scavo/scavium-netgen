# Implementation 26, internal iterations 1961–1964 — recovery timestamp canonicalization

Status: WIP / NO APLICAR. Baseline: user full ZIP 1955, plus internal differential 1956–1960. No live RPC, real blockchain, real wallet or funds.

## Production changes

`cmd/scavium-faucet/internal/store/sqlite/store.go`: in `ListStuckSending`, inspect canonical UTC RFC3339Nano representations of `created_at` and `updated_at` for *all unsigned sending reservations*, not merely the selected recovery page. Check SQLite TEXT storage class for both timestamps, in addition to existing numeric storage-class checks. Reject noncanonical and BLOB values fail-closed.

## Regressions

- 1962: offsets and noncanonical fractional precision in both timestamp columns, outside LIMIT; repair re-enables inventory.
- 1963: timestamp BLOB storage classes in both columns, outside LIMIT.
- 1964: distinct SQLite handles; committed corruption blocks recovery, repair restores inventory.

Local Go 1.23.2 offline focused tests PASS. Existing selected stuck-sending and sending-recipient tests PASS; focused 1962/1963 race PASS. These are not full E2E acceptance. Full normal/race suites and 1576 acceptance pending.

## Remaining scope

Recovery multiprocess full functional closure; lease/fencing and signed journal audit; canonical finality/reorg; X.7 authority with separate offline vs real RPC evidence; SQLite/in-memory parity; PhaseX 46-contract formal E2E acceptance. Do not elevate historical 82% functional estimate without a new audit. No application recommended.
