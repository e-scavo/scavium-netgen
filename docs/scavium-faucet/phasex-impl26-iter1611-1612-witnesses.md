# Implementation 26: iterations 1611-1612

## 1611: legacy native-claim compatibility

PX1.4 now has an independently executed Go witness: `TestInMemoryWalletProofIsOptionalForLegacyClaim` in `internal/faucet`. The witness only verifies the legacy wallet-proof compatibility behavior; it does not certify the full historical Phase 30 contract or browser behavior.

## 1612: verified registration canonical-evidence boundary

PX7.11 now has an independently executed SQLite witness: `TestVerifiedRegistration1016RejectsMissingCanonicalBlockWithoutSideEffects`. It verifies that a missing canonical block cannot create a durable registration. This is one TOCTOU-related boundary, **not** proof of all three freshness checks, chain reorganizations, or live RPC behavior.

## Evidence and limitations

- Selected Go tests: PASS.
- `scripts/verify-impl26-iter1612-witness-test.py`: PASS.
- `scripts/verify-impl26-iter1461-contract-evidence.py`: PASS, 35 individually mapped offline witnesses out of 46.
- Full certification: **0/46**; live EVM, browser, normal/race and multiprocess acceptance remain open.
- Historic functional estimate remains 82%, pending a measured functional reassessment.
