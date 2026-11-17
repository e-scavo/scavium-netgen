# Implementation 26, incremental 900: legacy test compatibility and RPC pause

Source baseline: user-supplied complete implementation 26 ZIP named iter900, containing the previously applied incremental 899 and first 900 corrections. This package retains all existing fixes and changes only the files listed by the incremental diff against the applied 899 tree.

- Legacy SQLite fixtures in `stranded_reservations_iter114_test.go` now use a canonical 20-byte, nonzero sender address for signed journal rows. The explicitly malformed sender cases are preserved; transaction hashes and nonce identities are not silently rewritten. This allows historical tests to reach their intended invariant rather than fail earlier at the 883 identity gate.
- Iter880 recognizes both the general malformed preparation diagnostic and the more specific unresolved-preparation diagnostic, retaining fail-closed requirements.
- Iter889's pausing RPC mock gates only the first receipt lookup. Repeated lookups no longer block trying to notify a channel that was never drained. The test still requires a stale owner to fail and forbids a confirmed payout or rebroadcast.
- Verification executes focused legacy regressions, the entire Go test suite, and then the chained iter899 script. It fails immediately on any failing step.

Validation status: Go tests **not run** in the packaging environment, whose Go 1.23.2 is below the repository's Go 1.24 requirement. The operator must run `bash scripts/verify-impl26-iter900.sh` and `go test -race -count=1 ./... -timeout 900s` with Go 1.24+.
