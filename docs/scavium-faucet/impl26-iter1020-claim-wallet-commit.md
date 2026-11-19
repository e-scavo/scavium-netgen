# Implementation 26 — iteration 1020: wallet challenge expiry at claim commit

## Productive defect and fix
The claim writer `CreateClaimWithWalletChallenge` previously consumed a wallet challenge with a caller-provided timestamp and committed a claim without checking that the challenge remained unexpired at commit time. This differed from registration writers hardened in iteration 1019.

`validateClaimChallengeAtCommit1020` now re-reads the consumed challenge's persisted expiry on the pinned SQLite connection while the `BEGIN IMMEDIATE` transaction is still open, comparing expiry against the current UTC time. It rejects expired or malformed evidence fail-closed, causing the existing transaction rollback to restore challenge consumption and discard the claim. The proofless claim writer remains unchanged.

## Regressions and results
`TestClaimChallenge1020ExpiredAtCommitRollsBack` passes a deliberately historical signature verification time against a challenge already expired in real time; asserts `ErrWalletChallengeInvalid`, no claim and no consumed challenge. Focal suite 5x PASS; related challenge tests 3x PASS; chain/faucet/httpapi PASS; focal race PASS. Full SQLite suite attempted but timed out, NOT PASS. No EVM tests run.

## Remaining
Actual blocking/delay crossing expiry during a SQLite transaction, global tests, cross-process recovery/finality, X.7 authority/proxy/activation policy, and X.1–X.7 acceptance remain. Progress percentages remain unverified historical estimates.
