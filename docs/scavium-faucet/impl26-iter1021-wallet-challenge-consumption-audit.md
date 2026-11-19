# Implementation 26 / iteration 1021 — wallet challenge consumption

## Productive change

`ConsumeWalletChallenge` now rechecks expiration against the actual UTC clock before committing the transaction. A stale caller-supplied timestamp can no longer authorize a consumed challenge after expiration. Failed validation rolls back the consumed marker. This closes the standalone consumption path after the registration (1019) and claim (1020) changes.

## Regression and compatibility

`TestConsumeWalletChallenge1021RejectsStaleCallerTimeAndRollsBack` and `TestConsumeWalletChallenge1021FreshChallengeStillWorks` cover expiration, rollback, valid consumption and replay. `TestWalletChallengesPersistExpireAndReplay` now uses a live UTC timestamp instead of a historical fixed date for its positive case.

## Executed locally

- Focused SQLite tests, count=5: PASS.
- Focused SQLite race tests: PASS.
- Complete chain, faucet and httpapi package tests: PASS.
- Complete SQLite suite: attempted but exceeded available execution time; NOT certified.
- Real EVM tests: deferred until implementation closure.

## Remaining

Audit the complete SQLite suite, other challenge consumers, X.7 authority and proxy policy, multiprocess recovery/finality, and the X.1-X.7 acceptance matrix. No percentage increase is certified by this local fix.
