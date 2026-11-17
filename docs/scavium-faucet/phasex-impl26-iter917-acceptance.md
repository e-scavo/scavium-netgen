# PhaseX implementation 26 — Iteration 917 — payout reservation / operator fence authority parity

## Confirmed source discrepancy

Iteration 916 hardened acquisition, renewal, release and transaction-scoped reconciliation to reject noncanonical persisted expiry strings. The independent payout reservation gate in `reconciliation_reservation_gate_iter356.go` still used permissive `time.Parse`, accepted expired owners containing Unicode format/space characters, and did not reject an owner assigned to the never-issued generation zero. A malformed authority row could therefore be interpreted as a free payout reservation gate while reconciliation refused the same record. This is a cross-path fail-closed discrepancy, not a claim of demonstrated double payment.

## Production fixes

1. Payout reservation now calls the same `parseStoredFenceExpiry916` parser used by reconciliation. It rejects noncanonical UTC offsets, redundant fractional precision and malformed dates, even for expired or unowned records.
2. Payout reservation now uses `validFenceInput` for any nonempty persisted owner, rejecting malformed UTF-8, Unicode format/space, controls and oversize identifiers.
3. Both payout reservation and fence acquisition reject a nonempty owner with generation zero; only an empty generation-zero row is a valid unissued initial authority state.
4. The existing live-fence `domain.ErrReconciliationFenceActive` behavior and legitimate expired/released fence behavior are preserved. No schema changes, automatic repair, RPC broadcasts or wallet integration.

## Test matrix

`TestReservation917CorruptFenceBlocksBothReservationPaths`: 8 corrupt authority cases, including offset/fraction, malformed timestamp, Unicode owner, generation zero and BLOB owner. Asserts read gate, exclusive dequeue and legacy batch dequeue reject; durable authority snapshot is unchanged.

`TestReservation917LiveAndReleasedFenceBoundary`: live lease blocks; release permits reservation gate.

`TestReservation917ExpiredWellFormedOwnerAllowsGate`: a legitimate expired owner is not permanently locked out.

`TestReservation917ZeroGenerationCannotBecomeOwner`: acquisition cannot normalize corrupt generation-zero ownership into a valid lease.

## Verification and release

Run `bash scripts/verify-impl26-iter917.sh` on the development repository with the project-supported Go toolchain. The script runs focused tests ten times, a three-pass race subset and the inherited iter916 chain. Formatting and shell syntax can be checked separately. Runtime tests have not been executed in the packaging environment; this iteration must not be called accepted or production-ready on static checks alone.

X.5 97%, PhaseX 82% remain historical, uncertified estimates. Remaining: full acceptance of signed-persist/RPC interruption, independent process competition, canonical reorg/finality, no double payout, and PhaseX X.1–X.7 acceptance.
