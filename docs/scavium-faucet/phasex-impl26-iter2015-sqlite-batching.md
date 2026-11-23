# Iter2015 — SQLite regression batches

Subsystem: PhaseX SQLite store and signed journal verification infrastructure.

Run from repository root with offline Go dependencies configured:

```bash
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/path/to/offline/gomod \
  BATCH_SIZE=20 TEST_TIMEOUT=180s bash scripts/verify-impl26-sqlite-batches-iter2015.sh
```

The runner discovers top-level tests using `go test -list`, builds anchored batch selectors, and stops on the first failing batch. It deliberately does not claim success unless all batches finish. In the current environment, 1193 top-level tests were enumerated and batches 1–400 passed; remaining tests and full race validation are not certified. The monolithic suite exceeded the available execution window. No production Go changes in this iteration.
