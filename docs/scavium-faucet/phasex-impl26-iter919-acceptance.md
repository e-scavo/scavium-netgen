# SCAVIUM Faucet — PhaseX / Implementation 26 / Iteration 919

## Base and delivery contract

Base: full 904 plus differential incrementals 905–918. This 919 archive is **only** a differential over 918. Implementation number remains 26. No user application recommended until a larger, runtime-verified functional block is closed.

## Iterative engineering record

1. Audited the current reconciliation-fence and payout-reservation guards, including the 917/918 hardening and migration sentinel.
2. Traced manual-review creation, review inventory, and fenced canonical confirmation through SQLite evidence identity queries.
3. Identified a concrete inconsistency: canonical confirmation already detects BLOB observation claim identities with `CAST(claim_id AS TEXT)` and `typeof`, while manual review creation and review inventory used TEXT-only equality, which can hide a newer malformed observation.
4. Hardened manual-review creation to reject malformed observation identities for the same claim, and require the latest physical observation even when its identity has been externally corrupted.
5. Hardened review inventory to fail closed on such corruption rather than incorrectly reporting `EvidenceCurrent` for an older review.
6. Added out-of-band SQLite corruption tests for review creation and historical inventory, including payout state immutability.
7. Added a positive-control regression: ordinary supersession keeps a historical review readable but marks its evidence stale.
8. Reviewed the code formatting, shell verifier syntax, differential content, and archive CRC.

## Acceptance matrix

| Scenario | Expected | Execution |
|---|---|---|
| Newer observation with BLOB claim identity | Reject manual review of older observation | Not run |
| Corrupted newer observation after review creation | Reject inventory rather than conceal corruption | Not run |
| Rejected review under corrupted observation | No review inserted, payout remains `sending` | Not run |
| Legitimate newer TEXT observation | Historical review remains readable and `EvidenceCurrent=false` | Not run |
| Existing review and confirmation regressions | Preserve previous behavior | Not run |

Execute `bash scripts/verify-impl26-iter919.sh` in a development environment to run repeat, race and inherited checks. Static checks do **not** constitute Go runtime acceptance.

## Outstanding acceptance

Full local-EVM deterministic crash boundary (signed journal persistence -> RPC send), cross-process failover, reorg/finality, idempotent no-double-payout and X.1–X.7 cross-cutting closure. Historical estimates X.5 97%, PhaseX 82% remain unverified and unchanged.
