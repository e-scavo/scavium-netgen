# Iter1012 — Canonical authority evidence (implementation 26)

## Production change

The trusted authority reader now supplies HeaderByNumber. Verification pins the hash of the confirmation-delayed block before contract calls, then checks the same block hash after successful owner/role authorization and final chain/head checks. Missing, inconsistent, cancelled or reorged headers fail closed. AuthorityEvidence includes BlockHash. This is an interface change for custom AuthorityReader implementations: they must implement HeaderByNumber. The production Ethereum client already supports it.

## Local validation

- chain tests x5: PASS
- chain race x1: PASS
- go build ./cmd/scavium-faucet: PASS
- chain/httpapi/sqlite Authority|Activation|Revalidate x2: PASS
- compile-only tests chain/faucet/httpapi/sqlite: PASS
- go test -count=1 -timeout 240s ./...: INTERRUPTED (global SQLite suite exceeded execution budget); earlier attempt exposed missing HeaderByNumber in three test mocks, now repaired and compile verified.
- EVM real: DEFERRED by user.

## Still pending

Physical multiprocess SQLite/finality acceptance; additional X.7 policy/role/proxy validation and end-to-end transitions; PhaseX.1–X.7 matrix; full normal/race suites; real EVM acceptance after implementation closure. Historical PhaseX completion 82%, remaining 18%, not recertified.

## Application

Single cumulative incremental 1005–1012 relative to the full 1004 base. Not recommended for application yet pending broad validation and functional block closure.
