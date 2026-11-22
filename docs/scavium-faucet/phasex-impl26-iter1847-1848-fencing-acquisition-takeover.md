# Iter1847–1848 — Fencing acquisition and takeover


## Iter1847–1848 — Fencing acquisition wait and takeover

- 1847: AcquireReconciliationFence samples current time after the transaction reads the persisted lease, not before a potentially delayed BeginTx. A waited acquisition no longer rejects an already-expired predecessor based on a stale pre-wait timestamp. Test1847 uses a single SQLite connection and a held transaction to reproduce a real connection wait; PASS.
- 1848: Adversarial successor generation test confirms old token cannot renew, release or validate successor after takeover; PASS.
- Selected multi-process/crash/fencing regressions PASS; focused race PASS. No change to the documented generation/owner renewal semantics and no claim of full recovery completion.
- Completion estimate remains 82% / 18%; X.1–X.7 certification, full suite, real Wallet/EVM testing remain pending. NO APLICAR.
