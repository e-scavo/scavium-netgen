# Iter1879–1880 — Authority genesis boundary


## Iter1879–1880 — X.7 authority canonical-height boundary

- Iter1879 (production): `verifyERC20AuthorityBase` rejects genesis-height evidence (latest == required confirmations), aligning the chain verifier with the SQLite activation requirement that authority evidence has a nonzero canonical block. This is a fail-closed cross-layer contract correction; the first post-genesis block remains eligible.
- Iter1880 (regression): verify direct owner, AccessControl role and combined owner/role public entrypoints cannot authorize a genesis snapshot, and role/combined checks do not proceed to contract calls after the invalid height is detected.
- Full `internal/chain` and `internal/admin` packages PASS in normal and race mode. Contract inventory adversarial tests PASS; contract evidence adversarial tests PASS. Global normal/race and complete X.1–X.7 acceptance not executed. Historical 82%/18% remains provisional. NO APLICAR.
