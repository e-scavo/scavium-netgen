# Implementation 26 / Iter900 — test failure triage

Input: user-supplied full implementation 26 with 899 applied and the output of `go test -count=1 ./... -timeout 900s`.

## Corrected test fixtures and assertions

- 895: the RFC3339Nano validator introduced in 896 now reports `malformed preparation timestamp` before the older unresolved-only validator; assert the actual fail-closed error.
- 880: same validation ordering; retain all read/write rejection assertions.
- 877: the shared historical identity validator rejects the malformed claim before the older per-row validator; retain rejection assertion.
- 884: use two independently signed transactions from the same key with identical nonce/chain but distinct gas prices and hashes. This exercises duplicate nonce detection without violating the separate UNIQUE(tx_hash) schema constraint.
- 597 and 600: replace malformed abbreviated sender address with a canonical 20-byte address to reach the intended detached-journal invariant.
- 889: increase the blocked-RPC test deadline and avoid incorrectly reporting timeout when the completed result is already available.

## Not yet fixed or verified

The legacy `stranded_reservations_iter114_test.go` suite contains numerous synthetic journal rows with abbreviated sender addresses (e.g. `0x1234`), which the newer historical identity gate now rejects before the older per-case assertions. These cases require individual fixture modernization and retesting, not a production bypass. This iteration does not claim all failures are resolved.

## Validation limitation

The available toolchain is Go 1.23.2 while go.mod requires Go >= 1.24.0. Syntax/format and ZIP integrity can be checked locally, but Go test results must be obtained in the user's Go 1.24+ environment. Do not apply to production until the entire suite and race checks pass.
