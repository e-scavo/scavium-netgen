# Implementation 26 — Iteration 1038: registration and campaign persistence integrity

## Productive changes

1. Token registration approval now rejects persisted identifiers and metadata with leading/trailing whitespace, and non-canonical integer strings for amount and daily budget. This prevents silent normalization of legacy or out-of-band corrupted records into enabled faucet tokens. Rejection for cleanup remains supported.
2. Direct campaign updates no longer overwrite the immutable `created_at` column. The returned campaign is re-read from SQLite, ensuring the caller receives the durable creation timestamp.

## Verification

- Focused registration and campaign tests, three repetitions: PASS.
- `internal/chain` and `internal/httpapi`: PASS.
- Broader multi-package test run: exceeded execution limit; not certified.
- Full SQLite suite, global `go test ./...`, and global race: not certified for this iteration.

## Remaining work

PhaseX.7 authority transition and activation acceptance; multiprocess recovery and finality; cross-phase X.1–X.7 acceptance. Live EVM tests deferred until implementation completion. Historical global completion estimate remains 82% pending an evidence-based acceptance reassessment.
