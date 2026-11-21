# Implementation 26 — iterations 1595–1597: additional PhaseX offline witnesses

Source base: cumulative iteration 1594, relative to full 1471.

- **1595 / PX4.2**: `TestTokenRegistrationRequiresWalletProofIter44` exercises absent/incomplete wallet proof against in-memory and persistent registration paths. Does **not** establish positive live wallet proof acceptance.
- **1596 / PX5.2**: `TestPersistentOwnerWalletProofConsumesOnceIter51` checks valid signature, invalid signature, missing proof and replay against a controlled store. Does **not** establish complete owner campaign lifecycle or real wallet integration.
- **1597 / PX5.3**: `TestInMemoryOwnerCampaignRequiresOwnedToken` and `TestOwnerCampaignMutationsRequireAtomicStoreIter1287` check scoped ownership and atomic capability rejection. Does **not** establish all concurrent SQLite owner transfer races.

`verify-impl26-iter1461-contract-evidence.py` now requires these exact tests to execute and pass. Historical 1479 extension regression retains its original minimum threshold, while `verify-impl26-iter1597-new-witnesses-test.py` pins the new exact mappings and total.

Offline witness count **23/46**, remaining **23/46** without individually mapped offline witnesses. **Fully certified: 0/46**, because live/integration requirements remain. Historical global 82% is not recalculated based on offline witness count.

Local verification: structural mapping checks PASS; selected Go tests PASS; actual JSON attestation PASS (23 witnesses). Full `go test ./...`, full race, multiprocess, live EVM/Wallet and finality/reorg acceptance remain pending for this iteration.

Do not apply this cumulative ZIP yet; continue accumulation.
