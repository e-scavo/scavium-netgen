# Iteration 876 — signed journal historical claim canonicality

Base: complete iteration 864 plus accumulated increments 865–875. Implementation number remains 26.

## Review passes

1. Reconstructed the accumulated source from the full 864 archive and the partial 875 archive.
2. Audited the historical journal identity predicate in `PrepareSignedTransaction` against the 875 incoming-claim canonicality check.
3. Identified a mismatch: incoming IDs with leading/trailing whitespace are rejected, while a historical signed attempt with such an ID was not considered corrupt (only entirely blank IDs were rejected).
4. Tightened the historical predicate to reject noncanonical leading/trailing ASCII spaces and extended adversarial cases for both sides of the ID.
5. Reworked the fixture to insert the corresponding historical request first, preserving foreign-key semantics; checked Go formatting and shell syntax.

The historical check fails closed before committing any new signed transaction. This does not establish complete EVM recovery acceptance. The test suite requires Go 1.24+ and must be executed on the user's environment at the agreed cumulative checkpoint.

## Still pending

Cross-path audit of journal state, nonce, recovery, ambiguous RPC, reorg/finality, crash/restart and double payout. The E2E blockchain acceptance remains deferred.
