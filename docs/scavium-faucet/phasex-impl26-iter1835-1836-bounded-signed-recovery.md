# Iter1835–1836: Exact bounded signed recovery chronology


## Iter1835–1836 — Bounded signed journal chronology without floating-point precision loss

- Iter1835: `listUnresolvedSignedAttemptsLimited323` no longer converts fractional timestamps to SQLite `REAL` for bounded recovery ordering. It compares nine-digit zero-padded fractional text after timezone-normalized whole-second ordering. Prevents adjacent-nanosecond signed evidence from being selected in the wrong bounded batch.
- Iter1836: mixed timestamp fraction widths (no fraction, one digit, nine digits), offset-equivalent instants, and second boundary are verified for correct bounded ordering. No changes to signed payload validation, journal mutation, or rebroadcast authorization.
- Focused offline Go 1.23.2 `TestSignedRecovery1835BoundedAdjacentNanoseconds`, `TestSignedRecovery1836MixedFractionWidthsAndOffsets`, `TestSignedRecovery1808NanosecondBoundedOrdering`: PASS normal and `-race`.
- Integrated full suite, crossphase acceptance and real EVM/Wallet remain pending; 82%/18% historical estimate unchanged; NO APLICAR.
