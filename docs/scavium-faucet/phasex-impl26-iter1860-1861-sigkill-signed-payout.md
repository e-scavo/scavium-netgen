# Iter1860-1861 — SIGKILL signed payout recovery


## Iter1860-1861 — SIGKILL pending signed payout recovery and no double confirmation

- Iter1860: a real subprocess acquires a durable lease while a signed payout remains `sending`; SIGKILL does not release the lease. A successor acquires generation+1 after expiry and confirms the persisted signed transaction using a mocked RPC receipt, without rebroadcasting.
- Iter1861: the killed owner's stale token cannot confirm before or after the successor commits. Exactly one confirmation proof and one signed journal entry remain.
- New integrated test TestIter1860SIGKILLPendingSignedPayoutSuccessor PASS. Race-focused test with existing 812, 1076 and 1077 PASS (6.994s). No production changes in this iteration; acceptance for other crash windows and live EVM remains open. Historical 82%/18%; NO APLICAR.
