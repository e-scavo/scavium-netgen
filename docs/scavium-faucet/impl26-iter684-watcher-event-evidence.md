# Implementation 26 — Iterations 682–684: repeated receipt event evidence

Baseline: cumulative incremental 681. No implementation renumbering and no Git operations.

## Iteration 682 — Bloom and event count

Require identical receipt Bloom and number of logs between the first and second RPC receipt observations before a terminal state write. Disagreement is ambiguous and leaves the claim pending, without rebroadcast.

## Iteration 683 — Deep event evidence

Compare each log's address, topics, payload bytes, block number/hash, transaction hash/index, log index and removed flag. Reject nil log entries as invalid comparison evidence. Preserve nil-vs-empty equivalence for the outer log slice.

## Iteration 684 — Regression and cumulative closure

Add tests covering Bloom, log content and placement changes, nil log entries, and stable evidence. Existing finality checks remain in place. New tests were not executed: the available Go 1.23.2 cannot build a module requiring Go >=1.24.

## Operational limitations

No claim of passing Go tests, race, or EVM integration acceptance. Still required: Go >=1.24 test/build/race, restart and ambiguous broadcast E2E, reorg persistence, cross-host signer exclusivity. Do not apply to production before acceptance.
