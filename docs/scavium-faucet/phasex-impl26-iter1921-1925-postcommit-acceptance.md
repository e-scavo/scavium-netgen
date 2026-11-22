# Iter1921–1925 — Post-commit cancellation acceptance


## Iter1921–1925 — Deterministic post-commit cancellation acceptance

- 1921: InMemoryReadService.VerifyWalletProof rechecks cancellation after consuming a challenge. The consumed proof is not restored and a canceled call never reports success.
- 1922: deterministic in-memory token-registration sink cancellation after commit; registration persists and proof cannot be replayed.
- 1923: deterministic in-memory challenge consumption cancellation via injected clock; proof cannot be replayed.
- 1924: real SQLite atomic registration/challenge/audit writer interposition cancels after commit; registration transaction remains committed and challenge consumed.
- 1925: real SQLite ConsumeWalletChallenge interposition cancels after commit; proof remains consumed.
- Verification: focused 1922–1925 PASS, complete internal/faucet PASS. Full repository and formal X.1–X.7 acceptance not run.
- Remaining: timestamp UpdatedAt contract, multiprocess recovery/fencing, signed journal/double payout, finality/reorg, authority on-chain X.7, PX1.1/PX1.2/PX1.3/PX6.1. Historical estimate 82% /18% remaining. NO APLICAR.
