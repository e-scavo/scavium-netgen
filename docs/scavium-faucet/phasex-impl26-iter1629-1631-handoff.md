# SCAVIUM Faucet PhaseX implementation 26 — cumulative checkpoint 1629–1631

Base: complete user 1619 ZIP with prompts, plus cumulative 1620–1628 overlay. **Do not apply yet**. The resulting differential is cumulative relative to complete 1619, not a standalone repository.

## Iteration 1629 — operator RPC endpoint trust-boundary validation

A real configuration gap was identified: `Config.Validate` previously required only a nonempty primary RPC URL and checked secondary URLs for emptiness/duplicates. It accepted malformed schemes, missing hosts, credentials in URL authority, and fragments. Added `validateRPCURL` for primary and secondary endpoints; require absolute HTTP(S), nonempty hostname, no URL userinfo/fragment/opaque form. This is syntax hardening, **not** proof of RPC trust, chain identity, or on-chain authority. Existing environment parsing intentionally trims whitespace; initial test expectations were corrected to reflect that established contract, rather than changing production parsing.

## Iteration 1630 — independent PX7.1 witness

Added `TestRPCURL1629RejectsAmbiguousEndpoints` as a narrowly scoped offline witness to `scripts/verify-impl26-iter1461-contract-evidence.py`. Verifier PASS: **36/46 individually mapped offline witnesses**, 10 without individual witness, **0/46 fully certified**. No assertion of real-chain validation.

## Iteration 1631 — focused regression and cumulative packaging

Go 1.23.2, offline dependencies. Local PASS: config normal and race; httpapi, chain, faucet normal and race; evidence verifier; evidence verifier adversarial unit script. Global normal/race and complete acceptance 1576 **NOT RUN**. Wallet/browser and live RPC/EVM **NOT RUN**. Preserve 82%/18% historical functional estimate, not certified.

## Next priorities

Remaining missing witnesses: PX1.1, PX1.2, PX1.3, PX2.3, PX6.1, PX6.2, PX6.3, PX7.7, PX7.14, PX7.17. Continue real defect reproduction in SQLite/in-memory parity, recovery/fencing, finality/reorg and bounded authority RPC; do not substitute witnesses for full certification. Preserve no-deploy/no-funds/no-git rule and Go 1.23.2.
