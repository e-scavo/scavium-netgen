# PhaseX implementation 26 — cumulative iterations 760–762

## 760 — Historical journal conflict barrier

`resolveConfirmedSignedAttemptTx` now checks **resolved** signed journal entries
for the same transaction hash or signer/chain/nonce as the claim being resolved.
This complements the unresolved-journal and `transactions` history checks from
757–759. The guard executes within the same SQLite write transaction as the
request/transaction/journal transition. Even if a historical transaction row
was lost, a resolved signed journal entry remains conflicting evidence.

## 761 — Failure atomicity review

The new guard runs before the request state update, transaction insertion and
journal resolution. Any conflict or SQL error returns without committing.
Existing checks for unresolved journal collisions, historical transaction hash
reuse and duplicate claim transactions remain in place.

## 762 — Adversarial regression

`TestResolution762RejectsResolvedJournalCollisionWithoutTransactionRow`
exercises hash collision and signer/chain/nonce collision, each with no
historical transaction row, and checks that the current claim remains `sending`,
its journal unresolved and its transaction history empty.

## Validation and release status

Source formatting and cumulative ZIP integrity are checked locally. Go tests,
race and EVM end-to-end checks remain deferred until the user applies the
cumulative incremental on their Go 1.24+ environment. These new tests are not
claimed as executed. Implementation number remains **26**.
