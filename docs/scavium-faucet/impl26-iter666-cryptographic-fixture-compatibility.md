# Implementation 26, internal iterations 664-666: signed watcher fixture compatibility

## Scope

The cryptographic fences added in 661-663 reject synthetic `signed_tx=x'01'` values. Several earlier *positive* regression tests still used this synthetic payload and would fail after the stronger validation, even though they intended to exercise a matching, resolved journal. This is a test-suite regression, not a reason to weaken production validation.

- **664**: Replace the positive matching journal fixtures in tests 630, 639 and 648 with real EIP-155-signed Ethereum transactions from `signedFixture93`. Persist the corresponding hash, nonce, sender and signed bytes consistently.
- **665**: Update the stale-snapshot terminal mismatch test 639 to begin with a genuine signed journal and only then corrupt the transaction row. This preserves the intended error assertion (`journal mismatch`) instead of triggering the unrelated invalid-signature fence. Update the resolved half of test 651 to use genuine evidence, while keeping the unresolved half as a fail-stop test.
- **666**: Add a disk-backed close/reopen positive regression for cryptographic journal verification followed by receipt-bound terminal confirmation.

These changes are confined to tests and documentation. The fail-closed production validation added in 661-663 remains intact. Earlier intentionally corrupt fixtures are retained as negative cases.

## Validation and limits

`gofmt` was executed. ZIP integrity and cumulative membership are checked at packaging time. Go execution remains blocked by the available Go 1.23.2 toolchain versus the project's Go >= 1.24 requirement. No Go tests, race tests or EVM integration tests are claimed to have passed.

The remaining P0 items are Go 1.24+ validation, RPC ambiguity/crash/restart E2E, cross-host signer exclusivity and reorganization E2E. Keep the general PhaseX estimate at 82% and X.5 at 97% pending verified acceptance.
