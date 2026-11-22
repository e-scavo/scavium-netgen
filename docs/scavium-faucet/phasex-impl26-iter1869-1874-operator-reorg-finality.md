# Iter1869–1874 — Public operator reorg/finality


## Iter1869–1874 — Public operators under reorg and finality adversarial transitions

- 1869–1870: one-shot public operator rejects an orphaned receipt (canonical header mismatch); independently leased successor confirms only a canonical replacement receipt, with no rebroadcast and exactly one durable confirmation.
- 1871–1872: one-shot operator rejects an immature canonical receipt and a later invocation resolves only after sufficient finality.
- 1873–1874: renewing/heartbeat public operator rejects orphaned and immature receipts and accepts later mature canonical evidence without rebroadcast.
- New tests PASS. Focused race suite (1869,1871,1873,1867,1864,1862) PASS in 4.801s. No production code changes in this pass; broader contractual acceptance and live-chain tests remain pending. Historical progress 82%/18%; NO APLICAR.
