# Iter2016–2017 — Resumable SQLite verification

## Scope
Verification infrastructure for PhaseX SQLite signed journal and recovery; no production Go changes.

## Usage
From module root, with the offline dependency cache configured:

```bash
START_INDEX=746 END_INDEX=850 BATCH_SIZE=20 TEST_TIMEOUT=120s bash scripts/verify-impl26-sqlite-batches-iter2015.sh
```

`START_INDEX` is 1-based inclusive; `END_INDEX` is inclusive, with 0 meaning the end of the discovered test list. This ordering is based on `go test -list '^Test'`; adding or renaming tests can change indices, so recheck discovery before resuming against a modified tree. Each batch uses `go test -count=1`.

## Evidence
401–420 PASS, 421–520 PASS, 521–720 PASS. Batch 721–745 PASS; the wider 721–1000 invocation was interrupted before further output. Earlier cut reported 1–400 PASS. No claim of a full SQLite suite pass, cross-package pass, race pass or E2E certification.
