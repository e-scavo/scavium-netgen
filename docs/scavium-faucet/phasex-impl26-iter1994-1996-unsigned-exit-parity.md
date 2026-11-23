# SCAVIUM Faucet Impl26 — Iter1994–1996

Base: complete 1955 plus cumulative differential 1956–1993.

1994: direct unsigned sending exits reject BLOB SQLite metadata (reason, token_id, token_symbol, campaign_id, invitation_code), and verify id/status storage types. Five adversarial tests PASS.

1995: distinct connection commits metadata corruption; both exits reject it and repair allows release. PASS.

1996: historical Iter62 regression discovered by broadening tests. Missing claims in Fail again return ErrNotFound; non-sending claims cannot retry. Focused suite and race PASS.

Evidence: test-1994-1995.log, test-1996-fixed.log, test-1996-race.log (local work logs, not included in differential).

No general suite or formal E2E certification claimed. NO APLICAR until general validation.
