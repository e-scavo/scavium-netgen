# PhaseX implementation 26 — iteration 925 acceptance

## Baseline
Full 904 plus ordered increments 905–924. Iteration 925 is a differential against 924, not a new implementation.

## Production change
The manual-review creation path previously joined signed attempts using ordinary SQLite equality, which can hide physically corrupt BLOB claim identities. A new transaction-local inspection counts all matching journal identities by CAST and rejects any non-TEXT claim or transaction hash before the authorization join. The read-only review inventory now counts physical identities using CAST and rejects non-TEXT journal transaction hashes even if they are not the first row. No payout state transition or repair is introduced.

## Acceptance cases
- Reject BLOB claim identity when creating a review; preserve `sending` and do not insert review.
- Reject BLOB transaction hash when creating a review; preserve `sending` and do not insert review.
- Reject corrupt signed hash when listing manual reviews.
- Preserve valid single-journal inventory and review history.
- Run iter925 targeted tests, race regressions and inherited verifier chain.

## Evidence / limitations
Static formatting and shell syntax can be checked in the build environment. Go functional and race tests are not asserted PASS without execution. X.5 and PhaseX percentages remain historical (97% and 82%); this change alone does not establish acceptance of RPC, reorg, multiprocess or double-payout scenarios.
