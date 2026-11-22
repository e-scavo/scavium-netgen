# Iter1842–1843: persisted lifecycle integrity


## Iter1842–1843 — Persisted administrative blocklist and campaign lifecycle fail-closed reads

- Iter1842: `ListAdminBlocklist` rejects persisted RFC3339 zero instants and does not return a partial inventory; valid timezone offsets retain support.
- Iter1843: `scanCampaign` rejects zero created/updated instants, reversed created/updated chronology at nanosecond precision and non-boolean enabled flags, without normalizing corrupt rows into valid domain campaigns. Applied to all campaign read callers through the shared scanner.
- New adversarial tests `TestBlocklist1842RejectsZeroTimestampWithoutPartialInventory` and `TestCampaign1843RejectsCorruptLifecycleWithoutPartialPage` PASS, plus selected prior regression tests. Focused `-race` PASS. No contractual closure; 82% historical implemented / 18% pending. Full suite, multiprocess recovery, signed journal E2E, finality/reorg, on-chain authority X.7 and contract X.1-X.7 remain open. NO APLICAR.
