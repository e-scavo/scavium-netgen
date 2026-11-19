# Implementation 26 — iteration 1026: wallet challenge transactional contract

## Productive changes

- `CreateClaimWithWalletChallenge` and both token-registration paths now reject persisted wallet challenges with future creation times (relative to both the verified caller timestamp and the server clock), blank nonce/message, and expired timestamps. Their atomic `UPDATE` statements remain under the existing SQLite transaction/write lock.
- Consumption timestamps in the claim/registration paths now reflect server time rather than a caller-supplied verification timestamp.
- Pre-commit checks for claim and token registration reject malformed persisted challenges, invalid creation/expiration ordering, and future creation instants. Rejected operations roll back challenge consumption and all associated state.
- SQLite `julianday` is used for timestamp predicates to avoid lexical comparison errors when RFC3339Nano strings contain different fractional-second precision. Subsecond boundary checks remain in Go at commit.

## Local verification

- Five repetitions of new and related wallet/registration regression tests: PASS.
- `-race` on focused SQLite wallet/registration tests: PASS.
- Complete `chain`, `faucet`, `httpapi` package tests: PASS.
- Complete SQLite package suite: PASS (36.204s).
- Real EVM validation: intentionally deferred. Global `./...` and global `-race`: not yet certified.

## Remaining

Continue X.7 role/proxy/activation acceptance, cross-process recovery and PhaseX.1–X.7 full acceptance. Percentages remain historical estimates until a new acceptance audit.
