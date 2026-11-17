# SCAVIUM Faucet — PhaseX / impl26 / iter918

## Contract and cumulative base

Full 904 + incremental 905..917. Iter918 is a differential against **917**, not a replacement for any prior incremental. Implementation remains **26**.

## Internal passes and concrete change

1. Reconstructed and inspected production fencing, migration 014, reservation gate and recovery preflight.
2. Identified an inconsistent durable unowned state: migration 014 and explicit release write only `owner=''` plus the Unix epoch sentinel, while acquisition/reservation accepted other canonical past timestamps.
3. Added `validUnownedFence918` to the production fence contract and rejected non-sentinel unowned records in acquisition.
4. Applied the same invariant to payout reservation, so queueing and operator recovery agree on authority corruption.
5. Added tests across direct acquisition, both dequeue paths, unchanged corrupted database, legitimate release, expired-owned takeover, signed canonical recovery and explicit operator repair.
6. Added chained repeat/race verifier and updated static audit.
7. Inspected formatting and differential packaging.

## Acceptance matrix

| Scenario | Expected result | Runtime evidence |
|---|---|---|
| Unowned canonical past non-sentinel | Reject acquisition and both reservations, no mutation | Not run |
| Unowned canonical future non-sentinel | Reject, no mutation | Not run |
| Migration sentinel and explicit release | Permit subsequent acquisition and reservation gate | Not run |
| Expired valid owned lease | Permit takeover, increment generation | Not run |
| Canonical signed receipt with corrupt unowned fence | Fail closed, zero sends, unresolved journal | Not run |
| Explicit repair then canonical recovery | Exactly one confirmation, zero sends | Not run |

Run `bash scripts/verify-impl26-iter918.sh` in the project development environment. The script repeats targeted tests and race tests and invokes the entire inherited chain. **No Go/race execution is claimed here.**

## Remaining work

Controlled EVM node tests for signed-persist/RPC crash boundaries, reorg/finality and double-payout, plus full X.1–X.7 acceptance. Historical X.5 97%, PhaseX 82% remain estimates, not certified. Do not deploy to production.
