# PhaseX / Implementation 26 / Iteration 923 — parent-evidence consistency

## Source of truth
Full repository through iteration 922; this patch is incremental **over 922**, not over 904.

## Productive changes
- `ListManualReviewActions` validates review/observation identity, physical SQLite storage classes, canonical UTC timestamps, decision and chronology even when the requested action page is empty or its cursor is past the end.
- `RecordManualReviewAction` invokes the same parent-evidence validator before appending an action, under its existing writer transaction and fence.
- An unknown review with no historical actions preserves the previous empty-page behavior; an unknown review with orphaned actions is rejected.
- Fail closed; do not alter `sending`, journal, fence, observations, reviews, or historical actions on validation failure.

## Internal implementation passes
1. Rebuilt from iteration 922 and inspected existing history/parent contracts.
2. Located empty-page bypass of parent observation checks.
3. Extracted full parent-evidence integrity validation with physical type checks.
4. Applied the validator on reads, including empty pages and high cursors.
5. Applied the validator on append, keeping transaction/fence semantics.
6. Preserved unknown-review empty behavior while rejecting orphaned history.
7. Added corruption and healthy-path regression tests; reviewed static format.
8. Prepared inherited verifier and differential packaging.

## Acceptance matrix
| Case | Required | Evidence |
| --- | --- | --- |
| Empty page + mismatched review hash | reject | `TestReview923EmptyHistoryParentCorruption` |
| Empty page + corrupt decision | reject | same |
| Empty page + noncanonical observation/review time | reject | same |
| Empty page + BLOB observation hash | reject | same |
| High cursor hides invalid parent | reject | same |
| Append after corrupt parent | reject without payout mutation | same |
| Healthy empty page then append | succeed | `TestReview923EmptyHistoryValidParentAndLaterAction` |

## Validation status
`gofmt`, `bash -n`, ZIP CRC and file-differential verification are static checks only. Go tests and race tests must run in a project-compatible toolchain. No claim of functional PASS until verified.

## Remaining
Cross-process EVM acceptance, signed-RPC uncertainty, reorg/finality, duplicate-payout prevention and cumulative Go regression. The historical 97% X.5 / 82% PhaseX are **not** independently certified.
