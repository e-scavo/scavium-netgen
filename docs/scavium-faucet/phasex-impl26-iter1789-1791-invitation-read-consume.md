# Impl26 iterations 1789-1791: invitation integrity

Baseline: installed 1619; differential cumulative archive 1620-1791.

- 1789: ConsumeInvitationCode rejects noncanonical `enabled` values and invalid SQLite storage classes for campaign identity and timestamps, in the atomic UPDATE. This prevents accepting SQLite truthy values such as `2` and coerced BLOB metadata.
- 1790: scanInvitationCode rejects invalid counter ranges, enabled values outside {0,1}, and reversed chronology. The read path no longer silently translates corrupted rows into apparently valid domain invitation objects.
- 1791: regression coverage for corrupt read and consume paths, including preservation of rejected records and historical invitation tests. The focused race suite and config/chain/frontend packages passed. A full SQLite run exposed an older test that deliberately advances a supplied clock for wallet-claim rollback; the initial future-timestamp rejection was removed to preserve that supported behavior.

Caveats: SQLite numeric affinity can normalize REAL 1.0 into INTEGER 1, so regression cases use nonintegral REAL 1.5. This hardening does not certify the entire PhaseX contract matrix, finality/reorg, multiprocess fencing, or global acceptance. Do not apply the differential archive until instructed.
