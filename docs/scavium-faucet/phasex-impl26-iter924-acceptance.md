# PhaseX — Implementation 26 — Incremental 924 (on 923)

## Scope and source of truth

This incremental modifies only files listed in the ZIP, relative to a fully applied 923 base. It does not renumber implementation 26, broadcast transactions, change payout state, or weaken the signed journal / fence invariant.

## Internal passes

1. Reconstructed the full 923 source tree and inspected review creation, review inventory, historical actions and signed journal read paths.
2. Hardened review creation against noncanonical observation timestamps and invalid durable fence owner identities.
3. Hardened review inventory against physical SQLite identity corruption in review/observation IDs and signed journal claim/hash columns.
4. Added cast-based detection of signed journal BLOB claim IDs that SQLite text equality otherwise hides.
5. Added negative tests for malformed observation chronology, invalid owner, signed journal claim/hash corruption, and a positive end-to-end review/action control.
6. Rechecked SQL result-column/Scan arity, formatted Go, checked Bash syntax, generated a strict differential and checked ZIP integrity.

## Acceptance matrix

| Case | Required behavior | Source |
|---|---|---|
| Alternate UTC offset encoding in observation | MarkSendingForManualReview fails; no review created; sending unchanged | TestReview924RejectsNoncanonicalObservationBeforeInsert |
| Invalid durable observation owner | Review creation fails | TestReview924RejectsInvalidStoredObservationOwner |
| Signed attempt hash stored as BLOB | ListManualReviews fails closed | TestReview924InventoryRejectsSignedJournalPhysicalCorruption/hash_blob |
| Signed attempt claim stored as BLOB | Cast-aware detection fails closed | TestReview924InventoryRejectsSignedJournalPhysicalCorruption/claim_blob |
| Valid review and action | Read-only inventory and action lifecycle still work | TestReview924ValidInventoryPreserved |

## Validation command

`bash scripts/verify-impl26-iter924.sh` (10 normal repeats, 3 race repeats, inherited 923 verifier chain).

**Execution status:** Go tests and race tests are NOT executed in the authoring environment; acceptance is NOT certified. No recommendation to apply to production or count the tests as passing.

## Remaining

End-to-end interrupted signing/broadcast, controlled RPC uncertainty, reorg/finality, multi-process lease transfer, full double-payout absence proof, and X.1–X.7 transversal acceptance. Historic X.5 97%, PhaseX 82% are not certified metrics.
