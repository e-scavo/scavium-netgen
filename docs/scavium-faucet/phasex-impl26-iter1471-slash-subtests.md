# Impl26 iter1471 - X.7 slash-bearing subtest labels

The iter1470 validator required every slash-separated prefix of a Go test name to have its own RUN/PASS record. This is not guaranteed by Go: a `t.Run("case/variant", ...)` name can produce `TestRoot/case/variant` without a distinct `TestRoot/case` event. Iter1471 accepts this structure only when an actually executed selected ancestor exists and its RUN/PASS chronology encloses the child. It continues to reject foreign package identities, unselected roots, missing/duplicated events, and children that complete outside the selected parent lifecycle.

Validation executed: `python3 scripts/verify-impl26-iter1462-contract-evidence-test.py` PASS (historical + iter1470 + iter1471 scenarios). Full Go acceptance cannot be run in this isolated environment because Go modules are not cached and `GOPROXY=off` is required by the acceptance script. User must run `bash scripts/verify-impl26-iter1396-full-acceptance.sh` after applying.

No productive Go code changed. No PhaseX contract is newly certified by this change.
