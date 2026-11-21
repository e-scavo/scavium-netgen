# Impl26 / 1575–1577: offline acceptance and cache isolation

Base: complete repo 1471 + cumulative differential 1574. This delivery is cumulative from 1471; do not apply yet.

- 1575: include Go build environment (GOOS, GOARCH, GOFLAGS, CGO_ENABLED, GOEXPERIMENT, GOTOOLCHAIN) in cached-evidence fingerprint; include more test fixture formats.
- 1576: add a full acceptance entrypoint that composes resumable normal/race runs and three independent transversal verification scripts. Final PASS is emitted only after all phases succeed.
- 1577: invalidate cached evidence after fixture changes; remove stale acceptance.pass at the beginning of each full acceptance run.

Verified: resumable adversarial smoke PASS; JSON parser 12 adversarial scenarios PASS; shell syntax PASS; normal worker and faucet PASS. Combined race attempt interrupted before completion, NOT PASS. Full acceptance not yet executed to completion, NOT PASS. No changes to database schema or go.mod/go.sum.

Offline Go environment: Go 1.23.2 with preloaded project dependency cache; GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local. Preserve original contracts, all previous tests and historical evidence. No real EVM transaction is exercised by offline acceptance.

Pending: complete normal/race acceptance (SQLite long-running package), transversal multiprocess/SIGKILL and owner-commit; certify 46 PhaseX contracts (26 lacking offline witnesses); Wallet/browser, EVM, finality/reorganizations. Historical progress 82% estimated / 18% remaining, unchanged.
