# Implementation 26 / Iteration 1028: authority bytecode bounds

Baseline: complete iter1004 plus cumulative iter1027. No changes to go.mod/go.sum, deployment or live EVM.

Production hardening in `internal/chain/token_authority.go`:
- Reject oversized runtime code (>24576 bytes, EIP-170 bound) for automatic authority evidence; route to manual review.
- Reject malformed or truncated `0xef 0x01` EIP-7702 delegation designators rather than only the exact `0xef 0x01 0x00` prefix.
- All Ownable, AccessControl and combined verification paths share this guard.

Regression: `TestAuthority1028RejectsOversizedAndMalformedDelegation`.

Local verification: targeted 3 repetitions PASS; full `internal/chain` 2 repetitions PASS; targeted race PASS. The broader `faucet`/`httpapi` run timed out, so it is not certified. Global SQLite and `./...` suites remain unverified in this iteration. Real EVM tests deferred.

No functional acceptance percentage adjustment without full X.1-X.7 matrix.
