# Implementation 26 — iteration 1019: wallet challenge expiry at commit

## Defect
The caller-supplied challenge validation timestamp was used when consuming the wallet challenge, but the transaction could remain open until after its expiry. A valid signature challenge must not grant an auto-approved ERC20 token or a regular registration after the real expiry time.

## Fix
`validateConsumedChallengeAtCommit1019` reads the challenge's stored expiry in the same SQLite transaction, verifies it is still consumed by that transaction, and compares it against the current wall clock immediately before commit. Both `CreateVerifiedTokenRegistrationWithChallenge` and `CreateTokenRegistrationWithChallenge` use this guard. Rejection rolls back the challenge consumption, registration, catalog token, and audit changes.

## Verification
The new regression provides a deliberately historical caller timestamp with an actually expired challenge and verifies no durable side effects. Five focal repetitions and race-focused testing passed. Related registration tests and chain/faucet/httpapi passed. The attempted combined broad SQLite run exceeded execution time; it is NOT claimed to pass. EVM tests remain deferred.

## Remaining
A real SQLite delay spanning expiry, whole SQLite/global suites, process-level recovery/finality and complete X.1–X.7 acceptance remain pending. PhaseX global progress remains historically estimated at 82%, not newly certified.
