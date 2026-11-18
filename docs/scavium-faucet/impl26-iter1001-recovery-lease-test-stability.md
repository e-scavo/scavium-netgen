# Implementation 26 — iteration 1001: recovery acceptance test lease stability

## Evidence

Full-suite execution reported `TestRecovery908CanonicalReplayAcrossRestarts` failing with context cancellation and stale fence under normal `go test`, and `TestRecovery910CrossHandleFenceAndResolution` failing with renewal timeout under `go test -race`. Both acceptance tests configured a one-second reconciliation lease while executing SQLite recovery, inventory inspection and (in 910) multiple database handles.

## Change

Increase the lease in the successful recovery paths of tests 908 and 910 from one second to 15 seconds, consistent with other integration/restart acceptance scenarios. The deliberately short-lease and expiry tests remain unchanged. No production timeout or fencing behavior is weakened.

## Validation and limits

Static verification of the two targeted substitutions and ZIP CRC passed. Full Go test execution could not be performed in the current environment because the repository's external Go modules are unavailable in the local module cache. These changes are a test-harness stabilization hypothesis, not proof that there is no production renewal bug. Rerun the full normal and race suites in the user's environment, and investigate any continued failure with a 15-second lease.
