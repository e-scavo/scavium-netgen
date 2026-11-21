# PhaseX / implementation 26: acceptance evidence 1377-1379

## Scope and provenance

Base: full implementation 1285 plus cumulative incremental 1286-1376. This handoff
adds operator-only acceptance scripts and documentation; it does not claim new
production protocol changes, a completed X.1-X.7 matrix, or real EVM execution.

## Executed, offline

- Iter1377 `scripts/verify-impl26-iter1377-transversal.sh`: 573 top-level tests
  across admin/chain/faucet/httpapi; 83 SQLite top-level tests for authority,
  finality, reconciliation and proof integrity; 3 SIGKILL scenarios repeated
  three times each. All PASS. JSONL logs under
  `/tmp/scavium-impl26-iter1377` and `/tmp/scavium-impl26-crossphase-1339`.
- Iter1378 `scripts/verify-impl26-iter1378-owner-commit.sh`: 4 Owner campaign
  COMMIT/rollback scenarios plus subprocess helper, each repeated three times.
  All PASS. Evidence under `/tmp/scavium-impl26-iter1378`.
- Iter1379 focused race: `go test -race -count=1 -timeout=180s
  ./cmd/scavium-faucet/internal/store/sqlite -run
  'Test(BatchProof|FencedBatch|RecordedInspection|OwnerCampaign)'`: PASS.

## Remaining acceptance gaps

- A full `go test -count=1 -timeout=900s ./...` attempt did not finish before
  the execution deadline; no global PASS is asserted.
- Full `go test -race ./...` was not run.
- No claim of complete production COMMIT coverage, canonical reorg/finality
  certification, or individual closure of the 46 X.1-X.7 contracts.
- The historical 82% completion estimate is not recalculated by test counts.

## Operational use

Scripts use offline Go module settings and a caller-provided `GOMODCACHE` if
needed. They run tests only, without modifying Git or broadcasting EVM txs.
