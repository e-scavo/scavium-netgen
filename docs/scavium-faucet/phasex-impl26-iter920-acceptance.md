# PhaseX implementation 26 — iteration 920 acceptance

## Baseline and scope
Full iter904 plus sequential overlays 905–919; differential 920 is relative to 919. Implementation number stays **26**. No deployment authorization.

## Internal passes
1. Reviewed manual review creation, inventory, action write and historical read paths.
2. Found that action creation checked logical equality of referenced observation but not physical SQLite storage types of the observation columns; a BLOB with identical bytes can be accepted as valid audit evidence.
3. Added physical-type validation to action creation and historical action reads.
4. Unified operator actor validation between write and read (invalid UTF-8, Unicode whitespace and format characters fail closed).
5. Added canonical UTC timestamp checks to review/action/observation historical reads and chronology cross-checks.
6. Added adversarial SQLite corruption regression tests and legitimate control paths.
7. Added targeted repeated/race verification and chained the previous verifier; checked Go formatting, Bash syntax and ZIP integrity.

## Acceptance matrix
| Case | Expected behavior | Status |
|---|---|---|
| Invalid/invisible actor on action creation | Reject, no action or payout mutation | Test authored; execution pending |
| Corrupt stored actor | Historical action listing errors | Test authored; execution pending |
| BLOB observation/review claim or hash | New action rejected, history fails closed | Test authored; execution pending |
| Noncanonical action/review/observation timestamp | Historical read rejects | Test authored; execution pending |
| Legitimate action lifecycle and superseded reviews | Existing behavior preserved | Regression scheduled; execution pending |
| Full inherited chain | All earlier safety properties pass | Pending developer execution |

Run `bash scripts/verify-impl26-iter920.sh`. The static packaging environment does not certify Go tests. Historical estimates X.5 97%, PhaseX 82% remain unchanged and unverified.

## Remaining closure
Full EVM-local chain acceptance for crash between durable signing and RPC broadcast, ambiguous RPC, reorg/finality, independent process recovery and double-payout prevention. Transversal X.1–X.7 acceptance remains open. Do not deploy until verified.
