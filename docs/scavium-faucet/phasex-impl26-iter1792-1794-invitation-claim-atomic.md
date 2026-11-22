# Impl26 iterations 1792–1794: atomic claim/invitation redemption

Baseline: installed iteration 1619, cumulative differential 1620–1791. This increment is cumulative, not a new installed baseline.

## 1792: Combined claim writer validation

`CreateClaimWithWalletChallenge` redeems an invitation inside its claim transaction, independently of `ConsumeInvitationCode`. Its SQL predicate previously lacked integer storage-class and bounds checks on `uses`/`max_uses`, allowing corrupted unlimited counters to overflow. The guarded UPDATE now enforces nonnegative integer counters, `uses < MaxInt64`, canonical enabled flag, text storage for identifying/timestamp columns, and the existing finite-use and campaign checks. A failed predicate returns `invalid_invitation_code` without inserting the claim or spending the wallet challenge.

`TestInvitation1792ClaimWriterRejectsCorruptCounter` exercises ten corrupt cases and verifies invitation and claim rollback. Historical `TestWalletClaimInsertRollbackRestoresInvitationIter57` remains green.

## 1793: Positive boundary

`TestInvitation1793ClaimWriterUnlimitedBoundary` verifies that an unlimited code at `MaxInt64-1` can be consumed exactly once more, then refuses the next claim without counter wraparound or claim persistence.

## 1794: Verification and limitations

Focused matrix passed with `-race -count=2`, including historical rollback and invitation integrity tests. An attempted complete SQLite package run did not finish before the execution environment timeout; therefore the full SQLite, global normal/race and offline acceptance suites are NOT certified by this increment. The earlier estimated completion remains 82%, with four individual PhaseX witnesses still unclosed; no claim is made that this patch closes one of those contracts.

Do not apply until more accumulated milestones are ready; installed baseline remains 1619.
