# Iter1912–1915 — Public read cancellation parity


## Iter1912–1915 — Public read cancellation parity

- Iter1912: both in-memory and persistent Status endpoints check cancellation after the injected clock callback, preserving parity even if a clock callback cancels the request.
- Iter1913: in-memory Tokens checks cancellation after materializing the public token catalog.
- Iter1914: in-memory AddressStatus checks cancellation while scanning the claim index under the read lock, releasing the lock on cancellation.
- Iter1915: persistent Tokens checks cancellation after applying runtime policy to public token responses.
- Regression coverage: parity_cancellation_iter1912_1915_test.go tests clock-triggered cancellation in both adapters and canceled catalog queries.
- Verification: full internal/faucet package PASS; internal/faucet, internal/chain, internal/admin PASS with -race. Full repository suite and contractual X.1–X.7 acceptance NOT certified.
- Remaining: timestamp contract UpdatedAt, multiprocess recovery/fencing, signed journal/double payout, finality/reorg, on-chain X.7, witnesses PX1.1/PX1.2/PX1.3/PX6.1. Historical estimate 82% and 18% pending. NO APLICAR.
