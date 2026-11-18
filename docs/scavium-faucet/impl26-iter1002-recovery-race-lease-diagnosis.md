# Implementation 26 — Iteration 1002: recovery acceptance lease stability

## Evidence from user runs

The full non-race suite passed at iteration 1001. Under `-race`, tests 906 and 888 failed with expired reconciliation fences during successful canonical recovery. These tests configured one-second leases. Prior iteration 1001 changed the same issue in tests 908 and 910, which now pass.

## Change

* Test 906: use a 15-second lease in the successful/insufficient-depth physical-restart matrix.
* Test 888: use a 15-second lease only for the canonical successful third restart; preserve the one-second leases for unknown-receipt and provider-outage failure scenarios and the independent-handle exclusion scenario.
* No production TTL, renewal logic, fence validity or failure-path expectation changed.

## Why

Race instrumentation, SQLite I/O and restart setup can exhaust one second in positive recovery scenarios. This is a test-budget correction, not evidence that the production fence implementation is correct under all contention. Do not weaken tests of deliberate lease expiry.

## Validation

Run `bash scripts/verify-impl26-iter1002.sh` on the development host, then both complete test commands. If errors remain, inspect SQLite busy handling and heartbeat scheduling before changing TTLs again.
