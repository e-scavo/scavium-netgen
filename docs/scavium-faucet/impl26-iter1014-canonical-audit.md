# SCAVIUM Faucet — Implementation 26 / iteration 1014

Base: complete user ZIP 1004 plus cumulative incremental 1013. This iteration is cumulative, differential against the complete 1004 baseline.

## Confirmed improvement

The ERC20 authority verification introduced a pinned canonical block hash in 1012, but the SQLite auto-approval audit detail continued recording only the block height. A same-height reorganization could not be distinguished from that audit record alone. The atomic auto-approval audit now also records `block_hash=<0x...>` from the supplied `AuthorityEvidence`. No schema migration or public API change is required.

The new SQLite regression `TestAuthority1014VerifiedRegistrationAuditsCanonicalHash` commits a verified registration with a nonzero pinned hash and verifies the durable audit detail. Existing rollback/replay and auto-approval tests continue to pass. This is an audit-traceability improvement; it is NOT a fresh on-chain revalidation and does not prove that arbitrary callers supply genuine evidence. Existing legacy tests use zero-hash evidence; tightening the SQLite evidence trust boundary requires a separately evaluated compatibility and caller contract decision.

## Local validations

- `go test -count=5 -timeout 180s -run 'TestAuthority1014|TestVerifiedRegistration' ./cmd/scavium-faucet/internal/store/sqlite`: PASS
- `go test -race -count=1 -timeout 180s -run 'TestAuthority1014|TestVerifiedRegistration' ./cmd/scavium-faucet/internal/store/sqlite`: PASS
- `go test -count=1 -timeout 300s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi`: PASS
- `go build ./cmd/scavium-faucet`: PASS
- Full SQLite package and full global normal/race suites: NOT EXECUTED in this iteration.
- Real EVM integration: DEFERRED at user request until implementations are complete.

## Still open

1. Review whether SQLite's verified-registration writer must reject evidence lacking canonical block hash, while preserving compatibility with legacy tests and callers.
2. Revalidate authority at token/campaign activation and audit its canonical block identity end-to-end; review concurrent changes and proxy/role policies.
3. Complete multiprocess SQLite/worker/finality recovery and X.1–X.7 acceptance matrix.
4. Complete full normal/race suites and live EVM testing only at the agreed final validation stage.

Historical estimate remains PhaseX 82% complete / 18% outstanding, not recertified by this audit improvement. Do not deploy.
