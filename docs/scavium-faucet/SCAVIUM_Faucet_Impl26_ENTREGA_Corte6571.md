# SCAVIUM Faucet — Implementation 26 — Cut 6571

Base: complete operator 6570.1 ZIP, SHA256 `7ef2905efad9ff43710b1f19c55df979a9ed46d9b5bf631c686f1d57c1eaaf72`.

## Scope

Resolve the already-persisted SCPROV1 pending registration without a new registration or manual database change. The 2026-12-14 incident had an authority timeout (5s total) and a 202 pending commit (11675ms), which Wallet subsequently recovered; independently a challenge failed with SQLITE_BUSY code 5 (5468ms). The 10s production HTTP write deadline can lose a valid response after commit. All three are addressed narrowly. Actual live RPC method latency and SQLite writer identity remain unknown; no retroactive causal claim is made. Wallet's exact Dart timeout/parser remains to be audited in its separate source.

- Registration authority budget 18s, complete existing verifier unchanged. Logical method timing diagnostics; no raw secrets.
- Actual HTTP server route-specific context/write budgets 25s/28s for registration/reverify and 12s/15s for challenge, all other server paths keep their former deadlines. Flush diagnostic, initial POST contract preserved.
- One bounded retry only for exact SQLITE_BUSY 5 before challenge writer reservation; no INSERT or COMMIT retry. No global SQLite policy changes.
- Owner-authorized new reverify endpoint, same pending ID, fresh proof, exact immutable original snapshot, original submit audit and consumed proof, trusted RPC and final canonical fence. Atomic same-row approval, disabled token, provisional listing, and distinct evidence audit. No manual admin approval, no financial action. Failure preserves pending row and fresh proof. No new schema migration.
- All modified/new Go sources gofmt and checked against import grouping normalization used in 6570.1. Prior sealed manifests and append-only audit are preserved via preimage shadow replay. No hardlinks.
- Contract, restrictions and operational checks: `SCAVIUM_Faucet_Impl26_WALLET_REGISTRATION_Corte6571.md`.

## Validation

Exact previous 149-test focal inventory plus 25 additional tests; 174 selected per pass. The local Go 1.23.2 offline environment differs from operator Go 1.24.13. Full repository suite is not requested; only focal regressions and affected builds. Refer to the sealed validation log for actual execution counts/results. DEV and TESTNET acceptance remain pending, as does real SCPROV1 automatic re-verification. The original owner-registration read recovery is already accepted from Wallet evidence. X.5 historical reference 82% / 18% unchanged until formal matrix recalculation.

## Operator

Apply exclusively on 6570.1. Run `python3 scripts/impl26/verify_impl26_delivery_6571.py --check-cut-6571`; then `FOCUSED_PASSES=2 GO_BUILD_TIMEOUT=600s GO_TEST_TIMEOUT=600s bash scripts/check-impl26-functional-6571.sh`; then `make clean && make build`. Do not deploy before DEV acceptance, do not register SCPROV1 again, do not mutate SQLite manually. No remote or financial operations were performed by this delivery.

Actual local results: 348/348 main tests, 620/620 subtests, no omissions; go vet, canonicality (305 files, 49 packages, zero violations), both builds PASS.
