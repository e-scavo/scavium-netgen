# PhaseX impl26: iterations 1659-1661 (OS-process claim persistence)

Baseline: complete iter1619 plus cumulative differential 1620-1658.

## 1659: cross-process idempotency after restart

A child process opens the SQLite file independently of the original process, replays the idempotency key and returns the original claim ID. The parent reopens the file and verifies durable identity. This does not share Go mutexes or in-memory caches.

## 1660: cross-process daily budget

Two separate child processes race with distinct keys against a daily allowance admitting only one claim. The test asserts both child responses (one admitted, one rejected) and SQLite persisted state (exactly one claim). This checks the DB serialization boundary, not a distributed network filesystem.

## 1661: killed worker after durable commit

The child writes a claim, signals completion through a local file, and blocks. The parent forcibly kills the process, opens the SQLite file independently and replays the key. The successor must retrieve the committed claim. A crash *before* commit, lease takeover and transaction-broadcast reconciliation are not established by this test.

## Verification

`GOMODCACHE=/mnt/data/gooffline/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestIter1659|TestIter1660|TestIter1661'` — PASS.

No runtime code changes. Global suite, global race, acceptance1576 and real EVM remain unexecuted in this batch. Functional progress estimate unchanged at 82%/18%; 42/46 offline individual witnesses remains last verified count.
